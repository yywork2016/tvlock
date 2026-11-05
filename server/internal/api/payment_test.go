package api_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"kidslock/server/internal/config"
	"kidslock/server/internal/pay"
)

const testAESKey = "abcdefghijklmnopqrstuvwxyz0123456789ABCDEFG"

// mockWechat 挡住所有出站微信调用，测试里绝不真的联网。
func mockWechat(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "stable_token") {
			_, _ = w.Write([]byte(`{"access_token":"mock-token","expires_in":7200}`))
			return
		}
		_, _ = w.Write([]byte(`{"errcode":0,"errmsg":"ok"}`))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func payTestServer(t *testing.T) *testServer {
	t.Helper()
	mock := mockWechat(t)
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

// 登录并把 session_key / openid 补上（dev-login 没有真实微信身份）。
func loginWithWxIdentity(t *testing.T, ts *testServer, openid string) (token, userID string) {
	t.Helper()
	env := ts.mustCall("POST", "/v1/auth/dev-login", "", gin.H{"openid": openid, "nickname": "测试家长"}, 200)
	var login struct {
		AccessToken string `json:"access_token"`
		User        struct {
			ID string `json:"id"`
		} `json:"user"`
	}
	if err := json.Unmarshal(env.Data, &login); err != nil {
		t.Fatalf("login decode: %v", err)
	}
	if _, err := ts.st.DB.Exec(`UPDATE users SET wx_openid = ?, wx_session_key = ? WHERE id = ?`,
		openid, "test-session-key", login.User.ID); err != nil {
		t.Fatalf("seed wx identity: %v", err)
	}
	return login.AccessToken, login.User.ID
}

// 支付没配置时必须给明确错误，不能假装成功。
func TestCreateOrderWithoutPayConfig(t *testing.T) {
	ts := newTestServer(t)
	token, _ := loginWithWxIdentity(t, ts, "pay-none")
	ts.mustCall("POST", "/v1/subscriptions/create", token, gin.H{"plan": "monthly"}, 501)

	env := ts.mustCall("GET", "/v1/subscriptions/plans", "", nil, 200)
	var data struct {
		Plans      []struct{ Key string } `json:"plans"`
		PayEnabled bool                   `json:"pay_enabled"`
	}
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatalf("plans decode: %v", err)
	}
	if data.PayEnabled || len(data.Plans) != 2 {
		t.Fatalf("unexpected plans payload: %s", env.Data)
	}
}

// 下单 → 微信推送发货 → 订阅生效，全链路走一遍（微信侧用本地 mock）。
func TestCreateOrderAndDeliverByNotify(t *testing.T) {
	ts := payTestServer(t)
	token, _ := loginWithWxIdentity(t, ts, "pay-flow")

	env := ts.mustCall("POST", "/v1/subscriptions/create", token, gin.H{"plan": "monthly"}, 200)
	var created struct {
		Order struct {
			OutTradeNo  string `json:"out_trade_no"`
			AmountCents int    `json:"amount_cents"`
			Status      string `json:"status"`
		} `json:"order"`
		Pay struct {
			Mode      string `json:"mode"`
			SignData  string `json:"sign_data"`
			PaySig    string `json:"pay_sig"`
			Signature string `json:"signature"`
		} `json:"pay"`
	}
	if err := json.Unmarshal(env.Data, &created); err != nil {
		t.Fatalf("create decode: %v", err)
	}
	if created.Order.OutTradeNo == "" || created.Order.Status != "pending" || created.Order.AmountCents != 990 {
		t.Fatalf("unexpected order: %s", env.Data)
	}
	if created.Pay.Mode != "short_series_goods" || created.Pay.PaySig == "" || created.Pay.Signature == "" {
		t.Fatalf("pay params incomplete: %s", env.Data)
	}
	// 下发参数与签名必须自洽：客户端拿到的 sign_data 就是被签名的那份字节。
	if want := pay.PaySig("test-app-key", created.Pay.SignData); want != created.Pay.PaySig {
		t.Fatalf("pay sig mismatch: %s != %s", want, created.Pay.PaySig)
	}
	if want := pay.UserSig("test-session-key", created.Pay.SignData); want != created.Pay.Signature {
		t.Fatalf("user sig mismatch: %s != %s", want, created.Pay.Signature)
	}
	if !strings.Contains(created.Pay.SignData, created.Order.OutTradeNo) {
		t.Fatalf("sign data missing outTradeNo: %s", created.Pay.SignData)
	}

	// 构造一条真实的加密发货推送。
	plain := fmt.Sprintf(`{"ToUserName":"gh_1","FromUserName":"o_user","CreateTime":%d,"MsgType":"event",`+
		`"Event":"xpay_goods_deliver_notify","OpenId":"pay-flow","OutTradeNo":"%s","Env":0,`+
		`"WeChatPayInfo":{"MchOrderNo":"wx_paid_1","TransactionId":"4200001","PaidTime":%d},`+
		`"GoodsInfo":{"ProductId":"p-month","Quantity":1,"OrigPrice":990,"ActualPrice":990,"Attach":""}}`,
		time.Now().Unix(), created.Order.OutTradeNo, time.Now().Unix())
	body, query := encryptedNotify(t, plain)
	status, reply := ts.rawCall("POST", "/v1/subscriptions/notify?"+query.Encode(), body)
	if status != 200 || !strings.Contains(reply, `"ErrCode":0`) {
		t.Fatalf("notify reply: %d %s", status, reply)
	}

	env = ts.mustCall("GET", "/v1/subscriptions/current", token, nil, 200)
	var current struct {
		Plan      string `json:"plan"`
		Status    string `json:"status"`
		Active    bool   `json:"active"`
		ExpiresAt string `json:"expires_at"`
		DaysLeft  int    `json:"days_left"`
	}
	if err := json.Unmarshal(env.Data, &current); err != nil {
		t.Fatalf("current decode: %v", err)
	}
	if !current.Active || current.Plan != "monthly" || current.Status != "active" {
		t.Fatalf("subscription not active: %s", env.Data)
	}
	if current.ExpiresAt == "" || current.DaysLeft < 29 {
		t.Fatalf("unexpected expiry: %s", env.Data)
	}
	firstExpiry := current.ExpiresAt

	// 同一笔推送重放：必须幂等，到期时间不能继续往后加。
	status, replay := ts.rawCall("POST", "/v1/subscriptions/notify?"+query.Encode(), body)
	if status != 200 || !strings.Contains(replay, `"ErrCode":0`) {
		t.Fatalf("replay reply: %d %s", status, replay)
	}
	env = ts.mustCall("GET", "/v1/subscriptions/current", token, nil, 200)
	if err := json.Unmarshal(env.Data, &current); err != nil {
		t.Fatalf("current decode 2: %v", err)
	}
	if current.ExpiresAt != firstExpiry {
		t.Fatalf("replay extended the subscription: %s -> %s", firstExpiry, current.ExpiresAt)
	}
}

// 伪造签名必须被拒绝，且不能发放权益。
func TestNotifyRejectsForgedSignature(t *testing.T) {
	ts := payTestServer(t)
	token, _ := loginWithWxIdentity(t, ts, "pay-forged")
	env := ts.mustCall("POST", "/v1/subscriptions/create", token, gin.H{"plan": "monthly"}, 200)
	var created struct {
		Order struct {
			OutTradeNo string `json:"out_trade_no"`
		} `json:"order"`
	}
	_ = json.Unmarshal(env.Data, &created)

	plain := fmt.Sprintf(`{"Event":"xpay_goods_deliver_notify","OpenId":"pay-forged","OutTradeNo":"%s",`+
		`"WeChatPayInfo":{"MchOrderNo":"wx_forged"},"GoodsInfo":{"ProductId":"p-month","ActualPrice":990}}`,
		created.Order.OutTradeNo)
	body, query := encryptedNotify(t, plain)
	query.Set("msg_signature", strings.Repeat("0", 40))

	_, reply := ts.rawCall("POST", "/v1/subscriptions/notify?"+query.Encode(), body)
	if !strings.Contains(reply, `"ErrCode":1`) {
		t.Fatalf("forged notify must fail: %s", reply)
	}
	env = ts.mustCall("GET", "/v1/subscriptions/current", token, nil, 200)
	var current struct {
		Active bool `json:"active"`
	}
	_ = json.Unmarshal(env.Data, &current)
	if current.Active {
		t.Fatal("forged notify granted the plan")
	}
}

// 金额被改过的推送不能发货。
func TestNotifyRejectsAmountMismatch(t *testing.T) {
	ts := payTestServer(t)
	token, _ := loginWithWxIdentity(t, ts, "pay-tamper")
	env := ts.mustCall("POST", "/v1/subscriptions/create", token, gin.H{"plan": "yearly"}, 200)
	var created struct {
		Order struct {
			OutTradeNo string `json:"out_trade_no"`
		} `json:"order"`
	}
	_ = json.Unmarshal(env.Data, &created)

	// 年卡实际 9900 分，推送里只付 1 分。
	plain := fmt.Sprintf(`{"Event":"xpay_goods_deliver_notify","OpenId":"pay-tamper","OutTradeNo":"%s",`+
		`"WeChatPayInfo":{"MchOrderNo":"wx_tamper"},"GoodsInfo":{"ProductId":"p-year","ActualPrice":1}}`,
		created.Order.OutTradeNo)
	body, query := encryptedNotify(t, plain)
	_, reply := ts.rawCall("POST", "/v1/subscriptions/notify?"+query.Encode(), body)
	if !strings.Contains(reply, `"ErrCode":1`) {
		t.Fatalf("amount mismatch must be rejected: %s", reply)
	}
	env = ts.mustCall("GET", "/v1/subscriptions/current", token, nil, 200)
	var current struct {
		Active bool `json:"active"`
	}
	_ = json.Unmarshal(env.Data, &current)
	if current.Active {
		t.Fatal("mismatched amount granted the plan")
	}
}

// 订单只能被自己家庭看到。
func TestOrderIsScopedToFamily(t *testing.T) {
	ts := payTestServer(t)
	owner, _ := loginWithWxIdentity(t, ts, "pay-owner")
	other, _ := loginWithWxIdentity(t, ts, "pay-other")

	env := ts.mustCall("POST", "/v1/subscriptions/create", owner, gin.H{"plan": "monthly"}, 200)
	var created struct {
		Order struct {
			OutTradeNo string `json:"out_trade_no"`
		} `json:"order"`
	}
	_ = json.Unmarshal(env.Data, &created)

	ts.mustCall("GET", "/v1/subscriptions/orders/"+created.Order.OutTradeNo, other, nil, 404)
	ts.mustCall("GET", "/v1/subscriptions/orders/"+created.Order.OutTradeNo, owner, nil, 200)

	// 订单列表同样只返回本家庭的。
	env = ts.mustCall("GET", "/v1/subscriptions/orders", other, nil, 200)
	var list struct {
		Total int `json:"total"`
	}
	_ = json.Unmarshal(env.Data, &list)
	if list.Total != 0 {
		t.Fatalf("other family saw %d orders", list.Total)
	}
}

// 道具直购没有自动续费，接口要如实说明而不是假装取消成功。
func TestCancelExplainsNoAutoRenew(t *testing.T) {
	ts := payTestServer(t)
	token, _ := loginWithWxIdentity(t, ts, "pay-cancel")
	env := ts.mustCall("POST", "/v1/subscriptions/cancel", token, nil, 200)
	var data struct {
		Canceled  bool   `json:"canceled"`
		AutoRenew bool   `json:"auto_renew"`
		Message   string `json:"message"`
	}
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatalf("cancel decode: %v", err)
	}
	if data.Canceled || data.AutoRenew || data.Message == "" {
		t.Fatalf("unexpected cancel payload: %s", env.Data)
	}
}

// 自助改档仍然关闭：套餐只能由支付回调或运营写入。
func TestPutSubscriptionStillForbidden(t *testing.T) {
	ts := payTestServer(t)
	token, _ := loginWithWxIdentity(t, ts, "pay-selfupgrade")
	ts.mustCall("PUT", "/v1/subscription", token, gin.H{"plan": "yearly"}, 403)
}

// rawCall 发送原始请求体（推送不是 JSON 信封），返回状态码与响应文本。
func (ts *testServer) rawCall(method, path string, body []byte) (int, string) {
	ts.t.Helper()
	req, err := http.NewRequest(method, ts.srv.URL+path, bytes.NewReader(body))
	if err != nil {
		ts.t.Fatalf("build request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		ts.t.Fatalf("raw call %s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		ts.t.Fatalf("read reply: %v", err)
	}
	return resp.StatusCode, string(raw)
}

// encryptedNotify 用与微信相同的算法构造一条加密推送，返回请求体与 query。
func encryptedNotify(t *testing.T, plain string) ([]byte, url.Values) {
	t.Helper()
	decoder := &pay.Decoder{Token: "AAAAA", AESKey: testAESKey, AppID: "wx_test_appid"}
	encrypted, err := decoder.EncryptForTest([]byte(plain), "wx_test_appid")
	if err != nil {
		t.Fatalf("encrypt notify: %v", err)
	}
	ts := fmt.Sprintf("%d", time.Now().Unix())
	nonce := "1514711492"
	q := url.Values{}
	q.Set("timestamp", ts)
	q.Set("nonce", nonce)
	q.Set("encrypt_type", "aes")
	q.Set("msg_signature", pay.NotifySignature("AAAAA", ts, nonce, encrypted))
	body := []byte(`{"Encrypt":"` + encrypted + `"}`)
	return body, q
}
