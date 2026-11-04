package store

import (
	"fmt"
)

type seedQuestion struct {
	ID          string
	Subject     string
	Grade       int
	Stem        string
	Options     []string
	Correct     int
	Explanation string
	Difficulty  string
}

// SeedBuiltin 只在库中没有任何内置题时执行，保证重启幂等。
func (s *Store) SeedBuiltin() error {
	var count int
	if err := s.DB.QueryRow(`SELECT COUNT(1) FROM questions WHERE source = 'builtin'`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	now := TS(Now())
	for _, q := range builtinQuestions {
		if q.Correct < 0 || q.Correct >= len(q.Options) {
			return fmt.Errorf("seed question %s has invalid correct index", q.ID)
		}
		_, err := s.DB.Exec(`INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json,
			explanation, difficulty, status, source, created_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
			q.ID, q.Subject, q.Grade, "choice", q.Stem, mustJSON(q.Options),
			mustJSON(answerPayload{CorrectIndex: q.Correct}), q.Explanation, q.Difficulty, "active", "builtin", now)
		if err != nil {
			return err
		}
	}
	return nil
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
