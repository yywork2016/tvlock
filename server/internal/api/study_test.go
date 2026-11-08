package api_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"kidslock/server/internal/store"
)

func studyPlanPayload() gin.H {
	return gin.H{
		"mode":                     "group",
		"daily_groups":             2,
		"group_size":               2,
		"pass_ratio":               0.5,
		"practice_wrong_threshold": 2,
		"practice_add_count":       1,
		"spaced_repeat":            true,
		"star_reward_enabled":      false,
		"star_minutes":             []int{1, 2, 3, 4, 5},
		"group_reward_minutes":     10,
	}
}

type studyTodayDTO struct {
	Date            string `json:"date"`
	Mode            string `json:"mode"`
	PracticeGate    bool   `json:"practice_gate"`
	PracticePending int    `json:"practice_pending"`
	RewardReady     bool   `json:"reward_ready"`
	RewardMinutes   int    `json:"reward_minutes"`
	ReviewDue       int    `json:"review_due"`
	Day             struct {
		GroupsTarget int `json:"groups_target"`
		GroupsDone   int `json:"groups_done"`
		GroupsPassed int `json:"groups_passed"`
	} `json:"day"`
	CurrentTask *struct {
		Size            int `json:"size"`
		RequiredCorrect int `json:"required_correct"`
	} `json:"current_task"`
}

func studyTodayData(t *testing.T, raw json.RawMessage) studyTodayDTO {
	t.Helper()
	var d struct {
		Today studyTodayDTO `json:"today"`
	}
	if err := json.Unmarshal(raw, &d); err != nil {
		t.Fatalf("decode study today: %s (%v)", raw, err)
	}
	return d.Today
}

// 配置下发、非法值拒绝、家长端与设备端今日计划读取。
func TestStudyPlanConfigAndTodayAPI(t *testing.T) {
	ts := newTestServer(t)
	parent, device, deviceID, childID := bindDeviceForTest(t, ts, "study-plan-parent", "tv-study-1")

	bad := studyPlanPayload()
	bad["mode"] = "unknown"
	ts.mustCall("PUT", "/v1/devices/"+deviceID+"/config", parent,
		gin.H{"study_plan": bad}, 400)

	saved := ts.mustCall("PUT", "/v1/devices/"+deviceID+"/config", parent,
		gin.H{"study_plan": studyPlanPayload()}, 200)
	var cfgView struct {
		StudyPlan store.StudyPlan `json:"study_plan"`
	}
	if err := json.Unmarshal(saved.Data, &cfgView); err != nil {
		t.Fatalf("decode config: %v", err)
	}
	if cfgView.StudyPlan.Mode != "group" || cfgView.StudyPlan.DailyGroups != 2 || !cfgView.StudyPlan.SpacedRepeat {
		t.Fatalf("study plan not persisted: %+v", cfgView.StudyPlan)
	}

	// 电视拉配置也要能拿到学习计划，否则离线时无法展示今日进度。
	devCfg := ts.mustCall("GET", "/v1/device/config", device, nil, 200)
	if !strings.Contains(string(devCfg.Data), `"study_plan"`) || !strings.Contains(string(devCfg.Data), `"mode":"group"`) {
		t.Fatalf("device config missing study_plan: %s", devCfg.Data)
	}

	parentToday := studyTodayData(t, ts.mustCall("GET",
		"/v1/study/today?child_id="+childID+"&device_id="+deviceID, parent, nil, 200).Data)
	if parentToday.Day.GroupsTarget != 2 || parentToday.CurrentTask == nil || parentToday.CurrentTask.Size != 2 {
		t.Fatalf("unexpected parent study today: %+v", parentToday)
	}
	deviceToday := studyTodayData(t, ts.mustCall("GET",
		"/v1/device/study/today?child_id="+childID, device, nil, 200).Data)
	if deviceToday.Mode != "group" || deviceToday.Day.GroupsTarget != 2 {
		t.Fatalf("unexpected device study today: %+v", deviceToday)
	}
	// 换一个不存在的孩子必须被拒绝，不能读到别家的计划。
	ts.mustCall("GET", "/v1/study/today?child_id=not-mine", parent, nil, 404)
}

type quizQuestionDTO struct {
	ID           string   `json:"id"`
	Options      []string `json:"options"`
	CorrectIndex int      `json:"correct_index"`
	ServeID      string   `json:"serve_id"`
	Stars        int      `json:"stars"`
}

func answerOne(t *testing.T, ts *testServer, device, childID string, correct bool, seq int) (envelope, quizQuestionDTO) {
	t.Helper()
	next := ts.mustCall("POST", "/v1/device/quiz/next", device, gin.H{"child_id": childID}, 200)
	var nextData struct {
		Question     quizQuestionDTO `json:"question"`
		QuestionKind string          `json:"question_kind"`
	}
	if err := json.Unmarshal(next.Data, &nextData); err != nil {
		t.Fatalf("decode quiz next: %s (%v)", next.Data, err)
	}
	q := nextData.Question
	idx := q.CorrectIndex
	if !correct && len(q.Options) > 0 {
		idx = (q.CorrectIndex + 1) % len(q.Options)
	}
	result := ts.mustCall("POST", "/v1/device/attempts/check", device, gin.H{
		"child_id":          childID,
		"question_id":       q.ID,
		"serve_id":          q.ServeID,
		"answer_index":      idx,
		"client_attempt_id": fmt.Sprintf("study-catt-%d", seq),
	}, 200)
	return result, q
}

// 端到端：按组答对 -> 奖励可领且只能领一次；重复提交同一答案不重复结算。
func TestStudyGroupRewardLifecycleAPI(t *testing.T) {
	ts := newTestServer(t)
	parent, device, deviceID, childID := bindDeviceForTest(t, ts, "study-reward-parent", "tv-study-2")
	plan := studyPlanPayload()
	plan["practice_wrong_threshold"] = 0
	plan["spaced_repeat"] = false
	ts.mustCall("PUT", "/v1/devices/"+deviceID+"/config", parent, gin.H{"study_plan": plan}, 200)

	first, _ := answerOne(t, ts, device, childID, true, 1)
	second, q2 := answerOne(t, ts, device, childID, true, 2)
	if !strings.Contains(string(first.Data), `"is_correct":true`) {
		t.Fatalf("first answer not graded correct: %s", first.Data)
	}
	if !strings.Contains(string(second.Data), `"task_passed":true`) || !strings.Contains(string(second.Data), `"reward_ready":true`) {
		t.Fatalf("group pass did not unlock reward: %s", second.Data)
	}

	claim := ts.mustCall("POST", "/v1/device/study/reward", device, gin.H{"child_id": childID}, 200)
	if !strings.Contains(string(claim.Data), `"minutes":10`) {
		t.Fatalf("first claim should grant 10 minutes: %s", claim.Data)
	}
	again := ts.mustCall("POST", "/v1/device/study/reward", device, gin.H{"child_id": childID}, 200)
	if !strings.Contains(string(again.Data), `"minutes":0`) {
		t.Fatalf("duplicate claim must grant nothing: %s", again.Data)
	}

	// 用同一个 client_attempt_id 重发，判分应回放，学习计划不得再记一次组完成。
	replay := ts.mustCall("POST", "/v1/attempts", device, gin.H{
		"child_id":          childID,
		"question_id":       q2.ID,
		"answer_index":      q2.CorrectIndex,
		"client_attempt_id": "study-catt-2",
	}, 200)
	if !strings.Contains(string(replay.Data), `"duplicate":true`) {
		t.Fatalf("expected idempotent replay: %s", replay.Data)
	}
	today := studyTodayData(t, ts.mustCall("GET", "/v1/device/study/today?child_id="+childID, device, nil, 200).Data)
	if today.Day.GroupsDone != 1 || today.Day.GroupsPassed != 1 {
		t.Fatalf("replay changed group progress: %+v", today.Day)
	}
}

// 可选熔断：做完每日组数上限后停止出题；加练池有欠账时仍允许还债。
func TestStudyDailyGateEnforcementAPI(t *testing.T) {
	ts := newTestServer(t)
	parent, device, deviceID, childID := bindDeviceForTest(t, ts, "study-gate-parent", "tv-study-4")
	plan := studyPlanPayload()
	plan["daily_groups"] = 1
	plan["group_size"] = 1
	plan["pass_ratio"] = 1
	plan["practice_wrong_threshold"] = 0
	plan["enforce_daily_groups"] = true
	ts.mustCall("PUT", "/v1/devices/"+deviceID+"/config", parent, gin.H{"study_plan": plan}, 200)

	answerOne(t, ts, device, childID, true, 20)
	status, env := ts.call("POST", "/v1/device/quiz/next", device, gin.H{"child_id": childID})
	if status != 409 || env.Code != 40902 {
		t.Fatalf("daily group limit should stop questions: status=%d code=%d body=%s", status, env.Code, env.Data)
	}

	// 关闭开关后立刻恢复出题，验证它确实是可选增量能力。
	plan["enforce_daily_groups"] = false
	ts.mustCall("PUT", "/v1/devices/"+deviceID+"/config", parent, gin.H{"study_plan": plan}, 200)
	ts.mustCall("POST", "/v1/device/quiz/next", device, gin.H{"child_id": childID}, 200)
}

// 答错累计产生加练欠账后：奖励冻结、新组不开始、出题切到 practice 语境。
func TestStudyPracticeGateAPI(t *testing.T) {
	ts := newTestServer(t)
	parent, device, deviceID, childID := bindDeviceForTest(t, ts, "study-practice-parent", "tv-study-3")
	ts.mustCall("PUT", "/v1/devices/"+deviceID+"/config", parent,
		gin.H{"study_plan": studyPlanPayload()}, 200)

	answerOne(t, ts, device, childID, false, 10)
	answerOne(t, ts, device, childID, false, 11)

	today := studyTodayData(t, ts.mustCall("GET", "/v1/device/study/today?child_id="+childID, device, nil, 200).Data)
	if today.PracticePending != 1 || !today.PracticeGate || today.RewardReady {
		t.Fatalf("practice gate not effective: %+v", today)
	}
	blocked := ts.mustCall("POST", "/v1/device/study/reward", device, gin.H{"child_id": childID}, 200)
	if !strings.Contains(string(blocked.Data), `"minutes":0`) {
		t.Fatalf("reward must be frozen while pool has debt: %s", blocked.Data)
	}
	next := ts.mustCall("POST", "/v1/device/quiz/next", device, gin.H{"child_id": childID}, 200)
	if !strings.Contains(string(next.Data), `"question_kind":"practice"`) {
		t.Fatalf("expected a practice question: %s", next.Data)
	}
}
