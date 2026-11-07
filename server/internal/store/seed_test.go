package store

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"
)

// 八上题库通过 go:embed 进二进制，这里验证三件事：题目确实落库、按科目齐全、
// 以及 SeedBuiltin 反复执行时既补齐缺失题又不覆盖已被改动过的题。
func TestSeedBuiltinGrade8Bank(t *testing.T) {
	st := openTestStore(t)

	var bank struct {
		Questions []seedQuestion `json:"questions"`
	}
	if err := json.Unmarshal(g8aBankJSON, &bank); err != nil {
		t.Fatalf("parse embedded bank: %v", err)
	}
	if len(bank.Questions) == 0 {
		t.Fatal("embedded grade-8 question bank is empty")
	}

	if err := st.SeedBuiltin(); err != nil {
		t.Fatalf("seed: %v", err)
	}

	want := len(builtinQuestions) + len(bank.Questions)
	var total int
	if err := st.DB.QueryRow(`SELECT COUNT(1) FROM questions WHERE source = 'builtin'`).Scan(&total); err != nil {
		t.Fatalf("count: %v", err)
	}
	if total != want {
		t.Fatalf("builtin questions = %d, want %d", total, want)
	}

	rows, err := st.DB.Query(`SELECT subject, COUNT(1) FROM questions
		WHERE source = 'builtin' AND grade = 8 GROUP BY subject`)
	if err != nil {
		t.Fatalf("group by subject: %v", err)
	}
	defer rows.Close()
	bySubject := map[string]int{}
	for rows.Next() {
		var subject string
		var n int
		if err := rows.Scan(&subject, &n); err != nil {
			t.Fatalf("scan: %v", err)
		}
		bySubject[subject] = n
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows: %v", err)
	}
	grade8Subjects := []string{"chinese", "math", "english", "physics", "ethics", "history", "geography", "biology"}
	for _, key := range grade8Subjects {
		if bySubject[key] == 0 {
			t.Errorf("grade-8 subject %q has no questions", key)
		}
	}

	// 落库不等于可用：出题服务按「年级 ∩ 启用科目 ∩ 家庭可见」取题，
	// 这里确认初二（grade=8）孩子 + 八上科目能真正检索到全部内置题。
	scope, err := st.InScopeQuestions(8, grade8Subjects, "")
	if err != nil {
		t.Fatalf("in-scope questions: %v", err)
	}
	if len(scope) != len(bank.Questions) {
		t.Fatalf("in-scope questions = %d, want %d", len(scope), len(bank.Questions))
	}

	// 模拟线上老库：删掉一道新增题、改掉另一道题，重启后应只补齐不覆盖。
	removed := bank.Questions[0].ID
	edited := bank.Questions[1].ID
	if _, err := st.DB.Exec(`DELETE FROM questions WHERE id = ?`, removed); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := st.DB.Exec(`UPDATE questions SET stem = '家长改过的题干' WHERE id = ?`, edited); err != nil {
		t.Fatalf("update: %v", err)
	}
	if err := st.SeedBuiltin(); err != nil {
		t.Fatalf("re-seed: %v", err)
	}

	if err := st.DB.QueryRow(`SELECT COUNT(1) FROM questions WHERE source = 'builtin'`).Scan(&total); err != nil {
		t.Fatalf("count after re-seed: %v", err)
	}
	if total != want {
		t.Fatalf("after re-seed builtin questions = %d, want %d (missing question was not backfilled)", total, want)
	}
	var stem string
	if err := st.DB.QueryRow(`SELECT stem FROM questions WHERE id = ?`, edited).Scan(&stem); err != nil {
		t.Fatalf("read edited question: %v", err)
	}
	if stem != "家长改过的题干" {
		t.Fatalf("edited stem was overwritten by re-seed: %q", stem)
	}
	_ = removed
}

// 第二批「主科基础题」的数据契约：4 门主科各 20 道、不带 hard，
// 且这些题确实能按「初二 + 主科」被出题服务检索到（数据好看但抽不到不算数）。
func TestSeedBuiltinGrade8BasicBank(t *testing.T) {
	var bank struct {
		Questions []seedQuestion `json:"questions"`
	}
	if err := json.Unmarshal(g8aBankJSON, &bank); err != nil {
		t.Fatalf("parse embedded bank: %v", err)
	}

	mainSubjects := map[string]int{"chinese": 0, "math": 0, "english": 0, "physics": 0}
	basic := 0
	for _, q := range bank.Questions {
		idx := strings.LastIndex(q.ID, "_")
		if idx < 0 {
			continue
		}
		n, err := strconv.Atoi(q.ID[idx+1:])
		if err != nil || n < 11 || n > 30 {
			continue // 首轮全科题（01-10）与第三批常考题（31-50），不属于基础批次
		}
		basic++
		if q.Difficulty == "hard" {
			t.Errorf("basic question %s should not be hard", q.ID)
		}
		if _, ok := mainSubjects[q.Subject]; !ok {
			t.Errorf("basic question %s belongs to non-main subject %q", q.ID, q.Subject)
			continue
		}
		mainSubjects[q.Subject]++
	}
	if basic != 80 {
		t.Fatalf("basic batch = %d questions, want 80", basic)
	}
	for subject, n := range mainSubjects {
		if n != 20 {
			t.Errorf("main subject %q has %d basic questions, want 20", subject, n)
		}
	}

	st := openTestStore(t)
	if err := st.SeedBuiltin(); err != nil {
		t.Fatalf("seed: %v", err)
	}
	scope, err := st.InScopeQuestions(8, []string{"chinese", "math", "english", "physics"}, "")
	if err != nil {
		t.Fatalf("in-scope questions: %v", err)
	}
	// 主科每科 50 题（首轮 10 + 基础批 20 + 常考批 20），共 200 题。
	if want := 50 * 4; len(scope) != want {
		t.Fatalf("in-scope main-subject questions = %d, want %d", len(scope), want)
	}
}

// 第三批「考试常考题」的数据契约：4 门主科各 20 道、以 normal/hard 为主，
// 且和前两批一样都能被出题服务检索到。
func TestSeedBuiltinGrade8ExamBank(t *testing.T) {
	var bank struct {
		Questions []seedQuestion `json:"questions"`
	}
	if err := json.Unmarshal(g8aBankJSON, &bank); err != nil {
		t.Fatalf("parse embedded bank: %v", err)
	}

	mainSubjects := map[string]int{"chinese": 0, "math": 0, "english": 0, "physics": 0}
	exam, hard := 0, 0
	for _, q := range bank.Questions {
		idx := strings.LastIndex(q.ID, "_")
		if idx < 0 {
			continue
		}
		n, err := strconv.Atoi(q.ID[idx+1:])
		if err != nil || n < 31 {
			continue // 前两批
		}
		exam++
		if q.Difficulty == "hard" {
			hard++
		}
		if _, ok := mainSubjects[q.Subject]; !ok {
			t.Errorf("exam question %s belongs to non-main subject %q", q.ID, q.Subject)
			continue
		}
		mainSubjects[q.Subject]++
	}
	if exam != 80 {
		t.Fatalf("exam batch = %d questions, want 80", exam)
	}
	if hard < 15 {
		t.Errorf("exam batch has only %d hard questions, want at least 15 (should be harder than basic batch)", hard)
	}
	for subject, n := range mainSubjects {
		if n != 20 {
			t.Errorf("main subject %q has %d exam questions, want 20", subject, n)
		}
	}
}

// 年级体系拆分后，老库里挂在旧「初中 = 7」的八上内置题必须在重启时校正到 8。
// 迁移只改内置题的 grade：家长编辑过的题干、家长自定义题、小学题都不能受影响。
func TestSeedBuiltinMigratesLegacyJuniorGrade(t *testing.T) {
	st := openTestStore(t)
	if err := st.SeedBuiltin(); err != nil {
		t.Fatalf("seed: %v", err)
	}

	var bank struct {
		Grade     int            `json:"grade"`
		Questions []seedQuestion `json:"questions"`
	}
	if err := json.Unmarshal(g8aBankJSON, &bank); err != nil {
		t.Fatalf("parse embedded bank: %v", err)
	}
	if bank.Grade != 8 {
		t.Fatalf("bank grade = %d, want 8 (初二)", bank.Grade)
	}

	edited := bank.Questions[0].ID
	// 模拟线上老库：八上内置题全部退回到旧年级 7，其中一道还被家长改过题干。
	if _, err := st.DB.Exec(`UPDATE questions SET grade = 7 WHERE id LIKE 'q_g8a_%' AND source = 'builtin'`); err != nil {
		t.Fatalf("simulate legacy grade: %v", err)
	}
	if _, err := st.DB.Exec(`UPDATE questions SET stem = '家长改过的题干' WHERE id = ?`, edited); err != nil {
		t.Fatalf("edit stem: %v", err)
	}
	// 家长自建题也挂在旧的 7，迁移不得动它。
	if _, err := st.DB.Exec(`INSERT INTO questions
		(id, family_id, subject, grade, type, stem, options_json, answer_json, status, source, created_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
		"q_custom_grade7", "family_test", "chinese", 7, "choice", "家长自建题",
		`["A","B"]`, `{"correct_index":0}`, "active", "custom", TS(Now())); err != nil {
		t.Fatalf("insert custom question: %v", err)
	}

	if err := st.SeedBuiltin(); err != nil {
		t.Fatalf("re-seed for migration: %v", err)
	}

	var migrated int
	if err := st.DB.QueryRow(`SELECT COUNT(1) FROM questions
		WHERE id LIKE 'q_g8a_%' AND source = 'builtin' AND grade = 8`).Scan(&migrated); err != nil {
		t.Fatalf("count migrated: %v", err)
	}
	if migrated != len(bank.Questions) {
		t.Fatalf("migrated grade-8 questions = %d, want %d", migrated, len(bank.Questions))
	}

	var stem string
	if err := st.DB.QueryRow(`SELECT stem FROM questions WHERE id = ?`, edited).Scan(&stem); err != nil {
		t.Fatalf("read edited question: %v", err)
	}
	if stem != "家长改过的题干" {
		t.Fatalf("migration overwrote edited stem: %q", stem)
	}
	var customGrade int
	if err := st.DB.QueryRow(`SELECT grade FROM questions WHERE id = 'q_custom_grade7'`).Scan(&customGrade); err != nil {
		t.Fatalf("read custom question: %v", err)
	}
	if customGrade != 7 {
		t.Errorf("migration changed a parent-owned question grade to %d, want 7", customGrade)
	}
	var primary int
	if err := st.DB.QueryRow(`SELECT COUNT(1) FROM questions WHERE source = 'builtin' AND grade BETWEEN 1 AND 3`).Scan(&primary); err != nil {
		t.Fatalf("count primary questions: %v", err)
	}
	if primary != len(builtinQuestions) {
		t.Errorf("primary builtin questions = %d, want %d", primary, len(builtinQuestions))
	}

	// 再跑一次：迁移与补题都必须幂等，不新增题目。
	if err := st.SeedBuiltin(); err != nil {
		t.Fatalf("third seed: %v", err)
	}
	var total int
	if err := st.DB.QueryRow(`SELECT COUNT(1) FROM questions`).Scan(&total); err != nil {
		t.Fatalf("count all: %v", err)
	}
	if want := len(builtinQuestions) + len(bank.Questions) + 1; total != want {
		t.Fatalf("questions after third seed = %d, want %d", total, want)
	}
}
