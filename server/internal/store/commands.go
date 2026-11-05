package store

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

const commandColumns = `id, device_id, type, payload_json, status, created_by, created_at, delivered_at, acked_at, expires_at`

// commandSelectColumns 在基础列之外带回执与幂等键，供家长端展示失败原因。
const commandSelectColumns = commandColumns + `, result_json, client_request_id`

func scanCommand(row interface{ Scan(dest ...any) error }) (*Command, error) {
	var c Command
	var delivered, acked, result, requestID sql.NullString
	if err := row.Scan(&c.ID, &c.DeviceID, &c.Type, &c.PayloadJSON, &c.Status, &c.CreatedBy,
		&c.CreatedAt, &delivered, &acked, &c.ExpiresAt, &result, &requestID); err != nil {
		return nil, err
	}
	c.DeliveredAt = ns(delivered)
	c.AckedAt = ns(acked)
	c.ResultJSON = result.String
	c.ClientRequestID = requestID.String
	return &c, nil
}

// CreateCommand 幂等创建：同一个 (device_id, client_request_id) 只落一条指令。
// 返回 duplicate=true 时调用方不应再向设备推送或广播，避免家长端重试造成重复执行。
func (s *Store) CreateCommand(deviceID, typ, payloadJSON, createdBy, clientRequestID string, ttl time.Duration) (*Command, bool, error) {
	now := Now()
	c := &Command{
		ID:              uuid.NewString(),
		DeviceID:        deviceID,
		Type:            typ,
		PayloadJSON:     payloadJSON,
		Status:          "pending",
		CreatedBy:       createdBy,
		CreatedAt:       TS(now),
		ExpiresAt:       TS(now.Add(ttl)),
		ClientRequestID: clientRequestID,
	}
	res, err := s.DB.Exec(`INSERT OR IGNORE INTO commands
		(`+commandColumns+`, result_json, client_request_id) VALUES (?,?,?,?,?,?,?,NULL,NULL,?,NULL,?)`,
		c.ID, c.DeviceID, c.Type, c.PayloadJSON, c.Status, c.CreatedBy, c.CreatedAt, c.ExpiresAt, c.ClientRequestID)
	if err != nil {
		return nil, false, err
	}
	if n, _ := res.RowsAffected(); n == 0 && clientRequestID != "" {
		existing, err := s.FindCommandByClientRequest(deviceID, clientRequestID)
		if err == nil {
			return existing, true, nil
		}
		return nil, false, err
	}
	return c, false, nil
}

func (s *Store) FindCommandByClientRequest(deviceID, clientRequestID string) (*Command, error) {
	row := s.DB.QueryRow(`SELECT `+commandSelectColumns+` FROM commands
		WHERE device_id = ? AND client_request_id = ? ORDER BY created_at DESC LIMIT 1`, deviceID, clientRequestID)
	return scanCommand(row)
}

func (s *Store) Command(id string) (*Command, error) {
	row := s.DB.QueryRow(`SELECT `+commandSelectColumns+` FROM commands WHERE id = ?`, id)
	return scanCommand(row)
}

func (s *Store) MarkCommandDelivered(id string) {
	_, _ = s.DB.Exec(`UPDATE commands SET status = 'delivered', delivered_at = ? WHERE id = ? AND status = 'pending'`, TS(Now()), id)
}

func (s *Store) AckCommand(id, resultJSON string) error {
	// 回执单独存 result_json，绝不覆盖指令原始 payload；只允许未终结的指令被 ack。
	_, err := s.DB.Exec(`UPDATE commands SET status = 'acked', acked_at = ?, result_json = ?
		WHERE id = ? AND status IN ('pending', 'delivered')`,
		TS(Now()), resultJSON, id)
	return err
}

// FailCommand 用于设备明确回执「不支持 / 执行失败」，家长端据此显示失败而非假成功。
func (s *Store) FailCommand(id, resultJSON string) error {
	_, err := s.DB.Exec(`UPDATE commands SET status = 'failed', acked_at = ?, result_json = ?
		WHERE id = ? AND status IN ('pending', 'delivered')`,
		TS(Now()), resultJSON, id)
	return err
}

func (s *Store) PendingCommands(deviceID string, now time.Time) ([]Command, error) {
	rows, err := s.DB.Query(`SELECT `+commandSelectColumns+` FROM commands WHERE device_id = ? AND status = 'pending' AND expires_at > ? ORDER BY created_at`,
		deviceID, TS(now))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Command
	for rows.Next() {
		c, err := scanCommand(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *c)
	}
	return out, rows.Err()
}

func (s *Store) ExpireCommands(now time.Time) (int64, error) {
	// delivered 也必须过期：设备收到了但一直不回执（掉线、断电）时，
	// 家长端会永远显示「已送达」，指令实际上永远不会执行。
	res, err := s.DB.Exec(`UPDATE commands SET status = 'expired'
		WHERE status IN ('pending', 'delivered') AND expires_at <= ?`, TS(now))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
