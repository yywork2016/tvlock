package pay

import "testing"

const (
	testSignData = `{"offerId":"1450001","buyQuantity":1,"env":0,"currencyType":"CNY","productId":"p-month","goodsPrice":990,"outTradeNo":"KL20261105213000ABCDEF","attach":"ord_test"}`
	testAppKey   = "test-app-key"
	testSession  = "test-session-key"
)

// 向量由 Python hmac/sha1 独立算出，用来锁死「换实现也不会走样」。
func TestSignatureVectors(t *testing.T) {
	if got := PaySig(testAppKey, testSignData); got != "9c83c4e68686891b02690e7ffb2856ebeb1ca41204c0d21eaab7351ef68d67e7" {
		t.Fatalf("paySig mismatch: %s", got)
	}
	if got := UserSig(testSession, testSignData); got != "6c291000e000a900e6421c7d4bc3befca9782ee424d0726316e25d62d6dd18cd" {
		t.Fatalf("signature mismatch: %s", got)
	}
	if got := APISig(testAppKey, "/xpay/query_order", `{"env":0,"openid":"o_test","order_id":"KL20261105213000ABCDEF"}`); got != "ae44a8c61100ef9aa5f67533346905d452252495e132c09a0dc57f04bef5e536" {
		t.Fatalf("api sig mismatch: %s", got)
	}
}

// 官方文档给出的 URL 校验示例：Token=AAAAA、timestamp=1714036504、nonce=1514711492
// → sha1("15147114921714036504AAAAA")。
func TestNotifySignatureMatchesOfficialExample(t *testing.T) {
	got := NotifySignature("AAAAA", "1714036504", "1514711492", "")
	if got != "f464b24fc39322e44b38aa78f5edd27bd1441696" {
		t.Fatalf("notify signature mismatch: %s", got)
	}
	if !VerifyNotifySignature("AAAAA", "1714036504", "1514711492", "", got) {
		t.Fatal("verify should accept the official signature")
	}
	if VerifyNotifySignature("AAAAA", "1714036504", "1514711492", "", "deadbeef") {
		t.Fatal("verify must reject a forged signature")
	}
}

func TestBuildSignDataMarshal(t *testing.T) {
	sd := BuildSignData("1450001", 0, "p-month", 990, "KL20261105213000ABCDEF", "ord_test")
	raw, err := sd.Marshal()
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if raw != testSignData {
		t.Fatalf("sign data drift:\n got %s\nwant %s", raw, testSignData)
	}
}
