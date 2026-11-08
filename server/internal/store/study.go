package store

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"kidslock/server/internal/study"
)

// 学习计划状态机。所有写操作都在单个事务内完成（ answer -> 任务进度 ->
// 加练池 -> 复习排期 -> 奖励记录 ），避免弱网重试时出现「题算过了但池没扣」。
// 连接数被限制为 1，因此事务内一律用 tx.*，不能再开 s.DB.Query，否则自锁。

func ensureStudyDay(tx dbtx, childID, date string, target int, now time.Time) (StudyDay, error) {
	var d StudyDay
	if _, err := tx.Exec(`INSERT OR IGNORE INTO study_days (child_id, usage_date, groups_target,
		groups_done, groups_passed, questions_answered, questions_correct, reward_minutes, updated_at)
		VALUES (?,?,?,0,0,0,0,0,?)`, childID, date, target, TS(now)); err != nil {
		return d, err
	}
	err := tx.QueryRow(`SELECT child_id, usage_date, groups_target, groups_done, groups_passed,
		questions_answered, questions_correct, reward_minutes FROM study_days
		WHERE child_id = ? AND usage_date = ?`, childID, date).
		Scan(&d.ChildID, &d.Date, &d.GroupsTarget, &d.GroupsDone, &d.GroupsPassed,
			&d.QuestionsAnswered, &d.QuestionsCorrect, &d.RewardMinutes)
	return d, err
}

// currentTask 返回当前未结算的组任务；今日组数未满时按当前配置创建新任务。
// 任务一旦创建就把题量/答对比例/奖励口径固定下来，中途改配置只影响下一组。
// blockNew=true 表示加练池还有欠账：此时即便今日组数未满也不开新组，
// 让孩子先把待做题清完（StudyOnTV：通过普通任务后继续完成加练题）。
func currentTask(tx dbtx, childID, date, groupID string, plan StudyPlan, day StudyDay, blockNew bool, now time.Time) (*StudyTask, error) {
	var t StudyTask
	var completed sql.NullString
	err := tx.QueryRow(`SELECT id, child_id, usage_date, seq, group_id, size, required_correct,
		answered, correct, reward_minutes, status, completed_at FROM study_tasks
		WHERE child_id = ? AND usage_date = ? AND status = 'active' ORDER BY seq DESC LIMIT 1`, childID, date).
		Scan(&t.ID, &t.ChildID, &t.Date, &t.Seq, &t.GroupID, &t.Size, &t.RequiredCorrect,
			&t.Answered, &t.Correct, &t.RewardMinutes, &t.Status, &completed)
	if err == nil {
		t.CompletedAt = ns(completed)
		return &t, nil
	}
	if err != sql.ErrNoRows {
		return nil, err
	}
	target := day.GroupsTarget
	if blockNew || !study.UsesGroups(plan.Mode) || target <= 0 || day.GroupsDone >= target {
		return nil, nil
	}
	size := plan.GroupSize
	if size <= 0 {
		size = 5
	}
	t = StudyTask{
		ID:              uuid.NewString(),
		ChildID:         childID,
		Date:            date,
		Seq:             day.GroupsDone + 1,
		GroupID:         groupID,
		Size:            size,
		RequiredCorrect: study.RequiredCorrect(size, plan.PassRatio),
		Status:          "active",
	}
	if _, err := tx.Exec(`INSERT INTO study_tasks (id, child_id, usage_date, seq, group_id, size,
		required_correct, answered, correct, reward_minutes, status, created_at, completed_at)
		VALUES (?,?,?,?,?,?,?,0,0,0,'active',?,NULL)`,
		t.ID, t.ChildID, t.Date, t.Seq, t.GroupID, t.Size, t.RequiredCorrect, TS(now)); err != nil {
		return nil, err
	}
	return &t, nil
}

func poolRow(tx dbtx, childID string, now time.Time) (PracticePool, error) {
	p := PracticePool{ChildID: childID}
	if _, err := tx.Exec(`INSERT OR IGNORE INTO study_practice_pool (child_id, pending, wrong_accum, updated_at)
		VALUES (?,0,0,?)`, childID, TS(now)); err != nil {
		return p, err
	}
	err := tx.QueryRow(`SELECT pending, wrong_accum FROM study_practice_pool WHERE child_id = ?`, childID).
		Scan(&p.Pending, &p.WrongAccum)
	return p, err
}

func dueReviewCount(tx dbtx, childID string, now time.Time) int {
	var n int
	if err := tx.QueryRow(`SELECT COUNT(1) FROM question_reviews r JOIN questions q ON q.id = r.question_id
		WHERE r.child_id = ? AND r.due_at <= ? AND q.status = 'active'`, childID, TS(now)).Scan(&n); err != nil {
		return 0
	}
	return n
}

// unclaimedReward 返回尚未领取的奖励总额；加练池未清空时一律不视为可领。
func unclaimedReward(tx dbtx, childID, date string, pending int) int {
	if pending > 0 {
		return 0
	}
	var n int
	if err := tx.QueryRow(`SELECT COALESCE(SUM(minutes),0) FROM study_rewards
		WHERE child_id = ? AND usage_date = ? AND claimed_at = ''`, childID, date).Scan(&n); err != nil {
		return 0
	}
	return n
}

func studyTarget(plan StudyPlan) int {
	if !study.UsesGroups(plan.Mode) {
		return 0
	}
	return plan.DailyGroups
}

// StudyToday 返回今日计划快照；首次访问会懒创建当日进度与第一个组任务。
// 自然日以 Asia/Shanghai 为准，零点自动换 key，加练池与复习进度不在日期维度里，跨天保留。
func (s *Store) StudyToday(childID, groupID string, plan StudyPlan, now time.Time) (*StudyToday, error) {
	date := DayKey(now)
	tx, err := s.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	day, err := ensureStudyDay(tx, childID, date, studyTarget(plan), now)
	if err != nil {
		return nil, err
	}
	pool, err := poolRow(tx, childID, now)
	if err != nil {
		return nil, err
	}
	task, err := currentTask(tx, childID, date, groupID, plan, day, pool.Pending > 0, now)
	if err != nil {
		return nil, err
	}
	reward := unclaimedReward(tx, childID, date, pool.Pending)
	view := &StudyToday{
		Date:            date,
		Mode:            plan.Mode,
		Enabled:         plan.Enabled(),
		Day:             day,
		CurrentTask:     task,
		GroupsRemaining: maxInt(0, day.GroupsTarget-day.GroupsDone),
		PracticePending: pool.Pending,
		PracticeGate:    pool.Pending > 0 && task == nil,
		WrongAccum:      pool.WrongAccum,
		ReviewDue:       dueReviewCount(tx, childID, now),
		RewardMinutes:   reward,
		RewardReady:     reward > 0,
		DailyLimitHit:   day.GroupsDone >= day.GroupsTarget && day.GroupsTarget > 0,
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return view, nil
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// RecordStudyAnswer 在判分之后结算一次作答。kind 来自 question_serves.context，
// 服务端权威，客户端无法把加练题报成普通题来提前领奖。
func (s *Store) RecordStudyAnswer(childID, questionID string, stars int, correct bool, kind string,
	groupID string, plan StudyPlan, now time.Time, attemptID ...string) (*StudyOutcome, error) {
	if kind == "" {
		kind = "normal"
	}
	if kind != "normal" && kind != "practice" && kind != "review" {
		return nil, fmt.Errorf("invalid study answer kind %q", kind)
	}
	date := DayKey(now)
	ledgerKey := ""
	if len(attemptID) > 0 {
		ledgerKey = attemptID[0]
	}
	if ledgerKey == "" {
		// 未带服务端 attempt id 的调用（如离线脚本/单测）不做去重，各自独立结算。
		ledgerKey = uuid.NewString()
	}
	tx, err := s.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// 判分若已落库但学习计划结算失败，重发时 InsertAttempt 会回放旧结果；
	// 这里凭 attempt_id 识别重放，避免重复扣加练池或重复累计奖励。
	res, err := tx.Exec(`INSERT OR IGNORE INTO study_answer_ledger (attempt_id, created_at) VALUES (?,?)`,
		ledgerKey, TS(now))
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		pool, perr := poolRow(tx, childID, now)
		if perr != nil {
			return nil, perr
		}
		ready := unclaimedReward(tx, childID, date, pool.Pending)
		if err := tx.Commit(); err != nil {
			return nil, err
		}
		return &StudyOutcome{Kind: kind, Pending: pool.Pending, RewardReady: ready > 0, RewardMinutes: ready}, nil
	}

	day, err := ensureStudyDay(tx, childID, date, studyTarget(plan), now)
	if err != nil {
		return nil, err
	}
	pool, err := poolRow(tx, childID, now)
	if err != nil {
		return nil, err
	}
	task, err := currentTask(tx, childID, date, groupID, plan, day, pool.Pending > 0, now)
	if err != nil {
		return nil, err
	}

	out := &StudyOutcome{Kind: kind}
	correctInt := 0
	if correct {
		correctInt = 1
	}

	// 1) 当日累计（含加练/复习题，让家长报告里的答题量不漏计）。
	if _, err := tx.Exec(`UPDATE study_days SET questions_answered = questions_answered + 1,
		questions_correct = questions_correct + ?, updated_at = ? WHERE child_id = ? AND usage_date = ?`,
		correctInt, TS(now), childID, date); err != nil {
		return nil, err
	}

	// 2) 间隔重复：只在开关打开时推进熟练度；关闭期间已积累的排期原样保留。
	if plan.SpacedRepeat {
		var level int
		err := tx.QueryRow(`SELECT level FROM question_reviews WHERE child_id = ? AND question_id = ?`,
			childID, questionID).Scan(&level)
		if err != nil && err != sql.ErrNoRows {
			return nil, err
		}
		nextLevel, due := study.ReviewDue(now, level, correct)
		out.NextReviewAt = TS(due)
		if _, err := tx.Exec(`INSERT INTO question_reviews (child_id, question_id, level, due_at,
			review_count, last_correct, updated_at) VALUES (?,?,?,?,1,?,?)
			ON CONFLICT(child_id, question_id) DO UPDATE SET level = excluded.level,
			due_at = excluded.due_at, review_count = question_reviews.review_count + 1,
			last_correct = excluded.last_correct, updated_at = excluded.updated_at`,
			childID, questionID, nextLevel, TS(due), correctInt, TS(now)); err != nil {
			return nil, err
		}
	}

	// 3) 加练池：答错累计（加练题答错同样累计），达到阈值批量增加待做；
	//    答对一道加练题扣一道。关闭新增加练后，既有待做题仍要逐道清完。
	if !correct {
		pool.WrongAccum++
		added, remain := study.PracticeAdded(pool.WrongAccum, plan.PracticeWrongThreshold, plan.PracticeAddCount)
		pool.WrongAccum = remain
		pool.Pending += added
	} else if kind == "practice" && pool.Pending > 0 {
		pool.Pending--
	}
	if _, err := tx.Exec(`UPDATE study_practice_pool SET pending = ?, wrong_accum = ?, updated_at = ?
		WHERE child_id = ?`, pool.Pending, pool.WrongAccum, TS(now), childID); err != nil {
		return nil, err
	}
	out.Pending = pool.Pending

	// 4) 普通任务结算：加练题与复习题都不占组任务额度，也不参与星级奖励。
	if task != nil && kind != "practice" {
		rewardDelta := 0
		if correct {
			rewardDelta = study.RewardForCorrect(plan.StarRewardEnabled, plan.StarMinutes, stars)
		}
		answered := task.Answered + 1
		taskCorrect := task.Correct + correctInt
		reward := task.RewardMinutes + rewardDelta
		if answered >= task.Size {
			passed := taskCorrect >= task.RequiredCorrect
			status := "failed"
			finalReward := 0
			if passed {
				status = "passed"
				finalReward = study.GroupReward(plan.StarRewardEnabled, reward, plan.GroupRewardMinutes)
			}
			if _, err := tx.Exec(`UPDATE study_tasks SET answered = ?, correct = ?, reward_minutes = ?,
				status = ?, completed_at = ? WHERE id = ?`,
				answered, taskCorrect, finalReward, status, TS(now), task.ID); err != nil {
				return nil, err
			}
			if _, err := tx.Exec(`UPDATE study_days SET groups_done = groups_done + 1,
				groups_passed = groups_passed + ?, updated_at = ? WHERE child_id = ? AND usage_date = ?`,
				boolInt(passed), TS(now), childID, date); err != nil {
				return nil, err
			}
			out.TaskPassed = passed
			// 奖励先落一条待领记录；只有池子清空后才允许领取（unclaimedReward 把关）。
			if passed && finalReward > 0 {
				if _, err := tx.Exec(`INSERT OR IGNORE INTO study_rewards (id, child_id, usage_date,
					task_id, minutes, claimed_at, created_at) VALUES (?,?,?,?,?,'',?)`,
					uuid.NewString(), childID, date, task.ID, finalReward, TS(now)); err != nil {
					return nil, err
				}
			}
		} else {
			if _, err := tx.Exec(`UPDATE study_tasks SET answered = ?, correct = ?, reward_minutes = ? WHERE id = ?`,
				answered, taskCorrect, reward, task.ID); err != nil {
				return nil, err
			}
		}
	}

	ready := unclaimedReward(tx, childID, date, pool.Pending)
	out.RewardReady = ready > 0
	out.RewardMinutes = ready
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

// ClaimStudyReward 幂等领取：同一批奖励只能领一次，且必须已清空加练池。
// 返回 minutes=0 表示当前没有可领奖励（调用方不应据此解锁时长）。
func (s *Store) ClaimStudyReward(childID string, now time.Time) (*StudyReward, error) {
	date := DayKey(now)
	tx, err := s.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	pool, err := poolRow(tx, childID, now)
	if err != nil {
		return nil, err
	}
	minutes := unclaimedReward(tx, childID, date, pool.Pending)
	if minutes <= 0 {
		return &StudyReward{ChildID: childID, Date: date, Minutes: 0}, tx.Commit()
	}
	if _, err := tx.Exec(`UPDATE study_rewards SET claimed_at = ?
		WHERE child_id = ? AND usage_date = ? AND claimed_at = ''`, TS(now), childID, date); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(`UPDATE study_days SET reward_minutes = reward_minutes + ?, updated_at = ?
		WHERE child_id = ? AND usage_date = ?`, minutes, TS(now), childID, date); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &StudyReward{ChildID: childID, Date: date, Minutes: minutes, ClaimedAt: TS(now)}, nil
}

// DueReviewQuestion 取最早到期的复习题；与错题本回流互不干扰，
// 只在家长打开「间隔重复」时由出题服务调用。
func (s *Store) DueReviewQuestion(childID string, subjects []string, familyID string, now time.Time) (*Question, error) {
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
	query := fmt.Sprintf(`SELECT %s FROM question_reviews r JOIN questions q ON q.id = r.question_id
		WHERE r.child_id = ? AND r.due_at <= ? AND q.status = 'active'
		AND q.subject IN (%s) AND (q.family_id IS NULL OR q.family_id = ? OR q.family_id = ?)
		ORDER BY r.due_at ASC LIMIT 1`, questionColumnsQ, strings.Join(placeholders, ","))
	return scanQuestion(s.DB.QueryRow(query, args...))
}

// PracticeQuestion 给加练池挑一道「最近答错」的题，比从全库随机抽更有针对性。
// 没有错题时返回 sql.ErrNoRows，出题服务会回退到常规候选池。
// 这里刻意不改 question_reviews.due_at：SM-2 排期只能由真实作答更新，
// 否则设备反复取题不作答会把熟练度越推越远。
func (s *Store) PracticeQuestion(childID string, subjects []string, familyID string) (*Question, error) {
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
	query := fmt.Sprintf(`SELECT %s FROM wrong_questions w JOIN questions q
		ON q.id = w.question_id AND q.source = w.question_source
		WHERE w.child_id = ? AND w.status = 'pending' AND q.status = 'active'
		AND q.subject IN (%s) AND (q.family_id IS NULL OR q.family_id = ? OR q.family_id = ?)
		ORDER BY w.last_wrong_at DESC, w.question_id ASC LIMIT 1`,
		questionColumnsQ, strings.Join(placeholders, ","))
	return scanQuestion(s.DB.QueryRow(query, args...))
}

// StudyReviews 给家长/后台看复习排期。
func (s *Store) StudyReviews(childID string, limit int) ([]QuestionReview, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.DB.Query(`SELECT child_id, question_id, level, due_at, review_count, last_correct
		FROM question_reviews WHERE child_id = ? ORDER BY due_at ASC LIMIT ?`, childID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []QuestionReview{}
	for rows.Next() {
		var r QuestionReview
		var lastCorrect int
		if err := rows.Scan(&r.ChildID, &r.QuestionID, &r.Level, &r.DueAt, &r.ReviewCount, &lastCorrect); err != nil {
			return nil, err
		}
		r.LastCorrect = lastCorrect == 1
		out = append(out, r)
	}
	return out, rows.Err()
}

// CreateServeWithContext 记录题目下发语境，判分时回查，防止客户端改写题目性质。
func (s *Store) CreateServeWithContext(deviceID, childID, questionID string, correctIndex int, context string) (string, error) {
	if context == "" {
		context = "normal"
	}
	id := uuid.NewString()
	_, err := s.DB.Exec(`INSERT INTO question_serves (id, device_id, child_id, question_id,
		correct_index, served_at, context) VALUES (?,?,?,?,?,?,?)`,
		id, deviceID, childID, questionID, correctIndex, TS(Now()), context)
	if err != nil {
		return "", err
	}
	return id, nil
}

// StudyChildren 给运营后台的下拉框提供孩子列表（运营管理台可跨家庭查看）。
func (s *Store) StudyChildren(limit int) ([]Child, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	rows, err := s.DB.Query(`SELECT id, family_id, name, grade, avatar FROM children
		ORDER BY created_at DESC, id ASC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Child{}
	for rows.Next() {
		var c Child
		var avatar sql.NullString
		if err := rows.Scan(&c.ID, &c.FamilyID, &c.Name, &c.Grade, &avatar); err != nil {
			return nil, err
		}
		c.Avatar = ns(avatar)
		out = append(out, c)
	}
	return out, rows.Err()
}

// ServeContext 读回下发语境；老数据没有该列值时按 normal 处理。
func (s *Store) ServeContext(serveID string) string {
	var ctx string
	if err := s.DB.QueryRow(`SELECT context FROM question_serves WHERE id = ?`, serveID).Scan(&ctx); err != nil {
		return "normal"
	}
	if ctx == "" {
		return "normal"
	}
	return ctx
}
