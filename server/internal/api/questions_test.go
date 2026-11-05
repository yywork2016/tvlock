package api_test

import (
	"encoding/json"
	"testing"

	"github.com/gin-gonic/gin"
)

func createQuestion(t *testing.T, ts *testServer, token, stem string) string {
	t.Helper()
	env := ts.mustCall("POST", "/v1/custom-questions", token, gin.H{
		"subject":       "math",
		"grade":         2,
		"type":          "choice",
		"stem":          stem,
		"options":       []string{"1", "2", "3", "4"},
		"correct_index": 0,
	}, 200)
	var q struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(env.Data, &q); err != nil || q.ID == "" {
		t.Fatalf("create question: %s (%v)", env.Data, err)
	}
	return q.ID
}

// S24：题库分页返回 total / has_more，单题按 ID 直取，跨家庭不可见。
func TestQuestionPaginationAndLookup(t *testing.T) {
	ts := newTestServer(t)
	parent, _, _, _ := bindDeviceForTest(t, ts, "page-parent", "tv-page")

	ids := []string{
		createQuestion(t, ts, parent, "分页题 1"),
		createQuestion(t, ts, parent, "分页题 2"),
		createQuestion(t, ts, parent, "分页题 3"),
	}

	env := ts.mustCall("GET", "/v1/questions?source=custom&page=1&page_size=2", parent, nil, 200)
	var page1 struct {
		Items    []struct{ ID string } `json:"items"`
		Total    int                   `json:"total"`
		PageSize int                   `json:"page_size"`
		HasMore  bool                  `json:"has_more"`
	}
	if err := json.Unmarshal(env.Data, &page1); err != nil {
		t.Fatalf("page1 decode: %v", err)
	}
	if page1.Total != 3 || len(page1.Items) != 2 || page1.PageSize != 2 || !page1.HasMore {
		t.Fatalf("unexpected page1: %s", env.Data)
	}

	env = ts.mustCall("GET", "/v1/questions?source=custom&page=2&page_size=2", parent, nil, 200)
	var page2 struct {
		Items   []struct{ ID string } `json:"items"`
		HasMore bool                  `json:"has_more"`
	}
	if err := json.Unmarshal(env.Data, &page2); err != nil {
		t.Fatalf("page2 decode: %v", err)
	}
	if len(page2.Items) != 1 || page2.HasMore {
		t.Fatalf("unexpected page2: %s", env.Data)
	}

	// 分页后编辑页仍能按 ID 取到任意一题。
	env = ts.mustCall("GET", "/v1/questions/"+ids[2], parent, nil, 200)
	var single struct {
		ID   string `json:"id"`
		Stem string `json:"stem"`
	}
	if err := json.Unmarshal(env.Data, &single); err != nil || single.ID != ids[2] {
		t.Fatalf("single question lookup failed: %s (%v)", env.Data, err)
	}

	// 另一个家庭看不到这道题。
	other := ts.mustCall("POST", "/v1/auth/dev-login", "", gin.H{"openid": "page-other", "nickname": "别人家"}, 200)
	var login struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(other.Data, &login); err != nil || login.AccessToken == "" {
		t.Fatalf("other login: %s", other.Data)
	}
	ts.mustCall("GET", "/v1/questions/"+ids[0], login.AccessToken, nil, 404)
}
