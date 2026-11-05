// Package pay 实现微信小程序虚拟支付（xpay）的服务端协议：
// 下单签名、消息推送验签解密、查单、发货回执与退款。
//
// 协议要点（务必按官方文档核对，字段随版本可能变化）：
//   - signData 原样传给 wx.requestVirtualPayment，paySig 用 AppKey 对它签名；
//   - signature 用 session_key 签名，代表「这个 openid 就是当前登录用户」；
//   - 出站接口的 paySig 是 HMAC-SHA256(AppKey, uri + "&" + body)，
//     uri 不含查询串，body 必须与真正发出的字节完全一致；
//   - 入站推送走小程序消息推送（Token 验签 + EncodingAESKey 解密），
//     与出站 AppKey 是两套密钥，不能混用。
package pay

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// SignData 是小程序端拉起支付的业务参数。字段名与微信协议一一对应，
// 不做任何重命名，避免序列化后签名对不上。
type SignData struct {
	OfferID      string `json:"offerId"`
	BuyQuantity  int    `json:"buyQuantity"`
	Env          int    `json:"env"`
	CurrencyType string `json:"currencyType"`
	ProductID    string `json:"productId"`
	GoodsPrice   int    `json:"goodsPrice"`
	OutTradeNo   string `json:"outTradeNo"`
	Attach       string `json:"attach"`
}

// BuildSignData 生成下单参数。goodsPrice 单位为分，必须与后台「道具管理」
// 配置的价格一致，否则微信侧会拒绝下单。
func BuildSignData(offerID string, env int, productID string, priceCents int, outTradeNo, attach string) SignData {
	return SignData{
		OfferID:      offerID,
		BuyQuantity:  1,
		Env:          env,
		CurrencyType: "CNY",
		ProductID:    productID,
		GoodsPrice:   priceCents,
		OutTradeNo:   outTradeNo,
		Attach:       attach,
	}
}

// Marshal 固定序列化结果：签名与下发必须用同一份字节。
func (s SignData) Marshal() (string, error) {
	raw, err := json.Marshal(s)
	if err != nil {
		return "", fmt.Errorf("marshal sign data: %w", err)
	}
	return string(raw), nil
}

func hmacHex(key, data string) string {
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(data))
	return hex.EncodeToString(mac.Sum(nil))
}

// PaySig 计算小程序端 requestVirtualPayment 的 paySig。
// 输入串固定为 "requestVirtualPayment&" + signData。
func PaySig(appKey, signData string) string {
	return hmacHex(appKey, "requestVirtualPayment&"+signData)
}

// UserSig 计算用户态签名：用 code2Session 拿到的 session_key 对 signData 签名。
// session_key 会随 wx.login 刷新，必须用最新那份，否则签名校验失败。
func UserSig(sessionKey, signData string) string {
	return hmacHex(sessionKey, signData)
}

// APISig 计算出站接口（/xpay/*）的 pay_sig。
// uri 不带查询串，body 必须与实际 HTTP 请求体逐字节一致。
func APISig(appKey, uri, body string) string {
	return hmacHex(appKey, uri+"&"+body)
}

// NotifySignature 计算消息推送签名：token、timestamp、nonce（安全模式再加 Encrypt）
// 按字典序排序后拼接，取 SHA1。返回小写十六进制。
func NotifySignature(token, timestamp, nonce, encrypt string) string {
	parts := []string{token, timestamp, nonce}
	if encrypt != "" {
		parts = append(parts, encrypt)
	}
	sort.Strings(parts)
	sum := sha1.Sum([]byte(strings.Join(parts, "")))
	return hex.EncodeToString(sum[:])
}

// VerifyNotifySignature 用固定时间比较避免时序侧信道。
func VerifyNotifySignature(token, timestamp, nonce, encrypt, signature string) bool {
	if signature == "" {
		return false
	}
	expected := NotifySignature(token, timestamp, nonce, encrypt)
	return hmac.Equal([]byte(expected), []byte(strings.ToLower(signature)))
}
