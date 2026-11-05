package api

import (
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"kidslock/server/internal/pay"
	"kidslock/server/internal/store"
)

// 后台订单模块：查询、主动查单补发、退款。
//
// 三件事都必须走服务端，不能靠家长端或微信后台人工操作：
// 查单补发决定「用户付了钱能不能拿到权益」，退款决定「钱退不退了、权益收不收」，
// 两者都要留审计痕迹，所以统一放在 /v1/admin/orders 下。

const (
	// 后台单页上限：客服按单号查单足够，不做全量导出。
	adminOrderMaxPageSize = 100
	// 退款只支持整笔：订单时长是整体发放的，退一半没法把权益切开。
	refundReasonOther = 5
)

// listAdminOrders 支持状态/套餐/家庭/关键字/日期区间筛选。
func (h *Handler) listAdminOrders(c *gin.Context) {
	page, pageSize, offset := pageParams(c)
	if pageSize > adminOrderMaxPageSize {
		pageSize = adminOrderMaxPageSize
	}
	from, to, err := parseDayRange(c.Query("from"), c.Query("to"))
	if err != nil {
		fail(c, badRequest(err.Error()))
		return
	}
	filter := store.AdminOrderFilter{
		Status:   c.Query("status"),
		Plan:     c.Query("plan"),
		FamilyID: c.Query("family_id"),
		Keyword:  c.Query("q"),
		From:     from,
		To:       to,
		Limit:    pageSize,
		Offset:   offset,
	}
	items, total, err := h.st.ListAdminOrders(filter)
	if err != nil {
		fail(c, err)
		return
	}
	overview, err := h.st.OrderOverview(store.Now())
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{
		"items":     items,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
		"overview":  overview,
		"pay_ready": h.cfg.PayReady(),
	})
}

// getAdminOrder 返回订单详情：订单本体、家庭当前权益、同家庭的其他订单。
// 客服处理退款时真正要看的是「这笔退款之后家里还剩多少天」，所以一并给出。
func (h *Handler) getAdminOrder(c *gin.Context) {
	row, err := h.adminOrderRow(c.Param("no"))
	if err != nil {
		fail(c, err)
		return
	}
	sub, days, err := h.st.FamilySubscription(row.FamilyID)
	if err != nil {
		fail(c, err)
		return
	}
	siblings, err := h.st.OrdersByFamily(row.FamilyID, 20)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{
		"order": row,
		"subscription": gin.H{
			"plan":       sub.Plan,
			"started_at": sub.StartedAt,
			"expires_at": sub.ExpiresAt,
			"source":     sub.Source,
			"days_left":  days,
			"active":     days > 0,
		},
		"family_orders": siblings,
		"pay_ready":     h.cfg.PayReady(),
	})
}

type channelView struct {
	Status    int    `json:"status"`
	PaidCents int    `json:"paid_cents"`
	LeftCents int    `json:"left_cents"`
	WxOrderID string `json:"wx_order_id"`
}

// syncAdminOrder 主动向微信查一次单，已支付但未发货的立刻补发。
// 这是「用户说付了钱但没到账」时的标准处置动作。
func (h *Handler) syncAdminOrder(c *gin.Context) {
	if !h.cfg.PayReady() {
		fail(c, &apiError{http.StatusNotImplemented, codePayUnavailable,
			"支付通道尚未配置，无法向微信查单"})
		return
	}
	row, err := h.adminOrderRow(c.Param("no"))
	if err != nil {
		fail(c, err)
		return
	}
	if row.Status == store.OrderRefunded {
		fail(c, badRequest("订单已退款，无需再查单"))
		return
	}
	if row.OpenID == "" {
		fail(c, badRequest("订单缺少 openid，无法查单"))
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	q, err := h.payClient().QueryOrder(ctx, row.OpenID, row.OutTradeNo)
	if err != nil {
		fail(c, &apiError{http.StatusBadGateway, codePayUnavailable, "查单失败：" + err.Error()})
		return
	}
	view := &channelView{Status: q.Status, PaidCents: q.PaidCents, LeftCents: q.LeftCents, WxOrderID: q.WxOrderID}
	h.audit("admin", h.adminFromCtx(c), "order.query", row.OutTradeNo,
		gin.H{"channel_status": q.Status, "paid_cents": q.PaidCents, "left_cents": q.LeftCents}, c.ClientIP())

	if !q.Paid() {
		ok(c, gin.H{"order": row, "changed": false, "channel": view,
			"message": "微信侧尚未支付，订单保持原状态"})
		return
	}

	delivered, err := h.st.DeliverOrder(store.DeliverInput{
		OutTradeNo:    row.OutTradeNo,
		WxOrderID:     q.WxOrderID,
		TransactionID: "",
		PaidAt:        q.PaidAt,
		ActualCents:   q.PaidCents,
	})
	if err != nil {
		// 金额不符是运营改价与渠道配置不一致的典型症状，必须原样回显。
		fail(c, &apiError{http.StatusConflict, codePayUnavailable, "补发失败：" + err.Error()})
		return
	}
	h.audit("admin", h.adminFromCtx(c), "order.delivered_manually", row.OutTradeNo,
		gin.H{"wx_order": q.WxOrderID, "amount": q.PaidCents, "period_end": delivered.PeriodEnd}, c.ClientIP())
	h.notifySubscriptionChanged(delivered.FamilyID, delivered.Plan, delivered.PeriodEnd)
	ok(c, gin.H{"order": delivered, "changed": true, "channel": view,
		"message": "已补发，权益已到账"})
}

type refundOrderReq struct {
	// Confirm 必须是完整单号：退款不可撤销，不能靠一次误点触发。
	Confirm string `json:"confirm"`
	// Reason 只在审计里记录，不参与渠道参数。
	Reason string `json:"reason"`
}

// refundAdminOrder 发起整笔退款并回撤权益。
//
// 顺序不能颠倒：先让渠道受理退款，成功后才动本地权益。
// 反过来会出现「权益没了但钱没退」的最坏情况。
func (h *Handler) refundAdminOrder(c *gin.Context) {
	if !h.cfg.PayReady() {
		fail(c, &apiError{http.StatusNotImplemented, codePayUnavailable,
			"支付通道尚未配置，无法退款"})
		return
	}
	row, err := h.adminOrderRow(c.Param("no"))
	if err != nil {
		fail(c, err)
		return
	}
	var req refundOrderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, badRequest("invalid json body"))
		return
	}
	if strings.TrimSpace(req.Confirm) != row.OutTradeNo {
		fail(c, badRequest("请完整输入订单号以确认退款"))
		return
	}
	if row.Status == store.OrderRefunded {
		ok(c, gin.H{"order": row, "already_refunded": true, "message": "该订单已退款"})
		return
	}
	if row.Status != store.OrderDelivered {
		fail(c, badRequest("只有已发货的订单可以退款，当前状态："+row.Status))
		return
	}
	if row.OpenID == "" {
		fail(c, badRequest("订单缺少 openid，无法退款"))
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()
	// 退款金额必须来自最新查单，不能用本地金额：可能已经退过一部分。
	q, err := h.payClient().QueryOrder(ctx, row.OpenID, row.OutTradeNo)
	if err != nil {
		fail(c, &apiError{http.StatusBadGateway, codePayUnavailable, "退款前查单失败：" + err.Error()})
		return
	}
	if !q.Paid() {
		fail(c, badRequest("微信侧显示该订单未支付，不能退款"))
		return
	}
	if q.LeftCents <= 0 {
		fail(c, badRequest("该订单已无剩余可退金额"))
		return
	}
	if q.LeftCents != row.AmountCents {
		// 已部分退款过的订单：权益是按整笔发放的，退剩余部分无法对应时长，
		// 这里明确拒绝并让运营人工核对，而不是猜一个折算比例。
		fail(c, badRequest("该订单可退金额与订单金额不一致（可能已部分退款），请人工核对后再处理"))
		return
	}

	// refund_order_id 复用同一单号：重试不会变成两笔退款。
	refundOrderID := "RF" + row.OutTradeNo
	if err := h.payClient().Refund(ctx, pay.RefundInput{
		OpenID:        row.OpenID,
		OutTradeNo:    row.OutTradeNo,
		RefundOrderID: refundOrderID,
		LeftFeeCents:  q.LeftCents,
		RefundCents:   q.LeftCents,
		Reason:        refundReasonOther,
		From:          1, // 人工客服
		BizMeta:       truncate(req.Reason, 120),
	}); err != nil {
		h.audit("admin", h.adminFromCtx(c), "order.refund.failed", row.OutTradeNo,
			gin.H{"error": err.Error()}, c.ClientIP())
		fail(c, &apiError{http.StatusBadGateway, codePayUnavailable, "微信退款受理失败：" + err.Error()})
		return
	}

	refunded, err := h.st.RefundOrder(row.OutTradeNo, q.WxOrderID, q.LeftCents, store.Now())
	if err != nil {
		// 渠道已受理但本地落库失败：绝不能静默，运营需要人工补记。
		log.Printf("admin refund accepted but local update failed: %s: %v", row.OutTradeNo, err)
		h.audit("admin", h.adminFromCtx(c), "order.refund.local_failed", row.OutTradeNo,
			gin.H{"refund_order_id": refundOrderID, "error": err.Error()}, c.ClientIP())
		fail(c, err)
		return
	}
	h.audit("admin", h.adminFromCtx(c), "order.refunded", row.OutTradeNo,
		gin.H{"refund_fee": q.LeftCents, "refund_order_id": refundOrderID, "reason": req.Reason}, c.ClientIP())
	h.notifySubscriptionChanged(refunded.FamilyID, "", "")
	ok(c, gin.H{"order": refunded, "refund_fee_cents": q.LeftCents,
		"message": "退款已受理，权益已回撤"})
}

// adminOrderRow 读单条订单并补齐家庭/家长名，供详情、查单、退款共用。
func (h *Handler) adminOrderRow(outTradeNo string) (*store.AdminOrderRow, error) {
	no := strings.TrimSpace(outTradeNo)
	if no == "" {
		return nil, badRequest("order no required")
	}
	row, err := h.st.AdminOrderByOutTradeNo(no)
	if err == store.ErrNotFound {
		return nil, notFound("订单不存在")
	}
	if err != nil {
		return nil, err
	}
	return row, nil
}

// adminDayZone 只用于把后台传的日期串解析成上海时区的零点。
var adminDayZone = time.FixedZone("CST", 8*3600)

// parseDayRange 解析 YYYY-MM-DD 形式的日期区间，按上海时区的自然日切分。
// to 取次日零点，配合 SQL 的半开区间，保证「当天」包含整天。
func parseDayRange(fromRaw, toRaw string) (time.Time, time.Time, error) {
	var from, to time.Time
	if s := strings.TrimSpace(fromRaw); s != "" {
		t, err := time.ParseInLocation("2006-01-02", s, adminDayZone)
		if err != nil {
			return from, to, badRequest("from must be YYYY-MM-DD")
		}
		from = t
	}
	if s := strings.TrimSpace(toRaw); s != "" {
		t, err := time.ParseInLocation("2006-01-02", s, adminDayZone)
		if err != nil {
			return from, to, badRequest("to must be YYYY-MM-DD")
		}
		to = t.AddDate(0, 0, 1)
	}
	return from, to, nil
}
