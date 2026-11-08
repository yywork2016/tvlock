package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"kidslock/server/internal/config"
)

var testSubjects = map[string]bool{"math": true, "chinese": true, "physics": true}

// mockAI 起一个假的 OpenAI 兼容服务，返回指定 content，并记录收到的请求。
func mockAI(t *testing.T, content string, status int) (*Service, *config.Config, func()) {
	t.Helper()
	var gotAuth, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		buf := make([]byte, 1<<16)
		n, _ := r.Body.Read(buf)
		gotBody = string(buf[:n])
		if r.URL.Path != "/chat/completions" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if status != 200 {
			_, _ = w.Write([]byte(`{"error":{"message":"upstream failure"}}`))
			return
		}
		resp, _ := json.Marshal(map[string]any{
			"choices": []any{map[string]any{"message": map[string]any{"content": content}}},
		})
		_, _ = w.Write(resp)
	}))
	cfg := &config.Config{
		DeepSeekAPIKey:  "sk-test-secret",
		DeepSeekBaseURL: srv.URL,
		DeepSeekModel:   "deepseek-chat",
		AITimeoutSec:    5,
	}
	svc := NewService(New(*cfg))
	return svc, cfg, func() {
		if gotAuth != "Bearer sk-test-secret" {
			t.Errorf("authorization header = %q", gotAuth)
		}
		if !strings.Contains(gotBody, `"response_format"`) {
			t.Errorf("request did not ask for JSON mode: %s", gotBody)
		}
		srv.Close()
	}
}

func draftJSON(items ...map[string]any) string {
	b, _ := json.Marshal(map[string]any{"questions": items})
	return string(b)
}

func goodDraft(stem string) map[string]any {
	return map[string]any{
		"subject": "math", "grade": 8, "type": "choice", "stem": stem,
		"options": []string{"A", "B", "C", "D"}, "correct_index": 1,
		"explanation": "因为 B 正确。", "difficulty": "easy",
		"chapter": "第一章", "topic": "加法",
	}
}

func TestGenerateKeepsOnlyLocallyValidQuestions(t *testing.T) {
	badIndex := goodDraft("下标越界的题")
	badIndex["correct_index"] = 9
	duplicateOption := goodDraft("选项重复的题")
	duplicateOption["options"] = []string{"A", "A", "C", "D"}
	judge := map[string]any{
		"subject": "physics", "grade": 8, "type": "judge", "stem": "光在真空中沿直线传播。",
		"options": []string{"√", "×"}, "correct_index": 0,
		"explanation": "光在同种均匀介质中沿直线传播。", "difficulty": "normal",
	}
	content := draftJSON(goodDraft("第一道合法题"), badIndex, duplicateOption,
		goodDraft("第一道合法题"), judge)
	svc, _, done := mockAI(t, content, 200)
	defer done()

	drafts, warnings, err := svc.Generate(context.Background(), GenerateSpec{
		Subject: "math", Grade: 8, Count: 5, Difficulty: "easy",
	}, testSubjects)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if len(drafts) != 2 {
		t.Fatalf("kept %d drafts, want 2: %+v", len(drafts), drafts)
	}
	if len(warnings) < 3 {
		t.Fatalf("expected warnings for rejected drafts, got %+v", warnings)
	}
	for _, d := range drafts {
		if d.Subject != "math" || d.Grade != 8 || d.Difficulty != "easy" {
			t.Fatalf("model was allowed to override the spec: %+v", d)
		}
		if d.CorrectIndex < 0 || d.CorrectIndex >= len(d.Options) {
			t.Fatalf("invalid answer survived: %+v", d)
		}
	}
}

func TestGenerateNormalizesJudgeQuestions(t *testing.T) {
	trueQuestion := map[string]any{
		"subject": "physics", "grade": 8, "type": "judge", "stem": "真空不能传声。",
		"options": []string{"√", "×"}, "correct_index": 0,
		"explanation": "声音传播需要介质。", "difficulty": "normal",
	}
	falseQuestion := map[string]any{
		"subject": "physics", "grade": 8, "type": "judge", "stem": "声音能在真空中传播。",
		"options": []string{"×", "√"}, "correct_index": 0,
		"explanation": "真空不能传声。", "difficulty": "normal",
	}
	svc, _, done := mockAI(t, draftJSON(trueQuestion, falseQuestion), 200)
	defer done()

	drafts, _, err := svc.Generate(context.Background(), GenerateSpec{
		Subject: "physics", Grade: 8, Count: 2,
	}, testSubjects)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if len(drafts) != 2 {
		t.Fatalf("got %d drafts, want 2", len(drafts))
	}
	for _, d := range drafts {
		if len(d.Options) != 2 || d.Options[0] != "正确" || d.Options[1] != "错误" {
			t.Fatalf("judge options not normalized: %+v", d.Options)
		}
	}
	if drafts[0].CorrectIndex != 0 {
		t.Fatalf("√ should map to 正确 (0), got %d", drafts[0].CorrectIndex)
	}
	if drafts[1].CorrectIndex != 1 {
		t.Fatalf("× should map to 错误 (1), got %d", drafts[1].CorrectIndex)
	}
}

func TestGenerateSupportsFencedJSONAndRejectsBadSpec(t *testing.T) {
	content := "```json\n" + draftJSON(goodDraft("带代码块的题")) + "\n```"
	svc, cfg, done := mockAI(t, content, 200)
	defer done()

	if _, _, err := svc.Generate(context.Background(), GenerateSpec{
		Subject: "math", Grade: 8, Count: 1,
	}, testSubjects); err != nil {
		t.Fatalf("fenced JSON should be accepted: %v", err)
	}
	if _, _, err := svc.Generate(context.Background(), GenerateSpec{
		Subject: "not-a-subject", Grade: 8, Count: 1,
	}, testSubjects); err == nil {
		t.Fatal("unknown subject must be rejected locally")
	}
	if _, _, err := svc.Generate(context.Background(), GenerateSpec{
		Subject: "math", Grade: 8, Count: 99,
	}, testSubjects); err == nil {
		t.Fatal("oversized batch must be rejected locally")
	}

	unconfigured := NewService(New(config.Config{DeepSeekBaseURL: cfg.DeepSeekBaseURL}))
	if unconfigured.Ready() {
		t.Fatal("client without API key must not be ready")
	}
	if _, _, err := unconfigured.Generate(context.Background(), GenerateSpec{
		Subject: "math", Grade: 8, Count: 1,
	}, testSubjects); err == nil {
		t.Fatal("unconfigured service must fail explicitly")
	}
}

func TestReviewFillsMissingAndClampsFields(t *testing.T) {
	content := `{"reviews":[{"index":0,"verdict":"pass","score":95,"issues":[],"suggestion":""},
		{"index":1,"verdict":"WRONG","score":999,"issues":null,"suggestion":"改一下"},
		{"index":99,"verdict":"pass","score":80,"issues":[]}]}`
	svc, _, done := mockAI(t, content, 200)
	defer done()

	drafts := []QuestionDraft{{Stem: "题1"}, {Stem: "题2"}, {Stem: "题3"}}
	results, err := svc.Review(context.Background(), drafts)
	if err != nil {
		t.Fatalf("review: %v", err)
	}
	if len(results) != 3 {
		t.Fatalf("got %d reviews, want 3", len(results))
	}
	if results[0].Verdict != "pass" || results[0].Score != 95 {
		t.Fatalf("first review = %+v", results[0])
	}
	if results[1].Verdict != "revise" || results[1].Score != 100 || results[1].Issues == nil {
		t.Fatalf("invalid model output not normalized: %+v", results[1])
	}
	if results[2].Verdict != "revise" || results[2].Score != 0 {
		t.Fatalf("missing review not defaulted to manual: %+v", results[2])
	}
}

func TestClientReportsHTTPErrorWithoutLeakingKey(t *testing.T) {
	svc, _, done := mockAI(t, `{"error":{"message":"nope"}}`, 500)
	defer done()
	_, _, err := svc.Generate(context.Background(), GenerateSpec{
		Subject: "math", Grade: 8, Count: 1,
	}, testSubjects)
	if err == nil {
		t.Fatal("HTTP 500 should surface as an error")
	}
	if strings.Contains(err.Error(), "sk-test-secret") {
		t.Fatalf("error leaked the API key: %v", err)
	}
}

func TestValidateDraftRejectsMalformedQuestion(t *testing.T) {
	cases := []QuestionDraft{
		{Subject: "math", Grade: 12, Type: "choice", Stem: "x", Options: []string{"a", "b"}, CorrectIndex: 0},
		{Subject: "math", Grade: 8, Type: "essay", Stem: "x", Options: []string{"a", "b"}, CorrectIndex: 0},
		{Subject: "math", Grade: 8, Type: "choice", Stem: "", Options: []string{"a", "b"}, CorrectIndex: 0},
		{Subject: "math", Grade: 8, Type: "choice", Stem: "x", Options: []string{"a"}, CorrectIndex: 0},
		{Subject: "math", Grade: 8, Type: "choice", Stem: "x", Options: []string{"a", "b"}, CorrectIndex: 5},
	}
	for i, d := range cases {
		if _, err := ValidateDraft(d, testSubjects); err == nil {
			t.Errorf("case %d should be rejected: %+v", i, d)
		}
	}
}
