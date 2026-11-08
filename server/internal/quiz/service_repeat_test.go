package quiz

import (
	"testing"

	"kidslock/server/internal/store"
)

// answer 模拟一次真实作答，写入 attempts 供出题侧判断「这题做对过还是做错过」。
func answer(t *testing.T, st *store.Store, childID, questionID string, correct bool) {
	t.Helper()
	_, _, err := st.InsertAttempt(store.Attempt{
		ID:              "att-" + questionID + "-" + map[bool]string{true: "ok", false: "bad"}[correct],
		DeviceID:        "dev-1",
		ChildID:         childID,
		QuestionID:      questionID,
		QuestionSource:  "admin",
		AnswerIndex:     0,
		IsCorrect:       correct,
		AnsweredAt:      store.TS(store.Now()),
		ClientAttemptID: "catt-" + questionID + "-" + map[bool]string{true: "ok", false: "bad"}[correct],
	}, 2)
	if err != nil {
		t.Fatalf("insert attempt: %v", err)
	}
}

// 答对过的题不该在还有新题时重复出现——这是「题目重复」最直观的形态。
func TestNextSkipsCorrectAnswerWhileFreshRemain(t *testing.T) {
	st := openQuizStore(t)
	groupID, ids := groupFixture(t, st)
	device, child, cfg := quizFixture()
	cfg.QuestionGroupID = groupID
	svc := New(st)

	var correctID string
	for id := range ids {
		correctID = id
		break
	}
	answer(t, st, child.ID, correctID, true)

	for i := 0; i < 12; i++ {
		q, err := svc.Next(device, child, cfg)
		if err != nil {
			t.Fatalf("next #%d: %v", i, err)
		}
		if q.ID == correctID {
			t.Fatalf("next #%d served the already-correct question %q while fresh ones remain", i, q.ID)
		}
	}
}

// 新题出完后优先重复错题，答对的题继续不出现。
func TestNextPrefersWrongQuestionWhenNoFreshLeft(t *testing.T) {
	st := openQuizStore(t)
	device, child, cfg := quizFixture()
	cfg.QuestionGroupID = mustGroup(t, st, cfg, 3)
	svc := New(st)

	questions := groupQuestions(t, st, cfg.QuestionGroupID)
	if len(questions) != 3 {
		t.Fatalf("group has %d questions, want 3", len(questions))
	}
	answer(t, st, child.ID, questions[0], true)
	answer(t, st, child.ID, questions[1], true)
	answer(t, st, child.ID, questions[2], false)

	for i := 0; i < 8; i++ {
		q, err := svc.Next(device, child, cfg)
		if err != nil {
			t.Fatalf("next #%d: %v", i, err)
		}
		if q.ID != questions[2] {
			t.Fatalf("next #%d served %q, want the only wrong question %q", i, q.ID, questions[2])
		}
	}
}

// 全部答对过时允许轮转，但不能紧接着重复刚下发的那道。
func TestNextAvoidsImmediateRepeatWhenAllAnsweredCorrect(t *testing.T) {
	st := openQuizStore(t)
	device, child, cfg := quizFixture()
	cfg.QuestionGroupID = mustGroup(t, st, cfg, 2)
	svc := New(st)

	questions := groupQuestions(t, st, cfg.QuestionGroupID)
	for _, qid := range questions {
		answer(t, st, child.ID, qid, true)
	}
	// 模拟上一轮刚把 questions[0] 下发出去。
	if _, err := st.CreateServe(device.ID, child.ID, questions[0], 0); err != nil {
		t.Fatalf("create serve: %v", err)
	}

	got, err := svc.Next(device, child, cfg)
	if err != nil {
		t.Fatalf("next: %v", err)
	}
	if got.ID == questions[0] {
		t.Fatalf("served the just-served question %q again", got.ID)
	}
}

// 整组下发同样遵守分层：新题优先，答对过的排到最后。
func TestNextGroupPrefersFreshThenWrong(t *testing.T) {
	st := openQuizStore(t)
	device, child, cfg := quizFixture()
	cfg.QuestionGroupID = mustGroup(t, st, cfg, 3)
	svc := New(st)

	questions := groupQuestions(t, st, cfg.QuestionGroupID)
	answer(t, st, child.ID, questions[0], true)
	answer(t, st, child.ID, questions[1], false)

	group, err := svc.NextGroup(device, child, cfg, 2)
	if err != nil {
		t.Fatalf("next group: %v", err)
	}
	got := map[string]bool{}
	for _, q := range group {
		got[q.ID] = true
	}
	if got[questions[0]] {
		t.Fatalf("group included the already-correct question %q", questions[0])
	}
	if !got[questions[1]] || !got[questions[2]] {
		t.Fatalf("group = %v, want wrong question + fresh question", got)
	}
}

func mustGroup(t *testing.T, st *store.Store, cfg *store.Config, n int) string {
	t.Helper()
	g, err := st.CreateGroup(store.GroupInput{Name: "重复题用例", Subject: "math", Grade: 8, GroupSize: n, PassRatio: 0.6})
	if err != nil {
		t.Fatalf("create group: %v", err)
	}
	ids := make([]string, 0, n)
	for i := 0; i < n; i++ {
		q, err := st.CreateQuestion(store.QuestionInput{
			Subject: "math", Grade: 8, Type: "choice",
			Stem:         "重复题 " + string(rune('A'+i)),
			Options:      []string{"1", "2", "3", "4"},
			CorrectIndex: 0,
			Difficulty:   "normal", Status: "active",
		})
		if err != nil {
			t.Fatalf("create question: %v", err)
		}
		ids = append(ids, q.ID)
	}
	if _, err := st.AddGroupItems(g.ID, ids); err != nil {
		t.Fatalf("add items: %v", err)
	}
	cfg.Subjects = []string{"math"}
	return g.ID
}

func groupQuestions(t *testing.T, st *store.Store, groupID string) []string {
	t.Helper()
	items, err := st.GroupQuestions(groupID, "", nil)
	if err != nil {
		t.Fatalf("group questions: %v", err)
	}
	out := make([]string, 0, len(items))
	for _, q := range items {
		out = append(out, q.ID)
	}
	return out
}
