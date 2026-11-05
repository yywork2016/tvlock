package pay

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Client 是出站调用微信 /xpay/* 的客户端。
//
// 注意：字段名以官方文档为准，首次接入真实商户号时务必用沙箱跑一遍
// query_order / notify_provide_goods，确认字段与返回结构一致。
type Client struct {
	AppID     string
	AppSecret string
	AppKey    string
	Env       int
	HTTP      *http.Client
	// BaseURL 便于测试注入；生产固定为微信 API 域名。
	BaseURL string

	mu          sync.Mutex
	cachedToken string
	tokenExpiry time.Time
}

func NewClient(appID, appSecret, appKey string, env int) *Client {
	return &Client{
		AppID:     appID,
		AppSecret: appSecret,
		AppKey:    appKey,
		Env:       env,
		HTTP:      &http.Client{Timeout: 8 * time.Second},
		BaseURL:   "https://api.weixin.qq.com",
	}
}

type wxError struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
}

func (e wxError) Error() string {
	return fmt.Sprintf("wechat api error %d: %s", e.ErrCode, e.ErrMsg)
}

// AccessToken 使用 stable_token 接口获取并缓存。
// 普通 /cgi-bin/token 有每日调用上限且会让旧 token 失效，stable_token 更稳。
func (c *Client) AccessToken(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cachedToken != "" && time.Now().Before(c.tokenExpiry) {
		return c.cachedToken, nil
	}
	if c.AppID == "" || c.AppSecret == "" {
		return "", fmt.Errorf("wx appid/appsecret not configured")
	}
	payload, _ := json.Marshal(map[string]any{
		"grant_type":    "client_credential",
		"appid":         c.AppID,
		"secret":        c.AppSecret,
		"force_refresh": false,
	})
	var out struct {
		wxError
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := c.postJSON(ctx, "/cgi-bin/stable_token", payload, &out); err != nil {
		return "", err
	}
	if out.ErrCode != 0 || out.AccessToken == "" {
		return "", wxError{out.ErrCode, out.ErrMsg}
	}
	ttl := time.Duration(out.ExpiresIn) * time.Second
	if ttl <= 0 {
		ttl = 7200 * time.Second
	}
	// 提前 5 分钟过期，避免边界上用到刚失效的 token。
	c.cachedToken = out.AccessToken
	c.tokenExpiry = time.Now().Add(ttl - 5*time.Minute)
	return c.cachedToken, nil
}

// InvalidateToken 在收到 token 失效错误时清缓存，下次调用会重新取。
func (c *Client) InvalidateToken() {
	c.mu.Lock()
	c.cachedToken = ""
	c.tokenExpiry = time.Time{}
	c.mu.Unlock()
}

// QueriedOrder 是查单结果的业务视图，只取发货需要的字段。
type QueriedOrder struct {
	OrderID   string
	WxOrderID string
	// Status 见微信枚举：2=已支付待发货 3=发货中 4=已发货 5/8=已退款。
	Status    int
	PaidCents int
	LeftCents int
	PaidAt    time.Time
}

// Paid 表示这笔订单是否已支付（2/3/4 都代表钱已经到账）。
func (o QueriedOrder) Paid() bool {
	return o.Status == 2 || o.Status == 3 || o.Status == 4
}

// QueryOrder 兜底查单：发货推送可能丢失，付费订单必须能靠这里补发。
func (c *Client) QueryOrder(ctx context.Context, openid, outTradeNo string) (*QueriedOrder, error) {
	if openid == "" || outTradeNo == "" {
		return nil, fmt.Errorf("query order: openid and order id required")
	}
	payload, err := json.Marshal(map[string]any{
		"openid":   openid,
		"env":      c.Env,
		"order_id": outTradeNo,
	})
	if err != nil {
		return nil, err
	}
	var out struct {
		wxError
		Order struct {
			OrderID     string `json:"order_id"`
			WxOrderID   string `json:"wx_order_id"`
			Status      int    `json:"status"`
			OrderFee    int    `json:"order_fee"`
			ActualPrice int    `json:"actual_price"`
			PaidFee     int    `json:"paid_fee"`
			LeftFee     int    `json:"left_fee"`
			PayTime     int64  `json:"pay_time"`
		} `json:"order"`
	}
	token, err := c.AccessToken(ctx)
	if err != nil {
		return nil, err
	}
	if err := c.postSigned(ctx, "/xpay/query_order", token, payload, &out); err != nil {
		return nil, err
	}
	if out.ErrCode != 0 {
		return nil, wxError{out.ErrCode, out.ErrMsg}
	}
	q := out.Order
	paid := q.ActualPrice
	if paid == 0 {
		paid = q.PaidFee
	}
	if paid == 0 {
		paid = q.OrderFee
	}
	res := &QueriedOrder{
		OrderID:   q.OrderID,
		WxOrderID: q.WxOrderID,
		Status:    q.Status,
		PaidCents: paid,
		LeftCents: q.LeftFee,
	}
	if q.PayTime > 0 {
		res.PaidAt = time.Unix(q.PayTime, 0).UTC()
	}
	return res, nil
}

// NotifyProvideGoods 在本地发货成功后告知微信，避免平台继续重试。
// 失败不回滚发货结果：本地已发权益，重试由平台的推送机制兜底。
func (c *Client) NotifyProvideGoods(ctx context.Context, openid, outTradeNo string) error {
	if openid == "" || outTradeNo == "" {
		return fmt.Errorf("notify provide goods: openid and order id required")
	}
	payload, err := json.Marshal(map[string]any{
		"openid":   openid,
		"env":      c.Env,
		"order_id": outTradeNo,
	})
	if err != nil {
		return err
	}
	token, err := c.AccessToken(ctx)
	if err != nil {
		return err
	}
	var out wxError
	if err := c.postSigned(ctx, "/xpay/notify_provide_goods", token, payload, &out); err != nil {
		return err
	}
	if out.ErrCode != 0 {
		return wxError{out.ErrCode, out.ErrMsg}
	}
	return nil
}

// RefundInput 对应 /xpay/refund_order 的必填参数。
type RefundInput struct {
	OpenID        string
	OutTradeNo    string
	RefundOrderID string // 我方退款单号，重试必须复用同一个值
	LeftFeeCents  int    // 当前剩余可退金额，必须来自最新 query_order
	RefundCents   int    // 本次退款金额
	Reason        int    // 0 无描述 1 产品问题 2 售后 3 用户主动 4 价格 5 其他
	From          int    // 1 人工客服 2 用户 3 其他
	BizMeta       string
}

// Refund 发起退款。errcode=0 只代表受理成功，最终结果要等 xpay_refund_notify
// 或轮询 query_order，不能据此直接回撤权益。
func (c *Client) Refund(ctx context.Context, in RefundInput) error {
	if in.OpenID == "" || in.OutTradeNo == "" || in.RefundOrderID == "" {
		return fmt.Errorf("refund: missing required field")
	}
	if in.LeftFeeCents <= 0 || in.RefundCents <= 0 || in.RefundCents > in.LeftFeeCents {
		return fmt.Errorf("refund: refund amount must be in (0, left_fee]")
	}
	payload, err := json.Marshal(map[string]any{
		"openid":          in.OpenID,
		"order_id":        in.OutTradeNo,
		"refund_order_id": in.RefundOrderID,
		"left_fee":        in.LeftFeeCents,
		"refund_fee":      in.RefundCents,
		"biz_meta":        in.BizMeta,
		"refund_reason":   in.Reason,
		"req_from":        in.From,
		"env":             c.Env,
	})
	if err != nil {
		return err
	}
	token, err := c.AccessToken(ctx)
	if err != nil {
		return err
	}
	var out wxError
	if err := c.postSigned(ctx, "/xpay/refund_order", token, payload, &out); err != nil {
		return err
	}
	if out.ErrCode != 0 {
		return wxError{out.ErrCode, out.ErrMsg}
	}
	return nil
}

func (c *Client) postJSON(ctx context.Context, uri string, payload []byte, out any) error {
	url := strings.TrimRight(c.BaseURL, "/") + uri
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("wechat %s unreachable: %w", uri, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("wechat %s read: %w", uri, err)
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("wechat %s decode: %w", uri, err)
	}
	return nil
}

// postSigned 发送带 access_token 与 pay_sig 的请求。
// pay_sig 的输入串是「uri + & + body」，uri 不含查询串，body 与实际发送字节一致。
func (c *Client) postSigned(ctx context.Context, uri, token string, payload []byte, out any) error {
	sig := APISig(c.AppKey, uri, string(payload))
	url := strings.TrimRight(c.BaseURL, "/") + uri +
		"?access_token=" + token + "&pay_sig=" + sig
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("wechat %s unreachable: %w", uri, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("wechat %s read: %w", uri, err)
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("wechat %s decode: %w", uri, err)
	}
	// access_token 失效时清缓存，让下一次调用重新取。
	if e, ok := out.(*wxError); ok && (e.ErrCode == 40001 || e.ErrCode == 42001) {
		c.InvalidateToken()
	}
	return nil
}
