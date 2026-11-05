package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// 本文件是「家长掌控端」的数据访问层：所有查询都按 family_id 隔离，
// 与 TV / 运营后台共用同一套表，不额外复制业务状态。

// ---------------------------------------------------------------------------
// 家庭设置（PIN、订阅套餐）
// ---------------------------------------------------------------------------

type FamilySettings struct {
	FamilyID       string `json:"family_id"`
	PINHash        string `json:"-"`
	Plan           string `json:"plan"`
	PINFailCount   int    `json:"-"`
	PINLockedUntil string `json:"-"`
	UpdatedAt      string `json:"updated_at"`
}

func (s *Store) FamilySettings(familyID string) (*FamilySettings, error) {
	f := &FamilySettings{FamilyID: familyID, Plan: "free"}
	err := s.DB.QueryRow(`SELECT pin_hash, plan, pin_fail_count, pin_locked_until, updated_at
		FROM family_settings WHERE family_id = ?`, familyID).
		Scan(&f.PINHash, &f.Plan, &f.PINFailCount, &f.PINLockedUntil, &f.UpdatedAt)
	if err == sql.ErrNoRows {
		return f, nil
	}
	if err != nil {
		return nil, err
	}
	if f.Plan == "" {
		f.Plan = "free"
	}
	return f, nil
}

func (s *Store) SetPIN(familyID, pinHash string) error {
	// 改 PIN 时把失败计数与锁定一并清零：新口令不该继承旧口令的惩罚。
	_, err := s.DB.Exec(`INSERT INTO family_settings (family_id, pin_hash, plan, pin_fail_count, pin_locked_until, updated_at)
		VALUES (?, ?, 'free', 0, '', ?)
		ON CONFLICT(family_id) DO UPDATE SET pin_hash = excluded.pin_hash,
			pin_fail_count = 0, pin_locked_until = '', updated_at = excluded.updated_at`,
		familyID, pinHash, TS(Now()))
	return err
}

// RecordPINFailure 累加失败次数；达到上限时写入锁定截止时间并清零计数。
func (s *Store) RecordPINFailure(familyID string, failures int, lockedUntil string) error {
	_, err := s.DB.Exec(`UPDATE family_settings SET pin_fail_count = ?, pin_locked_until = ?, updated_at = ?
		WHERE family_id = ?`, failures, lockedUntil, TS(Now()), familyID)
	return err
}

func (s *Store) ResetPINFailures(familyID string) error {
	_, err := s.DB.Exec(`UPDATE family_settings SET pin_fail_count = 0, pin_locked_until = ''
		WHERE family_id = ?`, familyID)
	return err
}

func (s *Store) SetPlan(familyID, plan string) error {
	_, err := s.DB.Exec(`INSERT INTO family_settings (family_id, pin_hash, plan, updated_at) VALUES (?, '', ?, ?)
		ON CONFLICT(family_id) DO UPDATE SET plan = excluded.plan, updated_at = excluded.updated_at`,
		familyID, plan, TS(Now()))
	return err
}

func (s *Store) RenameFamily(familyID, name string) (*Family, error) {
	res, err := s.DB.Exec(`UPDATE families SET name = ? WHERE id = ?`, name, familyID)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, sql.ErrNoRows
	}
	var f Family
	if err := s.DB.QueryRow(`SELECT id, owner_id, name, created_at FROM families WHERE id = ?`, familyID).
		Scan(&f.ID, &f.OwnerID, &f.Name, &f.CreatedAt); err != nil {
		return nil, err
	}
	return &f, nil
}

// ---------------------------------------------------------------------------
// 孩子档案
// ---------------------------------------------------------------------------

func (s *Store) CreateChild(familyID, name string, grade int, avatar string) (*Child, error) {
	c := &Child{ID: uuid.NewString(), FamilyID: familyID, Name: name, Grade: grade}
	_, err := s.DB.Exec(`INSERT INTO children (id, family_id, name, grade, avatar, created_at) VALUES (?,?,?,?,?,?)`,
		c.ID, c.FamilyID, c.Name, c.Grade, nullIfEmpty(avatar), TS(Now()))
	if err != nil {
		return nil, err
	}
	return s.Child(familyID, c.ID)
}

func (s *Store) UpdateChild(familyID, id, name string, grade int, avatar string) (*Child, error) {
	res, err := s.DB.Exec(`UPDATE children SET name = ?, grade = ?, avatar = ? WHERE id = ? AND family_id = ?`,
		name, grade, nullIfEmpty(avatar), id, familyID)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, sql.ErrNoRows
	}
	return s.Child(familyID, id)
}

// DeleteChild 清理错题本与设备档案关联，但保留 attempts / daily_usage 历史记录用于审计。
func (s *Store) DeleteChild(familyID, id string) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var found int
	if err := tx.QueryRow(`SELECT COUNT(1) FROM children WHERE id = ? AND family_id = ?`, id, familyID).Scan(&found); err != nil {
		return err
	}
	if found == 0 {
		return sql.ErrNoRows
	}
	statements := []struct {
		query string
		args  []any
	}{
		{`DELETE FROM wrong_questions WHERE child_id = ?`, []any{id}},
		{`DELETE FROM device_children WHERE child_id = ?`, []any{id}},
		{`UPDATE devices SET default_child_id = NULL WHERE default_child_id = ?`, []any{id}},
		{`DELETE FROM children WHERE id = ? AND family_id = ?`, []any{id, familyID}},
	}
	for _, stmt := range statements {
		if _, err := tx.Exec(stmt.query, stmt.args...); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ---------------------------------------------------------------------------
// 题库（内置只读 + 家庭自定义题）
// ---------------------------------------------------------------------------

type ParentQuestionFilter struct {
	FamilyID string
	Source   string
	Subject  string
	Grade    int
	Keyword  string
	// PageSize > 0 时分页返回；0 表示不分页（运营后台 / 历史调用）。
	Page     int
	PageSize int
}

// parentQuestionWhere 把筛选条件翻译成 WHERE 子句，分页与计数共用一份，避免两边口径漂移。
func parentQuestionWhere(f ParentQuestionFilter) (string, []any) {
	conds := []string{"(family_id IS NULL OR family_id = ?)", "status != 'deleted'"}
	args := []any{f.FamilyID}
	switch f.Source {
	case "custom":
		conds = append(conds, "source = 'custom' AND family_id = ?")
		args = append(args, f.FamilyID)
	case "builtin":
		conds = append(conds, "source != 'custom'")
	case "":
	default:
		conds = append(conds, "source = ?")
		args = append(args, f.Source)
	}
	if f.Subject != "" {
		conds = append(conds, "subject = ?")
		args = append(args, f.Subject)
	}
	if f.Grade > 0 {
		conds = append(conds, "grade = ?")
		args = append(args, f.Grade)
	}
	if kw := strings.TrimSpace(f.Keyword); kw != "" {
		conds = append(conds, "stem LIKE ?")
		args = append(args, "%"+kw+"%")
	}
	return strings.Join(conds, " AND "), args
}

// CountParentQuestions 返回筛选条件下的总条数，供列表分页与「共 N 题」展示。
func (s *Store) CountParentQuestions(f ParentQuestionFilter) (int, error) {
	where, args := parentQuestionWhere(f)
	var total int
	err := s.DB.QueryRow(`SELECT COUNT(*) FROM questions WHERE `+where, args...).Scan(&total)
	return total, err
}

// ListParentQuestions 返回「运营/内置题 + 本家庭自定义题」的并集，软删除题不返回。
func (s *Store) ListParentQuestions(f ParentQuestionFilter) ([]Question, error) {
	where, args := parentQuestionWhere(f)
	query := `SELECT ` + questionColumns + ` FROM questions WHERE ` + where +
		` ORDER BY CASE WHEN source = 'custom' THEN 0 ELSE 1 END, created_at DESC`
	if f.PageSize > 0 {
		page := f.Page
		if page < 1 {
			page = 1
		}
		query += ` LIMIT ? OFFSET ?`
		args = append(args, f.PageSize, (page-1)*f.PageSize)
	}
	rows, err := s.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Question{}
	for rows.Next() {
		q, err := scanQuestion(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *q)
	}
	return out, rows.Err()
}

// ParentQuestion 按 ID 取一道「本家庭自定义题或内置题」，跨家庭一律视为不存在。
// 分页后不能再靠列表遍历找单题，编辑页改为直接拉取。
func (s *Store) ParentQuestion(familyID, id string) (*Question, error) {
	q, err := s.QuestionByID(id)
	if err != nil {
		return nil, err
	}
	if q.Status == "deleted" {
		return nil, sql.ErrNoRows
	}
	if q.FamilyID != nil && *q.FamilyID != familyID {
		return nil, sql.ErrNoRows
	}
	return q, nil
}

func (s *Store) CreateCustomQuestion(familyID string, in QuestionInput) (*Question, error) {
	id := uuid.NewString()
	_, err := s.DB.Exec(`INSERT INTO questions (id, family_id, subject, grade, type, stem, options_json,
		answer_json, explanation, difficulty, status, source, created_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		id, familyID, in.Subject, in.Grade, in.Type, in.Stem, mustJSON(in.Options),
		mustJSON(answerPayload{CorrectIndex: in.CorrectIndex}), in.Explanation, in.Difficulty,
		in.Status, "custom", TS(Now()))
	if err != nil {
		return nil, err
	}
	return s.QuestionByID(id)
}

func (s *Store) customQuestionOwner(familyID, id string) (*Question, error) {
	row := s.DB.QueryRow(`SELECT `+questionColumns+` FROM questions
		WHERE id = ? AND family_id = ? AND source = 'custom' AND status != 'deleted'`, id, familyID)
	q, err := scanQuestion(row)
	if err == sql.ErrNoRows {
		return nil, sql.ErrNoRows
	}
	if err != nil {
		return nil, err
	}
	return q, nil
}

func (s *Store) UpdateCustomQuestion(familyID, id string, in QuestionInput) (*Question, error) {
	if _, err := s.customQuestionOwner(familyID, id); err != nil {
		return nil, err
	}
	_, err := s.DB.Exec(`UPDATE questions SET subject = ?, grade = ?, type = ?, stem = ?, options_json = ?,
		answer_json = ?, explanation = ?, difficulty = ?, status = ? WHERE id = ? AND family_id = ?`,
		in.Subject, in.Grade, in.Type, in.Stem, mustJSON(in.Options),
		mustJSON(answerPayload{CorrectIndex: in.CorrectIndex}), in.Explanation, in.Difficulty,
		in.Status, id, familyID)
	if err != nil {
		return nil, err
	}
	return s.QuestionByID(id)
}

// DeleteCustomQuestion 软删除：历史 attempts / wrong_questions 仍可回查题干。
func (s *Store) DeleteCustomQuestion(familyID, id string) error {
	res, err := s.DB.Exec(`UPDATE questions SET status = 'deleted'
		WHERE id = ? AND family_id = ? AND source = 'custom' AND status != 'deleted'`, id, familyID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s *Store) ToggleCustomQuestion(familyID, id string) (*Question, error) {
	res, err := s.DB.Exec(`UPDATE questions SET status = CASE WHEN status = 'active' THEN 'disabled' ELSE 'active' END
		WHERE id = ? AND family_id = ? AND source = 'custom' AND status != 'deleted'`, id, familyID)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, sql.ErrNoRows
	}
	return s.QuestionByID(id)
}

// ---------------------------------------------------------------------------
// 错题本
// ---------------------------------------------------------------------------

type WrongQuestionView struct {
	ID             string   `json:"id"`
	ChildID        string   `json:"child_id"`
	QuestionID     string   `json:"question_id"`
	QuestionSource string   `json:"question_source"`
	WrongCount     int      `json:"wrong_count"`
	CorrectStreak  int      `json:"correct_streak"`
	LastWrongAt    string   `json:"last_wrong_at"`
	NextReviewAt   string   `json:"next_review_at"`
	Status         string   `json:"status"`
	Pinned         bool     `json:"pinned"`
	Stem           string   `json:"stem"`
	Subject        string   `json:"subject"`
	Grade          int      `json:"grade"`
	Options        []string `json:"options"`
	CorrectIndex   int      `json:"correct_index"`
	Explanation    string   `json:"explanation"`
	Difficulty     string   `json:"difficulty"`
	ChildName      string   `json:"child_name"`
}

const wrongSelect = `SELECT w.id, w.child_id, w.question_id, w.question_source, w.wrong_count,
	w.correct_streak, COALESCE(w.last_wrong_at,''), COALESCE(w.next_review_at,''), w.status, w.pinned,
	COALESCE(q.stem,'题目已删除'), COALESCE(q.subject,''), COALESCE(q.grade,0),
	COALESCE(q.options_json,'[]'), COALESCE(q.answer_json,'{}'), COALESCE(q.explanation,''),
	COALESCE(q.difficulty,''), COALESCE(c.name,'未知')
	FROM wrong_questions w
	JOIN children c ON c.id = w.child_id AND c.family_id = ?
	LEFT JOIN questions q ON q.id = w.question_id AND q.source = w.question_source`

func scanWrong(row interface{ Scan(dest ...any) error }) (*WrongQuestionView, error) {
	var v WrongQuestionView
	var optionsJSON, answerJSON string
	if err := row.Scan(&v.ID, &v.ChildID, &v.QuestionID, &v.QuestionSource, &v.WrongCount,
		&v.CorrectStreak, &v.LastWrongAt, &v.NextReviewAt, &v.Status, &v.Pinned,
		&v.Stem, &v.Subject, &v.Grade, &optionsJSON, &answerJSON, &v.Explanation,
		&v.Difficulty, &v.ChildName); err != nil {
		return nil, err
	}
	v.Options = []string{}
	_ = json.Unmarshal([]byte(optionsJSON), &v.Options)
	var ans answerPayload
	_ = json.Unmarshal([]byte(answerJSON), &ans)
	v.CorrectIndex = ans.CorrectIndex
	return &v, nil
}

func (s *Store) ListWrongQuestions(familyID, childID, subject string, includeArchived bool) ([]WrongQuestionView, error) {
	where := ""
	args := []any{familyID}
	if childID != "" {
		where += " AND w.child_id = ?"
		args = append(args, childID)
	}
	if subject != "" {
		where += " AND q.subject = ?"
		args = append(args, subject)
	}
	if !includeArchived {
		where += " AND w.status != 'archived'"
	}
	query := wrongSelect + ` WHERE 1=1` + where +
		` ORDER BY w.pinned DESC, CASE w.status WHEN 'pending' THEN 0 WHEN 'mastered' THEN 1 ELSE 2 END,
			COALESCE(w.last_wrong_at, '') DESC`
	rows, err := s.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []WrongQuestionView{}
	for rows.Next() {
		v, err := scanWrong(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *v)
	}
	return out, rows.Err()
}

func (s *Store) WrongQuestion(familyID, id string) (*WrongQuestionView, error) {
	return scanWrong(s.DB.QueryRow(wrongSelect+` WHERE w.id = ?`, familyID, id))
}

func (s *Store) UpdateWrongQuestion(familyID, id, action string) (*WrongQuestionView, error) {
	var childID string
	if err := s.DB.QueryRow(`SELECT w.child_id FROM wrong_questions w
		JOIN children c ON c.id = w.child_id AND c.family_id = ? WHERE w.id = ?`, familyID, id).
		Scan(&childID); err != nil {
		if err == sql.ErrNoRows {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}

	var stmt string
	var args []any
	switch action {
	case "pin":
		stmt = `UPDATE wrong_questions SET pinned = CASE pinned WHEN 0 THEN 1 ELSE 0 END WHERE id = ?`
		args = []any{id}
	case "mastered":
		stmt = `UPDATE wrong_questions SET status = 'mastered', next_review_at = NULL, pinned = 0,
			last_seen_at = ? WHERE id = ?`
		args = []any{TS(Now()), id}
	case "archive":
		stmt = `UPDATE wrong_questions SET status = 'archived', next_review_at = NULL, pinned = 0 WHERE id = ?`
		args = []any{id}
	case "restore":
		stmt = `UPDATE wrong_questions SET status = 'pending', next_review_at = ?, pinned = 0 WHERE id = ?`
		args = []any{TS(Now().Add(24 * time.Hour)), id}
	default:
		return nil, fmt.Errorf("unsupported wrong-question action: %s", action)
	}
	if _, err := s.DB.Exec(stmt, args...); err != nil {
		return nil, err
	}
	return s.WrongQuestion(familyID, id)
}

// ---------------------------------------------------------------------------
// 家长端报表
// ---------------------------------------------------------------------------

type TodayReport struct {
	AnswerCount    int     `json:"answer_count"`
	CorrectCount   int     `json:"correct_count"`
	CorrectRate    float64 `json:"correct_rate"`
	WatchedSeconds int     `json:"watched_seconds"`
	UnlockCount    int     `json:"unlock_count"`
}

func (s *Store) TodayReport(familyID, childID string) (*TodayReport, error) {
	report := &TodayReport{}
	cond := `a.answered_at >= ? AND c.family_id = ?`
	args := []any{TS(ShanghaiDayStart(Now())), familyID}
	if childID != "" {
		cond += ` AND a.child_id = ?`
		args = append(args, childID)
	}
	if err := s.DB.QueryRow(`SELECT COUNT(1), COALESCE(SUM(a.is_correct),0) FROM attempts a
		JOIN children c ON c.id = a.child_id WHERE `+cond, args...).
		Scan(&report.AnswerCount, &report.CorrectCount); err != nil {
		return nil, err
	}
	if report.AnswerCount > 0 {
		report.CorrectRate = float64(int(float64(report.CorrectCount)/float64(report.AnswerCount)*1000+0.5)) / 10
	}

	usageCond := `d.usage_date = ? AND c.family_id = ?`
	usageArgs := []any{DayKey(Now()), familyID}
	if childID != "" {
		usageCond += ` AND d.child_id = ?`
		usageArgs = append(usageArgs, childID)
	}
	if err := s.DB.QueryRow(`SELECT COALESCE(SUM(d.watched_seconds),0), COALESCE(SUM(d.unlock_count),0)
		FROM daily_usage d JOIN children c ON c.id = d.child_id WHERE `+usageCond, usageArgs...).
		Scan(&report.WatchedSeconds, &report.UnlockCount); err != nil {
		return nil, err
	}
	return report, nil
}

type RecentAttempt struct {
	ID         string `json:"id"`
	ChildID    string `json:"child_id"`
	ChildName  string `json:"child_name"`
	QuestionID string `json:"question_id"`
	Stem       string `json:"stem"`
	Subject    string `json:"subject"`
	IsCorrect  bool   `json:"is_correct"`
	AnsweredAt string `json:"answered_at"`
}

func (s *Store) RecentAttempts(familyID, childID string, limit int) ([]RecentAttempt, error) {
	if limit <= 0 || limit > 50 {
		limit = 5
	}
	cond := `c.family_id = ?`
	args := []any{familyID}
	if childID != "" {
		cond += ` AND a.child_id = ?`
		args = append(args, childID)
	}
	args = append(args, limit)
	rows, err := s.DB.Query(`SELECT a.id, a.child_id, COALESCE(c.name,'孩子'), a.question_id,
		COALESCE(q.stem,'一道题目'), COALESCE(q.subject,''), a.is_correct, a.answered_at
		FROM attempts a
		JOIN children c ON c.id = a.child_id
		LEFT JOIN questions q ON q.id = a.question_id
		WHERE `+cond+` ORDER BY a.answered_at DESC LIMIT ?`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []RecentAttempt{}
	for rows.Next() {
		var item RecentAttempt
		if err := rows.Scan(&item.ID, &item.ChildID, &item.ChildName, &item.QuestionID,
			&item.Stem, &item.Subject, &item.IsCorrect, &item.AnsweredAt); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

// ---------------------------------------------------------------------------
// 指令历史
// ---------------------------------------------------------------------------

func (s *Store) ListCommandsByDevice(deviceID string, limit int) ([]Command, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	rows, err := s.DB.Query(`SELECT `+commandSelectColumns+` FROM commands
		WHERE device_id = ? ORDER BY created_at DESC LIMIT ?`, deviceID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Command{}
	for rows.Next() {
		c, err := scanCommand(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *c)
	}
	return out, rows.Err()
}

// DeleteAccount 注销账号：按方案 §07 APP-15 二次确认后解绑全部设备并清空个人数据。
//
// 只删属于该用户家庭的数据，不动内置题库（family_id 为空）与运营审计日志。
func (s *Store) DeleteAccount(userID string) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var familyID string
	err = tx.QueryRow(`SELECT id FROM families WHERE owner_id = ?`, userID).Scan(&familyID)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	if err == nil {
		children := `SELECT id FROM children WHERE family_id = ?`
		devices := `SELECT id FROM devices WHERE family_id = ?`
		scoped := []struct{ query, arg string }{
			{`DELETE FROM attempts WHERE child_id IN (` + children + `)`, familyID},
			{`DELETE FROM question_serves WHERE child_id IN (` + children + `)`, familyID},
			{`DELETE FROM wrong_questions WHERE child_id IN (` + children + `)`, familyID},
			{`DELETE FROM watch_sessions WHERE child_id IN (` + children + `)`, familyID},
			{`DELETE FROM daily_usage WHERE child_id IN (` + children + `)`, familyID},
			{`DELETE FROM device_configs WHERE device_id IN (` + devices + `)`, familyID},
			{`DELETE FROM device_children WHERE device_id IN (` + devices + `)`, familyID},
			{`DELETE FROM device_states WHERE device_id IN (` + devices + `)`, familyID},
			{`DELETE FROM commands WHERE device_id IN (` + devices + `)`, familyID},
			{`DELETE FROM pairing_codes WHERE device_id IN (` + devices + `)`, familyID},
		}
		for _, item := range scoped {
			if _, err := tx.Exec(item.query, item.arg); err != nil {
				return err
			}
		}
		for _, query := range []string{
			`DELETE FROM questions WHERE family_id = ?`,
			`DELETE FROM children WHERE family_id = ?`,
			`DELETE FROM devices WHERE family_id = ?`,
			`DELETE FROM family_settings WHERE family_id = ?`,
			`DELETE FROM families WHERE id = ?`,
		} {
			if _, err := tx.Exec(query, familyID); err != nil {
				return err
			}
		}
	}
	if _, err := tx.Exec(`DELETE FROM users WHERE id = ?`, userID); err != nil {
		return err
	}
	return tx.Commit()
}

// SetWxSessionKey 保存 code2Session 返回的 session_key。
// 虚拟支付的用户态签名（signature）必须用它计算，且每次 wx.login 都会刷新，
// 所以登录一次就要覆盖一次；不存就完全无法下单。
func (s *Store) SetWxSessionKey(userID, key string) error {
	_, err := s.DB.Exec(`UPDATE users SET wx_session_key = ? WHERE id = ?`, key, userID)
	return err
}

// WxSessionKey 读取当前用户的 session_key；未登录过微信时返回空串。
func (s *Store) WxSessionKey(userID string) (string, error) {
	var key string
	err := s.DB.QueryRow(`SELECT wx_session_key FROM users WHERE id = ?`, userID).Scan(&key)
	if err == sql.ErrNoRows {
		return "", ErrNotFound
	}
	return key, err
}

// UserOpenID 返回用户绑定的微信 openid；dev-login 用户为空。
func (s *Store) UserOpenID(userID string) (string, error) {
	var openid sql.NullString
	err := s.DB.QueryRow(`SELECT wx_openid FROM users WHERE id = ?`, userID).Scan(&openid)
	if err == sql.ErrNoRows {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	return openid.String, nil
}
