package pay

import (
	"encoding/base64"
	"errors"
	"net/url"
	"strings"
	"testing"
)

const testAESKey = "abcdefghijklmnopqrstuvwxyz0123456789ABCDEFG" // 43 位，与 EncodingAESKey 同长度

func testDecoder() *Decoder {
	return &Decoder{Token: "AAAAA", AESKey: testAESKey, AppID: "wx_test_appid"}
}

// 加密后再解密必须还原，且签名、appid 校验都要生效。
func TestDecodeEncryptedNotify(t *testing.T) {
	d := testDecoder()
	plain := `{"ToUserName":"gh_1","FromUserName":"o_user","CreateTime":1762300000,"MsgType":"event",` +
		`"Event":"xpay_goods_deliver_notify","OpenId":"o_user","OutTradeNo":"KL20261105213000ABCDEF","Env":0,` +
		`"WeChatPayInfo":{"MchOrderNo":"wx_order_1","TransactionId":"4200001","PaidTime":1762300000},` +
		`"GoodsInfo":{"ProductId":"p-month","Quantity":1,"OrigPrice":990,"ActualPrice":990,"Attach":"ord_1"}}`
	encrypted, err := d.EncryptForTest([]byte(plain), "wx_test_appid")
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	q := url.Values{}
	q.Set("timestamp", "1762300000")
	q.Set("nonce", "123456")
	q.Set("msg_signature", NotifySignature(d.Token, "1762300000", "123456", encrypted))

	env, err := d.Decode(q, []byte(`{"Encrypt":"`+encrypted+`"}`))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if env.Event != EventGoodsDeliver {
		t.Fatalf("unexpected event: %s", env.Event)
	}
	if env.OutTradeNo != "KL20261105213000ABCDEF" {
		t.Fatalf("unexpected order: %s", env.OutTradeNo)
	}
	if env.WxPaidOrderNo() != "wx_order_1" {
		t.Fatalf("wx order no: %s", env.WxPaidOrderNo())
	}
	if env.ActualPrice() != 990 {
		t.Fatalf("actual price: %d", env.ActualPrice())
	}
}

func TestDecodeRejectsForgedSignature(t *testing.T) {
	d := testDecoder()
	encrypted, err := d.EncryptForTest([]byte(`{"Event":"xpay_goods_deliver_notify"}`), "wx_test_appid")
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	q := url.Values{}
	q.Set("timestamp", "1762300000")
	q.Set("nonce", "123456")
	q.Set("msg_signature", strings.Repeat("0", 40))

	_, err = d.Decode(q, []byte(`{"Encrypt":"`+encrypted+`"}`))
	if !errors.Is(err, ErrBadSignature) {
		t.Fatalf("want ErrBadSignature, got %v", err)
	}
}

func TestDecodeRejectsWrongAppID(t *testing.T) {
	d := testDecoder()
	encrypted, err := d.EncryptForTest([]byte(`{"Event":"xpay_goods_deliver_notify"}`), "wx_other_appid")
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	q := url.Values{}
	q.Set("timestamp", "1762300000")
	q.Set("nonce", "123456")
	q.Set("msg_signature", NotifySignature(d.Token, "1762300000", "123456", encrypted))

	_, err = d.Decode(q, []byte(`{"Encrypt":"`+encrypted+`"}`))
	if !errors.Is(err, ErrAppIDMismatch) {
		t.Fatalf("want ErrAppIDMismatch, got %v", err)
	}
}

// 明文模式（仅本地联调）也要能解析，且签名必须匹配。
func TestDecodePlainXML(t *testing.T) {
	d := testDecoder()
	body := []byte(`<xml><ToUserName><![CDATA[gh_1]]></ToUserName><Event><![CDATA[xpay_goods_deliver_notify]]></Event>` +
		`<OutTradeNo><![CDATA[KL1234567890]]></OutTradeNo><OpenId><![CDATA[o_user]]></OpenId>` +
		`<WeChatPayInfo><MchOrderNo><![CDATA[wx_1]]></MchOrderNo></WeChatPayInfo></xml>`)
	q := url.Values{}
	q.Set("timestamp", "1762300000")
	q.Set("nonce", "999")
	q.Set("signature", NotifySignature(d.Token, "1762300000", "999", ""))

	env, err := d.Decode(q, body)
	if err != nil {
		t.Fatalf("decode xml: %v", err)
	}
	if env.Event != EventGoodsDeliver || env.OutTradeNo != "KL1234567890" {
		t.Fatalf("unexpected envelope: %+v", env)
	}

	// 签名不对必须拒绝，否则任何人都能伪造「已付款」。
	q.Set("signature", "badsignature")
	if _, err := d.Decode(q, body); !errors.Is(err, ErrBadSignature) {
		t.Fatalf("want ErrBadSignature, got %v", err)
	}
}

func TestReplyFormatMatchesPush(t *testing.T) {
	ct, body := Reply(true, true)
	if ct != "application/json" || !strings.Contains(string(body), `"ErrCode":0`) {
		t.Fatalf("json reply wrong: %s %s", ct, body)
	}
	ct, body = Reply(false, true)
	if ct != "application/xml" || !strings.Contains(string(body), "<ErrCode>0</ErrCode>") {
		t.Fatalf("xml reply wrong: %s %s", ct, body)
	}
	if !IsJSONBody([]byte(`  {"Encrypt":"x"}`)) {
		t.Fatal("json body detection failed")
	}
	if IsJSONBody([]byte(`<xml/>`)) {
		t.Fatal("xml body should not be detected as json")
	}
}

func TestDecodeWithBadAESKey(t *testing.T) {
	d := &Decoder{Token: "AAAAA", AESKey: base64.StdEncoding.EncodeToString(make([]byte, 10)), AppID: "wx"}
	if _, err := d.EncryptForTest([]byte("x"), "wx"); err == nil {
		t.Fatal("short aes key must be rejected")
	}
}
