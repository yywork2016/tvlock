package api_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"kidslock/server/internal/config"
)

// mockChannel 让「查单 / 退款」这类出站调用可以在测试里被精确控制。
// 真实微信的 query_order 会返回剩余可退金额，退款验收必须依赖它，
// 所以这里按请求里的 order_id 原样回显，避免写死单号。
type mockChannel struct {
	status    int // 2/3/4 已付，0 未付
	paidCents int
	leftCents int
	refundErr int
}

func mockWechatChannel(t *testing.T, ch *mockChannel) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.Contains(r.URL.Path, "stable_token"):
			_, _ = w.Write([]byte(`{"access_token":"mock-token","expires_in":7200}`))
		case strings.Contains(r.URL.Path, "query_order"):
			var req struct {
				OrderID string `json:"order_id"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			_, _ = fmt.Fprintf(w, `{"errcode":0,"errmsg":"ok","order":{"order_id":%q,"wx_order_id":"wx_mock_1",`+
				`"status":%d,"order_fee":%d,"actual_price":%d,"left_fee":%d,"pay_time":%d}}`,
				req.OrderID, ch.status, ch.paidCents, ch.paidCents, ch.leftCents, time.Now().Unix())
		case strings.Contains(r.URL.Path, "refund_order"):
			if ch.refundErr != 0 {
				_, _ = fmt.Fprintf(w, `{"errcode":%d,"errmsg":"refund rejected"}`, ch.refundErr)
				return
			}
			_, _ = w.Write([]byte(`{"errcode":0,"errmsg":"ok"}`))
		default:
			_, _ = w.Write([]byte(`{"errcode":0,"errmsg":"ok"}`))
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func payTestServerWithChannel(t *testing.T, ch *mockChannel) *testServer {
	t.Helper()
	mock := mockWechatChannel(t, ch)
	return newTestServerWithConfig(t, func(cfg *config.Config) {
		cfg.WxAppID = "wx_test_appid"
		cfg.WxAppSecret = "wx_test_secret"
		cfg.PayOfferID = "1450001"
		cfg.PayAppKey = "test-app-key"
		cfg.PayProductMonthly = "p-month"
		cfg.PayProductYearly = "p-year"
		cfg.PayPriceMonthly = 990
		cfg.PayPriceYearly = 9900
		cfg.PayNotifyToken = "AAAAA"
		cfg.PayEncodingAESKey = testAESKey
		cfg.PayBaseURL = mock.URL
		cfg.EnforceEntitlements = true
	})
}

// createPendingOrder 走家长端真实下单接口，拿到一个待支付订单号。
func createPendingOrder(t *testing.T, ts *testServer, token, plan string) string {
	t.Helper()
	env := ts.mustCall("POST", "/v1/subscriptions/create", token, gin.H{"plan": plan}, 200)
	var created struct {
		Order struct {
			OutTradeNo string `json:"out_trade_no"`
		} `json:"order"`
	}
	if err := json.Unmarshal(env.Data, &created); err != nil {
		t.Fatalf("create order decode: %v", err)
	}
	if created.Order.OutTradeNo == "" {
		t.Fatalf("empty out_trade_no: %s", env.Data)
	}
	return created.Order.OutTradeNo
}

type adminOrderList struct {
	Items []struct {
		OutTradeNo  string `json:"out_trade_no"`
		Status      string `json:"status"`
		AmountCents int    `json:"amount_cents"`
		FamilyName  string `json:"family_name"`
		ParentName  string `json:"parent_name"`
	} `json:"items"`
	Total    int  `json:"total"`
	PayReady bool `json:"pay_ready"`
	Overview struct {
		TodayCreated    int `json:"today_created"`
		TodayDelivered  int `json:"today_delivered"`
		Pending         int `json:"pending"`
		TodayGrossCents int `json:"today_gross_cents"`
	} `json:"overview"`
}

// 后台订单接口必须先过硬权限：无 token 与家长 token 都不能看到别人的单。
func TestAdminOrdersRequireAdminToken(t *testing.T) {
	ts := payTestServerWithChannel(t, &mockChannel{status: 4, paidCents: 990, leftCents: 990})
	parent, _ := loginWithWxIdentity(t, ts, "admin-orders-auth")
	no := createPendingOrder(t, ts, parent, "monthly")

	ts.mustCall("GET", "/v1/admin/orders", "", nil, 401)
	ts.mustCall("GET", "/v1/admin/orders", parent, nil, 401)
	ts.mustCall("GET", "/v1/admin/orders/"+no, parent, nil, 401)

	token := adminLogin(t, ts)
	env := ts.mustCall("GET", "/v1/admin/orders", token, nil, 200)
	var list adminOrderList
	if err := json.Unmarshal(env.Data, &list); err != nil {
		t.Fatalf("list decode: %v", err)
	}
	if list.Total != 1 || len(list.Items) != 1 || list.Items[0].OutTradeNo != no {
		t.Fatalf("unexpected order list: %s", env.Data)
	}
	if !list.PayReady || list.Overview.TodayCreated != 1 || list.Overview.Pending != 1 {
		t.Fatalf("overview wrong: %s", env.Data)
	}
	if list.Items[0].ParentName != "测试家长" {
		t.Fatalf("parent name not joined: %s", env.Data)
	}

	// 不存在的单号必须 404，而不是返回空对象。
	ts.mustCall("GET", "/v1/admin/orders/KLNOTEXIST", token, nil, 404)
}

// 用户付了钱但推送丢了：后台查单补发必须能救回来。
func TestAdminOrderSyncDeliversPendingOrder(t *testing.T) {
	ch := &mockChannel{status: 4, paidCents: 990, leftCents: 990}
	ts := payTestServerWithChannel(t, ch)
	parent, _ := loginWithWxIdentity(t, ts, "admin-orders-sync")
	no := createPendingOrder(t, ts, parent, "monthly")
	admin := adminLogin(t, ts)

	// 微信侧显示「未支付」时不能凭空发货。
	ch.status = 0
	env := ts.mustCall("POST", "/v1/admin/orders/"+no+"/sync", admin, nil, 200)
	var synced struct {
		Changed bool `json:"changed"`
	}
	_ = json.Unmarshal(env.Data, &synced)
	if synced.Changed {
		t.Fatalf("unpaid order must not be delivered: %s", env.Data)
	}

	ch.status = 4
	env = ts.mustCall("POST", "/v1/admin/orders/"+no+"/sync", admin, nil, 200)
	var delivered struct {
		Changed bool   `json:"changed"`
		Message string `json:"message"`
		Order   struct {
			Status    string `json:"status"`
			PeriodEnd string `json:"period_end"`
		} `json:"order"`
	}
	if err := json.Unmarshal(env.Data, &delivered); err != nil {
		t.Fatalf("sync decode: %v", err)
	}
	if !delivered.Changed || delivered.Order.Status != "delivered" || delivered.Order.PeriodEnd == "" {
		t.Fatalf("sync did not deliver: %s", env.Data)
	}

	// 补发后家长端立刻能看到有效订阅。
	env = ts.mustCall("GET", "/v1/subscriptions/current", parent, nil, 200)
	var current struct {
		Active bool `json:"active"`
	}
	_ = json.Unmarshal(env.Data, &current)
	if !current.Active {
		t.Fatalf("subscription not active after manual deliver: %s", env.Data)
	}

	// 再查一次必须幂等：不重复叠加时长。
	env = ts.mustCall("POST", "/v1/admin/orders/"+no+"/sync", admin, nil, 200)
	var again struct {
		Order struct {
			PeriodEnd string `json:"period_end"`
		} `json:"order"`
	}
	_ = json.Unmarshal(env.Data, &again)
	if again.Order.PeriodEnd != delivered.Order.PeriodEnd {
		t.Fatalf("repeat sync extended the period: %s -> %s", delivered.Order.PeriodEnd, again.Order.PeriodEnd)
	}
}

// 退款必须手输单号确认；确认后钱退、权益回撤；重复退款幂等。
func TestAdminOrderRefundFlow(t *testing.T) {
	ch := &mockChannel{status: 4, paidCents: 990, leftCents: 990}
	ts := payTestServerWithChannel(t, ch)
	parent, _ := loginWithWxIdentity(t, ts, "admin-orders-refund")
	no := createPendingOrder(t, ts, parent, "monthly")
	admin := adminLogin(t, ts)

	// 未发货的订单不能退款。
	ts.mustCall("POST", "/v1/admin/orders/"+no+"/refund", admin, gin.H{"confirm": no}, 400)

	ts.mustCall("POST", "/v1/admin/orders/"+no+"/sync", admin, nil, 200)

	// 确认串不匹配直接拒绝：这是防误触的最后一道闸。
	ts.mustCall("POST", "/v1/admin/orders/"+no+"/refund", admin, gin.H{"confirm": "KL000"}, 400)
	ts.mustCall("POST", "/v1/admin/orders/"+no+"/refund", admin, gin.H{"confirm": ""}, 400)

	env := ts.mustCall("POST", "/v1/admin/orders/"+no+"/refund", admin,
		gin.H{"confirm": no, "reason": "用户误购"}, 200)
	var refunded struct {
		Order struct {
			Status         string `json:"status"`
			RefundFeeCents int    `json:"refund_fee_cents"`
		} `json:"order"`
		RefundFeeCents int    `json:"refund_fee_cents"`
		Message        string `json:"message"`
	}
	if err := json.Unmarshal(env.Data, &refunded); err != nil {
		t.Fatalf("refund decode: %v", err)
	}
	if refunded.Order.Status != "refunded" || refunded.RefundFeeCents != 990 {
		t.Fatalf("unexpected refund result: %s", env.Data)
	}

	// 权益必须回撤：家长端看到的是未生效。
	env = ts.mustCall("GET", "/v1/subscriptions/current", parent, nil, 200)
	var current struct {
		Active bool `json:"active"`
	}
	_ = json.Unmarshal(env.Data, &current)
	if current.Active {
		t.Fatalf("entitlement survived the refund: %s", env.Data)
	}

	// 重复退款必须幂等，且不能再次调用渠道（left_fee 已为 0）。
	ch.leftCents = 0
	env = ts.mustCall("POST", "/v1/admin/orders/"+no+"/refund", admin, gin.H{"confirm": no}, 200)
	var twice struct {
		Already bool `json:"already_refunded"`
	}
	_ = json.Unmarshal(env.Data, &twice)
	if !twice.Already {
		t.Fatalf("second refund should be a no-op: %s", env.Data)
	}
}

// 渠道受理失败时不能动本地权益，否则会出现「钱没退、会员没了」。
func TestAdminRefundChannelFailureKeepsEntitlement(t *testing.T) {
	ch := &mockChannel{status: 4, paidCents: 990, leftCents: 990}
	ts := payTestServerWithChannel(t, ch)
	parent, _ := loginWithWxIdentity(t, ts, "admin-orders-refund-fail")
	no := createPendingOrder(t, ts, parent, "monthly")
	admin := adminLogin(t, ts)
	ts.mustCall("POST", "/v1/admin/orders/"+no+"/sync", admin, nil, 200)

	ch.refundErr = 268435459
	ts.mustCall("POST", "/v1/admin/orders/"+no+"/refund", admin, gin.H{"confirm": no}, 502)

	env := ts.mustCall("GET", "/v1/subscriptions/current", parent, nil, 200)
	var current struct {
		Active bool `json:"active"`
	}
	_ = json.Unmarshal(env.Data, &current)
	if !current.Active {
		t.Fatalf("entitlement revoked before channel accepted the refund: %s", env.Data)
	}

	// 审计里要留下失败记录，便于对账。
	env = ts.mustCall("GET", "/v1/admin/audits?q=order.refund", admin, nil, 200)
	if !strings.Contains(string(env.Data), "order.refund.failed") {
		t.Fatalf("refund failure not audited: %s", env.Data)
	}
}

// 支付没配置时，查单与退款都必须明确报「通道未开通」，不能假装成功。
func TestAdminOrderActionsWithoutPayConfig(t *testing.T) {
	ts := newTestServer(t)
	admin := adminLogin(t, ts)
	ts.mustCall("GET", "/v1/admin/orders", admin, nil, 200)
	ts.mustCall("POST", "/v1/admin/orders/KL1/sync", admin, nil, 501)
	ts.mustCall("POST", "/v1/admin/orders/KL1/refund", admin, gin.H{"confirm": "KL1"}, 501)
}
