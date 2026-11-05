package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// 订单状态。支付渠道是微信虚拟支付「道具直购」：一次购买一段时长，
// 不做自动扣费，因此 pending 之外的状态都必须由服务端显式推进。
const (
	OrderPending   = "pending"   // 已下单，等待支付
	OrderDelivered = "delivered" // 支付成功且已发货（权益生效）
	OrderClosed    = "closed"    // 超时未支付，主动关闭
	OrderFailed    = "failed"    // 渠道明确失败
	OrderRefunded  = "refunded"  // 已退款（权益已回收）
)

// ErrAmountMismatch 表示推送/查单返回的实付金额与订单金额不符。
// 这可能是运营改价未同步，也可能是伪造推送；无论哪种都不能发货。
var ErrAmountMismatch = errors.New("order amount mismatch")

// ErrOrderNotDeliverable 订单状态不允许发货（例如已退款）。
var ErrOrderNotDeliverable = errors.New("order not deliverable in current status")

type Order struct {
	ID             string `json:"id"`
	FamilyID       string `json:"family_id"`
	UserID         string `json:"user_id"`
	OpenID         string `json:"-"`
	OutTradeNo     string `json:"out_trade_no"`
	Plan           string `json:"plan"`
	ProductID      string `json:"product_id"`
	AmountCents    int    `json:"amount_cents"`
	Currency       string `json:"currency"`
	Quantity       int    `json:"quantity"`
	Status         string `json:"status"`
	Channel        string `json:"channel"`
	Env            int    `json:"env"`
	WxOrderID      string `json:"wx_order_id,omitempty"`
	TransactionID  string `json:"-"`
	PaidAt         string `json:"paid_at,omitempty"`
	DeliveredAt    string `json:"delivered_at,omitempty"`
	RefundedAt     string `json:"refunded_at,omitempty"`
	RefundFeeCents int    `json:"refund_fee_cents,omitempty"`
	PeriodStart    string `json:"period_start,omitempty"`
	PeriodEnd      string `json:"period_end,omitempty"`
	FailReason     string `json:"-"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
}

const orderColumns = `id, family_id, user_id, openid, out_trade_no, plan, product_id,
	amount_cents, currency, quantity, status, channel, env, wx_order_id, transaction_id,
	paid_at, delivered_at, refunded_at, refund_fee_cents, period_start, period_end,
	fail_reason, created_at, updated_at`

// nsv 把可空文本读成空字符串：订单里「未支付」用空串表达，
// 比到处判 nil 更适合直接序列化给前端。
func nsv(v sql.NullString) string {
	if !v.Valid {
		return ""
	}
	return v.String
}

// ParseTimeOrZero 解析库里的时间串，解析失败按零值处理（视为未设置）。
func ParseTimeOrZero(v string) time.Time {
	if v == "" {
		return time.Time{}
	}
	t, err := ParseTS(v)
	if err != nil {
		return time.Time{}
	}
	return t
}

func scanOrder(row interface{ Scan(dest ...any) error }) (*Order, error) {
	var o Order
	var openid, wxOrder, txID, paidAt, deliveredAt, refundedAt, periodStart, periodEnd, failReason sql.NullString
	err := row.Scan(&o.ID, &o.FamilyID, &o.UserID, &openid, &o.OutTradeNo, &o.Plan, &o.ProductID,
		&o.AmountCents, &o.Currency, &o.Quantity, &o.Status, &o.Channel, &o.Env, &wxOrder, &txID,
		&paidAt, &deliveredAt, &refundedAt, &o.RefundFeeCents, &periodStart, &periodEnd,
		&failReason, &o.CreatedAt, &o.UpdatedAt)
	if err != nil {
		return nil, err
	}
	o.OpenID = nsv(openid)
	o.WxOrderID = nsv(wxOrder)
	o.TransactionID = nsv(txID)
	o.PaidAt = nsv(paidAt)
	o.DeliveredAt = nsv(deliveredAt)
	o.RefundedAt = nsv(refundedAt)
	o.PeriodStart = nsv(periodStart)
	o.PeriodEnd = nsv(periodEnd)
	o.FailReason = nsv(failReason)
	return &o, nil
}

// PlanDuration 返回套餐时长；未知套餐返回 0，调用方必须先行校验。
func PlanDuration(plan string) time.Duration {
	switch plan {
	case "monthly":
		return 30 * 24 * time.Hour
	case "yearly":
		return 365 * 24 * time.Hour
	}
	return 0
}

func (s *Store) CreateOrder(o *Order) error {
	if o.ID == "" || o.OutTradeNo == "" || o.Plan == "" {
		return fmt.Errorf("create order: missing required field")
	}
	if o.Currency == "" {
		o.Currency = "CNY"
	}
	if o.Quantity <= 0 {
		o.Quantity = 1
	}
	if o.Status == "" {
		o.Status = OrderPending
	}
	if o.Channel == "" {
		o.Channel = "wechat_virtual"
	}
	now := TS(Now())
	if o.CreatedAt == "" {
		o.CreatedAt = now
	}
	o.UpdatedAt = now
	_, err := s.DB.Exec(`INSERT INTO orders (`+orderColumns+`)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		o.ID, o.FamilyID, o.UserID, o.OpenID, o.OutTradeNo, o.Plan, o.ProductID,
		o.AmountCents, o.Currency, o.Quantity, o.Status, o.Channel, o.Env,
		o.WxOrderID, o.TransactionID,
		o.PaidAt, o.DeliveredAt, o.RefundedAt,
		o.RefundFeeCents, o.PeriodStart, o.PeriodEnd,
		o.FailReason, o.CreatedAt, o.UpdatedAt)
	return err
}

func (s *Store) OrderByOutTradeNo(outTradeNo string) (*Order, error) {
	return scanOrder(s.DB.QueryRow(`SELECT `+orderColumns+` FROM orders WHERE out_trade_no = ?`, outTradeNo))
}

func (s *Store) OrderByID(id string) (*Order, error) {
	return scanOrder(s.DB.QueryRow(`SELECT `+orderColumns+` FROM orders WHERE id = ?`, id))
}

// OrdersByFamily 返回家庭的订单流水，最新在前。
func (s *Store) OrdersByFamily(familyID string, limit int) ([]Order, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.DB.Query(`SELECT `+orderColumns+` FROM orders WHERE family_id = ?
		ORDER BY created_at DESC LIMIT ?`, familyID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Order{}
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *o)
	}
	return out, rows.Err()
}

// PendingOrders 供兜底查单使用：发货推送可能丢失（用户杀进程、网络抖动），
// 超过 createdBefore 仍未发货的订单要主动去微信查一次。
func (s *Store) PendingOrders(createdBefore time.Time, limit int) ([]Order, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := s.DB.Query(`SELECT `+orderColumns+` FROM orders
		WHERE status = ? AND created_at <= ? ORDER BY created_at LIMIT ?`,
		OrderPending, TS(createdBefore), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Order{}
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *o)
	}
	return out, rows.Err()
}

// CountPendingOrders 用于限制单家庭未支付订单堆积（防刷单）。
func (s *Store) CountPendingOrders(familyID string) (int, error) {
	var n int
	err := s.DB.QueryRow(`SELECT count(*) FROM orders WHERE family_id = ? AND status = ?`,
		familyID, OrderPending).Scan(&n)
	return n, err
}

func (s *Store) FailOrder(outTradeNo, reason string) error {
	_, err := s.DB.Exec(`UPDATE orders SET status = ?, fail_reason = ?, updated_at = ?
		WHERE out_trade_no = ? AND status = ?`,
		OrderFailed, reason, TS(Now()), outTradeNo, OrderPending)
	return err
}

// CloseStaleOrders 关闭超时未支付的订单，避免 pending 永远堆积。
func (s *Store) CloseStaleOrders(createdBefore time.Time) (int64, error) {
	res, err := s.DB.Exec(`UPDATE orders SET status = ?, fail_reason = ?, updated_at = ?
		WHERE status = ? AND created_at <= ?`,
		OrderClosed, "order expired without payment", TS(Now()), OrderPending, TS(createdBefore))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// DeliverInput 是发货所需的渠道回执。金额与微信单号都来自推送或查单结果，
// 不信任客户端。
type DeliverInput struct {
	OutTradeNo    string
	WxOrderID     string
	TransactionID string
	PaidAt        time.Time
	ActualCents   int
}

// DeliverOrder 完成「支付成功 → 开通会员」的落库，幂等且原子：
//   - 同一 wx_order_id 重复推送只生效一次（微信最多重试 15 次）；
//   - 实付金额与下单金额不一致直接拒绝，绝不发货；
//   - 已有未过期订阅时在到期时间上叠加，续费不吃亏。
//
// 返回发货后的订单与新的到期时间。已发货的重复调用返回原订单，不叠加时长。
func (s *Store) DeliverOrder(in DeliverInput) (*Order, error) {
	if in.OutTradeNo == "" {
		return nil, fmt.Errorf("deliver: out_trade_no required")
	}
	tx, err := s.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	o, err := scanOrder(tx.QueryRow(`SELECT `+orderColumns+` FROM orders WHERE out_trade_no = ?`, in.OutTradeNo))
	if err != nil {
		return nil, err
	}

	// 幂等：同一笔已发货订单再推一次，直接返回，不改到期时间。
	if o.Status == OrderDelivered {
		if in.WxOrderID != "" && o.WxOrderID != "" && o.WxOrderID != in.WxOrderID {
			return nil, fmt.Errorf("order %s already delivered with different wx_order_id", o.OutTradeNo)
		}
		if err := tx.Commit(); err != nil {
			return nil, err
		}
		return o, nil
	}
	if o.Status == OrderRefunded {
		return nil, ErrOrderNotDeliverable
	}
	// 金额校验：订单金额是服务端定价，渠道实付必须完全一致。
	if in.ActualCents > 0 && in.ActualCents != o.AmountCents {
		_, _ = tx.Exec(`UPDATE orders SET fail_reason = ?, updated_at = ? WHERE out_trade_no = ?`,
			fmt.Sprintf("amount mismatch: paid %d, expected %d", in.ActualCents, o.AmountCents),
			TS(Now()), o.OutTradeNo)
		_ = tx.Commit()
		return nil, ErrAmountMismatch
	}

	now := Now()
	periodStart := now
	// 续费叠加：在原到期日之后继续延长，而不是从今天重新算。
	var existingExpiry, existingStart, existingPlan sql.NullString
	_ = tx.QueryRow(`SELECT plan_expires_at, plan_started_at, plan FROM family_settings WHERE family_id = ?`,
		o.FamilyID).Scan(&existingExpiry, &existingStart, &existingPlan)
	if exp := ParseTimeOrZero(nsv(existingExpiry)); !exp.IsZero() && exp.After(now) {
		periodStart = exp
	} else if start := ParseTimeOrZero(nsv(existingStart)); !start.IsZero() {
		// 未过期但 started_at 有值且没有到期时间（运营手工开通），保留原始开通时间。
		periodStart = start
		if periodStart.After(now) {
			periodStart = now
		}
	}
	duration := PlanDuration(o.Plan)
	if duration <= 0 {
		return nil, fmt.Errorf("deliver: unknown plan %q", o.Plan)
	}
	periodEnd := periodStart.Add(duration)

	paidAt := in.PaidAt
	if paidAt.IsZero() {
		paidAt = now
	}
	res, err := tx.Exec(`UPDATE orders SET status = ?, wx_order_id = ?, transaction_id = ?,
		paid_at = ?, delivered_at = ?, period_start = ?, period_end = ?, fail_reason = '', updated_at = ?
		WHERE out_trade_no = ? AND status IN (?, ?, ?)`,
		OrderDelivered, in.WxOrderID, in.TransactionID,
		TS(paidAt), TS(now), TS(periodStart), TS(periodEnd), TS(now),
		o.OutTradeNo, OrderPending, OrderClosed, OrderFailed)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		// 并发回调已经把订单推进到别的状态：回滚后按最新状态返回。
		_ = tx.Rollback()
		return s.OrderByOutTradeNo(in.OutTradeNo)
	}

	startedAt := periodStart
	if existingStart.Valid && existingStart.String != "" {
		if prev := ParseTimeOrZero(existingStart.String); !prev.IsZero() && prev.Before(startedAt) {
			startedAt = prev
		}
	}
	if _, err := tx.Exec(`INSERT INTO family_settings
		(family_id, pin_hash, plan, plan_started_at, plan_expires_at, plan_source, updated_at)
		VALUES (?, '', ?, ?, ?, 'wechat', ?)
		ON CONFLICT(family_id) DO UPDATE SET
			plan = excluded.plan,
			plan_started_at = excluded.plan_started_at,
			plan_expires_at = excluded.plan_expires_at,
			plan_source = 'wechat',
			updated_at = excluded.updated_at`,
		o.FamilyID, o.Plan, TS(startedAt), TS(periodEnd), TS(now)); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	o.Status = OrderDelivered
	o.WxOrderID = in.WxOrderID
	o.PaidAt = TS(paidAt)
	o.DeliveredAt = TS(now)
	o.PeriodStart = TS(periodStart)
	o.PeriodEnd = TS(periodEnd)
	return o, nil
}

// RefundOrder 记录退款结果并回撤权益。
// 只回撤「这笔订单仍然是当前生效订阅」的情况，避免退旧订单把新买的时长一起砍掉。
func (s *Store) RefundOrder(outTradeNo, wxOrderID string, feeCents int, at time.Time) (*Order, error) {
	tx, err := s.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	o, err := scanOrder(tx.QueryRow(`SELECT `+orderColumns+` FROM orders WHERE out_trade_no = ?`, outTradeNo))
	if err != nil {
		return nil, err
	}
	if o.Status == OrderRefunded {
		if err := tx.Commit(); err != nil {
			return nil, err
		}
		return o, nil
	}
	if at.IsZero() {
		at = Now()
	}
	res, err := tx.Exec(`UPDATE orders SET status = ?, refunded_at = ?, refund_fee_cents = ?,
		wx_order_id = CASE WHEN ? <> '' THEN ? ELSE wx_order_id END, updated_at = ?
		WHERE out_trade_no = ? AND status = ?`,
		OrderRefunded, TS(at), feeCents, wxOrderID, wxOrderID, TS(at), outTradeNo, OrderDelivered)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		_ = tx.Rollback()
		return s.OrderByOutTradeNo(outTradeNo)
	}

	// 权益回撤：把到期时间退回到这笔订单的起算点（等于撤销它带来的时长）。
	var expiry sql.NullString
	_ = tx.QueryRow(`SELECT plan_expires_at FROM family_settings WHERE family_id = ?`, o.FamilyID).Scan(&expiry)
	newExpiry := ParseTimeOrZero(o.PeriodStart)
	plan := o.Plan
	if current := ParseTimeOrZero(nsv(expiry)); !current.IsZero() && !current.Equal(ParseTimeOrZero(o.PeriodEnd)) {
		// 当前到期时间已被后续订单改写：只标记退款，不动权益。
		newExpiry = current
		plan = ""
	}
	if plan != "" {
		_, err = tx.Exec(`UPDATE family_settings SET plan_expires_at = ?, updated_at = ?,
			plan = CASE WHEN ? <= ? THEN 'free' ELSE plan END
			WHERE family_id = ?`, TS(newExpiry), TS(at), TS(newExpiry), TS(at), o.FamilyID)
		if err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	o.Status = OrderRefunded
	o.RefundedAt = TS(at)
	o.RefundFeeCents = feeCents
	return o, nil
}

// SubscriptionState 是「当前生效订阅」的读取视图。到期判断放在读取侧，
// 不依赖定时任务改库：即使服务停了一周，重启后过期状态依然正确。
type SubscriptionState struct {
	FamilyID  string `json:"family_id"`
	Plan      string `json:"plan"`
	StartedAt string `json:"started_at"`
	ExpiresAt string `json:"expires_at"`
	Source    string `json:"source"`
}

func (s *Store) SubscriptionState(familyID string) (*SubscriptionState, error) {
	st := &SubscriptionState{FamilyID: familyID, Plan: "free"}
	var started, expires, source sql.NullString
	err := s.DB.QueryRow(`SELECT plan, plan_started_at, plan_expires_at, plan_source
		FROM family_settings WHERE family_id = ?`, familyID).
		Scan(&st.Plan, &started, &expires, &source)
	if err == sql.ErrNoRows {
		return st, nil
	}
	if err != nil {
		return nil, err
	}
	if st.Plan == "" {
		st.Plan = "free"
	}
	st.StartedAt = nsv(started)
	st.ExpiresAt = nsv(expires)
	st.Source = nsv(source)
	return st, nil
}

// ActiveSubscription 返回是否处于付费有效期内，以及剩余天数。
func (s *Store) ActiveSubscription(familyID string, now time.Time) (bool, *SubscriptionState, int) {
	st, err := s.SubscriptionState(familyID)
	if err != nil || st == nil {
		return false, st, 0
	}
	if st.Plan == "free" || st.Plan == "" {
		return false, st, 0
	}
	exp := ParseTimeOrZero(st.ExpiresAt)
	if exp.IsZero() {
		// 没有到期时间：运营手工长期开通，视为有效。
		return true, st, 0
	}
	if !exp.After(now) {
		return false, st, 0
	}
	days := int(exp.Sub(now).Hours()/24) + 1
	return true, st, days
}

// SetPlanWithExpiry 供运营后台写入手工开通/延长（不改订单流水）。
func (s *Store) SetPlanWithExpiry(familyID, plan string, startedAt, expiresAt, source string) error {
	_, err := s.DB.Exec(`INSERT INTO family_settings
		(family_id, pin_hash, plan, plan_started_at, plan_expires_at, plan_source, updated_at)
		VALUES (?, '', ?, ?, ?, ?, ?)
		ON CONFLICT(family_id) DO UPDATE SET
			plan = excluded.plan,
			plan_started_at = excluded.plan_started_at,
			plan_expires_at = excluded.plan_expires_at,
			plan_source = excluded.plan_source,
			updated_at = excluded.updated_at`,
		familyID, plan, startedAt, expiresAt, source, TS(Now()))
	return err
}
