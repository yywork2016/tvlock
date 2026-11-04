package store

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

func scanCommand(row interface{ Scan(dest ...any) error }) (*Command, error) {
	var c Command
	var delivered, acked sql.NullString
	if err := row.Scan(&c.ID, &c.DeviceID, &c.Type, &c.PayloadJSON, &c.Status, &c.CreatedBy,
		&c.CreatedAt, &delivered, &acked, &c.ExpiresAt); err != nil {
		return nil, err
	}
	c.DeliveredAt = ns(delivered)
	c.AckedAt = ns(acked)
	return &c, nil
}

const commandColumns = `id, device_id, type, payload_json, status, created_by, created_at, delivered_at, acked_at, expires_at`

func (s *Store) CreateCommand(deviceID, typ, payloadJSON, createdBy string, ttl time.Duration) (*Command, error) {
	now := Now()
	c := &Command{
		ID:          uuid.NewString(),
		DeviceID:    deviceID,
		Type:        typ,
		PayloadJSON: payloadJSON,
		Status:      "pending",
		CreatedBy:   createdBy,
		CreatedAt:   TS(now),
		ExpiresAt:   TS(now.Add(ttl)),
	}
	_, err := s.DB.Exec(`INSERT INTO commands (`+commandColumns+`) VALUES (?,?,?,?,?,?,?,NULL,NULL,?)`,
		c.ID, c.DeviceID, c.Type, c.PayloadJSON, c.Status, c.CreatedBy, c.CreatedAt, c.ExpiresAt)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Store) Command(id string) (*Command, error) {
	row := s.DB.QueryRow(`SELECT `+commandColumns+` FROM commands WHERE id = ?`, id)
	return scanCommand(row)
}

func (s *Store) MarkCommandDelivered(id string) {
	_, _ = s.DB.Exec(`UPDATE commands SET status = 'delivered', delivered_at = ? WHERE id = ? AND status = 'pending'`, TS(Now()), id)
}

func (s *Store) AckCommand(id, resultJSON string) error {
	_, err := s.DB.Exec(`UPDATE commands SET status = 'acked', acked_at = ?, payload_json = ? WHERE id = ?`,
		TS(Now()), resultJSON, id)
	return err
}

func (s *Store) PendingCommands(deviceID string, now time.Time) ([]Command, error) {
	rows, err := s.DB.Query(`SELECT `+commandColumns+` FROM commands WHERE device_id = ? AND status = 'pending' AND expires_at > ? ORDER BY created_at`,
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
	res, err := s.DB.Exec(`UPDATE commands SET status = 'expired' WHERE status = 'pending' AND expires_at <= ?`, TS(now))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
