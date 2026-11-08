package store

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"sort"
	"strings"
)

// questions_g8a.json 是八上（初二）内置题库的唯一数据源，随二进制一起发布。
// tools/import-questions.js 也读同一份文件做校验与 SQL 导出，避免两处数据漂移。
//
//go:embed questions_g8a.json
var g8aBankJSON []byte

type seedQuestion struct {
	ID          string   `json:"id"`
	Subject     string   `json:"subject"`
	Grade       int      `json:"grade"`
	Type        string   `json:"type"`
	Stem        string   `json:"stem"`
	Options     []string `json:"options"`
	Correct     int      `json:"correct_index"`
	Explanation string   `json:"explanation"`
	Difficulty  string   `json:"difficulty"`
	Chapter     string   `json:"chapter"`
	Topic       string   `json:"topic"`
}

// SeedBuiltin 按题目 ID 幂等补齐所有内置题。
//
// 早期实现是「库中只要已有 builtin 题就整体跳过」，这会让后续新增的内置题永远
// 同步不到已经跑起来的库（线上库就是这样）。改为逐题 INSERT OR IGNORE 后，
// 服务每次启动都会补上缺失的题目，同时不会覆盖家长编辑过或已停用的题。
func (s *Store) SeedBuiltin() error {
	var bank struct {
		Grade     int            `json:"grade"`
		Questions []seedQuestion `json:"questions"`
	}
	if err := json.Unmarshal(g8aBankJSON, &bank); err != nil {
		return fmt.Errorf("parse builtin question bank: %w", err)
	}
	// 八上题库必须整体挂同一个年级（初二 = 8），避免同一批题被拆到多个年级。
	if bank.Grade < 1 || bank.Grade > 9 {
		return fmt.Errorf("builtin question bank has invalid grade %d", bank.Grade)
	}
	for _, q := range bank.Questions {
		if q.Grade != bank.Grade {
			return fmt.Errorf("builtin question %s has grade %d, want bank grade %d", q.ID, q.Grade, bank.Grade)
		}
	}

	// 旧版把初中统一记作 grade=7，八上题也全部挂在 7。拆分初一/初二/初三后，
	// 需要把已经跑起来的库里这些题校正到 8（初二），否则重启后初二孩子抽不到题。
	// 只命中 source='builtin' 且 grade 仍是旧值 7 的八上题、只写 grade 字段：
	// 家长或运营编辑过的题干、选项、状态都不会被覆盖，重复执行也没有副作用。
	const legacyJuniorGrade = 7
	if bank.Grade != legacyJuniorGrade {
		if _, err := s.DB.Exec(`UPDATE questions SET grade = ?
			WHERE id LIKE 'q_g8a_%' AND source = 'builtin' AND grade = ?`, bank.Grade, legacyJuniorGrade); err != nil {
			return fmt.Errorf("migrate legacy builtin question grade: %w", err)
		}
	}

	all := make([]seedQuestion, 0, len(builtinQuestions)+len(bank.Questions))
	all = append(all, builtinQuestions...)
	all = append(all, bank.Questions...)

	now := TS(Now())
	seen := make(map[string]bool, len(all))
	for _, q := range all {
		if q.ID == "" || seen[q.ID] {
			return fmt.Errorf("duplicate or empty builtin question id %q", q.ID)
		}
		seen[q.ID] = true
		if q.Correct < 0 || q.Correct >= len(q.Options) {
			return fmt.Errorf("seed question %s has invalid correct index", q.ID)
		}
		if q.Grade < 0 || q.Grade > 9 {
			return fmt.Errorf("seed question %s has invalid grade %d", q.ID, q.Grade)
		}
		typ := q.Type
		if typ == "" {
			typ = "choice"
		}
		if typ != "choice" && typ != "judge" {
			return fmt.Errorf("seed question %s has invalid type %q", q.ID, typ)
		}
		difficulty := q.Difficulty
		if difficulty == "" {
			difficulty = "normal"
		}
		stars := starsForDifficulty(difficulty)
		_, err := s.DB.Exec(`INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json,
			explanation, difficulty, chapter, topic, stars, status, source, created_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			q.ID, q.Subject, q.Grade, typ, q.Stem, mustJSON(q.Options),
			mustJSON(answerPayload{CorrectIndex: q.Correct}), q.Explanation, difficulty,
			q.Chapter, q.Topic, stars, "active", "builtin", now)
		if err != nil {
			return err
		}
	}
	// 已存在的老库行没有 chapter/topic（当时 JSON 有字段但没落库），补写且不覆盖人工编辑。
	for _, q := range bank.Questions {
		if q.Chapter == "" && q.Topic == "" {
			continue
		}
		if _, err := s.DB.Exec(`UPDATE questions SET chapter = ?, topic = ?
			WHERE id = ? AND source = 'builtin' AND chapter = ''`, q.Chapter, q.Topic, q.ID); err != nil {
			return err
		}
	}
	// 补列前的内置题 stars 落在默认值 3；按难度补写到 2/4，但家长手工改过
	// （不再是默认 3）的题目一律不动。
	for _, q := range all {
		want := starsForDifficulty(q.Difficulty)
		if want == 3 {
			continue
		}
		if _, err := s.DB.Exec(`UPDATE questions SET stars = ?
			WHERE id = ? AND source = 'builtin' AND stars = 3`, want, q.ID); err != nil {
			return err
		}
	}
	return s.seedBuiltinGroups(bank.Grade, bank.Questions)
}

// starsForDifficulty 把题库现有的三档难度映射成 1–5 星中的 2/3/4 星，
// 家长可在后台把个别题调到 1 星或 5 星，用于差异化时长奖励。
func starsForDifficulty(difficulty string) int {
	switch difficulty {
	case "easy":
		return 2
	case "hard":
		return 4
	default:
		return 3
	}
}

// seedBuiltinGroups 按「科目 + 章节」把内置题自动组成题组，让题库开箱即可按组使用。
// 组 ID 由科目/章节哈希生成，与题目顺序无关，重启后依旧稳定；每次启动只补缺失关系。
func (s *Store) seedBuiltinGroups(grade int, questions []seedQuestion) error {
	type bucket struct {
		subject, chapter string
		ids              []string
	}
	byKey := map[string]*bucket{}
	var keys []string
	for _, q := range questions {
		chapter := strings.TrimSpace(q.Chapter)
		if chapter == "" {
			continue
		}
		key := q.Subject + "|" + chapter
		b, ok := byKey[key]
		if !ok {
			b = &bucket{subject: q.Subject, chapter: chapter}
			byKey[key] = b
			keys = append(keys, key)
		}
		b.ids = append(b.ids, q.ID)
	}
	sort.Strings(keys)
	for _, key := range keys {
		b := byKey[key]
		h := fnv.New64a()
		_, _ = h.Write([]byte(key))
		id := fmt.Sprintf("qg_builtin_%016x", h.Sum64())
		size := len(b.ids)
		if size > 5 {
			size = 5
		}
		name := "八上·" + builtinSubjectLabel(b.subject) + "·" + b.chapter
		if err := s.UpsertBuiltinGroup(id, GroupInput{
			Name:        name,
			Subject:     b.subject,
			Grade:       grade,
			Chapter:     b.chapter,
			Description: "按教材章节自动组建，可在题组管理中调整题目与题量",
			GroupSize:   size,
			PassRatio:   0.6,
		}); err != nil {
			return fmt.Errorf("seed builtin group %s: %w", id, err)
		}
		if _, err := s.AddGroupItems(id, b.ids); err != nil {
			return fmt.Errorf("seed builtin group items %s: %w", id, err)
		}
	}
	return nil
}

func builtinSubjectLabel(key string) string {
	labels := map[string]string{
		"chinese": "语文", "math": "数学", "english": "英语", "physics": "物理",
		"ethics": "道法", "history": "历史", "geography": "地理", "biology": "生物",
		"pinyin": "拼音", "poetry": "古诗",
	}
	if v, ok := labels[key]; ok {
		return v
	}
	return key
}

var builtinQuestions = []seedQuestion{
	// 一年级
	{ID: "q_g1_math_01", Subject: "math", Grade: 1, Stem: "3 + 5 = ?", Options: []string{"6", "7", "8", "9"}, Correct: 2, Explanation: "3 加 5 等于 8。", Difficulty: "easy"},
	{ID: "q_g1_math_02", Subject: "math", Grade: 1, Stem: "9 - 4 = ?", Options: []string{"3", "4", "5", "6"}, Correct: 2, Explanation: "9 减 4 等于 5。", Difficulty: "easy"},
	{ID: "q_g1_pinyin_01", Subject: "pinyin", Grade: 1, Stem: "“妈”的正确拼音是？", Options: []string{"mā", "má", "mǎ", "mà"}, Correct: 0, Explanation: "“妈”读第一声 mā。", Difficulty: "easy"},
	{ID: "q_g1_pinyin_02", Subject: "pinyin", Grade: 1, Stem: "“鹅”的正确拼音是？", Options: []string{"ē", "é", "ě", "è"}, Correct: 1, Explanation: "“鹅”读第二声 é。", Difficulty: "easy"},
	{ID: "q_g1_english_01", Subject: "english", Grade: 1, Stem: "“苹果”的英文是？", Options: []string{"apple", "banana", "orange", "pear"}, Correct: 0, Explanation: "apple 是苹果。", Difficulty: "easy"},
	{ID: "q_g1_english_02", Subject: "english", Grade: 1, Stem: "“red” 是什么意思？", Options: []string{"红色", "蓝色", "绿色", "黄色"}, Correct: 0, Explanation: "red 表示红色。", Difficulty: "easy"},
	{ID: "q_g1_poetry_01", Subject: "poetry", Grade: 1, Stem: "“床前明月光”的下一句是？", Options: []string{"疑是地上霜", "举头望明月", "低头思故乡", "春眠不觉晓"}, Correct: 0, Explanation: "出自李白《静夜思》。", Difficulty: "easy"},
	{ID: "q_g1_poetry_02", Subject: "poetry", Grade: 1, Stem: "《咏鹅》的作者是？", Options: []string{"骆宾王", "李白", "杜甫", "王维"}, Correct: 0, Explanation: "《咏鹅》是骆宾王的作品。", Difficulty: "easy"},

	// 二年级
	{ID: "q_g2_math_01", Subject: "math", Grade: 2, Stem: "7 × 3 = ?", Options: []string{"18", "21", "24", "27"}, Correct: 1, Explanation: "三七二十一。", Difficulty: "easy"},
	{ID: "q_g2_math_02", Subject: "math", Grade: 2, Stem: "48 ÷ 6 = ?", Options: []string{"6", "7", "8", "9"}, Correct: 2, Explanation: "六八四十八。", Difficulty: "easy"},
	{ID: "q_g2_pinyin_01", Subject: "pinyin", Grade: 2, Stem: "“葡萄”的正确拼音是？", Options: []string{"pú tao", "pǔ tao", "pū tao", "pù tao"}, Correct: 0, Explanation: "“葡萄”读 pú tao。", Difficulty: "normal"},
	{ID: "q_g2_pinyin_02", Subject: "pinyin", Grade: 2, Stem: "“绿”的正确拼音是？", Options: []string{"lǜ", "lù", "lǚ", "lú"}, Correct: 0, Explanation: "“绿”读 lǜ。", Difficulty: "normal"},
	{ID: "q_g2_english_01", Subject: "english", Grade: 2, Stem: "“狗”的英文是？", Options: []string{"dog", "cat", "bird", "fish"}, Correct: 0, Explanation: "dog 是狗。", Difficulty: "easy"},
	{ID: "q_g2_english_02", Subject: "english", Grade: 2, Stem: "“yellow” 是什么意思？", Options: []string{"黄色", "紫色", "橙色", "白色"}, Correct: 0, Explanation: "yellow 表示黄色。", Difficulty: "easy"},
	{ID: "q_g2_poetry_01", Subject: "poetry", Grade: 2, Stem: "“白日依山尽”的下一句是？", Options: []string{"黄河入海流", "欲穷千里目", "更上一层楼", "床前明月光"}, Correct: 0, Explanation: "出自王之涣《登鹳雀楼》。", Difficulty: "normal"},
	{ID: "q_g2_poetry_02", Subject: "poetry", Grade: 2, Stem: "《静夜思》的作者是？", Options: []string{"李白", "杜甫", "白居易", "孟浩然"}, Correct: 0, Explanation: "《静夜思》是李白的作品。", Difficulty: "easy"},

	// 三年级
	{ID: "q_g3_math_01", Subject: "math", Grade: 3, Stem: "12 × 4 = ?", Options: []string{"36", "44", "48", "52"}, Correct: 2, Explanation: "12 乘 4 等于 48。", Difficulty: "normal"},
	{ID: "q_g3_math_02", Subject: "math", Grade: 3, Stem: "96 ÷ 8 = ?", Options: []string{"10", "11", "12", "13"}, Correct: 2, Explanation: "8 乘 12 等于 96。", Difficulty: "normal"},
	{ID: "q_g3_pinyin_01", Subject: "pinyin", Grade: 3, Stem: "“踌躇”的正确拼音是？", Options: []string{"chóu chú", "chóu chǔ", "zhóu chú", "chóu zhú"}, Correct: 0, Explanation: "“踌躇”读 chóu chú。", Difficulty: "hard"},
	{ID: "q_g3_pinyin_02", Subject: "pinyin", Grade: 3, Stem: "“倔强”中“强”的读音是？", Options: []string{"jiàng", "qiáng", "qiǎng", "jiáng"}, Correct: 0, Explanation: "“倔强”读 jué jiàng。", Difficulty: "hard"},
	{ID: "q_g3_english_01", Subject: "english", Grade: 3, Stem: "“library” 是什么意思？", Options: []string{"图书馆", "实验室", "体育馆", "厨房"}, Correct: 0, Explanation: "library 是图书馆。", Difficulty: "normal"},
	{ID: "q_g3_english_02", Subject: "english", Grade: 3, Stem: "“I ___ a student.” 应填？", Options: []string{"am", "is", "are", "be"}, Correct: 0, Explanation: "主语 I 后接 am。", Difficulty: "normal"},
	{ID: "q_g3_poetry_01", Subject: "poetry", Grade: 3, Stem: "“欲穷千里目”的下一句是？", Options: []string{"更上一层楼", "黄河入海流", "白日依山尽", "一览众山小"}, Correct: 0, Explanation: "出自《登鹳雀楼》。", Difficulty: "normal"},
	{ID: "q_g3_poetry_02", Subject: "poetry", Grade: 3, Stem: "“不知细叶谁裁出”的下一句是？", Options: []string{"二月春风似剪刀", "万条垂下绿丝绦", "碧玉妆成一树高", "忙趁东风放纸鸢"}, Correct: 0, Explanation: "出自贺知章《咏柳》。", Difficulty: "normal"},
}
