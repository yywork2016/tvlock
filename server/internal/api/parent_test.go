package api_test

import (
	"database/sql"
	"encoding/json"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"

	"kidslock/server/internal/config"
	"kidslock/server/internal/store"
)

func parentLogin(t *testing.T, ts *testServer) string {
	t.Helper()
	env := ts.mustCall("POST", "/v1/auth/dev-login", "", gin.H{"openid": "parent-test-01", "nickname": "测试家长"}, 200)
	var out struct {
		AccessToken string `json:"access_token"`
		LoginMode   string `json:"login_mode"`
	}
	if err := json.Unmarshal(env.Data, &out); err != nil {
		t.Fatalf("login decode: %v", err)
	}
	if out.AccessToken == "" || out.LoginMode != "dev-login" {
		t.Fatalf("unexpected login response: %s", env.Data)
	}
	return out.AccessToken
}

func TestParentContentAPIs(t *testing.T) {
	ts := newTestServer(t)
	parent := parentLogin(t, ts)

	// 家庭信息
	ts.mustCall("GET", "/v1/family", parent, nil, 200)
	env := ts.mustCall("PUT", "/v1/family", parent, gin.H{"name": "先答后看的家"}, 200)
	if !strings.Contains(string(env.Data), "先答后看的家") {
		t.Fatalf("family not renamed: %s", env.Data)
	}

	// 孩子档案 CRUD
	env = ts.mustCall("POST", "/v1/children", parent, gin.H{"name": "小 tester", "grade": 2, "avatar": "🐻"}, 200)
	var child struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(env.Data, &child); err != nil || child.ID == "" {
		t.Fatalf("create child: %s (%v)", env.Data, err)
	}
	ts.mustCall("PUT", "/v1/children/"+child.ID, parent, gin.H{"name": "小测", "grade": 3, "avatar": "🐻"}, 200)
	env = ts.mustCall("GET", "/v1/children", parent, nil, 200)
	if !strings.Contains(string(env.Data), "小测") {
		t.Fatalf("child not updated: %s", env.Data)
	}

	// PIN
	env = ts.mustCall("GET", "/v1/family/pin", parent, nil, 200)
	if !strings.Contains(string(env.Data), `"enabled":false`) {
		t.Fatalf("pin should be disabled initially: %s", env.Data)
	}
	ts.mustCall("PUT", "/v1/family/pin", parent, gin.H{"pin": "123456"}, 200)
	env = ts.mustCall("POST", "/v1/family/pin/verify", parent, gin.H{"pin": "000000"}, 200)
	if !strings.Contains(string(env.Data), `"valid":false`) {
		t.Fatalf("wrong pin accepted: %s", env.Data)
	}
	env = ts.mustCall("POST", "/v1/family/pin/verify", parent, gin.H{"pin": "123456"}, 200)
	if !strings.Contains(string(env.Data), `"valid":true`) {
		t.Fatalf("correct pin rejected: %s", env.Data)
	}
	ts.mustCall("PUT", "/v1/family/pin", parent, gin.H{"pin": "12x456"}, 400)

	// 订阅
	env = ts.mustCall("GET", "/v1/subscription", parent, nil, 200)
	if !strings.Contains(string(env.Data), `"plan":"free"`) {
		t.Fatalf("unexpected default subscription: %s", env.Data)
	}
	// 家长不能自助提权，套餐只能由运营后台写入。
	ts.mustCall("PUT", "/v1/subscription", parent, gin.H{"plan": "monthly"}, 403)
	env = ts.mustCall("GET", "/v1/subscription", parent, nil, 200)
	if !strings.Contains(string(env.Data), `"plan":"free"`) {
		t.Fatalf("self-service plan upgrade must not take effect: %s", env.Data)
	}
	famEnv := ts.mustCall("GET", "/v1/family", parent, nil, 200)
	var fam struct {
		Family struct {
			ID string `json:"id"`
		} `json:"family"`
	}
	if err := json.Unmarshal(famEnv.Data, &fam); err != nil || fam.Family.ID == "" {
		t.Fatalf("family decode: %v %s", err, famEnv.Data)
	}
	admin := adminLogin(t, ts)
	ts.mustCall("PUT", "/v1/admin/families/"+fam.Family.ID+"/subscription", admin, gin.H{"plan": "monthly"}, 200)
	env = ts.mustCall("GET", "/v1/subscription", parent, nil, 200)
	if !strings.Contains(string(env.Data), `"custom_questions":true`) {
		t.Fatalf("paid features not enabled: %s", env.Data)
	}

	// 题库：内置题 + 家庭自定义题
	env = ts.mustCall("GET", "/v1/questions?source=builtin", parent, nil, 200)
	if !strings.Contains(string(env.Data), "q_g1_math_01") {
		t.Fatalf("builtin questions missing: %s", env.Data[:clip200(len(env.Data))])
	}
	questionBody := gin.H{
		"subject": "math", "grade": 2, "type": "choice", "stem": "5 + 7 = ?",
		"options": []string{"10", "11", "12"}, "correct_index": 2,
		"explanation": "5 + 7 = 12", "difficulty": "easy",
	}
	env = ts.mustCall("POST", "/v1/custom-questions", parent, questionBody, 200)
	var question struct {
		ID     string `json:"id"`
		Source string `json:"source"`
	}
	if err := json.Unmarshal(env.Data, &question); err != nil || question.ID == "" || question.Source != "custom" {
		t.Fatalf("create custom question: %s (%v)", env.Data, err)
	}
	env = ts.mustCall("GET", "/v1/custom-questions", parent, nil, 200)
	if strings.Contains(string(env.Data), "q_g1_math_01") || !strings.Contains(string(env.Data), question.ID) {
		t.Fatalf("custom question listing wrong: %s", env.Data)
	}
	questionBody["stem"] = "5 + 8 = ?"
	questionBody["status"] = "active"
	ts.mustCall("PUT", "/v1/custom-questions/"+question.ID, parent, questionBody, 200)
	env = ts.mustCall("POST", "/v1/custom-questions/"+question.ID+"/toggle", parent, gin.H{}, 200)
	if !strings.Contains(string(env.Data), `"status":"disabled"`) {
		t.Fatalf("toggle failed: %s", env.Data)
	}
	ts.mustCall("DELETE", "/v1/custom-questions/"+question.ID, parent, nil, 200)
	env = ts.mustCall("GET", "/v1/custom-questions", parent, nil, 200)
	if strings.Contains(string(env.Data), question.ID) {
		t.Fatalf("deleted question still listed: %s", env.Data)
	}

	// 错题本：直接落库一条错题，验证列表与状态机操作
	if _, err := ts.st.DB.Exec(`INSERT INTO wrong_questions
		(id, child_id, question_source, question_id, wrong_count, correct_streak, last_wrong_at, next_review_at, status)
		VALUES ('w_test_01', ?, 'builtin', 'q_g1_math_01', 2, 0, ?, ?, 'pending')`,
		child.ID, store.TS(store.Now()), store.TS(store.Now().Add(time.Hour))); err != nil {
		t.Fatalf("seed wrong question: %v", err)
	}
	env = ts.mustCall("GET", "/v1/wrong-questions", parent, nil, 200)
	var wrongID string
	var list struct {
		Items []struct {
			ID      string   `json:"id"`
			Stem    string   `json:"stem"`
			Options []string `json:"options"`
		} `json:"items"`
	}
	if err := json.Unmarshal(env.Data, &list); err != nil || len(list.Items) != 1 {
		t.Fatalf("wrong question list: %s (%v)", env.Data, err)
	}
	wrongID = list.Items[0].ID
	if list.Items[0].Stem == "" || len(list.Items[0].Options) < 2 {
		t.Fatalf("wrong question not decorated: %+v", list.Items[0])
	}
	env = ts.mustCall("POST", "/v1/wrong-questions/"+wrongID+"/actions", parent, gin.H{"action": "pin"}, 200)
	if !strings.Contains(string(env.Data), `"pinned":true`) {
		t.Fatalf("pin failed: %s", env.Data)
	}
	ts.mustCall("POST", "/v1/wrong-questions/"+wrongID+"/actions", parent, gin.H{"action": "mastered"}, 200)
	ts.mustCall("POST", "/v1/wrong-questions/"+wrongID+"/actions", parent, gin.H{"action": "restore"}, 200)
	ts.mustCall("POST", "/v1/wrong-questions/"+wrongID+"/actions", parent, gin.H{"action": "archive"}, 200)
	ts.mustCall("POST", "/v1/wrong-questions/"+wrongID+"/actions", parent, gin.H{"action": "unknown"}, 400)

	// 报表
	now := store.Now()
	if _, err := ts.st.DB.Exec(`INSERT INTO attempts
		(id, device_id, child_id, question_id, question_source, answer_json, is_correct, duration_ms, answered_at, offline, client_attempt_id, created_at)
		VALUES ('a_test_01', 'd_test', ?, 'q_g1_math_01', 'builtin', '{}', 1, 5000, ?, 0, 'ca_test_01', ?)`,
		child.ID, store.TS(now), store.TS(now)); err != nil {
		t.Fatalf("seed attempt: %v", err)
	}
	if _, err := ts.st.DB.Exec(`INSERT INTO daily_usage (child_id, usage_date, watched_seconds, unlock_count, offline_unlock_count)
		VALUES (?, ?, 300, 2, 0)`, child.ID, store.DayKey(now)); err != nil {
		t.Fatalf("seed usage: %v", err)
	}
	env = ts.mustCall("GET", "/v1/reports/today", parent, nil, 200)
	var report struct {
		AnswerCount    int     `json:"answer_count"`
		CorrectRate    float64 `json:"correct_rate"`
		WatchedSeconds int     `json:"watched_seconds"`
		UnlockCount    int     `json:"unlock_count"`
	}
	if err := json.Unmarshal(env.Data, &report); err != nil {
		t.Fatalf("report decode: %v", err)
	}
	if report.AnswerCount != 1 || report.CorrectRate != 100 || report.WatchedSeconds != 300 || report.UnlockCount != 2 {
		t.Fatalf("unexpected report: %+v", report)
	}
	env = ts.mustCall("GET", "/v1/reports/recent-attempts?limit=5", parent, nil, 200)
	if !strings.Contains(string(env.Data), "3 + 5") {
		t.Fatalf("recent attempts missing question stem: %s", env.Data)
	}
}

func TestParentCommandHistoryAndWS(t *testing.T) {
	ts := newTestServer(t)
	parent := parentLogin(t, ts)

	// 配对一台设备，用于指令历史与家长长连接快照
	env := ts.mustCall("POST", "/v1/devices/pairing-tokens", "", gin.H{"client_id": "tv-parent-test-01"}, 200)
	var pairing struct {
		DeviceID string `json:"device_id"`
		Code     string `json:"pairing_code"`
	}
	if err := json.Unmarshal(env.Data, &pairing); err != nil {
		t.Fatalf("pairing decode: %v", err)
	}
	ts.mustCall("POST", "/v1/devices/pair", parent, gin.H{"pairing_code": pairing.Code, "device_name": "客厅电视"}, 200)
	ts.mustCall("POST", "/v1/devices/"+pairing.DeviceID+"/commands", parent,
		gin.H{"type": "lock", "payload": gin.H{}}, 200)
	env = ts.mustCall("GET", "/v1/devices/"+pairing.DeviceID+"/commands", parent, nil, 200)
	if !strings.Contains(string(env.Data), `"type":"lock"`) {
		t.Fatalf("command history missing: %s", env.Data)
	}

	// 家长长连接：hello + snapshot，随后接收写操作广播
	wsURL := "ws" + strings.TrimPrefix(ts.srv.URL, "http") + "/v1/ws/parent?token=" + url.QueryEscape(parent)
	conn, resp, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("parent ws dial: %v (resp=%v)", err, resp)
	}
	defer conn.Close()

	sawHello, sawSnapshot := false, false
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	for i := 0; i < 2; i++ {
		_, payload, err := conn.ReadMessage()
		if err != nil {
			t.Fatalf("parent ws read: %v", err)
		}
		if strings.Contains(string(payload), `"type":"hello"`) {
			sawHello = true
		}
		if strings.Contains(string(payload), `"type":"snapshot"`) {
			sawSnapshot = true
		}
	}
	if !sawHello || !sawSnapshot {
		t.Fatalf("parent ws handshake incomplete: hello=%v snapshot=%v", sawHello, sawSnapshot)
	}

	ts.mustCall("POST", "/v1/children", parent, gin.H{"name": "广播测试", "grade": 1}, 200)
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	_, payload, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("parent ws event: %v", err)
	}
	if !strings.Contains(string(payload), "children.updated") {
		t.Fatalf("expected children.updated broadcast, got %s", payload)
	}

	// 未授权连接必须被拒绝
	badURL := "ws" + strings.TrimPrefix(ts.srv.URL, "http") + "/v1/ws/parent"
	badConn, _, err := websocket.DefaultDialer.Dial(badURL, nil)
	if err == nil {
		badConn.Close()
		t.Fatal("parent ws without token should be rejected")
	}
}

func TestCommandIdempotency(t *testing.T) {
	ts := newTestServer(t)
	parent := parentLogin(t, ts)
	env := ts.mustCall("POST", "/v1/devices/pairing-tokens", "", gin.H{"client_id": "tv-idem-01"}, 200)
	var pairing struct {
		DeviceID string `json:"device_id"`
		Code     string `json:"pairing_code"`
	}
	if err := json.Unmarshal(env.Data, &pairing); err != nil {
		t.Fatalf("pairing decode: %v", err)
	}
	ts.mustCall("POST", "/v1/devices/pair", parent, gin.H{"pairing_code": pairing.Code, "device_name": "客厅电视"}, 200)

	body := gin.H{"type": "lock", "payload": gin.H{}, "client_request_id": "lock-20261105-001"}
	path := "/v1/devices/" + pairing.DeviceID + "/commands"
	env = ts.mustCall("POST", path, parent, body, 200)
	var first struct {
		CommandID string `json:"command_id"`
		Duplicate bool   `json:"duplicate"`
	}
	if err := json.Unmarshal(env.Data, &first); err != nil || first.CommandID == "" || first.Duplicate {
		t.Fatalf("first command: %s (%v)", env.Data, err)
	}
	env = ts.mustCall("POST", path, parent, body, 200)
	var second struct {
		CommandID string `json:"command_id"`
		Duplicate bool   `json:"duplicate"`
	}
	if err := json.Unmarshal(env.Data, &second); err != nil {
		t.Fatalf("second command decode: %v", err)
	}
	if !second.Duplicate || second.CommandID != first.CommandID {
		t.Fatalf("idempotency key did not reuse command: first=%s second=%s", env.Data, first.CommandID)
	}
	env = ts.mustCall("GET", path, parent, nil, 200)
	var list struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.Unmarshal(env.Data, &list); err != nil || len(list.Items) != 1 {
		t.Fatalf("expected exactly one command, got %s (%v)", env.Data, err)
	}
	// 非法幂等键必须拒绝，避免把任意内容写进唯一索引。
	ts.mustCall("POST", path, parent, gin.H{"type": "lock", "client_request_id": "bad key!"}, 400)
}

func TestEntitlementGate(t *testing.T) {
	// 门禁默认关闭（M2 免费试点）；本用例显式开启，验证 §19 的服务端拦截与开通后放行。
	ts := newTestServerWithConfig(t, func(cfg *config.Config) { cfg.EnforceEntitlements = true })
	parent := parentLogin(t, ts)

	questionBody := gin.H{
		"subject": "math", "grade": 2, "type": "choice", "stem": "5 + 7 = ?",
		"options": []string{"10", "11", "12"}, "correct_index": 2, "difficulty": "easy",
	}
	env := ts.mustCall("POST", "/v1/custom-questions", parent, questionBody, 403)
	if env.Code != 40302 || env.Message != "upgrade_required" {
		t.Fatalf("expected upgrade_required, got code=%d message=%q", env.Code, env.Message)
	}
	ts.mustCall("GET", "/v1/reports/recent-attempts", parent, nil, 403)
	ts.mustCall("POST", "/v1/wrong-questions/w_any/actions", parent, gin.H{"action": "pin"}, 403)

	famEnv := ts.mustCall("GET", "/v1/family", parent, nil, 200)
	var fam struct {
		Family struct {
			ID string `json:"id"`
		} `json:"family"`
	}
	if err := json.Unmarshal(famEnv.Data, &fam); err != nil || fam.Family.ID == "" {
		t.Fatalf("family decode: %v %s", err, famEnv.Data)
	}
	admin := adminLogin(t, ts)
	ts.mustCall("PUT", "/v1/admin/families/"+fam.Family.ID+"/subscription", admin, gin.H{"plan": "monthly"}, 200)
	ts.mustCall("POST", "/v1/custom-questions", parent, questionBody, 200)
	ts.mustCall("GET", "/v1/reports/recent-attempts", parent, nil, 200)
}

func TestWrongReviewDeferredAfterServe(t *testing.T) {
	ts := newTestServer(t)
	now := store.Now()
	if _, err := ts.st.DB.Exec(`INSERT INTO wrong_questions
		(id, child_id, question_source, question_id, wrong_count, correct_streak, last_wrong_at, next_review_at, status)
		VALUES ('w_defer_01', 'c_defer', 'builtin', 'q_g1_math_01', 1, 0, ?, ?, 'pending')`,
		store.TS(now.Add(-time.Hour)), store.TS(now.Add(-time.Minute))); err != nil {
		t.Fatalf("seed wrong question: %v", err)
	}
	q, err := ts.st.DueWrongQuestion("c_defer", []string{"math"}, "", now)
	if err != nil || q.ID != "q_g1_math_01" {
		t.Fatalf("due wrong question: %v %+v", err, q)
	}
	// 下发后顺延 10 分钟：立刻再取题不能重复命中同一道错题。
	ts.st.DeferWrongReview("c_defer", q.ID, now.Add(10*time.Minute))
	if _, err := ts.st.DueWrongQuestion("c_defer", []string{"math"}, "", now); err != sql.ErrNoRows {
		t.Fatalf("wrong question should be deferred, got err=%v", err)
	}
	q2, err := ts.st.DueWrongQuestion("c_defer", []string{"math"}, "", now.Add(11*time.Minute))
	if err != nil || q2.ID != q.ID {
		t.Fatalf("wrong question should become due again: err=%v q=%+v", err, q2)
	}
}

func clip200(n int) int {
	if n > 200 {
		return 200
	}
	return n
}

func TestWxLoginFallbackWhenNotConfigured(t *testing.T) {
	ts := newTestServer(t)
	// 未配置 AppID/Secret 时返回 404，小程序据此回退 dev-login。
	env := ts.mustCall("POST", "/v1/auth/wx-login", "", gin.H{"code": "mock-code"}, 404)
	if !strings.Contains(env.Message, "dev-login") {
		t.Fatalf("unexpected fallback message: %s", env.Message)
	}
}
