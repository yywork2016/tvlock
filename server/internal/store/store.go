package store

import (
	"database/sql"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaSQL string

const (
	tsLayout  = "2006-01-02T15:04:05Z"
	dayLayout = "2006-01-02"
)

var shanghai = time.FixedZone("Asia/Shanghai", 8*60*60)

// Store 封装 SQLite 连接，M2 阶段单实例足够；后续可换 PostgreSQL，接口保持不变。
type Store struct {
	DB   *sql.DB
	Path string
}

func Open(path string) (*Store, error) {
	if dir := filepath.Dir(path); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("create db dir: %w", err)
		}
	}
	dsn := "file:" + path + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)
	s := &Store{DB: db, Path: path}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error { return s.DB.Close() }

// migrate 分三段执行：先建表，再给老库补列，最后建索引。
// 顺序不能颠倒：新索引会引用新列（如 commands.client_request_id），
// 若先执行索引，老库升级时会因 "no such column" 直接启动失败。
func (s *Store) migrate() error {
	// Windows 检出可能把 schema.sql 转成 CRLF，而切分符是 ";\n"，
	// 不规范化会把整份 schema 当成一条语句执行（并引用尚不存在的列）。
	schema := strings.ReplaceAll(schemaSQL, "\r\n", "\n")
	var tables, others []string
	for _, stmt := range strings.Split(schema, ";\n") {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if strings.Contains(strings.ToLower(stmt), "create table") {
			tables = append(tables, stmt)
		} else {
			others = append(others, stmt)
		}
	}

	for _, stmt := range tables {
		if _, err := s.DB.Exec(stmt); err != nil {
			return fmt.Errorf("migrate %q: %w", firstLine(stmt), err)
		}
	}
	if err := s.ensureColumns(); err != nil {
		return err
	}
	for _, stmt := range others {
		if _, err := s.DB.Exec(stmt); err != nil {
			return fmt.Errorf("migrate %q: %w", firstLine(stmt), err)
		}
	}
	return nil
}

// ensureColumns 兼容已存在的数据库：CREATE TABLE IF NOT EXISTS 不会补新列。
// 每新增一列都在这里登记，避免升级后运行期 "no such column"。
func (s *Store) ensureColumns() error {
	additions := []struct {
		table, column, ddl string
	}{
		{"wrong_questions", "pinned", `ALTER TABLE wrong_questions ADD COLUMN pinned INTEGER NOT NULL DEFAULT 0`},
		{"device_configs", "difficulty", `ALTER TABLE device_configs ADD COLUMN difficulty TEXT NOT NULL DEFAULT 'normal'`},
		{"commands", "result_json", `ALTER TABLE commands ADD COLUMN result_json TEXT`},
		{"commands", "client_request_id", `ALTER TABLE commands ADD COLUMN client_request_id TEXT`},
		{"family_settings", "pin_fail_count", `ALTER TABLE family_settings ADD COLUMN pin_fail_count INTEGER NOT NULL DEFAULT 0`},
		{"family_settings", "pin_locked_until", `ALTER TABLE family_settings ADD COLUMN pin_locked_until TEXT NOT NULL DEFAULT ''`},
		{"family_settings", "plan_started_at", `ALTER TABLE family_settings ADD COLUMN plan_started_at TEXT NOT NULL DEFAULT ''`},
		{"family_settings", "plan_expires_at", `ALTER TABLE family_settings ADD COLUMN plan_expires_at TEXT NOT NULL DEFAULT ''`},
		{"family_settings", "plan_source", `ALTER TABLE family_settings ADD COLUMN plan_source TEXT NOT NULL DEFAULT ''`},
		{"users", "wx_session_key", `ALTER TABLE users ADD COLUMN wx_session_key TEXT NOT NULL DEFAULT ''`},
		{"questions", "chapter", `ALTER TABLE questions ADD COLUMN chapter TEXT NOT NULL DEFAULT ''`},
		{"questions", "topic", `ALTER TABLE questions ADD COLUMN topic TEXT NOT NULL DEFAULT ''`},
		{"device_configs", "question_group_id", `ALTER TABLE device_configs ADD COLUMN question_group_id TEXT NOT NULL DEFAULT ''`},
		{"device_configs", "group_size", `ALTER TABLE device_configs ADD COLUMN group_size INTEGER NOT NULL DEFAULT 5`},
		{"device_configs", "pass_ratio", `ALTER TABLE device_configs ADD COLUMN pass_ratio REAL NOT NULL DEFAULT 0.6`},
		{"device_configs", "study_plan_json", `ALTER TABLE device_configs ADD COLUMN study_plan_json TEXT NOT NULL DEFAULT ''`},
		{"questions", "stars", `ALTER TABLE questions ADD COLUMN stars INTEGER NOT NULL DEFAULT 3`},
		{"question_serves", "context", `ALTER TABLE question_serves ADD COLUMN context TEXT NOT NULL DEFAULT 'normal'`},
		{"devices", "note", `ALTER TABLE devices ADD COLUMN note TEXT NOT NULL DEFAULT ''`},
		{"devices", "health_json", `ALTER TABLE devices ADD COLUMN health_json TEXT NOT NULL DEFAULT ''`},
		{"devices", "health_at", `ALTER TABLE devices ADD COLUMN health_at TEXT NOT NULL DEFAULT ''`},
		{"device_configs", "schedule_enabled", `ALTER TABLE device_configs ADD COLUMN schedule_enabled INTEGER NOT NULL DEFAULT 0`},
		{"device_configs", "schedule_start", `ALTER TABLE device_configs ADD COLUMN schedule_start TEXT NOT NULL DEFAULT '17:00'`},
		{"device_configs", "schedule_end", `ALTER TABLE device_configs ADD COLUMN schedule_end TEXT NOT NULL DEFAULT '20:00'`},
	}
	for _, add := range additions {
		rows, err := s.DB.Query(`PRAGMA table_info(` + add.table + `)`)
		if err != nil {
			return fmt.Errorf("inspect %s: %w", add.table, err)
		}
		found := false
		for rows.Next() {
			var cid, notNull, pk int
			var name, colType string
			var dflt sql.NullString
			if err := rows.Scan(&cid, &name, &colType, &notNull, &dflt, &pk); err != nil {
				rows.Close()
				return fmt.Errorf("scan %s schema: %w", add.table, err)
			}
			if name == add.column {
				found = true
			}
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return err
		}
		if !found {
			if _, err := s.DB.Exec(add.ddl); err != nil {
				return fmt.Errorf("add %s.%s: %w", add.table, add.column, err)
			}
		}
	}
	return nil
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

// TS 统一以 UTC、秒级精度落库，保证字符串比较与排序正确。
func TS(t time.Time) string { return t.UTC().Format(tsLayout) }

func Now() time.Time { return time.Now().UTC() }

// tsLayouts 覆盖秒级、毫秒级与带时区偏移的时间写法。
// 客户端补传的 answered_at 常带毫秒，只认一种格式会静默解析失败，
// 让离线答题的更新时间被改写成「现在」，错题 24h/48h 排期随之错乱。
var tsLayouts = []string{tsLayout, "2006-01-02T15:04:05.999Z", time.RFC3339Nano}

func ParseTS(v string) (time.Time, error) {
	var lastErr error
	for _, layout := range tsLayouts {
		t, err := time.Parse(layout, v)
		if err == nil {
			return t, nil
		}
		lastErr = err
	}
	return time.Time{}, lastErr
}

func DayKey(t time.Time) string {
	return t.In(shanghai).Format(dayLayout)
}

func ShanghaiDayStart(t time.Time) time.Time {
	local := t.In(shanghai)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, shanghai)
}

// ErrNotFound 便于上层把 sql.ErrNoRows 统一成业务错误。
var ErrNotFound = sql.ErrNoRows
