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

// Next 按 R-02 出题：家长必考 → 到期错题 → 24h 未出现 → 按科目等权随机。
func (s *Service) Next(device *store.Device, child *store.Child, cfg *store.Config) (*store.Question, error) {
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
			return shuffle(q), nil
		}
	}

	// 优先级 2：到期错题，每轮最多 1 题。
	if cfg.WrongReview {
		q, err := s.st.DueWrongQuestion(child.ID, cfg.Subjects, familyID, now)
		if err == nil {
			return shuffle(q), nil
		}
		if err != sql.ErrNoRows {
			return nil, err
		}
	}

	// 优先级 3/4：年级 ∩ 科目候选集。
	candidates, err := s.st.InScopeQuestions(child.Grade, cfg.Subjects, familyID)
	if err != nil {
		return nil, err
	}
	if len(candidates) == 0 {
		// 当前年级题量不足时按年级降级，避免锁屏空转。
		for grade := child.Grade - 1; grade >= 1 && len(candidates) == 0; grade-- {
			candidates, err = s.st.InScopeQuestions(grade, cfg.Subjects, familyID)
			if err != nil {
				return nil, err
			}
		}
	}
	if len(candidates) == 0 {
		return nil, ErrNoQuestion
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
	return shuffle(&pool[rand.Intn(len(pool))]), nil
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
