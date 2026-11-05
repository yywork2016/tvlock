package quiz

import (
	"testing"

	"kidslock/server/internal/store"
)

func TestFilterDifficulty(t *testing.T) {
	questions := []store.Question{
		{ID: "easy_1", Difficulty: "easy"},
		{ID: "normal_1", Difficulty: "normal"},
		{ID: "hard_1", Difficulty: "hard"},
		{ID: "legacy_1", Difficulty: ""},
	}
	cases := []struct {
		difficulty string
		want       []string
	}{
		{"easy", []string{"easy_1", "legacy_1"}},
		{"normal", []string{"easy_1", "normal_1", "legacy_1"}},
		{"hard", []string{"easy_1", "normal_1", "hard_1", "legacy_1"}},
		{"", []string{"easy_1", "normal_1", "hard_1", "legacy_1"}},
	}
	for _, tc := range cases {
		got := filterDifficulty(questions, tc.difficulty)
		if len(got) != len(tc.want) {
			t.Fatalf("difficulty %q: got %d questions, want %d", tc.difficulty, len(got), len(tc.want))
		}
		for i := range got {
			if got[i].ID != tc.want[i] {
				t.Fatalf("difficulty %q: got %s at %d, want %s", tc.difficulty, got[i].ID, i, tc.want[i])
			}
		}
	}
}

func TestFilterDifficultyFallsBackWhenPoolEmpty(t *testing.T) {
	questions := []store.Question{{ID: "hard_only", Difficulty: "hard"}}
	got := filterDifficulty(questions, "easy")
	if len(got) != 1 || got[0].ID != "hard_only" {
		t.Fatalf("must not lock the child out when no matching difficulty exists: %+v", got)
	}
}
