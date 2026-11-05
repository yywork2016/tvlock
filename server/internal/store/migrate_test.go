package store

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
)

// 线上老库升级是真实发生过的故障场景：新索引引用了新列，
// 而 CREATE TABLE IF NOT EXISTS 不会给已有表补列。
// 这个用例用「删掉新列定义的 schema」建库，再走 Open，确认迁移顺序正确。
func TestMigrateLegacyDatabaseAddsColumnsBeforeIndexes(t *testing.T) {
	legacy := strings.ReplaceAll(schemaSQL, "\r\n", "\n")
	for _, col := range []string{
		"    result_json   TEXT,\n",
		"    client_request_id TEXT,\n",
		"    difficulty           TEXT NOT NULL DEFAULT 'normal',\n",
		"    pinned          INTEGER NOT NULL DEFAULT 0,\n",
	} {
		legacy = strings.Replace(legacy, col, "", 1)
	}

	path := filepath.Join(t.TempDir(), "legacy.db")
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatalf("open legacy db: %v", err)
	}
	for _, stmt := range strings.Split(legacy, ";\n") {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if strings.Contains(strings.ToLower(stmt), "index") {
			continue // 老库在建索引前还缺列，模拟升级前状态
		}
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("seed legacy schema %q: %v", firstLine(stmt), err)
		}
	}
	db.Close()

	st, err := Open(path)
	if err != nil {
		t.Fatalf("migrate legacy database: %v", err)
	}
	defer st.Close()

	want := []struct{ table, column string }{
		{"commands", "result_json"},
		{"commands", "client_request_id"},
		{"device_configs", "difficulty"},
		{"wrong_questions", "pinned"},
	}
	for _, w := range want {
		if !hasColumn(t, st, w.table, w.column) {
			t.Errorf("%s.%s 未在迁移中补齐", w.table, w.column)
		}
	}

	var n int
	if err := st.DB.QueryRow(
		`SELECT count(*) FROM sqlite_master WHERE type='table' AND name='family_settings'`).Scan(&n); err != nil {
		t.Fatalf("query family_settings: %v", err)
	}
	if n == 0 {
		t.Error("family_settings 表未创建")
	}
}

func hasColumn(t *testing.T, st *Store, table, column string) bool {
	t.Helper()
	rows, err := st.DB.Query("PRAGMA table_info(" + table + ")")
	if err != nil {
		t.Fatalf("pragma %s: %v", table, err)
	}
	defer rows.Close()
	for rows.Next() {
		var cid, notNull, pk int
		var name, colType string
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &colType, &notNull, &dflt, &pk); err != nil {
			t.Fatalf("scan %s: %v", table, err)
		}
		if name == column {
			return true
		}
	}
	return false
}
