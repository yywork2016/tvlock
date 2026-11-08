package store

import (
	"database/sql"
	"strings"

	"github.com/google/uuid"
)

// AdminStats 是运营总览的聚合数据，全部来自真实落库记录。
type AdminStats struct {
	Date             string `json:"date"`
	Users            int    `json:"users"`
	Families         int    `json:"families"`
	Children         int    `json:"children"`
	Devices          int    `json:"devices"`
	BoundDevices     int    `json:"bound_devices"`
	TodayWatchedSec  int    `json:"today_watched_seconds"`
	TodayUnlockCount int    `json:"today_unlock_count"`
	TodayAttempts    int    `json:"today_attempts"`
	TodayCorrect     int    `json:"today_correct"`
	WrongPending     int    `json:"wrong_pending"`
	PendingCommands  int    `json:"pending_commands"`
}

func (s *Store) AdminStats() (*AdminStats, error) {
	st := &AdminStats{Date: DayKey(Now())}
	counts := []struct {
		query string
		args  []any
		dest  *int
	}{
		{`SELECT COUNT(1) FROM users`, nil, &st.Users},
		{`SELECT COUNT(1) FROM families`, nil, &st.Families},
		{`SELECT COUNT(1) FROM children`, nil, &st.Children},
		{`SELECT COUNT(1) FROM devices`, nil, &st.Devices},
		{`SELECT COUNT(1) FROM devices WHERE status = 'bound'`, nil, &st.BoundDevices},
		{`SELECT COUNT(1) FROM wrong_questions WHERE status = 'pending'`, nil, &st.WrongPending},
		{`SELECT COUNT(1) FROM commands WHERE status = 'pending' AND expires_at > ?`, []any{TS(Now())}, &st.PendingCommands},
	}
	for _, c := range counts {
		if err := s.DB.QueryRow(c.query, c.args...).Scan(c.dest); err != nil {
			return nil, err
		}
	}

	if err := s.DB.QueryRow(`SELECT COALESCE(SUM(watched_seconds),0), COALESCE(SUM(unlock_count),0)
		FROM daily_usage WHERE usage_date = ?`, st.Date).
		Scan(&st.TodayWatchedSec, &st.TodayUnlockCount); err != nil {
		return nil, err
	}

	dayStart := TS(ShanghaiDayStart(Now()))
	if err := s.DB.QueryRow(`SELECT COUNT(1), COALESCE(SUM(is_correct),0) FROM attempts WHERE answered_at >= ?`, dayStart).
		Scan(&st.TodayAttempts, &st.TodayCorrect); err != nil {
		return nil, err
	}
	return st, nil
}

type AdminUserRow struct {
	ID            string `json:"id"`
	WxOpenID      string `json:"wx_openid"`
	Nickname      string `json:"nickname"`
	Status        string `json:"status"`
	CreatedAt     string `json:"created_at"`
	FamilyID      string `json:"family_id"`
	FamilyName    string `json:"family_name"`
	ChildrenCount int    `json:"children_count"`
	DeviceCount   int    `json:"device_count"`
}

func (s *Store) ListUsers(keyword string, limit, offset int) ([]AdminUserRow, int, error) {
	where := "1=1"
	var args []any
	if kw := strings.TrimSpace(keyword); kw != "" {
		where += " AND (u.nickname LIKE ? OR u.wx_openid LIKE ?)"
		like := "%" + kw + "%"
		args = append(args, like, like)
	}

	var total int
	if err := s.DB.QueryRow(`SELECT COUNT(1) FROM users u WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := `SELECT u.id, COALESCE(u.wx_openid,''), COALESCE(u.nickname,''), u.status, u.created_at,
		COALESCE(f.id,''), COALESCE(f.name,''),
		(SELECT COUNT(1) FROM children c WHERE c.family_id = f.id),
		(SELECT COUNT(1) FROM devices d WHERE d.family_id = f.id)
		FROM users u LEFT JOIN families f ON f.owner_id = u.id
		WHERE ` + where + ` ORDER BY u.created_at DESC LIMIT ? OFFSET ?`
	args = append(args, limit, offset)
	rows, err := s.DB.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []AdminUserRow
	for rows.Next() {
		var u AdminUserRow
		if err := rows.Scan(&u.ID, &u.WxOpenID, &u.Nickname, &u.Status, &u.CreatedAt,
			&u.FamilyID, &u.FamilyName, &u.ChildrenCount, &u.DeviceCount); err != nil {
			return nil, 0, err
		}
		out = append(out, u)
	}
	return out, total, rows.Err()
}

type AdminFamilyRow struct {
	ID            string `json:"id"`
	OwnerID       string `json:"owner_id"`
	Name          string `json:"name"`
	CreatedAt     string `json:"created_at"`
	OwnerNickname string `json:"owner_nickname"`
	ChildrenCount int    `json:"children_count"`
	DeviceCount   int    `json:"device_count"`
}

func (s *Store) ListFamilies(keyword string, limit, offset int) ([]AdminFamilyRow, int, error) {
	where := "1=1"
	var args []any
	if kw := strings.TrimSpace(keyword); kw != "" {
		where += " AND (f.name LIKE ? OR u.nickname LIKE ?)"
		like := "%" + kw + "%"
		args = append(args, like, like)
	}

	var total int
	if err := s.DB.QueryRow(`SELECT COUNT(1) FROM families f LEFT JOIN users u ON u.id = f.owner_id WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := `SELECT f.id, f.owner_id, f.name, f.created_at, COALESCE(u.nickname,''),
		(SELECT COUNT(1) FROM children c WHERE c.family_id = f.id),
		(SELECT COUNT(1) FROM devices d WHERE d.family_id = f.id)
		FROM families f LEFT JOIN users u ON u.id = f.owner_id
		WHERE ` + where + ` ORDER BY f.created_at DESC LIMIT ? OFFSET ?`
	args = append(args, limit, offset)
	rows, err := s.DB.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []AdminFamilyRow
	for rows.Next() {
		var f AdminFamilyRow
		if err := rows.Scan(&f.ID, &f.OwnerID, &f.Name, &f.CreatedAt, &f.OwnerNickname,
			&f.ChildrenCount, &f.DeviceCount); err != nil {
			return nil, 0, err
		}
		out = append(out, f)
	}
	return out, total, rows.Err()
}

type AdminDeviceRow struct {
	Device
	FamilyName string `json:"family_name"`
}

func (s *Store) ListAdminDevices(keyword string, limit, offset int) ([]AdminDeviceRow, int, error) {
	where := "1=1"
	var args []any
	if kw := strings.TrimSpace(keyword); kw != "" {
		where += " AND (d.name LIKE ? OR d.client_id LIKE ? OR d.model LIKE ? OR f.name LIKE ?)"
		like := "%" + kw + "%"
		args = append(args, like, like, like, like)
	}

	var total int
	if err := s.DB.QueryRow(`SELECT COUNT(1) FROM devices d LEFT JOIN families f ON f.id = d.family_id WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := `SELECT d.id, d.family_id, d.client_id, d.default_child_id, d.name, d.model, d.brand,
		d.android_version, d.sdk_int, d.app_version, d.status, d.last_seen_at, d.capabilities_json, d.created_at,
		COALESCE(f.name,'')
		FROM devices d LEFT JOIN families f ON f.id = d.family_id
		WHERE ` + where + ` ORDER BY d.created_at DESC LIMIT ? OFFSET ?`
	args = append(args, limit, offset)
	rows, err := s.DB.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []AdminDeviceRow
	for rows.Next() {
		var d Device
		var familyID, defaultChild, name, model, brand, androidVersion, appVersion, lastSeen, caps, familyName sql.NullString
		var sdk sql.NullInt64
		if err := rows.Scan(&d.ID, &familyID, &d.ClientID, &defaultChild, &name, &model, &brand,
			&androidVersion, &sdk, &appVersion, &d.Status, &lastSeen, &caps, &d.CreatedAt, &familyName); err != nil {
			return nil, 0, err
		}
		d.FamilyID = ns(familyID)
		d.DefaultChildID = ns(defaultChild)
		d.Name = ns(name)
		d.Model = ns(model)
		d.Brand = ns(brand)
		d.AndroidVersion = ns(androidVersion)
		d.AppVersion = ns(appVersion)
		d.SDKInt = ni(sdk)
		d.LastSeenAt = ns(lastSeen)
		d.CapabilitiesJSON = ns(caps)
		out = append(out, AdminDeviceRow{Device: d, FamilyName: familyName.String})
	}
	return out, total, rows.Err()
}

type AuditRow struct {
	ID          string `json:"id"`
	ActorType   string `json:"actor_type"`
	ActorID     string `json:"actor_id"`
	Action      string `json:"action"`
	Target      string `json:"target"`
	PayloadJSON string `json:"payload"`
	IP          string `json:"ip"`
	CreatedAt   string `json:"created_at"`
}

func (s *Store) ListAudits(keyword string, limit, offset int) ([]AuditRow, int, error) {
	where := "1=1"
	var args []any
	if kw := strings.TrimSpace(keyword); kw != "" {
		where += " AND (action LIKE ? OR actor_type LIKE ? OR target LIKE ?)"
		like := "%" + kw + "%"
		args = append(args, like, like, like)
	}

	var total int
	if err := s.DB.QueryRow(`SELECT COUNT(1) FROM audit_logs WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := `SELECT id, actor_type, actor_id, action, COALESCE(target,''), COALESCE(payload_json,''),
		COALESCE(ip,''), created_at FROM audit_logs WHERE ` + where + ` ORDER BY created_at DESC LIMIT ? OFFSET ?`
	args = append(args, limit, offset)
	rows, err := s.DB.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []AuditRow
	for rows.Next() {
		var a AuditRow
		if err := rows.Scan(&a.ID, &a.ActorType, &a.ActorID, &a.Action, &a.Target, &a.PayloadJSON, &a.IP, &a.CreatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, a)
	}
	return out, total, rows.Err()
}

type QuestionFilter struct {
	Subject string
	Grade   int
	Status  string
	Keyword string
	Limit   int
	Offset  int
}

func (s *Store) ListQuestions(f QuestionFilter) ([]Question, int, error) {
	conditions := []string{"1=1"}
	var args []any
	if f.Subject != "" {
		conditions = append(conditions, "subject = ?")
		args = append(args, f.Subject)
	}
	if f.Grade > 0 {
		conditions = append(conditions, "grade = ?")
		args = append(args, f.Grade)
	}
	if f.Status != "" {
		conditions = append(conditions, "status = ?")
		args = append(args, f.Status)
	}
	if kw := strings.TrimSpace(f.Keyword); kw != "" {
		conditions = append(conditions, "(stem LIKE ? OR id LIKE ?)")
		like := "%" + kw + "%"
		args = append(args, like, like)
	}

	var total int
	if err := s.DB.QueryRow(`SELECT COUNT(1) FROM questions WHERE `+strings.Join(conditions, " AND "), args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := `SELECT ` + questionColumns + ` FROM questions WHERE ` + strings.Join(conditions, " AND ") +
		` ORDER BY created_at DESC LIMIT ? OFFSET ?`
	args = append(args, f.Limit, f.Offset)
	rows, err := s.DB.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []Question
	for rows.Next() {
		q, err := scanQuestion(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *q)
	}
	return out, total, rows.Err()
}

type QuestionInput struct {
	Subject      string
	Grade        int
	Type         string
	Stem         string
	Options      []string
	CorrectIndex int
	Explanation  string
	Difficulty   string
	Status       string
	Chapter      string
	Topic        string
	Stars        int
}

func normalizeStars(n int) int {
	if n < 1 || n > 5 {
		return 3
	}
	return n
}

func (s *Store) CreateQuestion(in QuestionInput) (*Question, error) {
	id := uuid.NewString()
	_, err := s.DB.Exec(`INSERT INTO questions (id, family_id, subject, grade, type, stem, options_json,
		answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
		VALUES (?,NULL,?,?,?,?,?,?,?,?,?,?,?,?,'admin',?)`,
		id, in.Subject, in.Grade, in.Type, in.Stem, mustJSON(in.Options),
		mustJSON(answerPayload{CorrectIndex: in.CorrectIndex}), in.Explanation, in.Difficulty,
		in.Chapter, in.Topic, normalizeStars(in.Stars), in.Status, TS(Now()))
	if err != nil {
		return nil, err
	}
	return s.QuestionByID(id)
}

func (s *Store) UpdateQuestion(id string, in QuestionInput) error {
	_, err := s.DB.Exec(`UPDATE questions SET subject = ?, grade = ?, type = ?, stem = ?, options_json = ?,
		answer_json = ?, explanation = ?, difficulty = ?, stars = ?, status = ? WHERE id = ?`,
		in.Subject, in.Grade, in.Type, in.Stem, mustJSON(in.Options),
		mustJSON(answerPayload{CorrectIndex: in.CorrectIndex}), in.Explanation, in.Difficulty,
		normalizeStars(in.Stars), in.Status, id)
	return err
}

// DeactivateQuestion 采用软删除，避免历史作答记录引用失效。
func (s *Store) DeactivateQuestion(id string) error {
	_, err := s.DB.Exec(`UPDATE questions SET status = 'inactive' WHERE id = ?`, id)
	return err
}
