package store

import (
	"errors"
	"testing"
	"time"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	st, err := Open(t.TempDir() + "/orders.db")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

func newTestOrder(t *testing.T, st *Store, no, plan string, cents int) *Order {
	t.Helper()
	o := &Order{
		ID:          "ord_" + no,
		FamilyID:    "fam_1",
		UserID:      "user_1",
		OpenID:      "o_test",
		OutTradeNo:  no,
		Plan:        plan,
		ProductID:   "p_" + plan,
		AmountCents: cents,
		Env:         0,
	}
	if err := st.CreateOrder(o); err != nil {
		t.Fatalf("create order: %v", err)
	}
	return o
}

// 微信最多重试 15 次，同一笔支付重复推送必须只生效一次，时长不能叠加。
func TestDeliverOrderIsIdempotent(t *testing.T) {
	st := openTestStore(t)
	o := newTestOrder(t, st, "KL20261105000001", "monthly", 990)

	first, err := st.DeliverOrder(DeliverInput{
		OutTradeNo: o.OutTradeNo, WxOrderID: "wx_1", PaidAt: Now(), ActualCents: 990,
	})
	if err != nil {
		t.Fatalf("deliver: %v", err)
	}
	if first.Status != OrderDelivered || first.PeriodEnd == "" {
		t.Fatalf("unexpected order after deliver: %+v", first)
	}
	firstEnd := first.PeriodEnd

	second, err := st.DeliverOrder(DeliverInput{
		OutTradeNo: o.OutTradeNo, WxOrderID: "wx_1", PaidAt: Now(), ActualCents: 990,
	})
	if err != nil {
		t.Fatalf("repeat deliver: %v", err)
	}
	if second.PeriodEnd != firstEnd {
		t.Fatalf("repeat delivery changed period end: %s -> %s", firstEnd, second.PeriodEnd)
	}
	active, state, days := st.ActiveSubscription("fam_1", Now())
	if !active || state.Plan != "monthly" {
		t.Fatalf("subscription not active: %+v", state)
	}
	if days < 29 || days > 31 {
		t.Fatalf("unexpected days left: %d", days)
	}
}

// 金额不符必须拒绝发货，且不能把订单推进成已发货。
func TestDeliverOrderRejectsAmountMismatch(t *testing.T) {
	st := openTestStore(t)
	o := newTestOrder(t, st, "KL20261105000002", "yearly", 9900)

	if _, err := st.DeliverOrder(DeliverInput{
		OutTradeNo: o.OutTradeNo, WxOrderID: "wx_2", ActualCents: 100,
	}); !errors.Is(err, ErrAmountMismatch) {
		t.Fatalf("want ErrAmountMismatch, got %v", err)
	}
	stored, err := st.OrderByOutTradeNo(o.OutTradeNo)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if stored.Status != OrderPending {
		t.Fatalf("order should stay pending, got %s", stored.Status)
	}
	if active, _, _ := st.ActiveSubscription("fam_1", Now()); active {
		t.Fatal("mismatched payment must not grant the plan")
	}
}

// 续费要在原到期日之后叠加，而不是从今天重新算 30 天。
func TestDeliverOrderStacksRenewal(t *testing.T) {
	st := openTestStore(t)
	first := newTestOrder(t, st, "KL20261105000003", "monthly", 990)
	got1, err := st.DeliverOrder(DeliverInput{OutTradeNo: first.OutTradeNo, WxOrderID: "wx_3", ActualCents: 990})
	if err != nil {
		t.Fatalf("deliver first: %v", err)
	}
	end1 := ParseTimeOrZero(got1.PeriodEnd)

	second := newTestOrder(t, st, "KL20261105000004", "monthly", 990)
	got2, err := st.DeliverOrder(DeliverInput{OutTradeNo: second.OutTradeNo, WxOrderID: "wx_4", ActualCents: 990})
	if err != nil {
		t.Fatalf("deliver second: %v", err)
	}
	end2 := ParseTimeOrZero(got2.PeriodEnd)
	if diff := end2.Sub(end1); diff < 29*24*time.Hour || diff > 31*24*time.Hour {
		t.Fatalf("renewal did not stack on top of current period: %v", diff)
	}
}

// 退款要把这笔订单带来的时长收回去；收完已经过期就降级为 free。
func TestRefundRollsBackPlan(t *testing.T) {
	st := openTestStore(t)
	o := newTestOrder(t, st, "KL20261105000005", "monthly", 990)
	delivered, err := st.DeliverOrder(DeliverInput{OutTradeNo: o.OutTradeNo, WxOrderID: "wx_5", ActualCents: 990})
	if err != nil {
		t.Fatalf("deliver: %v", err)
	}
	refunded, err := st.RefundOrder(o.OutTradeNo, "wx_5", 990, Now())
	if err != nil {
		t.Fatalf("refund: %v", err)
	}
	if refunded.Status != OrderRefunded {
		t.Fatalf("unexpected status: %s", refunded.Status)
	}
	active, state, _ := st.ActiveSubscription("fam_1", Now())
	if active || state.Plan != "free" {
		t.Fatalf("plan should be downgraded after refund: %+v", state)
	}
	// 退款单再推一次也必须幂等。
	again, err := st.RefundOrder(o.OutTradeNo, "wx_5", 990, Now())
	if err != nil || again.Status != OrderRefunded {
		t.Fatalf("refund replay: %v %+v", err, again)
	}
	// 已退款订单不能被"补发货"复活。
	if _, err := st.DeliverOrder(DeliverInput{OutTradeNo: o.OutTradeNo, WxOrderID: "wx_5", ActualCents: 990}); err == nil {
		t.Fatal("refunded order must not be deliverable again")
	}
	_ = delivered
}

// 关闭/失败的单如果之后收到支付成功推送（用户在关闭前已完成支付），必须照常发货。
func TestDeliverOrderRescuesClosedOrder(t *testing.T) {
	st := openTestStore(t)
	o := newTestOrder(t, st, "KL20261105000006", "monthly", 990)
	if err := st.FailOrder(o.OutTradeNo, "timeout"); err != nil {
		t.Fatalf("fail order: %v", err)
	}
	if _, err := st.CloseStaleOrders(Now().Add(time.Hour)); err != nil {
		t.Fatalf("close stale: %v", err)
	}
	got, err := st.DeliverOrder(DeliverInput{OutTradeNo: o.OutTradeNo, WxOrderID: "wx_6", ActualCents: 990})
	if err != nil {
		t.Fatalf("rescue deliver: %v", err)
	}
	if got.Status != OrderDelivered {
		t.Fatalf("closed order should be rescued, got %s", got.Status)
	}
}

// 过期订阅在读取时就应判定为 free，不依赖任何定时任务。
func TestExpiredSubscriptionReadsAsFree(t *testing.T) {
	st := openTestStore(t)
	if err := st.SetPlanWithExpiry("fam_2", "monthly", TS(Now().Add(-40*24*time.Hour)), TS(Now().Add(-10*24*time.Hour)), "admin"); err != nil {
		t.Fatalf("set plan: %v", err)
	}
	active, state, days := st.ActiveSubscription("fam_2", Now())
	if active || days != 0 {
		t.Fatalf("expired plan must be inactive: %+v days=%d", state, days)
	}
	if state.Plan != "monthly" {
		t.Fatalf("raw plan should be preserved: %+v", state)
	}
}
