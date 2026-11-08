package quiz

import (
	"testing"
	"time"

	"kidslock/server/internal/store"
)

// 默认配置下学习计划层必须完全透明：语境恒为 normal，也不生成组任务。
func TestNextWithContextIsInertByDefault(t *testing.T) {
	st := openQuizStore(t)
	device, child, cfg := quizFixture()
	svc := New(st)
	pick, err := svc.NextWithContext(device, child, cfg)
	if err != nil {
		t.Fatalf("next: %v", err)
	}
	if pick.Kind != "normal" || pick.Question == nil {
		t.Fatalf("unexpected pick: %+v", pick)
	}
	today, err := st.StudyToday(child.ID, "", cfg.StudyPlan, store.Now())
	if err != nil {
		t.Fatalf("today: %v", err)
	}
	if today.Day.GroupsTarget != 0 || today.CurrentTask != nil || today.Enabled {
		t.Fatalf("default plan must not create tasks: %+v", today)
	}
}

// 有加练欠账时，出题语境切到 practice，且不占用组任务额度。
func TestNextWithContextServesPracticeWhenPoolHasDebt(t *testing.T) {
	st := openQuizStore(t)
	device, child, cfg := quizFixture()
	cfg.StudyPlan.PracticeWrongThreshold = 2
	cfg.StudyPlan.PracticeAddCount = 1
	svc := New(st)
	now := store.Now()
	for i := 0; i < 2; i++ {
		if _, err := st.RecordStudyAnswer(child.ID, "q-debt-"+string(rune('a'+i)), 3, false,
			"normal", "", cfg.StudyPlan, now); err != nil {
			t.Fatalf("accumulate debt: %v", err)
		}
	}
	today, err := st.StudyToday(child.ID, "", cfg.StudyPlan, now)
	if err != nil {
		t.Fatalf("today: %v", err)
	}
	if !today.PracticeGate || today.PracticePending != 1 {
		t.Fatalf("practice gate should be on: %+v", today)
	}
	pick, err := svc.NextWithContext(device, child, cfg)
	if err != nil {
		t.Fatalf("next: %v", err)
	}
	if pick.Kind != "practice" || pick.Question == nil {
		t.Fatalf("expected a practice question, got %+v", pick)
	}
	if _, err := st.RecordStudyAnswer(child.ID, pick.Question.ID, pick.Question.Stars, true,
		pick.Kind, "", cfg.StudyPlan, now); err != nil {
		t.Fatalf("settle practice: %v", err)
	}
	after, _ := st.StudyToday(child.ID, "", cfg.StudyPlan, now)
	if after.PracticePending != 0 || after.PracticeGate {
		t.Fatalf("practice debt not cleared: %+v", after)
	}
}

// 间隔重复开启且有到期题时，复习题优先于常规新题。
func TestNextWithContextPrioritizesDueReview(t *testing.T) {
	st := openQuizStore(t)
	device, child, cfg := quizFixture()
	cfg.StudyPlan.SpacedRepeat = true
	svc := New(st)
	now := store.Now()

	// 用一道真实题建立复习排期，再把到期时间拨到过去，模拟「今天该复习了」。
	candidates, err := svc.freshCandidates(device, child, cfg)
	if err != nil || len(candidates) == 0 {
		t.Fatalf("no candidates: %v %d", err, len(candidates))
	}
	q := candidates[0]
	if _, err := st.RecordStudyAnswer(child.ID, q.ID, q.Stars, true, "review", "", cfg.StudyPlan, now); err != nil {
		t.Fatalf("seed review: %v", err)
	}
	if _, err := st.DB.Exec(`UPDATE question_reviews SET due_at = ?
		WHERE child_id = ? AND question_id = ?`, store.TS(now.Add(-time.Hour)), child.ID, q.ID); err != nil {
		t.Fatal(err)
	}
	pick, err := svc.NextWithContext(device, child, cfg)
	if err != nil {
		t.Fatalf("next: %v", err)
	}
	if pick.Kind != "review" || pick.Question.ID != q.ID {
		t.Fatalf("due review question not served: kind=%s id=%s want=%s", pick.Kind, pick.Question.ID, q.ID)
	}
}
