package store

import (
	"database/sql"
	"encoding/json"
	"time"
)

type User struct {
	ID        string `json:"id"`
	WxOpenID  string `json:"wx_openid"`
	Nickname  string `json:"nickname"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}

type Family struct {
	ID        string `json:"id"`
	OwnerID   string `json:"owner_id"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
}

type Child struct {
	ID       string  `json:"id"`
	FamilyID string  `json:"family_id"`
	Name     string  `json:"name"`
	Grade    int     `json:"grade"`
	Avatar   *string `json:"avatar,omitempty"`
}

type Device struct {
	ID               string  `json:"id"`
	FamilyID         *string `json:"family_id,omitempty"`
	ClientID         string  `json:"client_id"`
	DefaultChildID   *string `json:"default_child_id,omitempty"`
	Name             *string `json:"name,omitempty"`
	Model            *string `json:"model,omitempty"`
	Brand            *string `json:"brand,omitempty"`
	AndroidVersion   *string `json:"android_version,omitempty"`
	SDKInt           *int    `json:"sdk_int,omitempty"`
	AppVersion       *string `json:"app_version,omitempty"`
	Status           string  `json:"status"`
	LastSeenAt       *string `json:"last_seen_at,omitempty"`
	CapabilitiesJSON *string `json:"capabilities,omitempty"`
	CreatedAt        string  `json:"created_at"`
}

type Pairing struct {
	ID          string  `json:"id"`
	DeviceID    string  `json:"device_id"`
	Code        string  `json:"code"`
	ExpiresAt   string  `json:"expires_at"`
	UsedAt      *string `json:"used_at,omitempty"`
	BoundAt     *string `json:"bound_at,omitempty"`
	Attempts    int     `json:"attempts"`
	IssuedToken *string `json:"-"`
	CreatedAt   string  `json:"created_at"`
}

type OfflineRules struct {
	DurationScale   float64 `json:"duration_scale"`
	MaxRoundsPerDay int     `json:"max_rounds_per_day"`
}

type Penalty struct {
	Enabled         bool `json:"enabled"`
	MinutesPerWrong int  `json:"minutes_per_wrong"`
	MinMinutes      int  `json:"min_minutes"`
}

// StudyPlan 是「学习计划」的设备级配置，参考 StudyOnTV 的每日任务/加练/复习口径。
// 默认全部关闭（Mode=free），保证存量设备升级后答题行为完全不变；
// 家长按需逐项开启。配置以 JSON 存在 device_configs.study_plan_json。
type StudyPlan struct {
	// Mode: free 自由练习 / streak 连续答对（沿用既有 required_correct）
	// / group 按组闯关（每日固定组数、每组题量、答对比例过关）。
	Mode string `json:"mode"`
	// 每天最多做几组，零点按 Asia/Shanghai 自然日重置。
	DailyGroups int `json:"daily_groups"`
	// 一组几题、答对比例多少算过关；规则在任务开始时固定。
	GroupSize int     `json:"group_size"`
	PassRatio float64 `json:"pass_ratio"`
	// 每累计答错 N 题增加 M 道加练题；Threshold=0 表示关闭新增加练，
	// 但已产生的待做题仍须完成（与 StudyOnTV 一致）。
	PracticeWrongThreshold int `json:"practice_wrong_threshold"`
	PracticeAddCount       int `json:"practice_add_count"`
	// 开启后优先抽到期复习题；关闭只改抽题方式，已积累的熟练度不清除。
	SpacedRepeat bool `json:"spaced_repeat"`
	// 做完每日组数上限后停止出题（StudyOnTV「答完上限即锁定」）。
	// 默认关闭：旧版 TV 不认识奖励领取接口，强制熔断会把它锁在屏外。
	EnforceDailyGroups bool `json:"enforce_daily_groups"`
	// 按 1–5 星分别奖励分钟；关闭时按 GroupRewardMinutes 每组固定发放。
	StarRewardEnabled  bool   `json:"star_reward_enabled"`
	StarMinutes        [5]int `json:"star_minutes"`
	GroupRewardMinutes int    `json:"group_reward_minutes"`
}

func DefaultStudyPlan() StudyPlan {
	return StudyPlan{
		Mode:                   "free",
		DailyGroups:            3,
		GroupSize:              5,
		PassRatio:              0.6,
		PracticeWrongThreshold: 0,
		PracticeAddCount:       1,
		SpacedRepeat:           false,
		StarRewardEnabled:      false,
		StarMinutes:            [5]int{1, 2, 3, 4, 5},
		GroupRewardMinutes:     10,
	}
}

// Normalize 把任何来源（客户端 patch / 老库空串 / 手工改库）的计划收敛到合法范围，
// 避免 0 题组、负数奖励或未知模式把出题链路锁死。
func (p *StudyPlan) Normalize() {
	d := DefaultStudyPlan()
	switch p.Mode {
	case "free", "streak", "group":
	default:
		p.Mode = d.Mode
	}
	if p.DailyGroups < 1 || p.DailyGroups > 20 {
		p.DailyGroups = d.DailyGroups
	}
	if p.GroupSize < 1 || p.GroupSize > 20 {
		p.GroupSize = d.GroupSize
	}
	if p.PassRatio <= 0 || p.PassRatio > 1 {
		p.PassRatio = d.PassRatio
	}
	if p.PracticeWrongThreshold < 0 || p.PracticeWrongThreshold > 50 {
		p.PracticeWrongThreshold = d.PracticeWrongThreshold
	}
	if p.PracticeAddCount < 1 || p.PracticeAddCount > 10 {
		p.PracticeAddCount = d.PracticeAddCount
	}
	for i := range p.StarMinutes {
		if p.StarMinutes[i] < 0 || p.StarMinutes[i] > 60 {
			p.StarMinutes[i] = d.StarMinutes[i]
		}
	}
	if p.GroupRewardMinutes < 0 || p.GroupRewardMinutes > 120 {
		p.GroupRewardMinutes = d.GroupRewardMinutes
	}
}

// Enabled 表示是否有任何「学习计划」能力被打开；全关时出题与判分走原链路。
func (p StudyPlan) Enabled() bool {
	return p.Mode != "free" || p.PracticeWrongThreshold > 0 || p.SpacedRepeat
}

type Config struct {
	UnlockMinutes     int          `json:"unlock_minutes"`
	DailyLimitMinutes int          `json:"daily_limit_minutes"`
	Subjects          []string     `json:"subjects"`
	ShowTimer         string       `json:"show_timer"`
	Difficulty        string       `json:"difficulty"`
	ShowExplanation   bool         `json:"show_explanation"`
	WrongReview       bool         `json:"wrong_review"`
	Cooldown          bool         `json:"cooldown"`
	RequiredCorrect   int          `json:"required_correct"`
	WrongReduction    bool         `json:"wrong_reduction"`
	MasteryThreshold  int          `json:"mastery_threshold"`
	OfflineRules      OfflineRules `json:"offline_rules"`
	Penalty           Penalty      `json:"penalty"`
	// 题组模式：为空表示按年级/科目自由抽题；非空表示只从该组内出题。
	// GroupSize / PassRatio 是「一组几题、答对多少算过关」的按组闯关口径。
	QuestionGroupID string  `json:"question_group_id"`
	GroupSize       int     `json:"group_size"`
	PassRatio       float64 `json:"pass_ratio"`
	// 学习计划配置；老库没有该列时 Config() 会填默认值。
	StudyPlan StudyPlan `json:"study_plan"`
	// 答题解锁时段：只有落在 [ScheduleStart, ScheduleEnd) 之内，电视才要求答题解锁；
	// 其余时间静默关闭（不锁屏、不拦应用、不显示倒计时）。格式 "HH:MM"，每天生效。
	// 起止相同视为「全天」，start > end 表示跨零点（如 22:00-06:00）。
	ScheduleEnabled  bool   `json:"schedule_enabled"`
	ScheduleStart    string `json:"schedule_start"`
	ScheduleEnd      string `json:"schedule_end"`
	Version          int    `json:"version"`
	UpdatedAt        string `json:"updated_at"`
	PinnedQuestionID string `json:"-"`
}

func DefaultConfig() Config {
	return Config{
		UnlockMinutes:     10,
		DailyLimitMinutes: 60,
		Subjects:          []string{"math", "pinyin", "english", "poetry", "chinese", "physics", "ethics", "history", "geography", "biology"},
		ShowTimer:         "always",
		Difficulty:        "normal",
		ShowExplanation:   true,
		WrongReview:       true,
		Cooldown:          true,
		RequiredCorrect:   0,
		WrongReduction:    true,
		MasteryThreshold:  2,
		OfflineRules:      OfflineRules{DurationScale: 0.5, MaxRoundsPerDay: 3},
		Penalty:           Penalty{Enabled: true, MinutesPerWrong: 2, MinMinutes: 2},
		QuestionGroupID:   "",
		GroupSize:         5,
		PassRatio:         0.6,
		StudyPlan:         DefaultStudyPlan(),
		ScheduleEnabled:   false,
		ScheduleStart:     "17:00",
		ScheduleEnd:       "20:00",
		Version:           1,
	}
}

type Question struct {
	ID           string   `json:"id"`
	FamilyID     *string  `json:"family_id,omitempty"`
	Subject      string   `json:"subject"`
	Grade        int      `json:"grade"`
	Type         string   `json:"type"`
	Stem         string   `json:"stem"`
	Options      []string `json:"options"`
	CorrectIndex int      `json:"correct_index"`
	Explanation  string   `json:"explanation,omitempty"`
	Difficulty   string   `json:"difficulty,omitempty"`
	Source       string   `json:"source"`
	Status       string   `json:"status"`
	Chapter      string   `json:"chapter,omitempty"`
	Topic        string   `json:"topic,omitempty"`
	// 1–5 星，用于按星级奖励时长；老题默认 3 星。
	Stars int `json:"stars"`
}

// ---- 学习计划运行状态 ----

type StudyDay struct {
	ChildID           string `json:"child_id"`
	Date              string `json:"date"`
	GroupsTarget      int    `json:"groups_target"`
	GroupsDone        int    `json:"groups_done"`
	GroupsPassed      int    `json:"groups_passed"`
	QuestionsAnswered int    `json:"questions_answered"`
	QuestionsCorrect  int    `json:"questions_correct"`
	RewardMinutes     int    `json:"reward_minutes"`
}

type StudyTask struct {
	ID              string  `json:"id"`
	ChildID         string  `json:"child_id"`
	Date            string  `json:"date"`
	Seq             int     `json:"seq"`
	GroupID         string  `json:"group_id,omitempty"`
	Size            int     `json:"size"`
	RequiredCorrect int     `json:"required_correct"`
	Answered        int     `json:"answered"`
	Correct         int     `json:"correct"`
	RewardMinutes   int     `json:"reward_minutes"`
	Status          string  `json:"status"`
	CompletedAt     *string `json:"completed_at,omitempty"`
}

type PracticePool struct {
	ChildID    string `json:"child_id"`
	Pending    int    `json:"pending"`
	WrongAccum int    `json:"wrong_accum"`
}

type QuestionReview struct {
	ChildID     string `json:"child_id"`
	QuestionID  string `json:"question_id"`
	Level       int    `json:"level"`
	DueAt       string `json:"due_at"`
	ReviewCount int    `json:"review_count"`
	LastCorrect bool   `json:"last_correct"`
}

type StudyReward struct {
	ID        string `json:"id"`
	ChildID   string `json:"child_id"`
	Date      string `json:"date"`
	TaskID    string `json:"task_id"`
	Minutes   int    `json:"minutes"`
	ClaimedAt string `json:"claimed_at,omitempty"`
}

// StudyToday 是给 TV / 小程序 / 后台的今日计划快照。
type StudyToday struct {
	Date            string     `json:"date"`
	Mode            string     `json:"mode"`
	Enabled         bool       `json:"enabled"`
	Day             StudyDay   `json:"day"`
	CurrentTask     *StudyTask `json:"current_task,omitempty"`
	GroupsRemaining int        `json:"groups_remaining"`
	PracticePending int        `json:"practice_pending"`
	// PracticeGate 表示当前被加练池拦住：必须先还清待做题才会开始下一组。
	PracticeGate  bool `json:"practice_gate"`
	WrongAccum    int  `json:"wrong_accum"`
	ReviewDue     int  `json:"review_due"`
	RewardReady   bool `json:"reward_ready"`
	RewardMinutes int  `json:"reward_minutes"`
	DailyLimitHit bool `json:"daily_limit_hit"`
}

// StudyOutcome 是一次作答对学习计划产生的结算结果，随判分接口回给设备。
type StudyOutcome struct {
	Kind          string `json:"kind"`
	TaskPassed    bool   `json:"task_passed"`
	RewardReady   bool   `json:"reward_ready"`
	RewardMinutes int    `json:"reward_minutes"`
	Pending       int    `json:"practice_pending"`
	NextReviewAt  string `json:"next_review_at,omitempty"`
}

// QuestionGroup 是一组可整体复用的题目，参考 StudyOnTV 的「按组闯关」：
// GroupSize 表示一次下发几题，PassRatio 表示答对比例达到多少算过关。
type QuestionGroup struct {
	ID          string     `json:"id"`
	FamilyID    *string    `json:"family_id,omitempty"`
	Name        string     `json:"name"`
	Subject     string     `json:"subject"`
	Grade       int        `json:"grade"`
	Chapter     string     `json:"chapter,omitempty"`
	Description string     `json:"description,omitempty"`
	GroupSize   int        `json:"group_size"`
	PassRatio   float64    `json:"pass_ratio"`
	Source      string     `json:"source"`
	Status      string     `json:"status"`
	CreatedAt   string     `json:"created_at"`
	ItemCount   int        `json:"item_count"`
	Items       []Question `json:"items,omitempty"`
}

type AIDraft struct {
	ID        string          `json:"id"`
	FamilyID  *string         `json:"family_id,omitempty"`
	BatchID   string          `json:"batch_id"`
	Question  json.RawMessage `json:"question"`
	Review    json.RawMessage `json:"review"`
	Status    string          `json:"status"`
	GroupID   string          `json:"group_id,omitempty"`
	CreatedAt string          `json:"created_at"`
	UpdatedAt string          `json:"updated_at"`
}

type Attempt struct {
	ID              string `json:"id"`
	DeviceID        string `json:"device_id"`
	ChildID         string `json:"child_id"`
	QuestionID      string `json:"question_id"`
	QuestionSource  string `json:"question_source"`
	AnswerIndex     int    `json:"answer_index"`
	IsCorrect       bool   `json:"is_correct"`
	DurationMs      int    `json:"duration_ms"`
	AnsweredAt      string `json:"answered_at"`
	Offline         bool   `json:"offline"`
	ClientAttemptID string `json:"client_attempt_id"`
}

type Command struct {
	ID          string  `json:"id"`
	DeviceID    string  `json:"device_id"`
	Type        string  `json:"type"`
	PayloadJSON string  `json:"payload"`
	Status      string  `json:"status"`
	CreatedBy   string  `json:"created_by"`
	CreatedAt   string  `json:"created_at"`
	DeliveredAt *string `json:"delivered_at,omitempty"`
	AckedAt     *string `json:"acked_at,omitempty"`
	ExpiresAt   string  `json:"expires_at"`
	// ResultJSON 是设备回执（可能含 unsupported / reason），与指令 payload 分开存。
	ResultJSON      string `json:"result_json,omitempty"`
	ClientRequestID string `json:"client_request_id,omitempty"`
}

type DeviceState struct {
	DeviceID         string  `json:"device_id"`
	Phase            string  `json:"phase"`
	ChildID          *string `json:"child_id,omitempty"`
	RemainingSeconds int     `json:"remaining_seconds"`
	DailyUsedSeconds int     `json:"daily_used_seconds"`
	UpdatedAt        string  `json:"updated_at"`
}

func ns(v sql.NullString) *string {
	if !v.Valid {
		return nil
	}
	s := v.String
	return &s
}

func ni(v sql.NullInt64) *int {
	if !v.Valid {
		return nil
	}
	n := int(v.Int64)
	return &n
}

func tsPtr(v sql.NullString) *string { return ns(v) }

func mustJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "null"
	}
	return string(b)
}

func TSPtr(t time.Time) *string {
	s := TS(t)
	return &s
}
