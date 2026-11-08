package api_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"kidslock/server/internal/config"
)

func groupListData(t *testing.T, raw json.RawMessage) ([]map[string]any, int) {
	t.Helper()
	var d struct {
		Items []map[string]any `json:"items"`
		Total int              `json:"total"`
	}
	if err := json.Unmarshal(raw, &d); err != nil {
		t.Fatalf("decode group list: %s (%v)", raw, err)
	}
	return d.Items, d.Total
}

// 内置题组随题库一起 seed；运营后台可以建组、加题、改题量、停用。
func TestAdminQuestionGroupCRUD(t *testing.T) {
	ts := newTestServer(t)
	admin := adminLogin(t, ts)

	items, total := groupListData(t, ts.mustCall("GET", "/v1/admin/question-groups", admin, nil, 200).Data)
	if total == 0 || len(items) == 0 {
		t.Fatal("builtin question groups were not exposed by the admin API")
	}

	created := ts.mustCall("POST", "/v1/admin/question-groups", admin, gin.H{
		"name": "单元测试题组", "subject": "math", "grade": 8,
		"chapter": "第一章", "group_size": 3, "pass_ratio": 0.7,
	}, 200)
	var g struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(created.Data, &g); err != nil || g.ID == "" {
		t.Fatalf("create group: %s", created.Data)
	}

	parentEnv := ts.mustCall("POST", "/v1/auth/dev-login", "", gin.H{
		"openid": "group-admin-parent", "nickname": "测试家长",
	}, 200)
	var parent struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.Unmarshal(parentEnv.Data, &parent)
	qid := createQuestion(t, ts, parent.AccessToken, "组内题")

	added := ts.mustCall("POST", "/v1/admin/question-groups/"+g.ID+"/items", admin,
		gin.H{"question_ids": []string{qid, qid, "missing-id"}}, 200)
	if !strings.Contains(string(added.Data), `"added":1`) {
		t.Fatalf("duplicate/missing ids should be skipped: %s", added.Data)
	}
	detail := ts.mustCall("GET", "/v1/admin/question-groups/"+g.ID, admin, nil, 200)
	if !strings.Contains(string(detail.Data), qid) {
		t.Fatalf("question not in group detail: %s", detail.Data)
	}

	ts.mustCall("PUT", "/v1/admin/question-groups/"+g.ID, admin, gin.H{
		"name": "改名后", "subject": "math", "grade": 8, "group_size": 5, "pass_ratio": 0.8,
	}, 200)
	ts.mustCall("DELETE", "/v1/admin/question-groups/"+g.ID, admin, nil, 200)
	ts.mustCall("GET", "/v1/admin/question-groups", "", nil, 401)
}

func TestParentGroupIsolation(t *testing.T) {
	ts := newTestServer(t)
	login := func(openid string) string {
		env := ts.mustCall("POST", "/v1/auth/dev-login", "", gin.H{"openid": openid, "nickname": "测试家长"}, 200)
		var d struct {
			AccessToken string `json:"access_token"`
		}
		_ = json.Unmarshal(env.Data, &d)
		return d.AccessToken
	}
	parentA, parentB := login("group-parent-a"), login("group-parent-b")

	created := ts.mustCall("POST", "/v1/question-groups", parentA, gin.H{
		"name": "A 家私有组", "subject": "math", "grade": 8,
		"group_size": 2, "pass_ratio": 0.5,
	}, 200)
	var g struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(created.Data, &g)

	// B 家看不到 A 的私有组，也不能按 ID 读取。
	ts.mustCall("GET", "/v1/question-groups/"+g.ID, parentB, nil, 404)
	itemsB, _ := groupListData(t, ts.mustCall("GET", "/v1/question-groups", parentB, nil, 200).Data)
	for _, item := range itemsB {
		if item["id"] == g.ID {
			t.Fatal("private group leaked into another family's list")
		}
	}

	// 内置组对所有家庭可读，但家长不能往全局组里加题。
	builtin, builtinTotal := groupListData(t, ts.mustCall("GET", "/v1/question-groups", parentA, nil, 200).Data)
	if builtinTotal == 0 {
		t.Fatal("builtin groups not visible to families")
	}
	var builtinID string
	for _, item := range builtin {
		if id, _ := item["id"].(string); strings.HasPrefix(id, "qg_builtin_") {
			builtinID = id
			break
		}
	}
	if builtinID == "" {
		t.Fatal("no builtin group found in family list")
	}
	ts.mustCall("GET", "/v1/question-groups/"+builtinID, parentA, nil, 200)
	ts.mustCall("POST", "/v1/question-groups/"+builtinID+"/items", parentA,
		gin.H{"question_ids": []string{"whatever"}}, 403)

	// 未登录一律拒绝。
	ts.mustCall("GET", "/v1/question-groups", "", nil, 401)
}

func TestAIStatusReportsUnconfiguredWithoutLeakingKey(t *testing.T) {
	ts := newTestServerWithConfig(t, func(cfg *config.Config) {
		cfg.DeepSeekAPIKey = ""
	})
	admin := adminLogin(t, ts)
	env := ts.mustCall("GET", "/v1/admin/ai/status", admin, nil, 200)
	if strings.Contains(string(env.Data), "sk-") {
		t.Fatalf("status leaked a key: %s", env.Data)
	}
	var status struct {
		Configured bool   `json:"configured"`
		Provider   string `json:"provider"`
	}
	_ = json.Unmarshal(env.Data, &status)
	if status.Configured {
		t.Fatal("status should report unconfigured when no key is set")
	}
	ts.mustCall("POST", "/v1/admin/ai/generate", admin, gin.H{
		"subject": "math", "grade": 8, "count": 2,
	}, 503)
}

// 用假的 OpenAI 兼容服务跑完整链路：生成 → 本地审题 → AI 审题 → 草稿 → 审批入库并加入题组。
func TestAIGenerateReviewApproveLifecycle(t *testing.T) {
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		body := string(raw)
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(body, "请出") {
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"questions\":[{\"subject\":\"math\",\"grade\":8,\"type\":\"choice\",\"stem\":\"AI 生成的加法题\",\"options\":[\"1\",\"2\",\"3\",\"4\"],\"correct_index\":1,\"explanation\":\"1+1=2\",\"difficulty\":\"easy\",\"chapter\":\"第一章\",\"topic\":\"加法\"}]}"}}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"reviews\":[{\"index\":0,\"verdict\":\"pass\",\"score\":93,\"issues\":[],\"suggestion\":\"\"}]}"}}]}`))
	}))
	defer mock.Close()

	ts := newTestServerWithConfig(t, func(cfg *config.Config) {
		cfg.DeepSeekAPIKey = "sk-unit-test"
		cfg.DeepSeekBaseURL = mock.URL
		cfg.DeepSeekModel = "deepseek-chat"
		cfg.AITimeoutSec = 5
	})
	admin := adminLogin(t, ts)
	status := ts.mustCall("GET", "/v1/admin/ai/status", admin, nil, 200)
	if !strings.Contains(string(status.Data), `"configured":true`) {
		t.Fatalf("status should report configured: %s", status.Data)
	}

	group := ts.mustCall("POST", "/v1/admin/question-groups", admin, gin.H{
		"name": "AI 入组", "subject": "math", "grade": 8, "group_size": 3, "pass_ratio": 0.6,
	}, 200)
	var g struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(group.Data, &g)

	gen := ts.mustCall("POST", "/v1/admin/ai/generate", admin, gin.H{
		"subject": "math", "grade": 8, "count": 1, "chapter": "第一章", "group_id": g.ID,
	}, 200)
	var generated struct {
		BatchID string `json:"batch_id"`
		Count   int    `json:"count"`
		Drafts  []struct {
			ID     string          `json:"id"`
			Review json.RawMessage `json:"review"`
		} `json:"drafts"`
		Reviews []struct {
			Verdict string `json:"verdict"`
		} `json:"reviews"`
	}
	if err := json.Unmarshal(gen.Data, &generated); err != nil {
		t.Fatalf("decode generate: %s (%v)", gen.Data, err)
	}
	if generated.Count != 1 || len(generated.Drafts) != 1 {
		t.Fatalf("unexpected generate result: %s", gen.Data)
	}
	if len(generated.Reviews) != 1 || generated.Reviews[0].Verdict != "pass" {
		t.Fatalf("AI review was not attached to the draft: %s", gen.Data)
	}

	// 草稿必须是待审状态，正式题库此时还没有 source=ai 的题。
	drafts := ts.mustCall("GET", "/v1/admin/ai/drafts?status=pending", admin, nil, 200)
	var list struct {
		Total int `json:"total"`
	}
	_ = json.Unmarshal(drafts.Data, &list)
	if list.Total != 1 {
		t.Fatalf("pending drafts = %d, want 1", list.Total)
	}

	approved := ts.mustCall("POST", "/v1/admin/ai/drafts/"+generated.Drafts[0].ID+"/approve", admin,
		gin.H{"group_id": g.ID}, 200)
	var result struct {
		Question struct {
			ID     string `json:"id"`
			Source string `json:"source"`
		} `json:"question"`
	}
	_ = json.Unmarshal(approved.Data, &result)
	if result.Question.Source != "ai" || result.Question.ID == "" {
		t.Fatalf("approved question missing: %s", approved.Data)
	}

	detail := ts.mustCall("GET", "/v1/admin/question-groups/"+g.ID, admin, nil, 200)
	var gd struct {
		ItemCount int `json:"item_count"`
		Items     []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	_ = json.Unmarshal(detail.Data, &gd)
	if gd.ItemCount != 1 || len(gd.Items) != 1 || gd.Items[0].ID != result.Question.ID {
		t.Fatalf("approved question was not added to the group: %s", detail.Data)
	}

	// 同一草稿不能重复审批，避免刷出多道正式题。
	ts.mustCall("POST", "/v1/admin/ai/drafts/"+generated.Drafts[0].ID+"/approve", admin,
		gin.H{"group_id": g.ID}, 409)
}

// 配置题组后，整组下发接口返回 N 道组内题，每题都有独立 serve_id。
func TestDeviceQuizGroupServesGroupQuestions(t *testing.T) {
	ts := newTestServer(t)
	parent, device, deviceID, childID := bindDeviceForTest(t, ts, "group-device-parent", "tv-group-device")

	group := ts.mustCall("POST", "/v1/question-groups", parent, gin.H{
		"name": "电视整组", "subject": "math", "grade": 8, "group_size": 3, "pass_ratio": 0.6,
	}, 200)
	var g struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(group.Data, &g)

	ids := []string{}
	for _, stem := range []string{"组内题甲", "组内题乙", "组内题丙"} {
		env := ts.mustCall("POST", "/v1/custom-questions", parent, gin.H{
			"subject": "math", "grade": 8, "type": "choice", "stem": stem,
			"options": []string{"1", "2", "3", "4"}, "correct_index": 0,
		}, 200)
		var q struct {
			ID string `json:"id"`
		}
		_ = json.Unmarshal(env.Data, &q)
		ids = append(ids, q.ID)
	}
	ts.mustCall("POST", "/v1/question-groups/"+g.ID+"/items", parent, gin.H{"question_ids": ids}, 200)

	ts.mustCall("PUT", "/v1/devices/"+deviceID+"/config", parent, gin.H{
		"question_group_id": g.ID, "group_size": 2, "pass_ratio": 0.5,
	}, 200)

	env := ts.mustCall("POST", "/v1/device/quiz/group", device, gin.H{
		"child_id": childID, "count": 2,
	}, 200)
	var out struct {
		Group struct {
			Size            int     `json:"size"`
			PassRatio       float64 `json:"pass_ratio"`
			RequiredCorrect int     `json:"required_correct"`
		} `json:"group"`
		Questions []struct {
			ID      string `json:"id"`
			ServeID string `json:"serve_id"`
		} `json:"questions"`
		ServeIDs []string `json:"serve_ids"`
	}
	if err := json.Unmarshal(env.Data, &out); err != nil {
		t.Fatalf("decode group quiz: %s (%v)", env.Data, err)
	}
	if len(out.Questions) != 2 || len(out.ServeIDs) != 2 {
		t.Fatalf("expected 2 questions with 2 serve ids, got %s", env.Data)
	}
	if out.Group.Size != 2 || out.Group.RequiredCorrect != 1 {
		t.Fatalf("pass ratio was not translated into required_correct: %+v", out.Group)
	}
	for _, q := range out.Questions {
		if q.ServeID == "" {
			t.Fatalf("question %s has no serve_id", q.ID)
		}
		found := false
		for _, id := range ids {
			if id == q.ID {
				found = true
			}
		}
		if !found {
			t.Fatalf("served %s which is not in the configured group", q.ID)
		}
	}
}
