package pay

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// 推送事件类型。
const (
	EventGoodsDeliver = "xpay_goods_deliver_notify" // 道具直购支付成功
	EventCoinPay      = "xpay_coin_pay_notify"      // 代币支付成功
	EventRefund       = "xpay_refund_notify"        // 退款结果
	EventIOSRefundAsk = "xpay_subscribe_ios_refund_query_notify"
)

var (
	ErrBadSignature  = errors.New("notify signature mismatch")
	ErrDecrypt       = errors.New("notify decrypt failed")
	ErrAppIDMismatch = errors.New("notify appid mismatch")
)

// NotifyEnvelope 同时兼容 JSON 与 XML 两种推送格式。
// 字段名与微信文档一致，不做重命名。
type NotifyEnvelope struct {
	XMLName      xml.Name `json:"-" xml:"xml"`
	ToUserName   string   `json:"ToUserName" xml:"ToUserName"`
	FromUserName string   `json:"FromUserName" xml:"FromUserName"`
	CreateTime   int64    `json:"CreateTime" xml:"CreateTime"`
	MsgType      string   `json:"MsgType" xml:"MsgType"`
	Event        string   `json:"Event" xml:"Event"`
	OpenID       string   `json:"OpenId" xml:"OpenId"`
	OutTradeNo   string   `json:"OutTradeNo" xml:"OutTradeNo"`
	Env          int      `json:"Env" xml:"Env"`

	WeChatPayInfo struct {
		MchOrderNo    string `json:"MchOrderNo" xml:"MchOrderNo"`
		TransactionID string `json:"TransactionId" xml:"TransactionId"`
		PaidTime      int64  `json:"PaidTime" xml:"PaidTime"`
	} `json:"WeChatPayInfo" xml:"WeChatPayInfo"`

	GoodsInfo struct {
		ProductID   string `json:"ProductId" xml:"ProductId"`
		Quantity    int    `json:"Quantity" xml:"Quantity"`
		OrigPrice   int    `json:"OrigPrice" xml:"OrigPrice"`
		ActualPrice int    `json:"ActualPrice" xml:"ActualPrice"`
		Attach      string `json:"Attach" xml:"Attach"`
	} `json:"GoodsInfo" xml:"GoodsInfo"`

	// 退款相关
	WxRefundID  string `json:"WxRefundId" xml:"WxRefundId"`
	MchRefundID string `json:"MchRefundId" xml:"MchRefundId"`
	WxOrderID   string `json:"WxOrderId" xml:"WxOrderId"`
	MchOrderID  string `json:"MchOrderId" xml:"MchOrderId"`
	RefundFee   int    `json:"RefundFee" xml:"RefundFee"`
	RetCode     int    `json:"RetCode" xml:"RetCode"`
	RetMsg      string `json:"RetMsg" xml:"RetMsg"`
}

// WxPaidOrderNo 返回微信侧支付单号，发货幂等与查询都用它。
func (e *NotifyEnvelope) WxPaidOrderNo() string {
	if e.WeChatPayInfo.MchOrderNo != "" {
		return e.WeChatPayInfo.MchOrderNo
	}
	return e.WxOrderID
}

// ActualPrice 返回实付金额（分）。OrigPrice 是道具原价，ActualPrice 才是用户实付。
func (e *NotifyEnvelope) ActualPrice() int {
	return e.GoodsInfo.ActualPrice
}

// Decoder 负责接收开发者服务器消息推送。Token 与 EncodingAESKey 来自
// 小程序后台「开发 → 消息推送」，与虚拟支付 AppKey 是两套不同的密钥。
type Decoder struct {
	Token  string
	AESKey string // EncodingAESKey，43 位
	AppID  string
}

type encryptedBody struct {
	Encrypt string `json:"Encrypt" xml:"Encrypt"`
}

// Decode 校验签名并解出明文事件。
//
// 支持两种模式：
//   - 安全模式（推荐）：query 带 msg_signature，body 里的 Encrypt 需 AES 解密；
//   - 明文模式：query 带 signature，body 即明文（仅用于本地联调）。
func (d *Decoder) Decode(query url.Values, body []byte) (*NotifyEnvelope, error) {
	if d.Token == "" || d.AESKey == "" {
		return nil, errors.New("notify decoder not configured")
	}
	timestamp := query.Get("timestamp")
	nonce := query.Get("nonce")

	var encrypted encryptedBody
	isEncrypted := json.Unmarshal(body, &encrypted) == nil && encrypted.Encrypt != ""
	if !isEncrypted {
		var x encryptedBody
		if err := xml.Unmarshal(body, &x); err == nil && x.Encrypt != "" {
			encrypted = x
			isEncrypted = true
		}
	}

	plain := body
	if isEncrypted {
		if !VerifyNotifySignature(d.Token, timestamp, nonce, encrypted.Encrypt, query.Get("msg_signature")) {
			return nil, ErrBadSignature
		}
		decrypted, appID, err := d.decrypt(encrypted.Encrypt)
		if err != nil {
			return nil, err
		}
		// appid 必须等于本小程序，否则可能是别的应用的消息。
		if d.AppID != "" && appID != "" && appID != d.AppID {
			return nil, ErrAppIDMismatch
		}
		plain = decrypted
	} else {
		if !VerifyNotifySignature(d.Token, timestamp, nonce, "", query.Get("signature")) {
			return nil, ErrBadSignature
		}
	}

	env := &NotifyEnvelope{}
	trimmed := bytes.TrimSpace(plain)
	if len(trimmed) > 0 && trimmed[0] == '<' {
		if err := xml.Unmarshal(trimmed, env); err != nil {
			return nil, fmt.Errorf("parse notify xml: %w", err)
		}
	} else if err := json.Unmarshal(trimmed, env); err != nil {
		return nil, fmt.Errorf("parse notify json: %w", err)
	}
	return env, nil
}

func (d *Decoder) decrypt(encrypted string) ([]byte, string, error) {
	key, err := base64.StdEncoding.DecodeString(d.AESKey + "=")
	if err != nil || len(key) != 32 {
		return nil, "", fmt.Errorf("%w: bad encoding aes key", ErrDecrypt)
	}
	raw, err := base64.StdEncoding.DecodeString(encrypted)
	if err != nil || len(raw) == 0 || len(raw)%aes.BlockSize != 0 {
		return nil, "", fmt.Errorf("%w: bad ciphertext", ErrDecrypt)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %v", ErrDecrypt, err)
	}
	out := make([]byte, len(raw))
	cipher.NewCBCDecrypter(block, key[:aes.BlockSize]).CryptBlocks(out, raw)

	// 微信使用 32 字节块的 PKCS#7 填充。
	out, err = pkcs7Unpad(out, 32)
	if err != nil || len(out) < 20 {
		return nil, "", fmt.Errorf("%w: bad padding", ErrDecrypt)
	}
	msgLen := binary.BigEndian.Uint32(out[16:20])
	if int(msgLen)+20 > len(out) {
		return nil, "", fmt.Errorf("%w: bad msg length", ErrDecrypt)
	}
	msg := out[20 : 20+msgLen]
	appID := string(out[20+msgLen:])
	return msg, appID, nil
}

func pkcs7Unpad(data []byte, blockSize int) ([]byte, error) {
	if len(data) == 0 || len(data)%blockSize != 0 {
		return nil, errors.New("invalid padding size")
	}
	pad := int(data[len(data)-1])
	if pad == 0 || pad > blockSize || pad > len(data) {
		return nil, errors.New("invalid padding")
	}
	for _, b := range data[len(data)-pad:] {
		if int(b) != pad {
			return nil, errors.New("invalid padding bytes")
		}
	}
	return data[:len(data)-pad], nil
}

// EncryptForTest 用与微信相同的算法加密一段明文，仅用于自测与本地联调，
// 生产代码不要调用。
func (d *Decoder) EncryptForTest(plain []byte, appID string) (string, error) {
	key, err := base64.StdEncoding.DecodeString(d.AESKey + "=")
	if err != nil || len(key) != 32 {
		return "", errors.New("bad encoding aes key")
	}
	buf := make([]byte, 0, 20+len(plain)+len(appID)+32)
	random := make([]byte, 16)
	for i := range random {
		random[i] = byte(i)
	}
	buf = append(buf, random...)
	lenBuf := make([]byte, 4)
	binary.BigEndian.PutUint32(lenBuf, uint32(len(plain)))
	buf = append(buf, lenBuf...)
	buf = append(buf, plain...)
	buf = append(buf, appID...)

	pad := 32 - len(buf)%32
	for i := 0; i < pad; i++ {
		buf = append(buf, byte(pad))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	out := make([]byte, len(buf))
	cipher.NewCBCEncrypter(block, key[:aes.BlockSize]).CryptBlocks(out, buf)
	return base64.StdEncoding.EncodeToString(out), nil
}

// Reply 按请求格式返回推送应答。微信要求应答格式与推送格式一致：
// XML 推送回 XML，JSON 推送回 JSON，否则按失败重试（最多 15 次）。
func Reply(jsonFormat bool, ok bool) (contentType string, body []byte) {
	if jsonFormat {
		if ok {
			return "application/json", []byte(`{"ErrCode":0,"ErrMsg":"success"}`)
		}
		return "application/json", []byte(`{"ErrCode":1,"ErrMsg":"failed"}`)
	}
	if ok {
		return "application/xml", []byte("<xml><ErrCode>0</ErrCode><ErrMsg><![CDATA[success]]></ErrMsg></xml>")
	}
	return "application/xml", []byte("<xml><ErrCode>1</ErrCode><ErrMsg><![CDATA[failed]]></ErrMsg></xml>")
}

// IsJSONBody 判断推送体是否为 JSON，用于决定应答格式。
func IsJSONBody(body []byte) bool {
	return strings.HasPrefix(strings.TrimSpace(string(body)), "{")
}
