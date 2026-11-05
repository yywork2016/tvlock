package store

import (
	"database/sql"
	"strings"
	"time"
)

// AdminOrderRow 是后台列表里的一行：订单本体 + 家庭/家长名。
// 订单本身不含昵称，运营排查时最需要的恰恰是「这是谁买的」，
// 所以在 store 层一次 join 出来，避免前端为每行再发一次请求。
type AdminOrderRow struct {
	Order
	FamilyName string `json:"family_name"`
	ParentName string `json:"parent_name"`
	// Reason 是最近一次失败/金额不符的原因，后台要能看到为什么没发货。
	Reason string `json:"fail_reason,omitempty"`
}

// AdminOrderFilter 是后台订单列表的筛选条件。
// 时间区间用半开区间 [From, To)，避免同一天的两端重复计入。
type AdminOrderFilter struct {
	Status   string
	Plan     string
	FamilyID string
	Keyword  string
	From     time.Time
	To       time.Time
	Limit    int
	Offset   int
}

// buildAdminOrderWhere 把筛选条件翻译成 SQL 片段，返回 where 与参数。
// 关键字同时命中单号、微信单号、openid、家庭名与家长昵称：
// 客服拿到的往往只有其中任意一项。
func buildAdminOrderWhere(f AdminOrderFilter) (string, []any) {
	where := "1=1"
	var args []any
	if s := strings.TrimSpace(f.Status); s != "" && s != "all" {
		where += " AND o.status = ?"
		args = append(args, s)
	}
	if p := strings.TrimSpace(f.Plan); p != "" && p != "all" {
		where += " AND o.plan = ?"
		args = append(args, p)
	}
	if fid := strings.TrimSpace(f.FamilyID); fid != "" {
		where += " AND o.family_id = ?"
		args = append(args, fid)
	}
	if kw := strings.TrimSpace(f.Keyword); kw != "" {
		like := "%" + kw + "%"
		where += ` AND (o.out_trade_no LIKE ? OR o.wx_order_id LIKE ? OR o.openid LIKE ?
			OR o.family_id LIKE ? OR f.name LIKE ? OR u.nickname LIKE ?)`
		args = append(args, like, like, like, like, like, like)
	}
	if !f.From.IsZero() {
		where += " AND o.created_at >= ?"
		args = append(args, TS(f.From))
	}
	if !f.To.IsZero() {
		where += " AND o.created_at < ?"
		args = append(args, TS(f.To))
	}
	return where, args
}

const adminOrderFrom = ` FROM orders o
	LEFT JOIN families f ON f.id = o.family_id
	LEFT JOIN users u ON u.id = o.user_id `

// adminOrderColumns 与 orderColumns 同序，只是带上 o. 前缀供 join 查询使用。
const adminOrderColumns = `o.id, o.family_id, o.user_id, o.openid, o.out_trade_no, o.plan, o.product_id,
	o.amount_cents, o.currency, o.quantity, o.status, o.channel, o.env, o.wx_order_id, o.transaction_id,
	o.paid_at, o.delivered_at, o.refunded_at, o.refund_fee_cents, o.period_start, o.period_end,
	o.fail_reason, o.created_at, o.updated_at`

// ListAdminOrders 返回订单流水，最新在前。
func (s *Store) ListAdminOrders(f AdminOrderFilter) ([]AdminOrderRow, int, error) {
	if f.Limit <= 0 || f.Limit > 200 {
		f.Limit = 20
	}
	where, args := buildAdminOrderWhere(f)

	var total int
	if err := s.DB.QueryRow(`SELECT COUNT(1)`+adminOrderFrom+`WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := `SELECT ` + adminOrderColumns + `, COALESCE(f.name,''), COALESCE(u.nickname,'')` +
		adminOrderFrom + `WHERE ` + where + ` ORDER BY o.created_at DESC LIMIT ? OFFSET ?`
	args = append(args, f.Limit, f.Offset)

	rows, err := s.DB.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := []AdminOrderRow{}
	for rows.Next() {
		var o Order
		var familyName, parentName sql.NullString
		if err := scanOrderExtra(rows, &o, &familyName, &parentName); err != nil {
			return nil, 0, err
		}
		out = append(out, AdminOrderRow{
			Order:      o,
			FamilyName: familyName.String,
			ParentName: parentName.String,
			Reason:     o.FailReason,
		})
	}
	return out, total, rows.Err()
}

// AdminOrderByOutTradeNo 按单号精确取一条，附带家庭名与家长昵称。
// 后台的详情/查单/退款都从单号进入，必须精确匹配而不是模糊搜索。
func (s *Store) AdminOrderByOutTradeNo(no string) (*AdminOrderRow, error) {
	row := s.DB.QueryRow(`SELECT `+adminOrderColumns+`, COALESCE(f.name,''), COALESCE(u.nickname,'')`+
		adminOrderFrom+`WHERE o.out_trade_no = ?`, no)
	var o Order
	var familyName, parentName sql.NullString
	if err := scanOrderExtra(row, &o, &familyName, &parentName); err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &AdminOrderRow{
		Order:      o,
		FamilyName: familyName.String,
		ParentName: parentName.String,
		Reason:     o.FailReason,
	}, nil
}

// scanOrderExtra 在 scanOrder 的基础上多读两列。
// 单独写一份是为了不让 scanOrder 的调用点全都要改签名。
func scanOrderExtra(row interface{ Scan(dest ...any) error }, o *Order, familyName, parentName *sql.NullString) error {
	var openid, wxOrder, txID, paidAt, deliveredAt, refundedAt, periodStart, periodEnd, failReason sql.NullString
	if err := row.Scan(&o.ID, &o.FamilyID, &o.UserID, &openid, &o.OutTradeNo, &o.Plan, &o.ProductID,
		&o.AmountCents, &o.Currency, &o.Quantity, &o.Status, &o.Channel, &o.Env, &wxOrder, &txID,
		&paidAt, &deliveredAt, &refundedAt, &o.RefundFeeCents, &periodStart, &periodEnd,
		&failReason, &o.CreatedAt, &o.UpdatedAt, familyName, parentName); err != nil {
		return err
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
	return nil
}

// OrderOverview 是后台顶部的支付概览。金额一律用「分」传输，
// 展示层再格式化，避免浮点在聚合里引入误差。
type OrderOverview struct {
	TodayCreated       int `json:"today_created"`
	TodayDelivered     int `json:"today_delivered"`
	TodayGrossCents    int `json:"today_gross_cents"`
	TodayRefundedCents int `json:"today_refunded_cents"`
	Pending            int `json:"pending"`
	PendingStale       int `json:"pending_stale"`
	DeliveredTotal     int `json:"delivered_total"`
	RefundedTotal      int `json:"refunded_total"`
}

// OrderOverview 统计口径统一按上海时区的自然日；
// 订单创建时间与支付时间可能跨日（23:59 下单 00:01 付款），两者分别按自己的日期计。
func (s *Store) OrderOverview(now time.Time) (*OrderOverview, error) {
	st := &OrderOverview{}
	dayStart := TS(ShanghaiDayStart(now))

	if err := s.DB.QueryRow(`SELECT COUNT(1) FROM orders WHERE created_at >= ?`, dayStart).
		Scan(&st.TodayCreated); err != nil {
		return nil, err
	}
	if err := s.DB.QueryRow(`SELECT COUNT(1), COALESCE(SUM(amount_cents),0) FROM orders
		WHERE status = ? AND delivered_at >= ?`, OrderDelivered, dayStart).
		Scan(&st.TodayDelivered, &st.TodayGrossCents); err != nil {
		return nil, err
	}
	if err := s.DB.QueryRow(`SELECT COALESCE(SUM(refund_fee_cents),0) FROM orders
		WHERE status = ? AND refunded_at >= ?`, OrderRefunded, dayStart).
		Scan(&st.TodayRefundedCents); err != nil {
		return nil, err
	}
	if err := s.DB.QueryRow(`SELECT COUNT(1) FROM orders WHERE status = ?`, OrderPending).
		Scan(&st.Pending); err != nil {
		return nil, err
	}
	// 超过 5 分钟还没付的 pending：要么用户放弃了，要么推送丢了，需要人工看一眼。
	if err := s.DB.QueryRow(`SELECT COUNT(1) FROM orders WHERE status = ? AND created_at <= ?`,
		OrderPending, TS(now.Add(-5*time.Minute))).Scan(&st.PendingStale); err != nil {
		return nil, err
	}
	if err := s.DB.QueryRow(`SELECT COUNT(1) FROM orders WHERE status = ?`, OrderDelivered).
		Scan(&st.DeliveredTotal); err != nil {
		return nil, err
	}
	if err := s.DB.QueryRow(`SELECT COUNT(1) FROM orders WHERE status = ?`, OrderRefunded).
		Scan(&st.RefundedTotal); err != nil {
		return nil, err
	}
	return st, nil
}

// FamilySubscription 是后台订单详情里展示的家庭当前权益。
func (s *Store) FamilySubscription(familyID string) (*SubscriptionState, int, error) {
	state, err := s.SubscriptionState(familyID)
	if err != nil {
		return nil, 0, err
	}
	_, _, days := s.ActiveSubscription(familyID, Now())
	return state, days, nil
}
