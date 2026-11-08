package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

// 题组与 AI 草稿的数据访问层。
//
// 设计要点：
//   - family_id IS NULL 的题组是内置/运营题组，所有家庭只读可见；
//     familyID 传空字符串代表运营管理视角，可读写全部题组。
//   - AI 生成的题目先落在 ai_drafts，审批通过时才写进 questions，
//     避免模型幻觉题目直接进入孩子端。

type GroupInput struct {
	Name        string
	Subject     string
	Grade       int
	Chapter     string
	Description string
	GroupSize   int
	PassRatio   float64
	Source      string
	FamilyID    *string
}

type GroupFilter struct {
	Subject  string
	Grade    int // -1 表示不限
	Status   string
	Keyword  string
	Page     int
	PageSize int
}

const groupColumns = `id, family_id, name, subject, grade, chapter, description,
	group_size, pass_ratio, source, status, created_at`

func scanGroup(row interface{ Scan(dest ...any) error }) (*QuestionGroup, error) {
	var g QuestionGroup
	var familyID sql.NullString
	if err := row.Scan(&g.ID, &familyID, &g.Name, &g.Subject, &g.Grade, &g.Chapter,
		&g.Description, &g.GroupSize, &g.PassRatio, &g.Source, &g.Status, &g.CreatedAt); err != nil {
		return nil, err
	}
	g.FamilyID = ns(familyID)
	return &g, nil
}

func (s *Store) groupItemCount(groupID string) int {
	var n int
	_ = s.DB.QueryRow(`SELECT COUNT(*) FROM question_group_items WHERE group_id = ?`, groupID).Scan(&n)
	return n
}

func (s *Store) ListGroups(familyID string, f GroupFilter) ([]QuestionGroup, int, error) {
	if f.Page <= 0 {
		f.Page = 1
	}
	if f.PageSize <= 0 || f.PageSize > 100 {
		f.PageSize = 20
	}
	where := []string{"1=1"}
	args := []any{}
	if familyID != "" {
		where = append(where, "(family_id IS NULL OR family_id = ?)")
		args = append(args, familyID)
	}
	if f.Subject != "" {
		where = append(where, "subject = ?")
		args = append(args, f.Subject)
	}
	if f.Grade >= 0 && f.Grade <= 9 {
		where = append(where, "grade = ?")
		args = append(args, f.Grade)
	}
	if f.Status != "" {
		where = append(where, "status = ?")
		args = append(args, f.Status)
	} else {
		where = append(where, "status = 'active'")
	}
	if kw := strings.TrimSpace(f.Keyword); kw != "" {
		where = append(where, "(name LIKE ? OR chapter LIKE ? OR description LIKE ?)")
		like := "%" + kw + "%"
		args = append(args, like, like, like)
	}
	clause := strings.Join(where, " AND ")

	var total int
	if err := s.DB.QueryRow(`SELECT COUNT(*) FROM question_groups WHERE `+clause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	queryArgs := append(append([]any{}, args...), f.PageSize, (f.Page-1)*f.PageSize)
	rows, err := s.DB.Query(`SELECT `+groupColumns+` FROM question_groups WHERE `+clause+
		` ORDER BY CASE WHEN family_id IS NULL THEN 0 ELSE 1 END, grade DESC, created_at ASC, id ASC LIMIT ? OFFSET ?`, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	out := []QuestionGroup{}
	for rows.Next() {
		g, err := scanGroup(rows)
		if err != nil {
			rows.Close()
			return nil, 0, err
		}
		out = append(out, *g)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, 0, err
	}
	// 连接池上限为 1：必须等上面的 rows 关闭后才能再查，否则自锁。
	for i := range out {
		out[i].ItemCount = s.groupItemCount(out[i].ID)
	}
	return out, total, nil
}

// GroupByID 返回题组详情；withItems=true 时按 position 附带组内题目。
func (s *Store) GroupByID(id, familyID string, withItems bool) (*QuestionGroup, error) {
	var g *QuestionGroup
	var err error
	if familyID == "" {
		row := s.DB.QueryRow(`SELECT `+groupColumns+` FROM question_groups WHERE id = ?`, id)
		g, err = scanGroup(row)
	} else {
		row := s.DB.QueryRow(`SELECT `+groupColumns+` FROM question_groups
			WHERE id = ? AND (family_id IS NULL OR family_id = ?)`, id, familyID)
		g, err = scanGroup(row)
	}
	if err != nil {
		return nil, err
	}
	g.ItemCount = s.groupItemCount(g.ID)
	if withItems {
		items, err := s.GroupQuestions(g.ID, familyID, nil)
		if err != nil {
			return nil, err
		}
		g.Items = items
	}
	return g, nil
}

func (s *Store) CreateGroup(in GroupInput) (*QuestionGroup, error) {
	if err := normalizeGroupInput(&in); err != nil {
		return nil, err
	}
	id := uuid.NewString()
	if _, err := s.DB.Exec(`INSERT INTO question_groups (id, family_id, name, subject, grade, chapter,
		description, group_size, pass_ratio, source, status, created_at) VALUES (?,?,?,?,?,?,?,?,?,?,'active',?)`,
		id, in.FamilyID, in.Name, in.Subject, in.Grade, in.Chapter, in.Description,
		in.GroupSize, in.PassRatio, in.Source, TS(Now())); err != nil {
		return nil, err
	}
	return s.GroupByID(id, "", false)
}

// UpsertBuiltinGroup 用稳定 ID 幂等创建内置题组，供 SeedBuiltin 每次启动调用。
// 只补缺失的组，绝不覆盖运营或家长后来改过的名称、题量与状态。
func (s *Store) UpsertBuiltinGroup(id string, in GroupInput) error {
	in.FamilyID = nil
	in.Source = "builtin"
	if err := normalizeGroupInput(&in); err != nil {
		return err
	}
	_, err := s.DB.Exec(`INSERT OR IGNORE INTO question_groups (id, family_id, name, subject, grade, chapter,
		description, group_size, pass_ratio, source, status, created_at) VALUES (?,NULL,?,?,?,?,?,?,?,?,'active',?)`,
		id, in.Name, in.Subject, in.Grade, in.Chapter, in.Description,
		in.GroupSize, in.PassRatio, in.Source, TS(Now()))
	return err
}

func normalizeGroupInput(in *GroupInput) error {
	in.Name = strings.TrimSpace(in.Name)
	in.Subject = strings.TrimSpace(in.Subject)
	in.Chapter = strings.TrimSpace(in.Chapter)
	in.Description = strings.TrimSpace(in.Description)
	if in.Name == "" || len([]rune(in.Name)) > 60 {
		return fmt.Errorf("group name must be 1-60 characters")
	}
	if in.Grade < 0 || in.Grade > 9 {
		return fmt.Errorf("group grade must be 0-9")
	}
	if len([]rune(in.Description)) > 200 {
		return fmt.Errorf("group description too long")
	}
	if in.GroupSize <= 0 || in.GroupSize > 50 {
		in.GroupSize = 5
	}
	if in.PassRatio <= 0 || in.PassRatio > 1 {
		in.PassRatio = 0.6
	}
	if in.Source == "" {
		in.Source = "manual"
	}
	return nil
}

func (s *Store) UpdateGroup(id, familyID string, in GroupInput) (*QuestionGroup, error) {
	g, err := s.GroupByID(id, familyID, false)
	if err != nil {
		return nil, err
	}
	// 内置组（family_id IS NULL）只允许运营视角修改；家庭组只允许归属家庭修改。
	if g.FamilyID == nil {
		if familyID != "" {
			return nil, fmt.Errorf("builtin group cannot be edited by family")
		}
	} else if familyID != "" && *g.FamilyID != familyID {
		return nil, fmt.Errorf("group does not belong to this family")
	}
	if err := normalizeGroupInput(&in); err != nil {
		return nil, err
	}
	_, err = s.DB.Exec(`UPDATE question_groups SET name=?, subject=?, grade=?, chapter=?, description=?,
		group_size=?, pass_ratio=? WHERE id=?`,
		in.Name, in.Subject, in.Grade, in.Chapter, in.Description, in.GroupSize, in.PassRatio, id)
	if err != nil {
		return nil, err
	}
	return s.GroupByID(id, familyID, true)
}

// SetGroupStatus 只停用不改内容；家庭只能停用自己创建的组。
func (s *Store) SetGroupStatus(id, familyID, status string) error {
	if status != "active" && status != "inactive" {
		return fmt.Errorf("invalid group status")
	}
	g, err := s.GroupByID(id, familyID, false)
	if err != nil {
		return err
	}
	if g.FamilyID != nil && familyID != "" && *g.FamilyID != familyID {
		return fmt.Errorf("group does not belong to this family")
	}
	_, err = s.DB.Exec(`UPDATE question_groups SET status = ? WHERE id = ?`, status, id)
	return err
}

// AddGroupItems 批量加题；已存在的题目保持原 position，不重复插入。
func (s *Store) AddGroupItems(groupID string, questionIDs []string) (int, error) {
	added := 0
	var maxPos int
	if err := s.DB.QueryRow(`SELECT COALESCE(MAX(position), -1) FROM question_group_items WHERE group_id = ?`, groupID).Scan(&maxPos); err != nil {
		return 0, err
	}
	for _, qid := range questionIDs {
		qid = strings.TrimSpace(qid)
		if qid == "" {
			continue
		}
		if _, err := s.QuestionByID(qid); err != nil {
			continue // 跳过不存在的题，不因单个坏 ID 让整批失败
		}
		maxPos++
		res, err := s.DB.Exec(`INSERT OR IGNORE INTO question_group_items (group_id, question_id, position) VALUES (?,?,?)`,
			groupID, qid, maxPos)
		if err != nil {
			return added, err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			added++
		}
	}
	return added, nil
}

func (s *Store) RemoveGroupItem(groupID, questionID string) error {
	_, err := s.DB.Exec(`DELETE FROM question_group_items WHERE group_id = ? AND question_id = ?`, groupID, questionID)
	return err
}

// GroupQuestions 返回组内候选题：只对当前家庭可见、题目仍启用；subjects 非空时再按科目过滤。
// 这是按组出题的唯一入口，避免各处手写 JOIN 导致可见性口径漂移。
func (s *Store) GroupQuestions(groupID, familyID string, subjects []string) ([]Question, error) {
	args := []any{groupID}
	// familyID 为空代表运营管理视角（可见全部）；家长视角才按家庭隔离。
	// 与 GroupByID 的口径必须一致，否则后台打开题组详情会看到 item_count 有值但列表为空。
	familyClause := ""
	if familyID != "" {
		familyClause = ` AND (q.family_id IS NULL OR q.family_id = ? OR q.family_id = ?)`
		args = append(args, familyID, familyID)
	}
	subjectClause := ""
	if len(subjects) > 0 {
		placeholders := make([]string, 0, len(subjects))
		for _, sub := range subjects {
			placeholders = append(placeholders, "?")
			args = append(args, sub)
		}
		subjectClause = ` AND q.subject IN (` + strings.Join(placeholders, ",") + `)`
	}
	rows, err := s.DB.Query(`SELECT `+questionColumnsQ+` FROM question_group_items gi
		JOIN questions q ON q.id = gi.question_id
		WHERE gi.group_id = ? AND q.status = 'active'`+familyClause+subjectClause+
		` ORDER BY gi.position ASC, gi.question_id ASC`, args...)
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

// StemsForSubjectGrade 给 AI 出题提供去重参照：同科目同年级最近入库的题干。
// 只取有限条，避免把整个题库塞进提示词。
func (s *Store) StemsForSubjectGrade(subject string, grade, limit int) ([]string, error) {
	if limit <= 0 || limit > 100 {
		limit = 40
	}
	rows, err := s.DB.Query(`SELECT stem FROM questions
		WHERE subject = ? AND grade = ? AND status = 'active'
		ORDER BY created_at DESC LIMIT ?`, subject, grade, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var stem string
		if err := rows.Scan(&stem); err != nil {
			return nil, err
		}
		out = append(out, stem)
	}
	return out, rows.Err()
}

// GroupExistsForFamily 校验家长配置里引用的题组是否可见且启用。
func (s *Store) GroupExistsForFamily(id, familyID string) bool {
	if id == "" {
		return true
	}
	_, err := s.GroupByID(id, familyID, false)
	return err == nil
}

// ---------- AI 草稿 ----------

const draftColumns = `id, family_id, batch_id, payload_json, review_json, status, group_id, created_at, updated_at`

func scanDraft(row interface{ Scan(dest ...any) error }) (*AIDraft, error) {
	var d AIDraft
	var familyID sql.NullString
	var payload, review string
	if err := row.Scan(&d.ID, &familyID, &d.BatchID, &payload, &review, &d.Status,
		&d.GroupID, &d.CreatedAt, &d.UpdatedAt); err != nil {
		return nil, err
	}
	d.FamilyID = ns(familyID)
	d.Question = json.RawMessage(payload)
	d.Review = json.RawMessage(review)
	return &d, nil
}

// CreateDrafts 把一次 AI 生成的题目整批落成待审草稿。
func (s *Store) CreateDrafts(batchID string, familyID *string, questions, reviews []json.RawMessage) ([]AIDraft, error) {
	if batchID == "" || len(questions) == 0 {
		return nil, fmt.Errorf("empty draft batch")
	}
	now := TS(Now())
	out := make([]AIDraft, 0, len(questions))
	for i, q := range questions {
		review := json.RawMessage(`{}`)
		if i < len(reviews) && len(reviews[i]) > 0 {
			review = reviews[i]
		}
		id := uuid.NewString()
		if _, err := s.DB.Exec(`INSERT INTO ai_drafts (id, family_id, batch_id, payload_json, review_json,
			status, group_id, created_at, updated_at) VALUES (?,?,?,?,?,'pending','',?,?)`,
			id, familyID, batchID, string(q), string(review), now, now); err != nil {
			return nil, err
		}
		out = append(out, AIDraft{
			ID: id, FamilyID: familyID, BatchID: batchID, Question: q, Review: review,
			Status: "pending", CreatedAt: now, UpdatedAt: now,
		})
	}
	return out, nil
}

func (s *Store) ListDrafts(familyID, status string, page, pageSize int) ([]AIDraft, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	where := "1=1"
	args := []any{}
	if familyID != "" {
		where += " AND (family_id IS NULL OR family_id = ?)"
		args = append(args, familyID)
	}
	if status != "" {
		where += " AND status = ?"
		args = append(args, status)
	}
	var total int
	if err := s.DB.QueryRow(`SELECT COUNT(*) FROM ai_drafts WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	queryArgs := append(append([]any{}, args...), pageSize, (page-1)*pageSize)
	rows, err := s.DB.Query(`SELECT `+draftColumns+` FROM ai_drafts WHERE `+where+
		` ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?`, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []AIDraft{}
	for rows.Next() {
		d, err := scanDraft(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *d)
	}
	return out, total, rows.Err()
}

func (s *Store) DraftByID(id, familyID string) (*AIDraft, error) {
	query := `SELECT ` + draftColumns + ` FROM ai_drafts WHERE id = ?`
	args := []any{id}
	if familyID != "" {
		query += ` AND (family_id IS NULL OR family_id = ?)`
		args = append(args, familyID)
	}
	return scanDraft(s.DB.QueryRow(query, args...))
}

func (s *Store) UpdateDraftReview(id string, review json.RawMessage) error {
	_, err := s.DB.Exec(`UPDATE ai_drafts SET review_json = ?, updated_at = ? WHERE id = ? AND status = 'pending'`,
		string(review), TS(Now()), id)
	return err
}

func (s *Store) RejectDraft(id string) error {
	_, err := s.DB.Exec(`UPDATE ai_drafts SET status = 'rejected', updated_at = ? WHERE id = ? AND status = 'pending'`,
		TS(Now()), id)
	return err
}

// ApproveDraft 在单个事务里完成「写正式题库 → 加入题组 → 标记草稿已审批」。
// 任何一步失败都整体回滚，绝不会留下没有题目的题组或没被标记的草稿。
func (s *Store) ApproveDraft(draftID string, in QuestionInput, groupID string, familyID *string) (*Question, error) {
	tx, err := s.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var status string
	if err := tx.QueryRow(`SELECT status FROM ai_drafts WHERE id = ?`, draftID).Scan(&status); err != nil {
		return nil, err
	}
	if status != "pending" {
		return nil, fmt.Errorf("draft is not pending")
	}

	id := uuid.NewString()
	if _, err := tx.Exec(`INSERT INTO questions (id, family_id, subject, grade, type, stem, options_json,
		answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,'active','ai',?)`,
		id, familyID, in.Subject, in.Grade, in.Type, in.Stem, mustJSON(in.Options),
		mustJSON(answerPayload{CorrectIndex: in.CorrectIndex}), in.Explanation, in.Difficulty,
		in.Chapter, in.Topic, normalizeStars(in.Stars), TS(Now())); err != nil {
		return nil, err
	}
	if groupID != "" {
		var pos int
		if err := tx.QueryRow(`SELECT COALESCE(MAX(position), -1) + 1 FROM question_group_items WHERE group_id = ?`, groupID).Scan(&pos); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(`INSERT OR IGNORE INTO question_group_items (group_id, question_id, position) VALUES (?,?,?)`,
			groupID, id, pos); err != nil {
			return nil, err
		}
	}
	if _, err := tx.Exec(`UPDATE ai_drafts SET status = 'approved', group_id = ?, updated_at = ? WHERE id = ?`,
		groupID, TS(Now()), draftID); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.QuestionByID(id)
}
