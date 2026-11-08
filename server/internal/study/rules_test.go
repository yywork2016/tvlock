package study

import (
	"testing"
	"time"
)

func TestRequiredCorrect(t *testing.T) {
	cases := []struct {
		size  int
		ratio float64
		want  int
	}{
		{5, 0.6, 3},
		{2, 0.5, 1},
		{3, 1, 3},
		{3, 0.01, 1},
		{0, 0.8, 0},
		{20, 2, 20},
	}
	for _, c := range cases {
		if got := RequiredCorrect(c.size, c.ratio); got != c.want {
			t.Errorf("RequiredCorrect(%d,%v) = %d, want %d", c.size, c.ratio, got, c.want)
		}
	}
}

func TestReviewDueSequence(t *testing.T) {
	now := time.Date(2026, 11, 8, 2, 0, 0, 0, time.UTC)
	level := 0
	wantDays := []float64{1, 6, 12, 24, 48, 60}
	for i, days := range wantDays {
		next, due := ReviewDue(now, level, true)
		got := due.Sub(now).Hours() / 24
		if got < days-0.01 || got > days+0.01 {
			t.Fatalf("step %d: interval = %v days, want %v", i, got, days)
		}
		if next != i+1 {
			t.Fatalf("step %d: level = %d, want %d", i, next, i+1)
		}
		level = next
	}
	// 答错立刻回落到 level 0、10 分钟后再练。
	level, due := ReviewDue(now, 4, false)
	if level != 0 || due.Sub(now) != 10*time.Minute {
		t.Fatalf("wrong answer schedule: level=%d due=%v", level, due.Sub(now))
	}
}

func TestPracticeAdded(t *testing.T) {
	added, remain := PracticeAdded(5, 2, 1)
	if added != 2 || remain != 1 {
		t.Fatalf("PracticeAdded(5,2,1) = %d,%d", added, remain)
	}
	if added, remain := PracticeAdded(5, 0, 1); added != 0 || remain != 5 {
		t.Fatalf("disabled threshold must leave accum untouched: %d,%d", added, remain)
	}
	if added, remain := PracticeAdded(1, 3, 2); added != 0 || remain != 1 {
		t.Fatalf("below threshold: %d,%d", added, remain)
	}
}

func TestRewardRules(t *testing.T) {
	stars := [5]int{1, 2, 3, 4, 5}
	if got := RewardForCorrect(false, stars, 5); got != 0 {
		t.Fatalf("star reward disabled should be 0, got %d", got)
	}
	if got := RewardForCorrect(true, stars, 5); got != 5 {
		t.Fatalf("5-star question should grant 5 minutes, got %d", got)
	}
	if got := RewardForCorrect(true, stars, 99); got != 3 {
		t.Fatalf("invalid stars should fall back to 3, got %d", got)
	}
	if got := GroupReward(false, 99, 10); got != 10 {
		t.Fatalf("fixed group reward = %d", got)
	}
	if got := GroupReward(true, 12, 10); got != 12 {
		t.Fatalf("accumulated star reward = %d", got)
	}
	if !UsesGroups("group") || UsesGroups("free") || UsesGroups("streak") {
		t.Fatal("UsesGroups must only accept group mode")
	}
}
