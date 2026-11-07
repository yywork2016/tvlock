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

// 年级体系：0 幼儿 / 1-6 小学 / 7 初一 / 8 初二 / 9 初三。
// 初中段本年级无题时先复用八上题库（8），避免旧「初中=7」档案升级后掉到小学题。
func TestScopeGrades(t *testing.T) {
	cases := []struct {
		grade int
		want  []int
	}{
		{0, []int{0}},
		{3, []int{3, 2, 1}},
		{6, []int{6, 5, 4, 3, 2, 1}},
		{7, []int{7, 8, 9, 6, 5, 4, 3, 2, 1}},
		{8, []int{8, 7, 9, 6, 5, 4, 3, 2, 1}},
		{9, []int{9, 8, 7, 6, 5, 4, 3, 2, 1}},
	}
	for _, tc := range cases {
		got := scopeGrades(tc.grade)
		if len(got) != len(tc.want) {
			t.Fatalf("grade %d: got %v, want %v", tc.grade, got, tc.want)
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Fatalf("grade %d: got %v, want %v", tc.grade, got, tc.want)
			}
		}
		if got[0] != tc.grade {
			t.Errorf("grade %d: first candidate must be the child's own grade, got %v", tc.grade, got)
		}
	}
}
