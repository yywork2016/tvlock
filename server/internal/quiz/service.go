package quiz

import (
	"database/sql"
	"errors"
	"math/rand"
	"sort"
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
	outcomes, err := s.st.RecentOutcomes(child.ID, now.Add(-repeatWindow))
	if err != nil {
		return nil, err
	}

	// 出题顺序：没做过的新题 → 最近做错的题 → 已经答对过的题。
	// 之前只用「24 小时内是否做过」一刀切，题池小（或家长只配了十几道的题组）时
	// 会退化成全池随机，答对的题也会立刻再出现，看起来就是「题目重复」。
	pool := orderCandidates(candidates, outcomes, s.st.LastServedQuestion(device.ID, child.ID))
	return &Pick{shuffle(&pool[0]), kind}, nil
}

// repeatWindow 是判断「这题最近做没做过」的时间窗。
// 窗口内答对过的题降到最后一档，只有新题和错题都出完了才会轮候。
const repeatWindow = 24 * time.Hour

// 出题分档：数字越小越优先。
const (
	tierFresh   = iota // 窗口内没做过（新题）
	tierWrong          // 窗口内做过，但最近一次答错：允许重复，用来纠错
	tierCorrect        // 窗口内做过且最近一次答对：其他题都出完了才轮候
)

// orderCandidates 把候选池按「新题 → 错题 → 答对过的题」排好序返回。
//
// 这样做的原因：原来只按 24h/6h 冷却过滤，题池一旦不足（家长只配了十几道题的题组、
// 或孩子一晚上答了很多道），过滤结果为空就会退回全池随机，刚答对的题马上又出现。
// 现在的口径是：
//   - 新题优先，保证孩子一直在做没见过的题；
//   - 新题出完时只重复「最近一次答错」的题，答对的题不再出现；
//   - 全部答对过才进入最后档，且同档内按作答时间从早到晚轮转，避免同一道题刷屏；
//   - excludeID（刚下发的那道）只要还有别的选择就一定排除，杜绝连续重复。
func orderCandidates(candidates []store.Question, outcomes map[string]store.AnsweredOutcome, excludeID string) []store.Question {
	pick := make([]store.Question, 0, len(candidates))
	for _, q := range candidates {
		if excludeID != "" && q.ID == excludeID {
			continue
		}
		pick = append(pick, q)
	}
	if len(pick) == 0 {
		pick = append(pick, candidates...)
	}

	// 先整体打乱：新题之间保持随机，同档内作答时间相同的题也有随机性。
	rand.Shuffle(len(pick), func(i, j int) { pick[i], pick[j] = pick[j], pick[i] })

	type ranked struct {
		question store.Question
		tier     int
		at       time.Time
	}
	items := make([]ranked, len(pick))
	for i, q := range pick {
		outcome, answered := outcomes[q.ID]
		tier := tierFresh
		if answered {
			tier = tierWrong
			if outcome.Correct {
				tier = tierCorrect
			}
		}
		items[i] = ranked{question: q, tier: tier, at: outcome.At}
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].tier != items[j].tier {
			return items[i].tier < items[j].tier
		}
		if items[i].tier == tierFresh {
			return false // 新题保持打乱后的随机顺序
		}
		// 错题 / 答对过的题：越久没碰的越靠前，形成轮转而不是死磕同一道。
		return items[i].at.Before(items[j].at)
	})

	out := make([]store.Question, len(items))
	for i, item := range items {
		out[i] = item.question
	}
	return out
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
	outcomes, err := s.st.RecentOutcomes(child.ID, store.Now().Add(-repeatWindow))
	if err != nil {
		return nil, err
	}
	pool := orderCandidates(candidates, outcomes, "")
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
