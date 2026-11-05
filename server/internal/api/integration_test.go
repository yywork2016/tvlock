package api_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"

	"kidslock/server/internal/api"
	"kidslock/server/internal/config"
	"kidslock/server/internal/realtime"
	"kidslock/server/internal/store"
)

type envelope struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

type testServer struct {
	t      *testing.T
	srv    *httptest.Server
	st     *store.Store
	parent string
	device string
	devID  string
}

func newTestServer(t *testing.T) *testServer {
	return newTestServerWithConfig(t, nil)
}

func newTestServerWithConfig(t *testing.T, tweak func(*config.Config)) *testServer {
	t.Helper()
	gin.SetMode(gin.TestMode)
	st, err := store.Open(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	if err := st.SeedBuiltin(); err != nil {
		t.Fatalf("seed: %v", err)
	}
	cfg := config.Config{
		JWTSecret:       "test-secret",
		DevLoginEnabled: true,
		// 这条用例覆盖的是旧版 TV 本地判分链路；新的服务端判分另在 step 9.5 验证。
		ExposeAnswer:   true,
		ParentTokenTTL: time.Hour,
		AdminTokenTTL:  time.Hour,
		PairingTTL:     5 * time.Minute,
		CommandTTL:     10 * time.Minute,
		AdminUser:      "admin",
		AdminPassword:  "admin123",
	}
	if tweak != nil {
		tweak(&cfg)
	}
	h := api.New(st, cfg, realtime.NewHub())
	ts := &testServer{t: t, srv: httptest.NewServer(h.Router()), st: st}
	t.Cleanup(func() {
		ts.srv.Close()
		st.Close()
	})
	return ts
}

func (ts *testServer) call(method, path, token string, body any) (int, envelope) {
	ts.t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			ts.t.Fatalf("marshal: %v", err)
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, ts.srv.URL+path, reader)
	if err != nil {
		ts.t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := ts.srv.Client().Do(req)
	if err != nil {
		ts.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		ts.t.Fatalf("%s %s: decode %s: %v", method, path, raw, err)
	}
	return resp.StatusCode, env
}

func (ts *testServer) mustCall(method, path, token string, body any, wantStatus int) envelope {
	ts.t.Helper()
	status, env := ts.call(method, path, token, body)
	if status != wantStatus {
		ts.t.Fatalf("%s %s: status=%d want=%d code=%d msg=%s", method, path, status, wantStatus, env.Code, env.Message)
	}
	return env
}

type childDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func TestDeviceMinimalLoop(t *testing.T) {
	ts := newTestServer(t)

	// 1. Mock 家长登录
	var login struct {
		AccessToken string     `json:"access_token"`
		Children    []childDTO `json:"children"`
	}
	env := ts.mustCall("POST", "/v1/auth/dev-login", "", gin.H{"nickname": "测试家长"}, 200)
	if err := json.Unmarshal(env.Data, &login); err != nil {
		t.Fatalf("login decode: %v", err)
	}
	if login.AccessToken == "" || len(login.Children) == 0 {
		t.Fatalf("login response incomplete: %+v", login)
	}
	ts.parent = login.AccessToken

	// 2. TV 申请配对令牌
	var pairing struct {
		DeviceID  string `json:"device_id"`
		Token     string `json:"pairing_token"`
		Code      string `json:"pairing_code"`
		QRPayload string `json:"qr_payload"`
	}
	env = ts.mustCall("POST", "/v1/devices/pairing-tokens", "", gin.H{
		"client_id":       "tv-client-0001",
		"model":           "MiTV-4A",
		"brand":           "Xiaomi",
		"android_version": "9",
		"sdk_int":         28,
		"app_version":     "0.3.0",
	}, 200)
	if err := json.Unmarshal(env.Data, &pairing); err != nil {
		t.Fatalf("pairing decode: %v", err)
	}
	if pairing.Token == "" || pairing.Code == "" || pairing.QRPayload == "" {
		t.Fatalf("pairing response incomplete: %+v", pairing)
	}
	ts.devID = pairing.DeviceID

	// 3. 家长扫码绑定
	env = ts.mustCall("POST", "/v1/devices/pair", ts.parent, gin.H{
		"pairing_code": pairing.Code,
		"device_name":  "客厅电视",
	}, 200)
	var pairResp struct {
		ConfigVersion int `json:"config_version"`
	}
	_ = json.Unmarshal(env.Data, &pairResp)
	if pairResp.ConfigVersion == 0 {
		t.Fatalf("expected config_version, got %s", env.Data)
	}

	// 4. TV 轮询领取设备令牌
	env = ts.mustCall("POST", "/v1/device/pairing-status", "", gin.H{
		"client_id":     "tv-client-0001",
		"pairing_token": pairing.Token,
	}, 200)
	var status struct {
		Status      string `json:"status"`
		DeviceToken string `json:"device_token"`
		DeviceID    string `json:"device_id"`
	}
	if err := json.Unmarshal(env.Data, &status); err != nil {
		t.Fatalf("status decode: %v", err)
	}
	if status.Status != "bound" || status.DeviceToken == "" {
		t.Fatalf("unexpected pairing status: %+v", status)
	}
	ts.device = status.DeviceToken

	// 再领取一次应该拿不到令牌（一次性）
	env = ts.mustCall("POST", "/v1/device/pairing-status", "", gin.H{
		"client_id":     "tv-client-0001",
		"pairing_token": pairing.Token,
	}, 200)
	if strings.Contains(string(env.Data), "device_token") {
		t.Fatalf("device token must be one-time: %s", env.Data)
	}

	// 5. 设备拉配置
	env = ts.mustCall("GET", "/v1/device/config", ts.device, nil, 200)
	if !strings.Contains(string(env.Data), `"unlock_minutes":10`) {
		t.Fatalf("unexpected default config: %s", env.Data)
	}

	// 6. 家长改配置
	env = ts.mustCall("PUT", "/v1/devices/"+ts.devID+"/config", ts.parent, gin.H{
		"unlock_minutes": 15,
		"subjects":       []string{"math", "poetry"},
	}, 200)
	if !strings.Contains(string(env.Data), `"unlock_minutes":15`) {
		t.Fatalf("config not updated: %s", env.Data)
	}

	// 7. 出题
	var question struct {
		Question struct {
			ID           string   `json:"id"`
			Options      []string `json:"options"`
			CorrectIndex int      `json:"correct_index"`
			Subject      string   `json:"subject"`
			ServeID      string   `json:"serve_id"`
		} `json:"question"`
		ConfigVersion int `json:"config_version"`
	}
	env = ts.mustCall("POST", "/v1/device/quiz/next", ts.device, gin.H{}, 200)
	if err := json.Unmarshal(env.Data, &question); err != nil {
		t.Fatalf("question decode: %v", err)
	}
	if question.Question.ID == "" || len(question.Question.Options) < 2 {
		t.Fatalf("bad question: %s", env.Data)
	}
	if question.ConfigVersion != 2 {
		t.Fatalf("config version not propagated: %d", question.ConfigVersion)
	}
	q1 := question.Question.ID

	// 8. 提交错误答案，进入错题本
	wrongIndex := (question.Question.CorrectIndex + 1) % len(question.Question.Options)
	env = ts.mustCall("POST", "/v1/attempts", ts.device, gin.H{
		"client_attempt_id": "c-1",
		"question_id":       q1,
		"serve_id":          question.Question.ServeID,
		"answer_index":      wrongIndex,
		"duration_ms":       4200,
	}, 200)
	var attempt struct {
		IsCorrect bool `json:"is_correct"`
	}
	_ = json.Unmarshal(env.Data, &attempt)
	if attempt.IsCorrect {
		t.Fatalf("expected wrong answer")
	}

	// 幂等：重复提交同一 client_attempt_id 不应重复计数
	ts.mustCall("POST", "/v1/attempts", ts.device, gin.H{
		"client_attempt_id": "c-1",
		"question_id":       q1,
		"serve_id":          question.Question.ServeID,
		"answer_index":      wrongIndex,
	}, 200)

	// 9. 同题 24h 冷却：下一题不应还是 q1
	env = ts.mustCall("POST", "/v1/device/quiz/next", ts.device, gin.H{}, 200)
	var next struct {
		Question struct {
			ID           string `json:"id"`
			CorrectIndex int    `json:"correct_index"`
			ServeID      string `json:"serve_id"`
		} `json:"question"`
	}
	_ = json.Unmarshal(env.Data, &next)
	if next.Question.ID == q1 {
		t.Fatalf("question repeated within cooldown: %s", q1)
	}

	// 9.5 服务端判分入口：答案只在作答后返回，且落一条幂等答题记录。
	checkEnv := ts.mustCall("POST", "/v1/device/attempts/check", ts.device, gin.H{
		"client_attempt_id": "c-check-1",
		"question_id":       next.Question.ID,
		"serve_id":          next.Question.ServeID,
		"answer_index":      next.Question.CorrectIndex,
	}, 200)
	var checked struct {
		IsCorrect    bool `json:"is_correct"`
		CorrectIndex int  `json:"correct_index"`
		Duplicate    bool `json:"duplicate"`
	}
	_ = json.Unmarshal(checkEnv.Data, &checked)
	if !checked.IsCorrect || checked.Duplicate {
		t.Fatalf("server grading failed: %s", checkEnv.Data)
	}

	// 9.6 同一 serve 换一个 client_attempt_id 重放必须被拒，否则可遍历选项必中。
	ts.mustCall("POST", "/v1/device/attempts/check", ts.device, gin.H{
		"client_attempt_id": "c-check-replay",
		"question_id":       next.Question.ID,
		"serve_id":          next.Question.ServeID,
		"answer_index":      next.Question.CorrectIndex,
	}, 400)

	// 9.7 同一 client_attempt_id 的弱网重发应回放上次结果而不是报错。
	replayEnv := ts.mustCall("POST", "/v1/device/attempts/check", ts.device, gin.H{
		"client_attempt_id": "c-check-1",
		"question_id":       next.Question.ID,
		"serve_id":          next.Question.ServeID,
		"answer_index":      next.Question.CorrectIndex,
	}, 200)
	var replayed struct {
		IsCorrect bool `json:"is_correct"`
		Duplicate bool `json:"duplicate"`
	}
	_ = json.Unmarshal(replayEnv.Data, &replayed)
	if !replayed.Duplicate || !replayed.IsCorrect {
		t.Fatalf("idempotent replay failed: %s", replayEnv.Data)
	}

	// 10. 错题到期后优先回流
	if _, err := ts.st.DB.Exec(`UPDATE wrong_questions SET next_review_at = ? WHERE question_id = ?`,
		store.TS(store.Now().Add(-time.Minute)), q1); err != nil {
		t.Fatalf("force due: %v", err)
	}
	env = ts.mustCall("POST", "/v1/device/quiz/next", ts.device, gin.H{}, 200)
	_ = json.Unmarshal(env.Data, &next)
	if next.Question.ID != q1 {
		t.Fatalf("due wrong question should be served first, got %s want %s", next.Question.ID, q1)
	}

	// 11. 错题答对一次，streak=1，仍未掌握
	ts.mustCall("POST", "/v1/attempts", ts.device, gin.H{
		"client_attempt_id": "c-2",
		"question_id":       q1,
		"serve_id":          next.Question.ServeID,
		"answer_index":      next.Question.CorrectIndex,
	}, 200)
	var streak int
	var wqStatus string
	if err := ts.st.DB.QueryRow(`SELECT correct_streak, status FROM wrong_questions WHERE question_id = ?`, q1).Scan(&streak, &wqStatus); err != nil {
		t.Fatalf("load wrong question: %v", err)
	}
	if streak != 1 || wqStatus != "pending" {
		t.Fatalf("unexpected wrong state: streak=%d status=%s", streak, wqStatus)
	}

	// 12. 状态上报与观看时段结算
	started := store.TS(store.Now().Add(-2 * time.Minute))
	ts.mustCall("POST", "/v1/device/state", ts.device, gin.H{
		"phase":              "unlocked",
		"child_id":           login.Children[0].ID,
		"remaining_seconds":  600,
		"session_started_at": started,
	}, 200)
	env = ts.mustCall("POST", "/v1/device/state", ts.device, gin.H{
		"phase":              "locked",
		"child_id":           login.Children[0].ID,
		"daily_used_seconds": 0,
	}, 200)
	var stateResp struct {
		TodayUsage struct {
			WatchedSeconds int `json:"watched_seconds"`
			UnlockCount    int `json:"unlock_count"`
		} `json:"today_usage"`
	}
	_ = json.Unmarshal(env.Data, &stateResp)
	if stateResp.TodayUsage.WatchedSeconds < 110 || stateResp.TodayUsage.WatchedSeconds > 130 {
		t.Fatalf("unexpected watched seconds: %d", stateResp.TodayUsage.WatchedSeconds)
	}
	if stateResp.TodayUsage.UnlockCount != 1 {
		t.Fatalf("unexpected unlock count: %d", stateResp.TodayUsage.UnlockCount)
	}

	// 13. 指令下发 + WS 回执
	wsURL := "ws" + strings.TrimPrefix(ts.srv.URL, "http") + "/v1/ws/device?token=" + url.QueryEscape(ts.device)
	conn, resp, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("ws dial: %v (resp=%v)", err, resp)
	}
	defer conn.Close()

	_, hello, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("ws hello: %v", err)
	}
	if !strings.Contains(string(hello), `"type":"hello"`) {
		t.Fatalf("expected hello, got %s", hello)
	}

	env = ts.mustCall("POST", "/v1/devices/"+ts.devID+"/commands", ts.parent, gin.H{
		"type":    "lock",
		"payload": gin.H{"reason": "parent_lock"},
	}, 200)
	var cmd struct {
		CommandID string `json:"command_id"`
		Status    string `json:"status"`
	}
	_ = json.Unmarshal(env.Data, &cmd)
	if cmd.CommandID == "" || cmd.Status != "delivered" {
		t.Fatalf("unexpected command response: %s", env.Data)
	}

	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, msg, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("ws command: %v", err)
	}
	if !strings.Contains(string(msg), `"type":"command.lock"`) || !strings.Contains(string(msg), cmd.CommandID) {
		t.Fatalf("unexpected command message: %s", msg)
	}

	ack, _ := json.Marshal(gin.H{"type": "command.ack", "command_id": cmd.CommandID, "data": gin.H{"result": "ok"}})
	if err := conn.WriteMessage(websocket.TextMessage, ack); err != nil {
		t.Fatalf("ws ack: %v", err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		env = ts.mustCall("GET", "/v1/commands/"+cmd.CommandID, ts.parent, nil, 200)
		if strings.Contains(string(env.Data), `"status":"acked"`) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("command not acked: %s", env.Data)
		}
		time.Sleep(30 * time.Millisecond)
	}
}

func TestPairingStatusExpired(t *testing.T) {
	ts := newTestServer(t)
	env := ts.mustCall("POST", "/v1/devices/pairing-tokens", "", gin.H{"client_id": "tv-client-0002"}, 200)
	var pairing struct {
		Token string `json:"pairing_token"`
	}
	_ = json.Unmarshal(env.Data, &pairing)
	if _, err := ts.st.DB.Exec(`UPDATE pairing_codes SET expires_at = ? WHERE token_hash IS NOT NULL`,
		store.TS(store.Now().Add(-time.Minute))); err != nil {
		t.Fatalf("expire pairing: %v", err)
	}
	env = ts.mustCall("POST", "/v1/device/pairing-status", "", gin.H{
		"client_id":     "tv-client-0002",
		"pairing_token": pairing.Token,
	}, 200)
	if !strings.Contains(string(env.Data), `"status":"expired"`) {
		t.Fatalf("expected expired, got %s", env.Data)
	}
}
