package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type answerPayload struct {
	CorrectIndex int `json:"correct_index"`
}

const questionColumns = `id, family_id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, source, status, chapter, topic, stars`

const questionColumnsQ = `q.id, q.family_id, q.subject, q.grade, q.type, q.stem, q.options_json, q.answer_json, q.explanation, q.difficulty, q.source, q.status, q.chapter, q.topic, q.stars`

func scanQuestion(row interface{ Scan(dest ...any) error }) (*Question, error) {
	var q Question
	var familyID sql.NullString
	var optionsJSON, answerJSON, explanation, difficulty, chapter, topic sql.NullString
	if err := row.Scan(&q.ID, &familyID, &q.Subject, &q.Grade, &q.Type, &q.Stem, &optionsJSON, &answerJSON,
		&explanation, &difficulty, &q.Source, &q.Status, &chapter, &topic, &q.Stars); err != nil {
		return nil, err
	}
	q.FamilyID = ns(familyID)
	q.Explanation = explanation.String
	q.Difficulty = difficulty.String
	q.Chapter = chapter.String
	q.Topic = topic.String
	if q.Stars < 1 || q.Stars > 5 {
		q.Stars = 3
	}
	_ = json.Unmarshal([]byte(optionsJSON.String), &q.Options)
	var ans answerPayload
	_ = json.Unmarshal([]byte(answerJSON.String), &ans)
	q.CorrectIndex = ans.CorrectIndex
	return &q, nil
}

func (s *Store) QuestionByID(id string) (*Question, error) {
	row := s.DB.QueryRow(`SELECT `+questionColumns+` FROM questions WHERE id = ?`, id)
	return scanQuestion(row)
}

// InScopeQuestions 返回「年级 ∩ 启用科目 ∩ 家庭可见」的候选题。
func (s *Store) InScopeQuestions(grade int, subjects []string, familyID string) ([]Question, error) {
	if len(subjects) == 0 {
		return nil, nil
	}
	args := []any{grade}
	placeholders := make([]string, 0, len(subjects))
	for _, sub := range subjects {
		placeholders = append(placeholders, "?")
		args = append(args, sub)
	}
	args = append(args, familyID, familyID)
	query := fmt.Sprintf(`SELECT %s FROM questions WHERE grade = ? AND status = 'active'
		AND subject IN (%s) AND (family_id IS NULL OR family_id = ? OR family_id = ?)`,
		questionColumns, strings.Join(placeholders, ","))
	rows, err := s.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Question
	for rows.Next() {
		q, err := scanQuestion(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *q)
	}
	return out, rows.Err()
}

// LastAnswered 返回孩子在给定时间窗内每题最近一次作答时间，用于同题冷却。
func (s *Store) LastAnswered(childID string, since time.Time) (map[string]time.Time, error) {
	rows, err := s.DB.Query(`SELECT question_id, MAX(answered_at) FROM attempts WHERE child_id = ? AND answered_at >= ? GROUP BY question_id`,
		childID, TS(since))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	seen := map[string]time.Time{}
	for rows.Next() {
		var qid, at string
		if err := rows.Scan(&qid, &at); err != nil {
			return nil, err
		}
		if t, err := ParseTS(at); err == nil {
			seen[qid] = t
		}
	}
	return seen, rows.Err()
}

// AnsweredOutcome 是一道题「最近一次」作答的结果。
// 出题侧要区分「答对过」和「答错过」：前者不该再重复出现，后者才是允许重复复习的对象。
type AnsweredOutcome struct {
	Correct bool
	At      time.Time
}

// RecentOutcomes 返回时间窗内每题最近一次作答的正误。
// 同一题多次作答时后者覆盖前者，与 LastAnswered 的「最近时间」口径保持一致。
func (s *Store) RecentOutcomes(childID string, since time.Time) (map[string]AnsweredOutcome, error) {
	rows, err := s.DB.Query(`SELECT question_id, is_correct, answered_at FROM attempts
		WHERE child_id = ? AND answered_at >= ?
		ORDER BY answered_at ASC, created_at ASC`, childID, TS(since))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := map[string]AnsweredOutcome{}
	for rows.Next() {
		var qid, at string
		var correct int
		if err := rows.Scan(&qid, &correct, &at); err != nil {
			return nil, err
		}
		t, err := ParseTS(at)
		if err != nil {
			// 客户端补传的时间可能带毫秒/时区：解析不了就按现在算，
			// 宁可把它当成「刚做过」，也不要让同一道题立刻再出一次。
			t = Now()
		}
		out[qid] = AnsweredOutcome{Correct: correct != 0, At: t}
	}
	return out, rows.Err()
}

// LastServedQuestion 返回该设备/孩子最近一次下发的题目 ID。
// 出题时把它排除掉，避免「上一题刚答完，下一题又是它」的直观重复。
func (s *Store) LastServedQuestion(deviceID, childID string) string {
	var qid string
	err := s.DB.QueryRow(`SELECT question_id FROM question_serves
		WHERE device_id = ? AND child_id = ?
		ORDER BY served_at DESC LIMIT 1`, deviceID, childID).Scan(&qid)
	if err != nil {
		return ""
	}
	return qid
}

// DueWrongQuestion 按 R-03 取最早到期的错题（每轮最多回流 1 题）。
func (s *Store) DueWrongQuestion(childID string, subjects []string, familyID string, now time.Time) (*Question, error) {
	if len(subjects) == 0 {
		return nil, sql.ErrNoRows
	}
	args := []any{childID, TS(now)}
	placeholders := make([]string, 0, len(subjects))
	for _, sub := range subjects {
		placeholders = append(placeholders, "?")
		args = append(args, sub)
	}
	args = append(args, familyID, familyID)
	query := fmt.Sprintf(`SELECT %s FROM wrong_questions w JOIN questions q ON q.id = w.question_id AND q.source = w.question_source
		WHERE w.child_id = ? AND w.status = 'pending' AND w.next_review_at IS NOT NULL AND w.next_review_at <= ?
		AND q.status = 'active' AND q.subject IN (%s) AND (q.family_id IS NULL OR q.family_id = ? OR q.family_id = ?)
		ORDER BY w.next_review_at ASC LIMIT 1`, questionColumnsQ, strings.Join(placeholders, ","))
	row := s.DB.QueryRow(query, args...)
	return scanQuestion(row)
}

// DeferWrongReview 在题目下发后顺延下一次复习时间，避免同一道到期错题被反复取出。
func (s *Store) DeferWrongReview(childID, questionID string, at time.Time) {
	_, _ = s.DB.Exec(`UPDATE wrong_questions SET last_seen_at = ?, next_review_at = ?
		WHERE child_id = ? AND question_id = ? AND status = 'pending'`,
		TS(Now()), TS(at), childID, questionID)
}

// PinnedWrongQuestion 取家长标记「下次必考」的错题（不受 next_review_at 限制）。
// 之前 pinned 只写入错题本，出题侧读的是 device_configs.pinned_question_id，
// 两边对不上，家长点了「下次必考」实际毫无效果。
func (s *Store) PinnedWrongQuestion(childID string, subjects []string, familyID string) (*Question, error) {
	if len(subjects) == 0 {
		return nil, sql.ErrNoRows
	}
	args := []any{childID}
	placeholders := make([]string, 0, len(subjects))
	for _, sub := range subjects {
		placeholders = append(placeholders, "?")
		args = append(args, sub)
	}
	args = append(args, familyID, familyID)
	query := fmt.Sprintf(`SELECT %s FROM wrong_questions w JOIN questions q ON q.id = w.question_id AND q.source = w.question_source
		WHERE w.child_id = ? AND w.status = 'pending' AND w.pinned = 1
		AND q.status = 'active' AND q.subject IN (%s) AND (q.family_id IS NULL OR q.family_id = ? OR q.family_id = ?)
		ORDER BY w.last_wrong_at ASC LIMIT 1`, questionColumnsQ, strings.Join(placeholders, ","))
	row := s.DB.QueryRow(query, args...)
	return scanQuestion(row)
}

// ClearWrongPinned 消费掉「下次必考」标记，保证这道题本轮只出现一次。
func (s *Store) ClearWrongPinned(childID, questionID string) {
	_, _ = s.DB.Exec(`UPDATE wrong_questions SET pinned = 0 WHERE child_id = ? AND question_id = ?`,
		childID, questionID)
}

// InsertAttempt 幂等落库，并按 R-03 更新错题本状态机。
// AttemptByClientID 支持幂等重试：同一 client_attempt_id 的网络重发直接回放上次结果，
// 不会因为 serve 已被消费而丢记录。未找到返回 (nil, nil)。
func (s *Store) AttemptByClientID(clientAttemptID string) (*Attempt, error) {
	if strings.TrimSpace(clientAttemptID) == "" {
		return nil, nil
	}
	var a Attempt
	var correct int
	err := s.DB.QueryRow(`SELECT id, device_id, child_id, question_id, question_source, is_correct,
		duration_ms, answered_at, offline, client_attempt_id FROM attempts WHERE client_attempt_id = ?`,
		clientAttemptID).
		Scan(&a.ID, &a.DeviceID, &a.ChildID, &a.QuestionID, &a.QuestionSource, &correct,
			&a.DurationMs, &a.AnsweredAt, &a.Offline, &a.ClientAttemptID)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	a.IsCorrect = correct != 0
	return &a, nil
}

func (s *Store) InsertAttempt(a Attempt, masteryThreshold int) (bool, *Attempt, error) {
	tx, err := s.DB.Begin()
	if err != nil {
		return false, nil, err
	}
	defer tx.Rollback()

	if masteryThreshold <= 0 {
		masteryThreshold = 2
	}
	now := TS(Now())
	res, err := tx.Exec(`INSERT OR IGNORE INTO attempts (id, device_id, child_id, question_id, question_source,
		answer_json, is_correct, duration_ms, answered_at, offline, client_attempt_id, created_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
		a.ID, a.DeviceID, a.ChildID, a.QuestionID, a.QuestionSource, mustJSON(map[string]int{"option_index": a.AnswerIndex}),
		boolInt(a.IsCorrect), a.DurationMs, a.AnsweredAt, boolInt(a.Offline), a.ClientAttemptID, now)
	if err != nil {
		return false, nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		var existing Attempt
		err := tx.QueryRow(`SELECT id, device_id, child_id, question_id, question_source, is_correct, duration_ms,
			answered_at, offline, client_attempt_id FROM attempts WHERE client_attempt_id = ?`, a.ClientAttemptID).
			Scan(&existing.ID, &existing.DeviceID, &existing.ChildID, &existing.QuestionID, &existing.QuestionSource,
				&existing.IsCorrect, &existing.DurationMs, &existing.AnsweredAt, &existing.Offline, &existing.ClientAttemptID)
		if err != nil {
			return false, nil, err
		}
		if err := tx.Commit(); err != nil {
			return false, nil, err
		}
		return false, &existing, nil
	}

	answered, err := ParseTS(a.AnsweredAt)
	if err != nil {
		answered = Now()
	}
	if !a.IsCorrect {
		next := TS(answered.Add(24 * time.Hour))
		_, err = tx.Exec(`INSERT INTO wrong_questions (id, child_id, question_source, question_id, wrong_count,
			correct_streak, last_wrong_at, last_seen_at, next_review_at, status)
			VALUES (?,?,?,?,1,0,?,?,?,'pending')
			ON CONFLICT(child_id, question_source, question_id) DO UPDATE SET
				wrong_count = wrong_questions.wrong_count + 1,
				correct_streak = 0,
				last_wrong_at = excluded.last_wrong_at,
				last_seen_at = excluded.last_seen_at,
				next_review_at = excluded.next_review_at,
				status = 'pending'`,
			uuid.NewString(), a.ChildID, a.QuestionSource, a.QuestionID, TS(answered), TS(answered), next)
		if err != nil {
			return false, nil, err
		}
	} else {
		var streak int
		var status string
		err := tx.QueryRow(`SELECT correct_streak, status FROM wrong_questions WHERE child_id = ? AND question_source = ? AND question_id = ?`,
			a.ChildID, a.QuestionSource, a.QuestionID).Scan(&streak, &status)
		if err == nil {
			streak++
			if streak >= masteryThreshold {
				_, err = tx.Exec(`UPDATE wrong_questions SET correct_streak = ?, last_seen_at = ?, status = 'mastered', next_review_at = NULL
					WHERE child_id = ? AND question_source = ? AND question_id = ?`,
					streak, TS(answered), a.ChildID, a.QuestionSource, a.QuestionID)
			} else {
				next := TS(answered.Add(48 * time.Hour))
				_, err = tx.Exec(`UPDATE wrong_questions SET correct_streak = ?, last_seen_at = ?, status = 'pending', next_review_at = ?
					WHERE child_id = ? AND question_source = ? AND question_id = ?`,
					streak, TS(answered), next, a.ChildID, a.QuestionSource, a.QuestionID)
			}
			if err != nil {
				return false, nil, err
			}
		} else if err != sql.ErrNoRows {
			return false, nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return false, nil, err
	}
	a.AnsweredAt = TS(answered)
	return true, &a, nil
}

func (s *Store) WrongCount(childID string) (int, error) {
	var n int
	err := s.DB.QueryRow(`SELECT COUNT(1) FROM wrong_questions WHERE child_id = ? AND status = 'pending'`, childID).Scan(&n)
	return n, err
}

type Serve struct {
	ID           string
	DeviceID     string
	ChildID      string
	QuestionID   string
	CorrectIndex int
	ServedAt     string
	ConsumedAt   *string
}

// CreateServe 记录本次下发的选项顺序，服务端判分必须回查这条记录。
func (s *Store) CreateServe(deviceID, childID, questionID string, correctIndex int) (string, error) {
	id := uuid.NewString()
	_, err := s.DB.Exec(`INSERT INTO question_serves (id, device_id, child_id, question_id, correct_index, served_at)
		VALUES (?,?,?,?,?,?)`, id, deviceID, childID, questionID, correctIndex, TS(Now()))
	if err != nil {
		return "", err
	}
	return id, nil
}

func (s *Store) Serve(id string) (*Serve, error) {
	var serve Serve
	var consumed sql.NullString
	err := s.DB.QueryRow(`SELECT id, device_id, child_id, question_id, correct_index, served_at, consumed_at
		FROM question_serves WHERE id = ?`, id).
		Scan(&serve.ID, &serve.DeviceID, &serve.ChildID, &serve.QuestionID, &serve.CorrectIndex, &serve.ServedAt, &consumed)
	if err != nil {
		return nil, err
	}
	serve.ConsumedAt = ns(consumed)
	return &serve, nil
}

// ConsumeServe 原子占用一次出题记录：并发提交时只有一个能成功。
// 返回 false 表示该 serve 已被使用过，调用方必须拒绝重复判分，避免遍历选项。
func (s *Store) ConsumeServe(id string) (bool, error) {
	res, err := s.DB.Exec(`UPDATE question_serves SET consumed_at = ?
		WHERE id = ? AND consumed_at IS NULL`, TS(Now()), id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}
