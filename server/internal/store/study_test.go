package store

import (
	"testing"
	"time"
)

var studyNow = time.Date(2026, 11, 8, 2, 0, 0, 0, time.UTC) // 上海 10:00

func groupPlan() StudyPlan {
	p := DefaultStudyPlan()
	p.Mode = "group"
	p.DailyGroups = 2
	p.GroupSize = 2
	p.PassRatio = 0.5
	p.GroupRewardMinutes = 10
	return p
}

// 默认配置必须让存量设备保持原样，学习计划所有能力默认关闭。
func TestStudyPlanDefaultsAndPersistence(t *testing.T) {
	st := openTestStore(t)
	cfg, err := st.Config("dev-study-1")
	if err != nil {
		t.Fatalf("config: %v", err)
	}
	if cfg.StudyPlan.Mode != "free" || cfg.StudyPlan.Enabled() {
		t.Fatalf("default plan should be inert: %+v", cfg.StudyPlan)
	}
	want := groupPlan()
	want.SpacedRepeat = true
	want.PracticeWrongThreshold = 3
	cfg.StudyPlan = want
	if err := st.SaveConfig("dev-study-1", cfg); err != nil {
		t.Fatalf("save: %v", err)
	}
	got, err := st.Config("dev-study-1")
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if got.StudyPlan.Mode != "group" || !got.StudyPlan.SpacedRepeat ||
		got.StudyPlan.PracticeWrongThreshold != 3 || got.StudyPlan.DailyGroups != 2 {
		t.Fatalf("study plan did not round-trip: %+v", got.StudyPlan)
	}
	// 老库空串也要能读出合法默认值，不能被零值锁死。
	if _, err := st.DB.Exec(`UPDATE device_configs SET study_plan_json = '' WHERE device_id = ?`, "dev-study-1"); err != nil {
		t.Fatal(err)
	}
	legacy, err := st.Config("dev-study-1")
	if err != nil {
		t.Fatalf("legacy config: %v", err)
	}
	if legacy.StudyPlan.GroupSize != 5 || legacy.StudyPlan.PassRatio <= 0 {
		t.Fatalf("legacy plan not normalized: %+v", legacy.StudyPlan)
	}
}

// 按组闯关：任务规则在开始时固定，答对比例达标才通过，奖励只能领一次。
func TestStudyGroupTaskPassAndClaimOnce(t *testing.T) {
	st := openTestStore(t)
	p := groupPlan()
	today, err := st.StudyToday("child-1", "", p, studyNow)
	if err != nil {
		t.Fatalf("today: %v", err)
	}
	if today.Day.GroupsTarget != 2 || today.CurrentTask == nil || today.CurrentTask.Seq != 1 {
		t.Fatalf("unexpected day/task: %+v %+v", today.Day, today.CurrentTask)
	}
	if today.CurrentTask.Size != 2 || today.CurrentTask.RequiredCorrect != 1 {
		t.Fatalf("task rule not frozen: %+v", today.CurrentTask)
	}
	// 任务进行中改配置，已开始的一组仍用旧规则。
	p.GroupSize = 9
	if _, err := st.RecordStudyAnswer("child-1", "q1", 3, true, "normal", "", groupPlan(), studyNow); err != nil {
		t.Fatalf("answer 1: %v", err)
	}
	mid, _ := st.StudyToday("child-1", "", p, studyNow)
	if mid.CurrentTask == nil || mid.CurrentTask.Size != 2 || mid.CurrentTask.Answered != 1 {
		t.Fatalf("in-flight task changed: %+v", mid.CurrentTask)
	}
	out, err := st.RecordStudyAnswer("child-1", "q2", 3, true, "normal", "", groupPlan(), studyNow)
	if err != nil {
		t.Fatalf("answer 2: %v", err)
	}
	if !out.TaskPassed || !out.RewardReady || out.RewardMinutes != 10 {
		t.Fatalf("expected pass + 10min reward: %+v", out)
	}
	reward, err := st.ClaimStudyReward("child-1", studyNow)
	if err != nil {
		t.Fatalf("claim: %v", err)
	}
	if reward.Minutes != 10 {
		t.Fatalf("first claim = %d, want 10", reward.Minutes)
	}
	again, err := st.ClaimStudyReward("child-1", studyNow)
	if err != nil {
		t.Fatalf("claim again: %v", err)
	}
	if again.Minutes != 0 {
		t.Fatalf("duplicate claim granted %d minutes", again.Minutes)
	}
	done, _ := st.StudyToday("child-1", "", p, studyNow)
	if done.Day.GroupsDone != 1 || done.Day.GroupsPassed != 1 || done.GroupsRemaining != 1 {
		t.Fatalf("day progress wrong: %+v", done.Day)
	}
}

// 累计加练池：答错累计触发、答对逐道扣除；池未清空时不许领奖，也不开新组。
func TestPracticePoolBlocksRewardUntilDrained(t *testing.T) {
	st := openTestStore(t)
	base := groupPlan() // 不开启新增加练
	// 先完整通过一组，产生一条待领奖励。
	if _, err := st.RecordStudyAnswer("child-2", "ok1", 3, true, "normal", "", base, studyNow); err != nil {
		t.Fatal(err)
	}
	out, err := st.RecordStudyAnswer("child-2", "ok2", 3, true, "normal", "", base, studyNow)
	if err != nil {
		t.Fatal(err)
	}
	if !out.TaskPassed || !out.RewardReady {
		t.Fatalf("clean pass should make reward ready: %+v", out)
	}

	// 累计答错 4 次，阈值 2 / 每次加 1 道 -> 2 道加练题，奖励被反向冻结。
	p := groupPlan()
	p.PracticeWrongThreshold = 2
	p.PracticeAddCount = 1
	for i := 0; i < 4; i++ {
		if _, err := st.RecordStudyAnswer("child-2", "bad"+string(rune('a'+i)), 3, false, "normal", "", p, studyNow); err != nil {
			t.Fatalf("wrong answer %d: %v", i, err)
		}
	}
	view, err := st.StudyToday("child-2", "", p, studyNow)
	if err != nil {
		t.Fatalf("today: %v", err)
	}
	if view.PracticePending != 2 {
		t.Fatalf("practice pending = %d, want 2", view.PracticePending)
	}
	if view.RewardReady || !view.PracticeGate {
		t.Fatalf("reward must be frozen and no new group may start: %+v", view)
	}
	if current, _ := st.StudyToday("child-2", "", p, studyNow); current.CurrentTask != nil {
		t.Fatalf("new group opened while practice pool has debt: %+v", current.CurrentTask)
	}
	blocked, err := st.ClaimStudyReward("child-2", studyNow)
	if err != nil {
		t.Fatal(err)
	}
	if blocked.Minutes != 0 {
		t.Fatalf("claimed %d minutes while pool not empty", blocked.Minutes)
	}

	// 关闭新增加练后，既有待做题仍要一道道还；答错不扣，答对扣一。
	p.PracticeWrongThreshold = 0
	if out, err := st.RecordStudyAnswer("child-2", "e1", 3, false, "practice", "", p, studyNow); err != nil {
		t.Fatal(err)
	} else if out.Pending != 2 {
		t.Fatalf("wrong practice answer must not clear pending: %+v", out)
	}
	for i := 0; i < 2; i++ {
		out, err := st.RecordStudyAnswer("child-2", "e2", 3, true, "practice", "", p, studyNow)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 && out.RewardReady {
			t.Fatal("reward ready before pool drained")
		}
		if i == 1 && (!out.RewardReady || out.RewardMinutes != 10) {
			t.Fatalf("reward should unlock after pool drained: %+v", out)
		}
	}
	claimed, err := st.ClaimStudyReward("child-2", studyNow)
	if err != nil || claimed.Minutes != 10 {
		t.Fatalf("final claim = %+v, err %v", claimed, err)
	}
}

// 每日进度零点重置，加练池与复习熟练度跨天保留。
func TestPracticePoolSurvivesDayRollover(t *testing.T) {
	st := openTestStore(t)
	p := groupPlan()
	p.PracticeWrongThreshold = 2
	p.PracticeAddCount = 1
	for i := 0; i < 2; i++ {
		if _, err := st.RecordStudyAnswer("child-5", "q"+string(rune('a'+i)), 3, false, "normal", "", p, studyNow); err != nil {
			t.Fatal(err)
		}
	}
	nextDay := studyNow.Add(24 * time.Hour)
	tomorrow, err := st.StudyToday("child-5", "", p, nextDay)
	if err != nil {
		t.Fatalf("next day: %v", err)
	}
	if tomorrow.Day.GroupsDone != 0 || tomorrow.PracticePending != 1 {
		t.Fatalf("day should reset but pool must persist: %+v pending=%d", tomorrow.Day, tomorrow.PracticePending)
	}
	if tomorrow.CurrentTask != nil {
		t.Fatal("new group must not start while yesterday's practice debt remains")
	}
}

// SM-2 简化：答对 1 天 -> 6 天 -> 逐级延长，答错回落 10 分钟；关闭开关后进度保留。
func TestSpacedRepeatProgressionAndPersistence(t *testing.T) {
	st := openTestStore(t)
	p := groupPlan()
	p.SpacedRepeat = true
	out, err := st.RecordStudyAnswer("child-3", "q-review", 3, true, "review", "", p, studyNow)
	if err != nil {
		t.Fatalf("first correct: %v", err)
	}
	first, err := time.Parse(tsLayout, out.NextReviewAt)
	if err != nil {
		t.Fatalf("parse due: %v", err)
	}
	if d := first.Sub(studyNow); d < 23*time.Hour || d > 25*time.Hour {
		t.Fatalf("first interval = %v, want ~24h", d)
	}
	out, _ = st.RecordStudyAnswer("child-3", "q-review", 3, true, "review", "", p, studyNow)
	second, _ := time.Parse(tsLayout, out.NextReviewAt)
	if d := second.Sub(studyNow); d < 5*24*time.Hour || d > 7*24*time.Hour {
		t.Fatalf("second interval = %v, want ~6d", d)
	}
	out, _ = st.RecordStudyAnswer("child-3", "q-review", 3, false, "review", "", p, studyNow)
	back, _ := time.Parse(tsLayout, out.NextReviewAt)
	if d := back.Sub(studyNow); d < 9*time.Minute || d > 11*time.Minute {
		t.Fatalf("wrong answer interval = %v, want ~10min", d)
	}
	reviews, err := st.StudyReviews("child-3", 10)
	if err != nil || len(reviews) != 1 {
		t.Fatalf("reviews: %v %+v", err, reviews)
	}
	if reviews[0].ReviewCount != 3 || reviews[0].Level != 0 || reviews[0].LastCorrect {
		t.Fatalf("review state wrong: %+v", reviews[0])
	}
	// 关闭开关后进度不被清空，重新打开时接着走。
	off, _ := st.StudyToday("child-3", "", groupPlan(), studyNow)
	if off.ReviewDue < 0 {
		t.Fatal("negative due count")
	}
	still, _ := st.StudyReviews("child-3", 10)
	if len(still) != 1 || still[0].ReviewCount != 3 {
		t.Fatalf("review progress lost when disabled: %+v", still)
	}
}

// serve.context 必须能回读，判分链路依赖它区分加练题与普通题。
func TestServeContextRoundTrip(t *testing.T) {
	st := openTestStore(t)
	id, err := st.CreateServeWithContext("dev-1", "child-4", "q-1", 2, "practice")
	if err != nil {
		t.Fatalf("create serve: %v", err)
	}
	if got := st.ServeContext(id); got != "practice" {
		t.Fatalf("serve context = %q", got)
	}
	if got := st.ServeContext("missing"); got != "normal" {
		t.Fatalf("missing serve should fall back to normal, got %q", got)
	}
}
