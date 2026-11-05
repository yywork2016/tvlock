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

func (s *Store) migrate() error {
	for _, stmt := range strings.Split(schemaSQL, ";\n") {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if _, err := s.DB.Exec(stmt); err != nil {
			return fmt.Errorf("migrate %q: %w", firstLine(stmt), err)
		}
	}
	return s.ensureColumns()
}

// ensureColumns 兼容 M2 已存在的数据库：CREATE TABLE IF NOT EXISTS 不会补新列。
func (s *Store) ensureColumns() error {
	rows, err := s.DB.Query(`PRAGMA table_info(wrong_questions)`)
	if err != nil {
		return fmt.Errorf("inspect wrong_questions: %w", err)
	}
	defer rows.Close()

	hasPinned := false
	for rows.Next() {
		var cid, notNull, pk int
		var name, colType string
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &colType, &notNull, &dflt, &pk); err != nil {
			return fmt.Errorf("scan wrong_questions schema: %w", err)
		}
		if name == "pinned" {
			hasPinned = true
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if !hasPinned {
		if _, err := s.DB.Exec(`ALTER TABLE wrong_questions ADD COLUMN pinned INTEGER NOT NULL DEFAULT 0`); err != nil {
			return fmt.Errorf("add wrong_questions.pinned: %w", err)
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

func ParseTS(v string) (time.Time, error) { return time.Parse(tsLayout, v) }

func DayKey(t time.Time) string {
	return t.In(shanghai).Format(dayLayout)
}

func ShanghaiDayStart(t time.Time) time.Time {
	local := t.In(shanghai)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, shanghai)
}

// ErrNotFound 便于上层把 sql.ErrNoRows 统一成业务错误。
var ErrNotFound = sql.ErrNoRows
