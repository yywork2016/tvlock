package store

import (
	"testing"
)

// seedAdminOrderFixture 造两个家庭/两位家长，用于验证后台列表的 join 与筛选。
func seedAdminOrderFixture(t *testing.T, st *Store) {
	t.Helper()
	now := TS(Now())
	stmts := []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO users (id, wx_openid, nickname, status, created_at) VALUES (?,?,?,'active',?)`,
			[]any{"u1", "o_parent_a", "小明妈妈", now}},
		{`INSERT INTO users (id, wx_openid, nickname, status, created_at) VALUES (?,?,?,'active',?)`,
			[]any{"u2", "o_parent_b", "小红爸爸", now}},
		{`INSERT INTO families (id, owner_id, name, created_at) VALUES (?,?,?,?)`,
			[]any{"fam_a", "u1", "小明家", now}},
		{`INSERT INTO families (id, owner_id, name, created_at) VALUES (?,?,?,?)`,
			[]any{"fam_b", "u2", "小红家", now}},
	}
	for _, s := range stmts {
		if _, err := st.DB.Exec(s.sql, s.args...); err != nil {
			t.Fatalf("seed fixture: %v", err)
		}
	}
}

func TestListAdminOrdersFilters(t *testing.T) {
	st := openTestStore(t)
	seedAdminOrderFixture(t, st)

	mk := func(no, family, user, plan string, cents int) *Order {
		o := &Order{
			ID: "ord_" + no, FamilyID: family, UserID: user, OpenID: "o_" + user,
			OutTradeNo: no, Plan: plan, ProductID: "p_" + plan, AmountCents: cents,
		}
		if err := st.CreateOrder(o); err != nil {
			t.Fatalf("create order %s: %v", no, err)
		}
		return o
	}
	mk("KL001", "fam_a", "u1", "monthly", 990)
	delivered := mk("KL002", "fam_a", "u1", "yearly", 9900)
	mk("KL003", "fam_b", "u2", "monthly", 990)

	if _, err := st.DeliverOrder(DeliverInput{
		OutTradeNo: delivered.OutTradeNo, WxOrderID: "wx_2", PaidAt: Now(), ActualCents: 9900,
	}); err != nil {
		t.Fatalf("deliver: %v", err)
	}

	all, total, err := st.ListAdminOrders(AdminOrderFilter{Limit: 20})
	if err != nil {
		t.Fatalf("list all: %v", err)
	}
	if total != 3 || len(all) != 3 {
		t.Fatalf("want 3 orders, got total=%d len=%d", total, len(all))
	}
	// join 出来的家庭名/家长昵称必须正确。
	for _, row := range all {
		if row.OutTradeNo == "KL002" {
			if row.FamilyName != "小明家" || row.ParentName != "小明妈妈" {
				t.Fatalf("join mismatch: %+v", row)
			}
			if row.Status != OrderDelivered {
				t.Fatalf("KL002 should be delivered, got %s", row.Status)
			}
		}
	}

	// 状态筛选
	deliveredRows, n, err := st.ListAdminOrders(AdminOrderFilter{Status: OrderDelivered})
	if err != nil {
		t.Fatalf("filter status: %v", err)
	}
	if n != 1 || deliveredRows[0].OutTradeNo != "KL002" {
		t.Fatalf("status filter wrong: n=%d %+v", n, deliveredRows)
	}

	// 家庭筛选
	if _, n, err = st.ListAdminOrders(AdminOrderFilter{FamilyID: "fam_b"}); err != nil || n != 1 {
		t.Fatalf("family filter: n=%d err=%v", n, err)
	}

	// 关键字命中家长昵称
	byName, n, err := st.ListAdminOrders(AdminOrderFilter{Keyword: "小红"})
	if err != nil || n != 1 || byName[0].OutTradeNo != "KL003" {
		t.Fatalf("keyword by parent name: n=%d err=%v", n, err)
	}

	// 关键字命中单号
	if _, n, err = st.ListAdminOrders(AdminOrderFilter{Keyword: "KL002"}); err != nil || n != 1 {
		t.Fatalf("keyword by order no: n=%d err=%v", n, err)
	}

	// 日期区间：明天开始应当是 0 条
	tomorrow := ShanghaiDayStart(Now()).AddDate(0, 0, 1)
	if _, n, err = st.ListAdminOrders(AdminOrderFilter{From: tomorrow}); err != nil || n != 0 {
		t.Fatalf("future from should be empty: n=%d err=%v", n, err)
	}
	// 今天整天应当包含全部 3 条（to 为次日零点，半开区间）
	if _, n, err = st.ListAdminOrders(AdminOrderFilter{
		From: ShanghaiDayStart(Now()), To: tomorrow,
	}); err != nil || n != 3 {
		t.Fatalf("today range should hold all: n=%d err=%v", n, err)
	}
}

func TestAdminOrderByOutTradeNoExact(t *testing.T) {
	st := openTestStore(t)
	seedAdminOrderFixture(t, st)
	o := &Order{
		ID: "ord_1", FamilyID: "fam_a", UserID: "u1", OpenID: "o_parent_a",
		OutTradeNo: "KL100", Plan: "monthly", ProductID: "p_monthly", AmountCents: 990,
	}
	if err := st.CreateOrder(o); err != nil {
		t.Fatalf("create: %v", err)
	}

	row, err := st.AdminOrderByOutTradeNo("KL100")
	if err != nil {
		t.Fatalf("by no: %v", err)
	}
	if row.FamilyName != "小明家" || row.ParentName != "小明妈妈" {
		t.Fatalf("join mismatch: %+v", row)
	}
	// 模糊前缀不能命中：后台按单号进入时必须精确。
	if _, err := st.AdminOrderByOutTradeNo("KL10"); err != ErrNotFound {
		t.Fatalf("partial no should be not found, got %v", err)
	}
}

func TestOrderOverviewCounts(t *testing.T) {
	st := openTestStore(t)
	seedAdminOrderFixture(t, st)
	now := Now()

	paid := &Order{
		ID: "ord_paid", FamilyID: "fam_a", UserID: "u1", OpenID: "o_parent_a",
		OutTradeNo: "KLPAID", Plan: "monthly", ProductID: "p_monthly", AmountCents: 990,
	}
	refunded := &Order{
		ID: "ord_refund", FamilyID: "fam_b", UserID: "u2", OpenID: "o_parent_b",
		OutTradeNo: "KLREFUND", Plan: "yearly", ProductID: "p_yearly", AmountCents: 9900,
	}
	pending := &Order{
		ID: "ord_pending", FamilyID: "fam_a", UserID: "u1", OpenID: "o_parent_a",
		OutTradeNo: "KLPENDING", Plan: "monthly", ProductID: "p_monthly", AmountCents: 990,
	}
	for _, o := range []*Order{paid, refunded, pending} {
		if err := st.CreateOrder(o); err != nil {
			t.Fatalf("create %s: %v", o.OutTradeNo, err)
		}
	}
	if _, err := st.DeliverOrder(DeliverInput{OutTradeNo: "KLPAID", WxOrderID: "wx_paid", PaidAt: now, ActualCents: 990}); err != nil {
		t.Fatalf("deliver paid: %v", err)
	}
	if _, err := st.DeliverOrder(DeliverInput{OutTradeNo: "KLREFUND", WxOrderID: "wx_refund", PaidAt: now, ActualCents: 9900}); err != nil {
		t.Fatalf("deliver refund: %v", err)
	}
	if _, err := st.RefundOrder("KLREFUND", "wx_refund", 9900, now); err != nil {
		t.Fatalf("refund: %v", err)
	}

	ov, err := st.OrderOverview(now)
	if err != nil {
		t.Fatalf("overview: %v", err)
	}
	if ov.TodayCreated != 3 {
		t.Fatalf("today created want 3, got %d", ov.TodayCreated)
	}
	if ov.TodayDelivered != 1 || ov.TodayGrossCents != 990 {
		t.Fatalf("delivered/gross wrong: %+v", ov)
	}
	if ov.TodayRefundedCents != 9900 || ov.RefundedTotal != 1 {
		t.Fatalf("refund stats wrong: %+v", ov)
	}
	if ov.Pending != 1 || ov.DeliveredTotal != 1 {
		t.Fatalf("pending/delivered wrong: %+v", ov)
	}
	// 刚创建的订单不满 5 分钟，不应计入「僵单」。
	if ov.PendingStale != 0 {
		t.Fatalf("fresh pending should not be stale, got %d", ov.PendingStale)
	}
}

// 退单后权益回撤，后台详情要能读出「还剩 0 天」。
func TestAdminRefundRollsBackEntitlement(t *testing.T) {
	st := openTestStore(t)
	seedAdminOrderFixture(t, st)
	o := &Order{
		ID: "ord_1", FamilyID: "fam_a", UserID: "u1", OpenID: "o_parent_a",
		OutTradeNo: "KLRB", Plan: "monthly", ProductID: "p_monthly", AmountCents: 990,
	}
	if err := st.CreateOrder(o); err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := st.DeliverOrder(DeliverInput{OutTradeNo: "KLRB", WxOrderID: "wx_rb", PaidAt: Now(), ActualCents: 990}); err != nil {
		t.Fatalf("deliver: %v", err)
	}
	if ok, _, days := st.ActiveSubscription("fam_a", Now()); !ok || days < 29 {
		t.Fatalf("should be active right after deliver, days=%d", days)
	}
	if _, err := st.RefundOrder("KLRB", "wx_rb", 990, Now()); err != nil {
		t.Fatalf("refund: %v", err)
	}
	state, days, err := st.FamilySubscription("fam_a")
	if err != nil {
		t.Fatalf("family subscription: %v", err)
	}
	if days != 0 || state.Plan != "free" {
		t.Fatalf("entitlement not rolled back: plan=%s days=%d", state.Plan, days)
	}
}

// 时间区间用半开区间，先确认一下边界不会被算两次。
func TestAdminOrderFilterBounds(t *testing.T) {
	st := openTestStore(t)
	seedAdminOrderFixture(t, st)
	dayStart := ShanghaiDayStart(Now())
	o := &Order{
		ID: "ord_1", FamilyID: "fam_a", UserID: "u1", OpenID: "o_parent_a",
		OutTradeNo: "KLB", Plan: "monthly", ProductID: "p_monthly", AmountCents: 990,
		CreatedAt: TS(dayStart),
	}
	if err := st.CreateOrder(o); err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, n, _ := st.ListAdminOrders(AdminOrderFilter{From: dayStart.AddDate(0, 0, 1)}); n != 0 {
		t.Fatalf("order exactly at dayStart leaked into next day filter: %d", n)
	}
	if _, n, _ := st.ListAdminOrders(AdminOrderFilter{To: dayStart}); n != 0 {
		t.Fatalf("half-open upper bound included the boundary: %d", n)
	}
	if _, n, _ := st.ListAdminOrders(AdminOrderFilter{From: dayStart, To: dayStart.AddDate(0, 0, 1)}); n != 1 {
		t.Fatalf("boundary order should be inside its own day: %d", n)
	}
}
