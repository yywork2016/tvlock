package store_test

import (
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"

	"kidslock/server/internal/store"
)

// 线上是已有库：CREATE TABLE IF NOT EXISTS 不会补列，必须靠 ensureColumns 升级。
// 这里用「旧版 devices 表」模拟，验证启动后能直接读写设备档案/健康/版本发布。
func TestDeviceManagementMigrationOnExistingDB(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open raw db: %v", err)
	}
	_, err = db.Exec(`CREATE TABLE devices (
		id TEXT PRIMARY KEY, family_id TEXT, client_id TEXT NOT NULL UNIQUE,
		default_child_id TEXT, name TEXT, model TEXT, brand TEXT,
		android_version TEXT, sdk_int INTEGER, app_version TEXT,
		status TEXT NOT NULL DEFAULT 'unbound', last_seen_at TEXT,
		token_hash TEXT, pin_verifier TEXT, capabilities_json TEXT,
		created_at TEXT NOT NULL);
		INSERT INTO devices (id, client_id, status, created_at)
		VALUES ('d_old', 'tv-old-client', 'bound', '2026-11-01T00:00:00Z');`)
	if err != nil {
		db.Close()
		t.Fatalf("create old schema: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close raw db: %v", err)
	}

	st, err := store.Open(path)
	if err != nil {
		t.Fatalf("migrate old db: %v", err)
	}
	defer st.Close()

	cols := map[string]bool{}
	rows, err := st.DB.Query(`PRAGMA table_info(devices)`)
	if err != nil {
		t.Fatalf("inspect devices: %v", err)
	}
	for rows.Next() {
		var cid, notNull, pk int
		var name, colType string
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &colType, &notNull, &dflt, &pk); err != nil {
			rows.Close()
			t.Fatalf("scan columns: %v", err)
		}
		cols[name] = true
	}
	rows.Close()
	for _, want := range []string{"note", "health_json", "health_at"} {
		if !cols[want] {
			t.Fatalf("missing migrated column %q: %+v", want, cols)
		}
	}

	var tableCount int
	if err := st.DB.QueryRow(`SELECT COUNT(1) FROM sqlite_master WHERE type='table' AND name='app_releases'`).Scan(&tableCount); err != nil || tableCount != 1 {
		t.Fatalf("app_releases table missing: count=%d err=%v", tableCount, err)
	}

	name := "客厅电视"
	note := "升级后补写"
	if err := st.UpdateDeviceProfile("d_old", &name, &note); err != nil {
		t.Fatalf("update profile: %v", err)
	}
	if err := st.SaveDeviceHealth("d_old", store.DeviceHealth{
		AppVersion:  "0.2.0",
		Permissions: map[string]bool{"overlay": true, "accessibility": false},
	}); err != nil {
		t.Fatalf("save health: %v", err)
	}
	profile, err := st.DeviceProfile("d_old")
	if err != nil {
		t.Fatalf("read profile: %v", err)
	}
	if profile.Note != note || profile.Name == nil || *profile.Name != name ||
		profile.Health == nil || !profile.Health.Permissions["overlay"] || profile.HealthAt == "" {
		t.Fatalf("unexpected profile after migration: %+v", profile)
	}

	usage, err := st.DeviceUsage("d_old", 7)
	if err != nil || len(usage) != 7 {
		t.Fatalf("device usage after migration: len=%d err=%v", len(usage), err)
	}
	release := &store.AppRelease{Platform: "tv", Version: "0.2.0", VersionCode: 2, Status: "published"}
	if err := st.CreateAppRelease(release, "tester"); err != nil {
		t.Fatalf("create release: %v", err)
	}
	latest, err := st.LatestAppRelease("tv")
	if err != nil || latest == nil || latest.Version != "0.2.0" {
		t.Fatalf("latest release after migration: %+v err=%v", latest, err)
	}
}
