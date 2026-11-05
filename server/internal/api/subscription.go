package api

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"kidslock/server/internal/pay"
	"kidslock/server/internal/realtime"
	"kidslock/server/internal/store"
)

// 支付通道未配置时的错误码：客户端据此展示「开通中」而不是报错重试。
const (
	codePayUnavailable = 50101
	codeLoginRequired  = 40903
)

// 单家庭同时存在的未支付订单上限，防刷单（每次下单都会生成新单号）。
const maxPendingOrdersPerFamily = 3

// planView 是下发给小程序的套餐视图。价格由服务端配置决定，
// 客户端只负责展示，绝不把价格回传给服务端。
type planView struct {
	Key          string   `json:"key"`
	Name         string   `json:"name"`
	PriceCents   int      `json:"price_cents"`
	PriceLabel   string   `json:"price_label"`
	DurationDays int      `json:"duration_days"`
	PerDayLabel  string   `json:"per_day_label"`
	Badge        string   `json:"badge,omitempty"`
	Features     []string `json:"features"`
	Available    bool     `json:"available"`
}

func (h *Handler) planViews() []planView {
	monthly := planView{
		Key:          "monthly",
		Name:         "月卡",
		PriceCents:   h.cfg.PayPriceMonthly,
		PriceLabel:   yuanLabel(h.cfg.PayPriceMonthly),
		DurationDays: 30,
		Badge:        "先试一个月",
		Features:     []string{"自定义题目不限量", "错题本与讲解", "完整学习报告", "远程查看屏幕"},
		Available:    h.cfg.PayReady() && h.cfg.PayProductMonthly != "",
	}
	yearly := planView{
		Key:          "yearly",
		Name:         "年卡",
		PriceCents:   h.cfg.PayPriceYearly,
		PriceLabel:   yuanLabel(h.cfg.PayPriceYearly),
		DurationDays: 365,
		Badge:        "最划算",
		Features:     []string{"月卡全部功能", "折合每月更便宜", "到期不自动扣费"},
		Available:    h.cfg.PayReady() && h.cfg.PayProductYearly != "",
	}
	if yearly.PriceCents > 0 {
		perDay := yearly.PriceCents / 365
		yearly.PerDayLabel = fmt.Sprintf("约 %.1f 元/月", float64(yearly.PriceCents)/12/100)
		_ = perDay
	}
	if monthly.PriceCents > 0 {
		monthly.PerDayLabel = fmt.Sprintf("约 %.1f 元/天", float64(monthly.PriceCents)/30/100)
	}
	return []planView{monthly, yearly}
}

func yuanLabel(cents int) string {
	if cents <= 0 {
		return "—"
	}
	if cents%100 == 0 {
		return "¥" + strconv.Itoa(cents/100)
	}
	return "¥" + strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", float64(cents)/100), "0"), ".")
}

func (h *Handler) planByKey(key string) (planView, bool) {
	for _, p := range h.planViews() {
		if p.Key == key {
			return p, true
		}
	}
	return planView{}, false
}

// ---------------------------------------------------------------------------
// 当前订阅
// ---------------------------------------------------------------------------

// subscriptionPayload 统一构造订阅状态。状态机按 §19：
// free / active / expired；pending 由「未支付订单」单独表达，不影响权益。
func (h *Handler) subscriptionPayload(familyID string) (gin.H, error) {
	now := store.Now()
	active, st, daysLeft := h.st.ActiveSubscription(familyID, now)
	status := "free"
	plan := "free"
	startedAt, expiresAt, source := "", "", ""
	if st != nil {
		plan = st.Plan
		startedAt = st.StartedAt
		expiresAt = st.ExpiresAt
		source = st.Source
	}
	switch {
	case active:
		status = "active"
	case plan != "free" && expiresAt != "":
		status = "expired"
	case plan != "free":
		// 有套餐但没有到期时间：运营手工长期开通，按有效处理。
		status = "active"
		active = true
	default:
		plan = "free"
	}

	pending, _ := h.pendingOrderView(familyID)
	features := gin.H{
		"custom_questions": active,
		"wrong_book":       active,
		"full_report":      active,
		"remote_capture":   active,
	}
	return gin.H{
		"plan":          plan,
		"status":        status,
		"active":        active,
		"started_at":    startedAt,
		"expires_at":    expiresAt,
		"days_left":     daysLeft,
		"source":        source,
		"auto_renew":    false, // 道具直购，一次买一段时长，不自动扣费
		"features":      features,
		"plans":         h.planViews(),
		"pay_enabled":   h.cfg.PayReady(),
		"pending_order": pending,
	}, nil
}

// pendingOrderView 返回最近一笔未支付订单，前端可据此「继续支付」或查询结果。
func (h *Handler) pendingOrderView(familyID string) (any, error) {
	orders, err := h.st.OrdersByFamily(familyID, 20)
	if err != nil {
		return nil, err
	}
	for i := range orders {
		if orders[i].Status == store.OrderPending {
			return h.orderView(&orders[i]), nil
		}
	}
	return nil, nil
}

func (h *Handler) orderView(o *store.Order) gin.H {
	view := gin.H{
		"id":           o.ID,
		"out_trade_no": o.OutTradeNo,
		"plan":         o.Plan,
		"amount_cents": o.AmountCents,
		"amount_label": yuanLabel(o.AmountCents),
		"status":       o.Status,
		"created_at":   o.CreatedAt,
	}
	if o.PaidAt != "" {
		view["paid_at"] = o.PaidAt
	}
	if o.PeriodEnd != "" {
		view["period_end"] = o.PeriodEnd
	}
	if o.RefundedAt != "" {
		view["refunded_at"] = o.RefundedAt
	}
	return view
}

func (h *Handler) currentSubscription(c *gin.Context) {
	payload, err := h.subscriptionPayload(h.familyFromCtx(c))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, payload)
}

// getSubscription 保留旧路径 /v1/subscription，返回同一份状态，避免老版本小程序失效。
func (h *Handler) getSubscription(c *gin.Context) {
	h.currentSubscription(c)
}

func (h *Handler) listPlans(c *gin.Context) {
	ok(c, gin.H{
		"plans":       h.planViews(),
		"pay_enabled": h.cfg.PayReady(),
		"channel":     "wechat_virtual",
		"note":        "道具直购：一次购买一段时长，到期不自动扣费",
	})
}

func (h *Handler) listSubscriptionOrders(c *gin.Context) {
	orders, err := h.st.OrdersByFamily(h.familyFromCtx(c), 50)
	if err != nil {
		fail(c, err)
		return
	}
	items := make([]gin.H, 0, len(orders))
	for i := range orders {
		items = append(items, h.orderView(&orders[i]))
	}
	ok(c, gin.H{"items": items, "total": len(items)})
}

func (h *Handler) subscriptionOrder(c *gin.Context) {
	outTradeNo := strings.TrimSpace(c.Param("no"))
	if outTradeNo == "" {
		fail(c, badRequest("order no required"))
		return
	}
	o, err := h.st.OrderByOutTradeNo(outTradeNo)
	if err != nil {
		fail(c, notFound("订单不存在"))
		return
	}
	if o.FamilyID != h.familyFromCtx(c) {
		// 不暴露别家订单是否存在。
		fail(c, notFound("订单不存在"))
		return
	}
	// 前端支付成功后轮询这个接口。若仍是 pending，主动查一次微信：
	// 发货推送可能比前端回调更慢，甚至丢失。
	if o.Status == store.OrderPending {
		if refreshed, ok := h.refreshPendingOrder(c.Request.Context(), o); ok {
			o = refreshed
		}
	}
	ok(c, h.orderView(o))
}

// ---------------------------------------------------------------------------
// 下单
// ---------------------------------------------------------------------------

type createOrderReq struct {
	Plan string `json:"plan"`
}

func (h *Handler) createSubscriptionOrder(c *gin.Context) {
	if !h.cfg.PayReady() {
		fail(c, &apiError{http.StatusNotImplemented, codePayUnavailable,
			"支付通道尚未开通：需在微信后台完成虚拟支付签约并配置 OfferID、AppKey 与道具 ID"})
		return
	}
	var req createOrderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, badRequest("invalid json body"))
		return
	}
	plan, okPlan := h.planByKey(strings.TrimSpace(req.Plan))
	if !okPlan || !plan.Available {
		fail(c, badRequest("套餐不存在或未上架"))
		return
	}
	familyID := h.familyFromCtx(c)
	userID := h.userFromCtx(c)

	sessionKey, err := h.st.WxSessionKey(userID)
	if err != nil || sessionKey == "" {
		// 支付签名必须用 session_key，没有就说明这次登录不是 wx.login 换来的。
		fail(c, &apiError{http.StatusConflict, codeLoginRequired,
			"登录状态已过期，请退出小程序重新进入后再试"})
		return
	}
	openid, err := h.st.UserOpenID(userID)
	if err != nil || openid == "" {
		fail(c, &apiError{http.StatusConflict, codeLoginRequired,
			"当前账号未绑定微信身份，无法发起支付"})
		return
	}

	if n, err := h.st.CountPendingOrders(familyID); err == nil && n >= maxPendingOrdersPerFamily {
		// 未支付订单堆太多：先关掉最老的，再让用户重试。
		_, _ = h.st.CloseStaleOrders(store.Now().Add(-time.Minute))
		if rest, _ := h.st.CountPendingOrders(familyID); rest >= maxPendingOrdersPerFamily {
			fail(c, tooMany("有太多未完成的订单，请稍后再试"))
			return
		}
	}

	outTradeNo, err := newOutTradeNo()
	if err != nil {
		fail(c, err)
		return
	}
	productID := h.cfg.PayProductMonthly
	if plan.Key == "yearly" {
		productID = h.cfg.PayProductYearly
	}
	order := &store.Order{
		ID:          randomID("ord"),
		FamilyID:    familyID,
		UserID:      userID,
		OpenID:      openid,
		OutTradeNo:  outTradeNo,
		Plan:        plan.Key,
		ProductID:   productID,
		AmountCents: plan.PriceCents,
		Currency:    "CNY",
		Quantity:    1,
		Status:      store.OrderPending,
		Channel:     "wechat_virtual",
		Env:         h.cfg.PayEnv,
	}
	if err := h.st.CreateOrder(order); err != nil {
		fail(c, err)
		return
	}

	signData := pay.BuildSignData(h.cfg.PayOfferID, h.cfg.PayEnv, productID,
		plan.PriceCents, outTradeNo, order.ID)
	raw, err := signData.Marshal()
	if err != nil {
		fail(c, err)
		return
	}
	h.audit("parent", userID, "subscription.order.create", order.ID,
		gin.H{"plan": plan.Key, "amount_cents": plan.PriceCents, "out_trade_no": outTradeNo}, c.ClientIP())

	ok(c, gin.H{
		"order": h.orderView(order),
		"pay": gin.H{
			"mode":      "short_series_goods",
			"sign_data": raw,
			"pay_sig":   pay.PaySig(h.cfg.PayKey(), raw),
			"signature": pay.UserSig(sessionKey, raw),
			"env":       h.cfg.PayEnv,
			"offer_id":  h.cfg.PayOfferID,
		},
	})
}

// newOutTradeNo 生成业务单号：前缀 + 秒级时间 + 8 字节随机（base32，无填充）。
// 只用大写字母与数字，满足微信对单号字符集的要求，且不可被猜测。
func newOutTradeNo() (string, error) {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate order no: %w", err)
	}
	suffix := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(buf)
	return "KL" + time.Now().Format("20060102150405") + suffix[:6], nil
}

// ---------------------------------------------------------------------------
// 支付结果通知
// ---------------------------------------------------------------------------

// verifySubscriptionNotifyURL 处理消息推送的 URL 校验（GET + echostr）。
func (h *Handler) verifySubscriptionNotifyURL(c *gin.Context) {
	if !pay.VerifyNotifySignature(h.cfg.PayNotifyToken, c.Query("timestamp"), c.Query("nonce"), "", c.Query("signature")) {
		c.String(http.StatusForbidden, "invalid signature")
		return
	}
	c.String(http.StatusOK, c.Query("echostr"))
}

// subscriptionNotify 接收发货/退款推送。微信会重试最多 15 次，
// 因此除「验签失败」外一律尽量返回成功，失败原因写审计供人工处理。
func (h *Handler) subscriptionNotify(c *gin.Context) {
	jsonFormat := strings.Contains(c.GetHeader("Content-Type"), "json")
	body, err := readNotifyBody(c)
	if err != nil {
		h.replyNotify(c, jsonFormat, false)
		return
	}
	jsonFormat = pay.IsJSONBody(body) || jsonFormat

	decoder := &pay.Decoder{
		Token:  h.cfg.PayNotifyToken,
		AESKey: h.cfg.PayEncodingAESKey,
		AppID:  h.cfg.WxAppID,
	}
	env, err := decoder.Decode(c.Request.URL.Query(), body)
	if err != nil {
		// 验签失败可能是被伪造，也可能是 Token/AESKey 配错，两者都必须记下来。
		log.Printf("subscription notify rejected: %v", err)
		h.audit("wechat", "notify", "subscription.notify.rejected", "", gin.H{"error": err.Error()}, c.ClientIP())
		h.replyNotify(c, jsonFormat, false)
		return
	}

	switch env.Event {
	case pay.EventGoodsDeliver:
		h.handleGoodsDeliver(c, env, jsonFormat)
	case pay.EventRefund:
		h.handleRefundNotify(c, env, jsonFormat)
	case pay.EventCoinPay:
		// 只卖道具，不卖代币；收到也照常应答，避免无意义重试。
		h.audit("wechat", "notify", "subscription.notify.ignored", env.OutTradeNo,
			gin.H{"event": env.Event}, c.ClientIP())
		h.replyNotify(c, jsonFormat, true)
	default:
		h.replyNotify(c, jsonFormat, true)
	}
}

func readNotifyBody(c *gin.Context) ([]byte, error) {
	const limit = 1 << 20
	body, err := c.GetRawData()
	if err != nil {
		return nil, err
	}
	if len(body) > limit {
		return nil, fmt.Errorf("notify body too large")
	}
	return body, nil
}

// handleGoodsDeliver 发货：校验通过则开通会员，并把结果回执给微信。
func (h *Handler) handleGoodsDeliver(c *gin.Context, env *pay.NotifyEnvelope, jsonFormat bool) {
	outTradeNo := env.OutTradeNo
	if outTradeNo == "" {
		h.audit("wechat", "notify", "subscription.notify.missing_order", "", gin.H{"event": env.Event}, c.ClientIP())
		h.replyNotify(c, jsonFormat, false)
		return
	}
	o, err := h.st.OrderByOutTradeNo(outTradeNo)
	if err != nil {
		log.Printf("deliver order %s: %v", outTradeNo, err)
		h.audit("wechat", "notify", "subscription.notify.unknown_order", outTradeNo, nil, c.ClientIP())
		// 不认识的单号会一直重试，明确应答失败以便在后台告警里看见。
		h.replyNotify(c, jsonFormat, false)
		return
	}
	// 防止串单：推送的 openid/商品必须与下单时一致。
	if o.OpenID != "" && env.OpenID != "" && o.OpenID != env.OpenID {
		h.audit("wechat", "notify", "subscription.notify.openid_mismatch", outTradeNo,
			gin.H{"expected": o.OpenID, "got": env.OpenID}, c.ClientIP())
		h.replyNotify(c, jsonFormat, false)
		return
	}
	if o.ProductID != "" && env.GoodsInfo.ProductID != "" && o.ProductID != env.GoodsInfo.ProductID {
		h.audit("wechat", "notify", "subscription.notify.product_mismatch", outTradeNo,
			gin.H{"expected": o.ProductID, "got": env.GoodsInfo.ProductID}, c.ClientIP())
		h.replyNotify(c, jsonFormat, false)
		return
	}

	paidAt := store.Now()
	if env.WeChatPayInfo.PaidTime > 0 {
		paidAt = time.Unix(env.WeChatPayInfo.PaidTime, 0).UTC()
	}
	delivered, err := h.st.DeliverOrder(store.DeliverInput{
		OutTradeNo:    outTradeNo,
		WxOrderID:     env.WxPaidOrderNo(),
		TransactionID: env.WeChatPayInfo.TransactionID,
		PaidAt:        paidAt,
		ActualCents:   env.ActualPrice(),
	})
	if err != nil {
		log.Printf("deliver order %s: %v", outTradeNo, err)
		h.audit("wechat", "notify", "subscription.notify.deliver_failed", outTradeNo,
			gin.H{"error": err.Error(), "paid_cents": env.ActualPrice()}, c.ClientIP())
		// 返回成功会让微信停止重试，这里刻意返回失败：金额不符必须人工介入。
		h.replyNotify(c, jsonFormat, false)
		return
	}

	h.audit("wechat", "notify", "subscription.delivered", outTradeNo, gin.H{
		"plan":       delivered.Plan,
		"amount":     delivered.AmountCents,
		"wx_order":   delivered.WxOrderID,
		"period_end": delivered.PeriodEnd,
	}, c.ClientIP())
	h.notifySubscriptionChanged(delivered.FamilyID, delivered.Plan, delivered.PeriodEnd)
	h.replyNotify(c, jsonFormat, true)

	// 告知微信已发货：失败不影响本地权益，推送会重试或由兜底查单补上。
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		if err := h.payClient().NotifyProvideGoods(ctx, delivered.OpenID, delivered.OutTradeNo); err != nil {
			log.Printf("notify provide goods %s: %v", delivered.OutTradeNo, err)
		}
	}()
}

// handleRefundNotify 处理退款结果：RetCode=0 才回撤权益。
func (h *Handler) handleRefundNotify(c *gin.Context, env *pay.NotifyEnvelope, jsonFormat bool) {
	outTradeNo := env.MchOrderID
	if outTradeNo == "" {
		outTradeNo = env.OutTradeNo
	}
	if outTradeNo == "" {
		h.replyNotify(c, jsonFormat, false)
		return
	}
	if env.RetCode != 0 {
		h.audit("wechat", "notify", "subscription.refund.failed", outTradeNo,
			gin.H{"ret_code": env.RetCode, "ret_msg": env.RetMsg}, c.ClientIP())
		h.replyNotify(c, jsonFormat, true)
		return
	}
	if _, err := h.st.RefundOrder(outTradeNo, env.WxOrderID, env.RefundFee, store.Now()); err != nil {
		log.Printf("refund order %s: %v", outTradeNo, err)
		h.replyNotify(c, jsonFormat, false)
		return
	}
	h.audit("wechat", "notify", "subscription.refunded", outTradeNo,
		gin.H{"refund_fee": env.RefundFee, "ret_code": env.RetCode}, c.ClientIP())
	if o, err := h.st.OrderByOutTradeNo(outTradeNo); err == nil {
		h.notifySubscriptionChanged(o.FamilyID, "", "")
	}
	h.replyNotify(c, jsonFormat, true)
}

func (h *Handler) replyNotify(c *gin.Context, jsonFormat, success bool) {
	contentType, body := pay.Reply(jsonFormat, success)
	c.Data(http.StatusOK, contentType, body)
}

// notifySubscriptionChanged 通过家长端 WS 推一条状态变更，小程序可即时刷新。
func (h *Handler) notifySubscriptionChanged(familyID, plan, expiresAt string) {
	if familyID == "" || h.hub == nil {
		return
	}
	h.hub.BroadcastFamily(familyID, realtime.Message{
		Type:       "subscription.updated",
		ServerTime: store.TS(store.Now()),
		Data:       gin.H{"plan": plan, "expires_at": expiresAt},
	})
}

// ---------------------------------------------------------------------------
// 兜底查单
// ---------------------------------------------------------------------------

// refreshPendingOrder 主动向微信查一次订单，已支付则立刻补发。
// 返回刷新后的订单与是否发生了变化。
func (h *Handler) refreshPendingOrder(ctx context.Context, o *store.Order) (*store.Order, bool) {
	if !h.cfg.PayReady() || o.OpenID == "" {
		return o, false
	}
	queryCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	q, err := h.payClient().QueryOrder(queryCtx, o.OpenID, o.OutTradeNo)
	if err != nil {
		return o, false
	}
	if !q.Paid() {
		return o, false
	}
	delivered, err := h.st.DeliverOrder(store.DeliverInput{
		OutTradeNo:    o.OutTradeNo,
		WxOrderID:     q.WxOrderID,
		TransactionID: "",
		PaidAt:        q.PaidAt,
		ActualCents:   q.PaidCents,
	})
	if err != nil {
		log.Printf("fallback deliver %s: %v", o.OutTradeNo, err)
		return o, false
	}
	h.audit("system", "scheduler", "subscription.delivered_by_query", o.OutTradeNo,
		gin.H{"wx_order": q.WxOrderID, "amount": q.PaidCents, "period_end": delivered.PeriodEnd}, "")
	h.notifySubscriptionChanged(delivered.FamilyID, delivered.Plan, delivered.PeriodEnd)
	return delivered, true
}

// SweepPendingOrders 由后台定时任务调用：超过 minAge 仍未发货的订单逐笔查单。
func (h *Handler) SweepPendingOrders(ctx context.Context, minAge time.Duration) {
	if !h.cfg.PayReady() {
		return
	}
	orders, err := h.st.PendingOrders(store.Now().Add(-minAge), 50)
	if err != nil {
		log.Printf("sweep pending orders: %v", err)
		return
	}
	for i := range orders {
		if ctx.Err() != nil {
			return
		}
		h.refreshPendingOrder(ctx, &orders[i])
	}
}

func (h *Handler) payClient() *pay.Client { return h.wxPay }

// ---------------------------------------------------------------------------
// 取消续费
// ---------------------------------------------------------------------------

// cancelSubscription 当前渠道是道具直购，没有自动扣费，因此不存在「取消续费」。
// 这里如实说明，而不是假装成功，避免用户以为关掉了某个会自动扣款的开关。
func (h *Handler) cancelSubscription(c *gin.Context) {
	ok(c, gin.H{
		"canceled":   false,
		"auto_renew": false,
		"message":    "当前为一次性购买，到期后不会自动扣费，无需取消。",
	})
}
