package api_test

import (
	"encoding/json"
	"testing"

	"github.com/gin-gonic/gin"

	"kidslock/server/internal/store"
)

// bindDeviceForTest 跑一遍最小配对链路，返回家长令牌、设备令牌、设备 ID 与孩子 ID。
func bindDeviceForTest(t *testing.T, ts *testServer, openid, clientID string) (parent, device, deviceID, childID string) {
	t.Helper()

	env := ts.mustCall("POST", "/v1/auth/dev-login", "", gin.H{"openid": openid, "nickname": "测试家长"}, 200)
	var login struct {
		AccessToken string     `json:"access_token"`
		Children    []childDTO `json:"children"`
	}
	if err := json.Unmarshal(env.Data, &login); err != nil {
		t.Fatalf("login decode: %v", err)
	}
	if login.AccessToken == "" || len(login.Children) == 0 {
		t.Fatalf("login response incomplete: %s", env.Data)
	}
	parent = login.AccessToken
	childID = login.Children[0].ID

	var pairing struct {
		DeviceID string `json:"device_id"`
		Token    string `json:"pairing_token"`
		Code     string `json:"pairing_code"`
	}
	env = ts.mustCall("POST", "/v1/devices/pairing-tokens", "", gin.H{
		"client_id": clientID,
		"model":     "MiTV-4A",
		"brand":     "Xiaomi",
	}, 200)
	if err := json.Unmarshal(env.Data, &pairing); err != nil {
		t.Fatalf("pairing decode: %v", err)
	}
	deviceID = pairing.DeviceID

	ts.mustCall("POST", "/v1/devices/pair", parent, gin.H{
		"pairing_code": pairing.Code,
		"device_name":  "客厅电视",
	}, 200)

	env = ts.mustCall("POST", "/v1/device/pairing-status", "", gin.H{
		"client_id":     clientID,
		"pairing_token": pairing.Token,
	}, 200)
	var status struct {
		DeviceToken string `json:"device_token"`
	}
	if err := json.Unmarshal(env.Data, &status); err != nil {
		t.Fatalf("pairing status decode: %v", err)
	}
	if status.DeviceToken == "" {
		t.Fatalf("device token missing: %s", env.Data)
	}
	return parent, status.DeviceToken, deviceID, childID
}

// B1：每日上限必须在服务端熔断，不能只看客户端上报。
func TestDailyLimitBlocksQuizNext(t *testing.T) {
	ts := newTestServer(t)
	parent, device, deviceID, childID := bindDeviceForTest(t, ts, "daily-limit-parent", "tv-daily-limit")

	// 先在未超限时确认能正常出题。
	ts.mustCall("POST", "/v1/device/quiz/next", device, gin.H{"child_id": childID}, 200)

	// 把今日用量直接写成 60 分钟（模拟已看完）。
	if _, err := ts.st.DB.Exec(
		`INSERT INTO daily_usage (child_id, usage_date, watched_seconds, unlock_count, offline_unlock_count)
		 VALUES (?,?,?,0,0)
		 ON CONFLICT(child_id, usage_date) DO UPDATE SET watched_seconds = excluded.watched_seconds`,
		childID, store.DayKey(store.Now()), 60*60); err != nil {
		t.Fatalf("seed daily usage: %v", err)
	}

	env := ts.mustCall("POST", "/v1/device/quiz/next", device, gin.H{"child_id": childID}, 409)
	if env.Code != 40902 {
		t.Fatalf("expected code 40902, got %d (%s)", env.Code, env.Message)
	}

	// 家长把上限改成 0（不限）后应该恢复出题，说明熔断读的是配置而不是死值。
	ts.mustCall("PUT", "/v1/devices/"+deviceID+"/config", parent, gin.H{"daily_limit_minutes": 0}, 200)
	ts.mustCall("POST", "/v1/device/quiz/next", device, gin.H{"child_id": childID}, 200)
}

// S1：配置写入必须是真 CAS，落在读-写之间的并发修改要被拒绝而不是静默覆盖。
func TestConfigSaveRejectsStaleVersion(t *testing.T) {
	ts := newTestServer(t)
	parent, _, deviceID, _ := bindDeviceForTest(t, ts, "cas-parent", "tv-cas")

	// 第一次写入：带当前版本，成功并升到下一版。
	env := ts.mustCall("PUT", "/v1/devices/"+deviceID+"/config", parent, gin.H{
		"unlock_minutes":   15,
		"expected_version": 1,
	}, 200)
	var first struct {
		Version int `json:"version"`
	}
	if err := json.Unmarshal(env.Data, &first); err != nil || first.Version != 2 {
		t.Fatalf("expected version 2 after save: %s (%v)", env.Data, err)
	}

	// 第二次仍拿旧版本号提交：必须 409，不能把上面的修改悄悄覆盖掉。
	ts.mustCall("PUT", "/v1/devices/"+deviceID+"/config", parent, gin.H{
		"unlock_minutes":   20,
		"expected_version": 1,
	}, 409)

	// 版本没被破坏，详情仍是 15 分钟 / version 2。
	env = ts.mustCall("GET", "/v1/devices/"+deviceID, parent, nil, 200)
	var detail struct {
		Config struct {
			UnlockMinutes int `json:"unlock_minutes"`
			Version       int `json:"version"`
		} `json:"config"`
	}
	if err := json.Unmarshal(env.Data, &detail); err != nil {
		t.Fatalf("device detail: %v", err)
	}
	if detail.Config.UnlockMinutes != 15 || detail.Config.Version != 2 {
		t.Fatalf("stale write leaked through: %+v", detail.Config)
	}
}

// S10：错题本里标记「下次必考」的题必须真的优先出现。
func TestPinnedWrongQuestionIsServedNext(t *testing.T) {
	ts := newTestServer(t)
	parent, device, _, childID := bindDeviceForTest(t, ts, "pin-parent", "tv-pin")

	env := ts.mustCall("POST", "/v1/device/quiz/next", device, gin.H{"child_id": childID}, 200)
	var served struct {
		Question struct {
			ID           string   `json:"id"`
			Options      []string `json:"options"`
			CorrectIndex int      `json:"correct_index"`
			ServeID      string   `json:"serve_id"`
		} `json:"question"`
	}
	if err := json.Unmarshal(env.Data, &served); err != nil {
		t.Fatalf("question decode: %v", err)
	}
	if len(served.Question.Options) < 2 || served.Question.CorrectIndex < 0 {
		t.Fatalf("test server should expose answers: %s", env.Data)
	}
	wrongIndex := (served.Question.CorrectIndex + 1) % len(served.Question.Options)

	env = ts.mustCall("POST", "/v1/device/attempts/check", device, gin.H{
		"serve_id":          served.Question.ServeID,
		"child_id":          childID,
		"question_id":       served.Question.ID,
		"answer_index":      wrongIndex,
		"duration_ms":       900,
		"client_attempt_id": "pin-wrong-1",
		"answered_at":       store.TS(store.Now()),
	}, 200)
	var graded struct {
		IsCorrect bool `json:"is_correct"`
	}
	if err := json.Unmarshal(env.Data, &graded); err != nil || graded.IsCorrect {
		t.Fatalf("expected a wrong answer: %s (%v)", env.Data, err)
	}

	env = ts.mustCall("GET", "/v1/wrong-questions", parent, nil, 200)
	var list struct {
		Items []struct {
			ID         string `json:"id"`
			QuestionID string `json:"question_id"`
		} `json:"items"`
	}
	if err := json.Unmarshal(env.Data, &list); err != nil || len(list.Items) == 0 {
		t.Fatalf("wrong book empty: %s (%v)", env.Data, err)
	}
	var pinID string
	for _, item := range list.Items {
		if item.QuestionID == served.Question.ID {
			pinID = item.ID
			break
		}
	}
	if pinID == "" {
		t.Fatalf("wrong question not recorded: %s", env.Data)
	}

	ts.mustCall("POST", "/v1/wrong-questions/"+pinID+"/actions", parent, gin.H{"action": "pin"}, 200)

	// 刚答错的题 next_review_at 是 24 小时后，正常不会立刻出现；
	// 能拿到它只可能是「下次必考」生效。
	env = ts.mustCall("POST", "/v1/device/quiz/next", device, gin.H{"child_id": childID}, 200)
	var second struct {
		Question struct {
			ID string `json:"id"`
		} `json:"question"`
	}
	if err := json.Unmarshal(env.Data, &second); err != nil {
		t.Fatalf("second question decode: %v", err)
	}
	if second.Question.ID != served.Question.ID {
		t.Fatalf("pinned question not served first: got %s, want %s", second.Question.ID, served.Question.ID)
	}
}

// S11：家长关掉「答错显示解析」后，判分接口也不能把解析返回。
func TestExplanationRespectsConfig(t *testing.T) {
	ts := newTestServer(t)
	parent, device, deviceID, childID := bindDeviceForTest(t, ts, "explain-parent", "tv-explain")

	ts.mustCall("PUT", "/v1/devices/"+deviceID+"/config", parent, gin.H{"show_explanation": false}, 200)

	env := ts.mustCall("POST", "/v1/device/quiz/next", device, gin.H{"child_id": childID}, 200)
	var served struct {
		Question struct {
			ID      string `json:"id"`
			ServeID string `json:"serve_id"`
		} `json:"question"`
	}
	if err := json.Unmarshal(env.Data, &served); err != nil {
		t.Fatalf("question decode: %v", err)
	}

	env = ts.mustCall("POST", "/v1/device/attempts/check", device, gin.H{
		"serve_id":          served.Question.ServeID,
		"child_id":          childID,
		"question_id":       served.Question.ID,
		"answer_index":      0,
		"duration_ms":       1200,
		"client_attempt_id": "explain-off-1",
		"answered_at":       store.TS(store.Now()),
		"offline":           false,
	}, 200)
	if !json.Valid(env.Data) {
		t.Fatalf("unexpected grading payload: %s", env.Data)
	}
	var data map[string]any
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatalf("grading decode: %v", err)
	}
	if _, ok := data["explanation"]; ok {
		t.Fatalf("explanation must not be returned when disabled: %s", env.Data)
	}
}
