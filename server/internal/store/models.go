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
	Version           int          `json:"version"`
	UpdatedAt         string       `json:"updated_at"`
	PinnedQuestionID  string       `json:"-"`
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
