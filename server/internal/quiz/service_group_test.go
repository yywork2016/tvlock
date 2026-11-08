package quiz

import (
	"path/filepath"
	"testing"

	"kidslock/server/internal/store"
)

func openQuizStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "quiz.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := st.SeedBuiltin(); err != nil {
		t.Fatalf("seed: %v", err)
	}
	return st
}

func groupFixture(t *testing.T, st *store.Store) (string, map[string]bool) {
	t.Helper()
	g, err := st.CreateGroup(store.GroupInput{
		Name: "单元测试题组", Subject: "math", Grade: 8, GroupSize: 3, PassRatio: 0.6,
	})
	if err != nil {
		t.Fatalf("create group: %v", err)
	}
	ids := map[string]bool{}
	for i := 0; i < 4; i++ {
		q, err := st.CreateQuestion(store.QuestionInput{
			Subject: "math", Grade: 8, Type: "choice",
			Stem:    "组内题 " + string(rune('A'+i)),
			Options: []string{"1", "2", "3", "4"}, CorrectIndex: i % 4,
			Difficulty: "normal", Status: "active",
		})
		if err != nil {
			t.Fatalf("create question: %v", err)
		}
		ids[q.ID] = true
	}
	ordered := make([]string, 0, len(ids))
	for id := range ids {
		ordered = append(ordered, id)
	}
	if _, err := st.AddGroupItems(g.ID, ordered); err != nil {
		t.Fatalf("add items: %v", err)
	}
	return g.ID, ids
}

func quizFixture() (*store.Device, *store.Child, *store.Config) {
	family := "family-quiz"
	device := &store.Device{ID: "dev-1", FamilyID: &family}
	child := &store.Child{ID: "child-1", FamilyID: family, Grade: 8}
	cfg := store.DefaultConfig()
	cfg.Subjects = []string{"math"}
	cfg.Difficulty = "normal"
	return device, child, &cfg
}

// 家长选定题组后，Next 只能出组内题，且不会因为「组内科目的题不够」偷偷回落到全库。
func TestNextUsesOnlySelectedGroup(t *testing.T) {
	st := openQuizStore(t)
	groupID, ids := groupFixture(t, st)
	device, child, cfg := quizFixture()
	cfg.QuestionGroupID = groupID
	svc := New(st)

	for i := 0; i < 8; i++ {
		q, err := svc.Next(device, child, cfg)
		if err != nil {
			t.Fatalf("next #%d: %v", i, err)
		}
		if !ids[q.ID] {
			t.Fatalf("next served %q which is outside the selected group", q.ID)
		}
	}
}

func TestNextGroupReturnsDistinctQuestionsWithOwnShuffledAnswers(t *testing.T) {
	st := openQuizStore(t)
	groupID, ids := groupFixture(t, st)
	device, child, cfg := quizFixture()
	cfg.QuestionGroupID = groupID
	svc := New(st)

	questions, err := svc.NextGroup(device, child, cfg, 3)
	if err != nil {
		t.Fatalf("next group: %v", err)
	}
	if len(questions) != 3 {
		t.Fatalf("got %d questions, want 3", len(questions))
	}
	seen := map[string]bool{}
	for _, q := range questions {
		if !ids[q.ID] {
			t.Fatalf("question %q is outside the group", q.ID)
		}
		if seen[q.ID] {
			t.Fatalf("question %q duplicated inside one group", q.ID)
		}
		seen[q.ID] = true
		if q.CorrectIndex < 0 || q.CorrectIndex >= len(q.Options) {
			t.Fatalf("question %q has invalid correct index %d", q.ID, q.CorrectIndex)
		}
	}
}

func TestEmptyGroupDoesNotFallBackToWholeBank(t *testing.T) {
	st := openQuizStore(t)
	device, child, cfg := quizFixture()
	// 指向一个不存在的题组：即使库里有 264 道内置题，也必须报无题。
	cfg.QuestionGroupID = "group-does-not-exist"
	svc := New(st)
	if _, err := svc.Next(device, child, cfg); err != ErrNoQuestion {
		t.Fatalf("Next err = %v, want ErrNoQuestion", err)
	}
	if _, err := svc.NextGroup(device, child, cfg, 3); err != ErrNoQuestion {
		t.Fatalf("NextGroup err = %v, want ErrNoQuestion", err)
	}
}

func TestFreshCandidatesUsesBuiltinGroupFromSeed(t *testing.T) {
	st := openQuizStore(t)
	groups, total, err := st.ListGroups("", store.GroupFilter{Grade: -1, Page: 1, PageSize: 5})
	if err != nil {
		t.Fatalf("list builtin groups: %v", err)
	}
	if total == 0 {
		t.Fatal("no builtin groups seeded")
	}
	device, child, cfg := quizFixture()
	cfg.QuestionGroupID = groups[0].ID
	cfg.Subjects = []string{groups[0].Subject}
	svc := New(st)
	candidates, err := svc.freshCandidates(device, child, cfg)
	if err != nil {
		t.Fatalf("fresh candidates: %v", err)
	}
	if len(candidates) == 0 {
		t.Fatal("seeded builtin group produced no candidates")
	}
	for _, q := range candidates {
		if q.Subject != groups[0].Subject || q.Grade != groups[0].Grade {
			t.Fatalf("candidate %+v does not match group metadata", q)
		}
	}
}
