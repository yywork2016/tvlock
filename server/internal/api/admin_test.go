package api_test

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func adminLogin(t *testing.T, ts *testServer) string {
	t.Helper()
	env := ts.mustCall("POST", "/v1/admin/login", "", gin.H{
		"username": "admin",
		"password": "admin123",
	}, 200)
	var data struct {
		AccessToken string `json:"access_token"`
		Admin       struct {
			Username string `json:"username"`
		} `json:"admin"`
	}
	if err := json.Unmarshal(env.Data, &data); err != nil {
		t.Fatalf("decode admin login: %v", err)
	}
	if data.AccessToken == "" || data.Admin.Username != "admin" {
		t.Fatalf("unexpected admin login: %s", env.Data)
	}
	return data.AccessToken
}

func TestAdminAuthAndStats(t *testing.T) {
	ts := newTestServer(t)

	// 错误口令先记一次失败，但仍允许随后正常登录。
	ts.mustCall("POST", "/v1/admin/login", "", gin.H{
		"username": "admin",
		"password": "wrong-pass",
	}, 401)

	token := adminLogin(t, ts)

	// 未携带 token 与家长 token 都不能进入运营接口。
	ts.mustCall("GET", "/v1/admin/stats", "", nil, 401)
	parent := ts.mustCall("POST", "/v1/auth/dev-login", "", gin.H{"nickname": "测试家长"}, 200)
	var parentData struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.Unmarshal(parent.Data, &parentData)
	ts.mustCall("GET", "/v1/admin/stats", parentData.AccessToken, nil, 401)

	env := ts.mustCall("GET", "/v1/admin/stats", token, nil, 200)
	var stats struct {
		Users    int `json:"users"`
		Families int `json:"families"`
		Children int `json:"children"`
		Devices  struct {
			Total  int `json:"total"`
			Bound  int `json:"bound"`
			Online int `json:"online"`
		} `json:"devices"`
		Today struct {
			Attempts int     `json:"attempts"`
			Accuracy float64 `json:"accuracy"`
		} `json:"today"`
		WrongPending    int `json:"wrong_pending"`
		PendingCommands int `json:"pending_commands"`
		RecentAudits    []struct {
			Action string `json:"action"`
		} `json:"recent_audits"`
		ServerTime string `json:"server_time"`
	}
	if err := json.Unmarshal(env.Data, &stats); err != nil {
		t.Fatalf("decode stats: %v", err)
	}
	if stats.Children < 1 || stats.Families != 1 {
		t.Fatalf("mock login should create one family and one child: %s", env.Data)
	}
	if stats.ServerTime == "" || len(stats.RecentAudits) == 0 {
		t.Fatalf("stats missing server time or audits: %s", env.Data)
	}
	hasLogin := false
	for _, a := range stats.RecentAudits {
		if a.Action == "admin.login" {
			hasLogin = true
		}
	}
	if !hasLogin {
		t.Fatalf("recent audits missing admin.login: %s", env.Data)
	}

	for _, path := range []string{"/v1/admin/users", "/v1/admin/families", "/v1/admin/devices", "/v1/admin/audits", "/v1/admin/questions"} {
		env := ts.mustCall("GET", path, token, nil, 200)
		var page struct {
			Items []json.RawMessage `json:"items"`
			Total int               `json:"total"`
			Page  int               `json:"page"`
		}
		if err := json.Unmarshal(env.Data, &page); err != nil {
			t.Fatalf("%s decode: %v", path, err)
		}
		if page.Page != 1 || page.Items == nil {
			t.Fatalf("%s unexpected payload: %s", path, env.Data)
		}
	}
}

func TestAdminQuestionCRUD(t *testing.T) {
	ts := newTestServer(t)
	token := adminLogin(t, ts)

	invalid := gin.H{
		"subject":       "math",
		"grade":         3,
		"stem":          "1 + 1 = ?",
		"options":       []string{"2"},
		"correct_index": 0,
	}
	ts.mustCall("POST", "/v1/admin/questions", token, invalid, 400)

	payload := gin.H{
		"subject":       "math",
		"grade":         3,
		"type":          "choice",
		"stem":          "运营新增：7 × 8 = ?",
		"options":       []string{"54", "56", "58", "64"},
		"correct_index": 1,
		"explanation":   "七八五十六",
		"difficulty":    "normal",
		"status":        "active",
	}
	env := ts.mustCall("POST", "/v1/admin/questions", token, payload, 200)
	var created struct {
		ID           string   `json:"id"`
		Source       string   `json:"source"`
		Status       string   `json:"status"`
		Stem         string   `json:"stem"`
		Options      []string `json:"options"`
		CorrectIndex int      `json:"correct_index"`
	}
	if err := json.Unmarshal(env.Data, &created); err != nil {
		t.Fatalf("decode created question: %v", err)
	}
	if created.ID == "" || created.Source != "admin" || created.Status != "active" {
		t.Fatalf("unexpected created question: %s", env.Data)
	}
	if len(created.Options) != 4 || created.CorrectIndex != 1 {
		t.Fatalf("options not persisted: %s", env.Data)
	}

	env = ts.mustCall("GET", "/v1/admin/questions?q="+created.ID+"&page=1&page_size=10", token, nil, 200)
	if !strings.Contains(string(env.Data), created.ID) {
		t.Fatalf("created question not listed: %s", env.Data)
	}

	update := gin.H{
		"subject":       "math",
		"grade":         4,
		"type":          "choice",
		"stem":          "运营编辑：8 × 8 = ?",
		"options":       []string{"60", "62", "64"},
		"correct_index": 2,
		"explanation":   "八八六十四",
		"difficulty":    "easy",
		"status":        "active",
	}
	env = ts.mustCall("PUT", "/v1/admin/questions/"+created.ID, token, update, 200)
	if !strings.Contains(string(env.Data), "运营编辑") || !strings.Contains(string(env.Data), `"grade":4`) {
		t.Fatalf("question not updated: %s", env.Data)
	}

	env = ts.mustCall("DELETE", "/v1/admin/questions/"+created.ID, token, nil, 200)
	if !strings.Contains(string(env.Data), `"status":"inactive"`) {
		t.Fatalf("delete should deactivate: %s", env.Data)
	}

	env = ts.mustCall("GET", "/v1/admin/questions?q="+created.ID+"&status=inactive", token, nil, 200)
	if !strings.Contains(string(env.Data), created.ID) {
		t.Fatalf("inactive question not listed: %s", env.Data)
	}

	env = ts.mustCall("GET", "/v1/admin/audits?q=question&page_size=10", token, nil, 200)
	body := string(env.Data)
	if !strings.Contains(body, "question.create") || !strings.Contains(body, "question.update") || !strings.Contains(body, "question.deactivate") {
		t.Fatalf("question audits missing: %s", body)
	}
}

func TestAdminUIContract(t *testing.T) {
	ts := newTestServer(t)

	client := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	for _, path := range []string{"/", "/admin"} {
		resp, err := client.Get(ts.srv.URL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusFound || resp.Header.Get("Location") != "/admin/" {
			t.Fatalf("%s should redirect to /admin/, got %d %q", path, resp.StatusCode, resp.Header.Get("Location"))
		}
	}

	resp, err := ts.srv.Client().Get(ts.srv.URL + "/admin/")
	if err != nil {
		t.Fatalf("GET /admin/: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		t.Fatalf("/admin/ status=%d body=%s", resp.StatusCode, body)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "text/html") {
		t.Fatalf("unexpected content type: %s", ct)
	}
	html := string(body)
	for _, want := range []string{
		"运营管理台", "gridstack-all.js", "dashboardGrid", "app.js",
		// 题组与 AI 出题两个视图必须随 go:embed 一起发布，避免页面有导航但没内容。
		"view-groups", "view-ai", "groupsBody", "aiBody",
		// 学习计划视图：导航、今日进度、规则表单与复习排期必须一起发布。
		"view-study", "studySummary", "studyForm", "studyReviewBody",
		// 设备管理与版本发布：导航、设备表新列、发布列表与表单必须一起发布。
		"view-releases", "releasesBody", "releaseForm", "createReleaseBtn",
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("/admin/ missing %q", want)
		}
	}

	jsResp, err := ts.srv.Client().Get(ts.srv.URL + "/admin/app.js")
	if err != nil {
		t.Fatalf("GET app.js: %v", err)
	}
	defer jsResp.Body.Close()
	js, _ := io.ReadAll(jsResp.Body)
	for _, want := range []string{"loadGroups", "loadAI", "generateAIDrafts", "/ai/generate",
		"loadStudy", "saveStudy", "/study/overview", "/study/plan",
		"loadReleases", "saveRelease", "/app-releases", "releaseState"} {
		if !strings.Contains(string(js), want) {
			t.Fatalf("app.js missing %q", want)
		}
	}

	resp, err = ts.srv.Client().Get(ts.srv.URL + "/admin/styles.css")
	if err != nil {
		t.Fatalf("GET styles.css: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("styles.css status=%d", resp.StatusCode)
	}
	css, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(css), "--accent") {
		t.Fatalf("styles.css looks wrong: %s", css[:min(len(css), 80)])
	}
}
