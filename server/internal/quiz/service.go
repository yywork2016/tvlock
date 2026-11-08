package quiz

import (
	"database/sql"
	"errors"
	"math/rand"
	"time"

	"kidslock/server/internal/store"
)

var ErrNoQuestion = errors.New("no question available")

type Service struct {
	st *store.Store
}

func New(st *store.Store) *Service { return &Service{st: st} }

// Pick 是带语境的出题结果。Kind 决定判分之后如何结算学习计划：
//
//	normal   计入组任务、参与星级奖励
//	practice 只用于偿还加练池，不占组任务、不奖励时长
//	review   间隔重复到期题，按普通题计任务，同时推进熟练度
type Pick struct {
	Question *store.Question
	Kind     string
}

// Next 保留旧签名，供不需要学习计划语境的调用方（含整组下发）使用。
func (s *Service) Next(device *store.Device, child *store.Child, cfg *store.Config) (*store.Question, error) {
	p, err := s.NextWithContext(device, child, cfg)
	if err != nil {
		return nil, err
	}
	return p.Question, nil
}

// NextWithContext 按 R-02 出题，并在其后叠加「学习计划」层：
// 家长必考 → 到期错题 → 间隔重复到期题 → 加练池欠账 → 常规候选池。
// 默认配置 plan.Enabled()==false 时完全走原链路，存量设备行为不变。
func (s *Service) NextWithContext(device *store.Device, child *store.Child, cfg *store.Config) (*Pick, error) {
	now := store.Now()
	familyID := ""
	if device.FamilyID != nil {
		familyID = *device.FamilyID
	}

	// 优先级 1：家长标记「下次必考」，本轮只出现一次。
	if cfg.PinnedQuestionID != "" {
		q, err := s.st.QuestionByID(cfg.PinnedQuestionID)
		s.st.ClearPinnedQuestion(device.ID)
		if err == nil && q.Status == "active" && subjectEnabled(cfg.Subjects, q.Subject) && familyVisible(q, familyID) {
			return &Pick{shuffle(q), "normal"}, nil
		}
	}

	// 优先级 1.5：家长在错题本里点「下次必考」的题。
	// 与优先级 1 的区别是：这一题是错题本里的题，标记存在 wrong_questions.pinned。
	if cfg.WrongReview {
		q, err := s.st.PinnedWrongQuestion(child.ID, cfg.Subjects, familyID)
		if err == nil {
			s.st.ClearWrongPinned(child.ID, q.ID)
			return &Pick{shuffle(q), "normal"}, nil
		}
		if err != sql.ErrNoRows {
			return nil, err
		}
	}

	// 优先级 2：到期错题，每轮最多 1 题。
	if cfg.WrongReview {
		q, err := s.st.DueWrongQuestion(child.ID, cfg.Subjects, familyID, now)
		if err == nil {
			// 出题后先顺延复习时间，避免 TV 反复取题不作答时永远卡在同一道错题。
			// 真正作答时 InsertAttempt 会按对错重新计算 24h / 48h。
			s.st.DeferWrongReview(child.ID, q.ID, now.Add(10*time.Minute))
			return &Pick{shuffle(q), "normal"}, nil
		}
		if err != sql.ErrNoRows {
			return nil, err
		}
	}

	kind := "normal"
	var preferred *store.Question
	if cfg.StudyPlan.Enabled() {
		today, err := s.st.StudyToday(child.ID, cfg.QuestionGroupID, cfg.StudyPlan, now)
		if err != nil {
			return nil, err
		}
		// 优先级 3：间隔重复到期题优先于新题（StudyOnTV「先复习再补新题」）。
		if cfg.StudyPlan.SpacedRepeat && today.ReviewDue > 0 {
			q, err := s.st.DueReviewQuestion(child.ID, cfg.Subjects, familyID, now)
			if err == nil {
				preferred, kind = q, "review"
			} else if err != sql.ErrNoRows {
				return nil, err
			}
		}
		// 优先级 4：普通任务已通过 / 组数已满 / 自由模式下，先还清加练池。
		// 优先挑孩子最近答错的题；没有错题时从常规候选池抽一道，仍标记 practice。
		if preferred == nil && today.PracticeGate {
			q, err := s.st.PracticeQuestion(child.ID, cfg.Subjects, familyID)
			if err == nil {
				preferred, kind = q, "practice"
			} else if err != sql.ErrNoRows {
				return nil, err
			} else {
				kind = "practice"
			}
		}
	}
	if preferred != nil {
		return &Pick{shuffle(preferred), kind}, nil
	}

	candidates, err := s.freshCandidates(device, child, cfg)
	if err != nil {
		return nil, err
	}
	seen, err := s.st.LastAnswered(child.ID, now.Add(-24*time.Hour))
	if err != nil {
		return nil, err
	}

	pool := filterCooldown(candidates, seen, 24*time.Hour)
	if len(pool) < 3 {
		pool = filterCooldown(candidates, seen, 6*time.Hour)
	}
	if len(pool) == 0 {
		pool = candidates
	}
	return &Pick{shuffle(&pool[rand.Intn(len(pool))]), kind}, nil
}

// freshCandidates 是「新题」候选池的唯一入口：
//   - 配置了题组时，只从该组内取题，且不再按年级降级，保证家长选的组就是孩子答的题；
//   - 未配置题组时维持原有「年级 ∩ 科目 → 初中段互借 → 逐级降小学」逻辑。
//
// 两种模式都会再应用难度过滤；题组内无可用题时返回 ErrNoQuestion，不偷偷回落到全库。
func (s *Service) freshCandidates(device *store.Device, child *store.Child, cfg *store.Config) ([]store.Question, error) {
	familyID := ""
	if device.FamilyID != nil {
		familyID = *device.FamilyID
	}

	var candidates []store.Question
	if cfg.QuestionGroupID != "" {
		var err error
		candidates, err = s.st.GroupQuestions(cfg.QuestionGroupID, familyID, cfg.Subjects)
		if err != nil {
			return nil, err
		}
	} else {
		var err error
		for _, grade := range scopeGrades(child.Grade) {
			candidates, err = s.st.InScopeQuestions(grade, cfg.Subjects, familyID)
			if err != nil {
				return nil, err
			}
			if len(candidates) > 0 {
				break
			}
		}
	}
	candidates = filterDifficulty(candidates, cfg.Difficulty)
	if len(candidates) == 0 {
		return nil, ErrNoQuestion
	}
	return candidates, nil
}

// NextGroup 一次给出一组题（按组闯关），供 TV / 小程序整组下发使用。
// 每题独立打乱选项，调用方仍需为每题分别创建 serve，判分口径与单题下发一致。
// 组内题量不足时返回全部可用题，不重复凑数。
func (s *Service) NextGroup(device *store.Device, child *store.Child, cfg *store.Config, count int) ([]store.Question, error) {
	if count <= 0 {
		count = cfg.GroupSize
	}
	if count <= 0 {
		count = 5
	}
	if count > 20 {
		count = 20
	}
	candidates, err := s.freshCandidates(device, child, cfg)
	if err != nil {
		return nil, err
	}
	seen, err := s.st.LastAnswered(child.ID, store.Now().Add(-24*time.Hour))
	if err != nil {
		return nil, err
	}
	pool := filterCooldown(candidates, seen, 24*time.Hour)
	if len(pool) < count {
		pool = filterCooldown(candidates, seen, 6*time.Hour)
	}
	if len(pool) == 0 {
		pool = candidates
	}
	rand.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	if len(pool) > count {
		pool = pool[:count]
	}
	out := make([]store.Question, 0, len(pool))
	for i := range pool {
		out = append(out, *shuffle(&pool[i]))
	}
	return out, nil
}

// scopeGrades 给出出题时的年级检索顺序：本年级优先，无题时逐级降级，避免锁屏空转。
//
// 年级体系：0 幼儿 / 1-6 小学 / 7 初一 / 8 初二 / 9 初三。目前内置题库只有
// 八上（grade=8），七上、九上题库尚未补齐。旧版把初中统一记作「初中 = 7」，
// 若不特殊处理，这些档案升级后会被当成初一、直接掉到小学题。因此初中段
// 在本年级无题时先复用初中题库（8 优先，其次 7、9），再降级到小学。
func scopeGrades(grade int) []int {
	grades := []int{grade}
	if grade >= 7 && grade <= 9 {
		for _, g := range []int{8, 7, 9} {
			if g != grade {
				grades = append(grades, g)
			}
		}
	}
	for g := minInt(grade-1, 6); g >= 1; g-- {
		if !containsInt(grades, g) {
			grades = append(grades, g)
		}
	}
	return grades
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func containsInt(values []int, target int) bool {
	for _, v := range values {
		if v == target {
			return true
		}
	}
	return false
}

// filterDifficulty 让家长设置的 easy/normal/hard 真正作用在服务端出题上。
// easy 只出简单题，normal 出简单+适中，hard 放开全部；题库不足时退回全集，
// 避免因为过滤导致「无题可答」把孩子永久锁在屏外。
func filterDifficulty(questions []store.Question, difficulty string) []store.Question {
	allowed := map[string]bool{"easy": true, "normal": true, "hard": true, "": true}
	switch difficulty {
	case "easy":
		allowed = map[string]bool{"easy": true, "": true}
	case "normal":
		allowed = map[string]bool{"easy": true, "normal": true, "": true}
	}
	out := make([]store.Question, 0, len(questions))
	for _, q := range questions {
		if allowed[q.Difficulty] {
			out = append(out, q)
		}
	}
	if len(out) == 0 {
		return questions
	}
	return out
}

func filterCooldown(questions []store.Question, seen map[string]time.Time, window time.Duration) []store.Question {
	cutoff := store.Now().Add(-window)
	out := make([]store.Question, 0, len(questions))
	for _, q := range questions {
		at, ok := seen[q.ID]
		if !ok || at.Before(cutoff) {
			out = append(out, q)
		}
	}
	return out
}

func subjectEnabled(subjects []string, subject string) bool {
	for _, s := range subjects {
		if s == subject {
			return true
		}
	}
	return false
}

func familyVisible(q *store.Question, familyID string) bool {
	return q.FamilyID == nil || *q.FamilyID == familyID
}

// shuffle 每次出题都打乱选项顺序，正确答案位置随之变化。
func shuffle(q *store.Question) *store.Question {
	out := *q
	out.Options = append([]string(nil), q.Options...)
	if len(out.Options) == 0 {
		return &out
	}
	correct := ""
	if q.CorrectIndex >= 0 && q.CorrectIndex < len(q.Options) {
		correct = q.Options[q.CorrectIndex]
	}
	rand.Shuffle(len(out.Options), func(i, j int) {
		out.Options[i], out.Options[j] = out.Options[j], out.Options[i]
	})
	out.CorrectIndex = 0
	for i, opt := range out.Options {
		if opt == correct {
			out.CorrectIndex = i
			break
		}
	}
	return &out
}
