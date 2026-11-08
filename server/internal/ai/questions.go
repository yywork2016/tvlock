package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"
)

// QuestionDraft 是 AI 生成后、入库之前的中间表示。
// 字段刻意与后台题目表单一致，方便审批时直接复用现有的 questionReq.validate()。
type QuestionDraft struct {
	Subject      string   `json:"subject"`
	Grade        int      `json:"grade"`
	Type         string   `json:"type"`
	Stem         string   `json:"stem"`
	Options      []string `json:"options"`
	CorrectIndex int      `json:"correct_index"`
	Explanation  string   `json:"explanation"`
	Difficulty   string   `json:"difficulty"`
	Chapter      string   `json:"chapter"`
	Topic        string   `json:"topic"`
}

type GenerateSpec struct {
	Subject      string
	Grade        int
	Chapter      string
	Topic        string
	Count        int
	Difficulty   string
	ExcludeStems []string
}

type ReviewResult struct {
	Index      int      `json:"index"`
	Verdict    string   `json:"verdict"` // pass / revise / reject
	Score      int      `json:"score"`   // 0-100
	Issues     []string `json:"issues"`
	Suggestion string   `json:"suggestion"`
}

type Service struct {
	client *Client
}

func NewService(c *Client) *Service { return &Service{client: c} }

func (s *Service) Ready() bool { return s != nil && s.client.Ready() }

var gradeNames = map[int]string{
	0: "幼儿", 1: "小学一年级", 2: "小学二年级", 3: "小学三年级",
	4: "小学四年级", 5: "小学五年级", 6: "小学六年级",
	7: "初一", 8: "初二", 9: "初三",
}

func gradeName(g int) string {
	if v, ok := gradeNames[g]; ok {
		return v
	}
	return fmt.Sprintf("年级%d", g)
}

const generateSystem = `你是一位严谨的中国中小学命题老师，负责为「先答题再看电视」的家庭学习系统出题。
只输出一个 JSON 对象，格式为 {"questions": [ ... ]}，不要输出任何解释文字、Markdown 或代码块。
每道题必须包含字段：subject, grade, type, stem, options, correct_index, explanation, difficulty, chapter, topic。
硬性要求：
1. type 只能是 "choice"（单选）或 "judge"（判断）。judge 题的 options 必须恰好是 ["正确","错误"]。
2. choice 题给 4 个选项，选项之间不能重复、不能含糊、不能使用「以上都对/以上都不对」。
3. correct_index 是正确选项在 options 中的下标，从 0 开始，必须指向唯一正确答案。
4. stem 用简体中文，1-200 字，题干自足，不依赖图片或外部材料；知识点必须与该年级教材相符，不要超纲。
5. explanation 给出简明解析并说明为什么选该项，不超过 500 字。
6. difficulty 只能是 easy / normal / hard。
7. 题目之间不得重复或只是换数字的同质题；不要编造事实、年份、人名或课文原文。
8. 输出题数必须正好等于要求的数量。`

const reviewSystem = `你是一位严格的中小学题目审核员，负责检查题目是否适合给孩子作答。
只输出一个 JSON 对象，格式为 {"reviews":[{"index":0,"verdict":"pass","score":90,"issues":[],"suggestion":""}]}。
reviews 数组长度必须与输入题目数一致，index 从 0 开始且与输入顺序一一对应。
verdict 只能是 pass / revise / reject：
- pass：题意清晰、答案唯一且正确、解析准确、难度与年级匹配。
- revise：有小瑕疵（表述、选项、解析），但修正后可用，必须在 suggestion 里给出具体改法。
- reject：答案错误、事实性错误、超纲、有歧义、重复或无法判断，必须说明原因。
score 为 0-100 的整数。issues 是具体问题列表，没有则给空数组。
不要修改或新增题目，只给审核结论。`

// Generate 让模型按规格批量出题，并立刻做本地规则审题。
// 本地审题是硬门槛：任何字段不合法、答案越界、题干重复的题都会被丢弃，
// 绝不因为「模型说自己对」就进入待审草稿。warnings 记录被丢弃的原因。
func (s *Service) Generate(ctx context.Context, spec GenerateSpec, allowed map[string]bool) ([]QuestionDraft, []string, error) {
	if !s.Ready() {
		return nil, nil, fmt.Errorf("AI service is not configured")
	}
	if !allowed[spec.Subject] {
		return nil, nil, fmt.Errorf("unknown subject %q", spec.Subject)
	}
	if spec.Grade < 0 || spec.Grade > 9 {
		return nil, nil, fmt.Errorf("grade must be 0-9")
	}
	if spec.Count <= 0 || spec.Count > 20 {
		return nil, nil, fmt.Errorf("count must be 1-20")
	}
	if spec.Difficulty == "" {
		spec.Difficulty = "normal"
	}
	if spec.Difficulty != "easy" && spec.Difficulty != "normal" && spec.Difficulty != "hard" {
		return nil, nil, fmt.Errorf("difficulty must be easy/normal/hard")
	}

	user := fmt.Sprintf(`请出 %d 道题。
科目：%s；年级：%s（grade=%d）；难度：%s。
章节：%s；知识点：%s。
已有题干（务必避开这些题及高度相似的题）：%s
输出 {"questions":[...]}，其中每道题的 subject 固定为 "%s"、grade 固定为 %d、difficulty 固定为 "%s"。`,
		spec.Count, spec.Subject, gradeName(spec.Grade), spec.Grade, spec.Difficulty,
		emptyAs(spec.Chapter, "不限"), emptyAs(spec.Topic, "不限"),
		joinStems(spec.ExcludeStems), spec.Subject, spec.Grade, spec.Difficulty)

	var payload struct {
		Questions []QuestionDraft `json:"questions"`
	}
	if err := s.client.chatJSON(ctx, generateSystem, user, 0.8, &payload); err != nil {
		return nil, nil, err
	}
	if len(payload.Questions) == 0 {
		return nil, nil, fmt.Errorf("AI returned no questions")
	}

	out := make([]QuestionDraft, 0, len(payload.Questions))
	warnings := []string{}
	seen := map[string]bool{}
	for _, stem := range spec.ExcludeStems {
		seen[normalizeStem(stem)] = true
	}
	for i, raw := range payload.Questions {
		d, err := ValidateDraft(raw, allowed)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("第 %d 题丢弃：%v", i+1, err))
			continue
		}
		// 出题规格是硬约束，模型自行改科目/年级/难度一律纠正而非信任。
		d.Subject, d.Grade, d.Difficulty = spec.Subject, spec.Grade, spec.Difficulty
		if d.Chapter == "" {
			d.Chapter = spec.Chapter
		}
		if d.Topic == "" {
			d.Topic = spec.Topic
		}
		key := normalizeStem(d.Stem)
		if seen[key] {
			warnings = append(warnings, fmt.Sprintf("第 %d 题丢弃：与已有题目重复", i+1))
			continue
		}
		seen[key] = true
		out = append(out, d)
		if len(out) >= spec.Count {
			break
		}
	}
	if len(out) == 0 {
		return nil, warnings, fmt.Errorf("no valid question survived local review: %s", strings.Join(warnings, "; "))
	}
	return out, warnings, nil
}

// Review 把题目交给模型做语义审题；本地字段校验已在 Generate/审批前完成，
// 这里专注答案正确性、超纲、歧义、解析质量等规则无法覆盖的问题。
func (s *Service) Review(ctx context.Context, drafts []QuestionDraft) ([]ReviewResult, error) {
	if !s.Ready() {
		return nil, fmt.Errorf("AI service is not configured")
	}
	if len(drafts) == 0 || len(drafts) > 20 {
		return nil, fmt.Errorf("review count must be 1-20")
	}
	items := make([]map[string]any, 0, len(drafts))
	for i, d := range drafts {
		items = append(items, map[string]any{
			"index": i, "subject": d.Subject, "grade": d.Grade, "type": d.Type,
			"stem": d.Stem, "options": d.Options, "correct_index": d.CorrectIndex,
			"explanation": d.Explanation, "difficulty": d.Difficulty,
		})
	}
	userJSON, err := json.Marshal(map[string]any{"questions": items})
	if err != nil {
		return nil, fmt.Errorf("encode review input: %w", err)
	}
	var payload struct {
		Reviews []ReviewResult `json:"reviews"`
	}
	if err := s.client.chatJSON(ctx, reviewSystem,
		"请审核以下题目，逐题给出结论：\n"+string(userJSON), 0.2, &payload); err != nil {
		return nil, err
	}
	out := make([]ReviewResult, len(drafts))
	for i := range out {
		out[i] = ReviewResult{Index: i, Verdict: "revise", Score: 0,
			Issues: []string{"模型未给出该题的审核结论，请人工复核"}}
	}
	for _, r := range payload.Reviews {
		if r.Index < 0 || r.Index >= len(out) {
			continue
		}
		if r.Verdict != "pass" && r.Verdict != "revise" && r.Verdict != "reject" {
			r.Verdict = "revise"
		}
		if r.Score < 0 {
			r.Score = 0
		}
		if r.Score > 100 {
			r.Score = 100
		}
		if r.Issues == nil {
			r.Issues = []string{}
		}
		out[r.Index] = r
	}
	return out, nil
}

// ValidateDraft 是本地规则审题：所有字段都按后台题目表单的约束归一与校验。
// 这是模型输出进入系统的唯一入口，审批入库前 API 层还会再校验一次。
func ValidateDraft(d QuestionDraft, allowed map[string]bool) (QuestionDraft, error) {
	d.Subject = strings.TrimSpace(d.Subject)
	d.Type = strings.TrimSpace(d.Type)
	d.Stem = strings.TrimSpace(d.Stem)
	d.Explanation = strings.TrimSpace(d.Explanation)
	d.Difficulty = strings.TrimSpace(d.Difficulty)
	d.Chapter = strings.TrimSpace(d.Chapter)
	d.Topic = strings.TrimSpace(d.Topic)

	if !allowed[d.Subject] {
		return d, fmt.Errorf("unknown subject %q", d.Subject)
	}
	if d.Grade < 0 || d.Grade > 9 {
		return d, fmt.Errorf("grade must be 0-9")
	}
	if d.Type == "" {
		d.Type = "choice"
	}
	if d.Type != "choice" && d.Type != "judge" {
		return d, fmt.Errorf("type must be choice/judge")
	}
	if d.Stem == "" || utf8.RuneCountInString(d.Stem) > 200 {
		return d, fmt.Errorf("stem must be 1-200 characters")
	}
	if d.Type == "judge" {
		// 判断题统一成平台固定选项，避免模型写出「对/错」「√/×」等无法判分的变体。
		// 关键是按「原答案文本」重新定位下标，而不是直接沿用模型给的下标：
		// 选项顺序一变，直接沿用会把「正确」错映射成「错误」。
		correctText := ""
		if d.CorrectIndex >= 0 && d.CorrectIndex < len(d.Options) {
			correctText = strings.TrimSpace(d.Options[d.CorrectIndex])
		}
		d.Options = []string{"正确", "错误"}
		d.CorrectIndex = 0
		if isFalseLabel(correctText) {
			d.CorrectIndex = 1
		}
	} else {
		if len(d.Options) < 2 || len(d.Options) > 6 {
			return d, fmt.Errorf("options must be 2-6 items")
		}
		cleaned := make([]string, 0, len(d.Options))
		distinct := map[string]bool{}
		for _, o := range d.Options {
			o = strings.TrimSpace(o)
			if o == "" || utf8.RuneCountInString(o) > 80 {
				return d, fmt.Errorf("each option must be 1-80 characters")
			}
			if distinct[o] {
				return d, fmt.Errorf("duplicate option %q", o)
			}
			distinct[o] = true
			cleaned = append(cleaned, o)
		}
		d.Options = cleaned
	}
	if d.CorrectIndex < 0 || d.CorrectIndex >= len(d.Options) {
		return d, fmt.Errorf("correct_index out of range")
	}
	if utf8.RuneCountInString(d.Explanation) > 500 {
		return d, fmt.Errorf("explanation too long")
	}
	if d.Difficulty != "easy" && d.Difficulty != "normal" && d.Difficulty != "hard" {
		d.Difficulty = "normal"
	}
	if utf8.RuneCountInString(d.Chapter) > 60 || utf8.RuneCountInString(d.Topic) > 60 {
		return d, fmt.Errorf("chapter/topic too long")
	}
	return d, nil
}

// isFalseLabel 识别判断题里表示「错误」的各种变体，其余一律按「正确」处理。
func isFalseLabel(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "错误", "错", "不对", "×", "x", "✗", "false", "f", "no":
		return true
	}
	return false
}

func normalizeStem(s string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(s)), "")
}

func emptyAs(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return v
}

func joinStems(stems []string) string {
	if len(stems) == 0 {
		return "（无）"
	}
	limit := len(stems)
	if limit > 40 {
		limit = 40
	}
	return "；" + strings.Join(stems[:limit], "；")
}
