package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ---------------------------------------------------------------------------
// 设备档案与管控能力
//
// 参考 StudyOnTV 家长面板「设置 → 设备 → 管控能力」：把服务、悬浮窗、
// 使用情况访问、无障碍、通知、电池优化、自启动等状态显式展示给家长，
// 缺失时给出引导而不是让用户猜为什么锁屏不生效。
// 本项目是云端多家庭，权限由 TV 上报、服务端白名单收敛后存快照，
// 家长端只读；设备自报的其它字段一律不入库。
// ---------------------------------------------------------------------------

// HealthPermissionKeys 是允许上报的能力键，顺序同时也是家长端展示顺序。
var HealthPermissionKeys = []string{
	"foreground_service",          // 前台服务 / 管控服务是否在运行
	"overlay",                     // 显示在其他应用上层
	"usage_access",                // 使用情况访问
	"accessibility",               // 无障碍服务
	"notifications",               // Android 13+ 通知权限
	"battery_optimization_exempt", // 电池优化豁免（后台保活）
	"autostart",                   // 自启动 / 后台白名单
	"device_admin",                // 设备管理员（可选防卸载）
}

// IsHealthPermission 防止设备把任意字段塞进健康快照。
func IsHealthPermission(key string) bool {
	for _, k := range HealthPermissionKeys {
		if k == key {
			return true
		}
	}
	return false
}

// DeviceHealth 是 TV 每次心跳上报的能力快照，服务端不解释业务含义，
// 只做白名单化、限长与时间戳，展示与引导完全交给家长端。
type DeviceHealth struct {
	ReportedAt     string          `json:"reported_at"`
	AppVersion     string          `json:"app_version,omitempty"`
	AndroidVersion string          `json:"android_version,omitempty"`
	SDKInt         int             `json:"sdk_int,omitempty"`
	Permissions    map[string]bool `json:"permissions"`
}

// DeviceProfile 是设备的基础档案，name 沿用 devices.name（可为空表示用默认名）。
type DeviceProfile struct {
	Name     *string       `json:"name,omitempty"`
	Note     string        `json:"note"`
	Health   *DeviceHealth `json:"health,omitempty"`
	HealthAt string        `json:"health_at"`
}

func (s *Store) DeviceProfile(deviceID string) (*DeviceProfile, error) {
	var name, note, health, healthAt sql.NullString
	err := s.DB.QueryRow(`SELECT name, note, health_json, health_at FROM devices WHERE id = ?`, deviceID).
		Scan(&name, &note, &health, &healthAt)
	if err != nil {
		return nil, err
	}
	p := &DeviceProfile{Name: ns(name), Note: note.String, HealthAt: healthAt.String}
	if health.String != "" {
		var h DeviceHealth
		if json.Unmarshal([]byte(health.String), &h) == nil {
			if h.Permissions == nil {
				h.Permissions = map[string]bool{}
			}
			p.Health = &h
		}
	}
	return p, nil
}

// UpdateDeviceProfile 只改家长自己填写的名称与备注；设备元数据（型号/系统）
// 永远由 TV 上报，家长不能伪造。
func (s *Store) UpdateDeviceProfile(deviceID string, name, note *string) error {
	var nameValue, noteValue string
	if name != nil {
		nameValue = strings.TrimSpace(*name)
	}
	if note != nil {
		noteValue = strings.TrimSpace(*note)
	}
	_, err := s.DB.Exec(`UPDATE devices SET
		name = CASE WHEN ? = 1 THEN NULLIF(?, '') ELSE name END,
		note = CASE WHEN ? = 1 THEN ? ELSE note END
		WHERE id = ?`,
		boolInt(name != nil), nameValue, boolInt(note != nil), noteValue, deviceID)
	return err
}

// SaveDeviceHealth 覆盖式写入最近一次能力快照，并顺带刷新设备元数据与活跃时间。
// 心跳频率高于配对，因此 app_version / 系统版本以这里为准更新更及时。
func (s *Store) SaveDeviceHealth(deviceID string, h DeviceHealth) error {
	h.ReportedAt = TS(Now())
	if h.Permissions == nil {
		h.Permissions = map[string]bool{}
	}
	raw, err := json.Marshal(h)
	if err != nil {
		return err
	}
	_, err = s.DB.Exec(`UPDATE devices SET health_json = ?, health_at = ?, last_seen_at = ?,
		app_version = CASE WHEN ? <> '' THEN ? ELSE app_version END,
		android_version = CASE WHEN ? <> '' THEN ? ELSE android_version END,
		sdk_int = CASE WHEN ? > 0 THEN ? ELSE sdk_int END
		WHERE id = ?`,
		string(raw), h.ReportedAt, h.ReportedAt,
		h.AppVersion, h.AppVersion,
		h.AndroidVersion, h.AndroidVersion,
		h.SDKInt, h.SDKInt, deviceID)
	return err
}

// HealthStale 判断能力快照是否已过期（默认 10 分钟）。
// 电视离线/被强退后不能一直显示「全部正常」，家长端据此转成「状态未知」。
func (h *DeviceHealth) HealthStale(now time.Time, ttl time.Duration) bool {
	if h == nil || h.ReportedAt == "" {
		return true
	}
	t, err := ParseTS(h.ReportedAt)
	if err != nil {
		return true
	}
	return now.Sub(t) > ttl
}

// DeviceUsageDay 是一台设备一天的观看汇总，用于家长端「近 7 天使用记录」。
// 数据来源是 watch_sessions（带 device_id），不混用按孩子聚合的 daily_usage，
// 避免多设备共用一个孩子档案时重复计数。
type DeviceUsageDay struct {
	Date            string `json:"date"`
	Sessions        int    `json:"sessions"`
	WatchedSeconds  int    `json:"watched_seconds"`
	OfflineSessions int    `json:"offline_sessions"`
}

// DeviceUsage 返回连续 days 天（含今天，Asia/Shanghai 自然日）的设备用量。
// 没有会话的日期补 0，前端直接画列表/柱状图，不必自己补空档。
func (s *Store) DeviceUsage(deviceID string, days int) ([]DeviceUsageDay, error) {
	if days < 1 || days > 31 {
		days = 7
	}
	since := TS(Now().AddDate(0, 0, -days))
	rows, err := s.DB.Query(`SELECT date(started_at, '+8 hours') AS d, COUNT(1),
		COALESCE(SUM(CASE WHEN ended_at IS NULL
			THEN MIN(MAX(0, CAST((julianday('now') - julianday(started_at)) * 86400 AS INTEGER)), MAX(granted_seconds, 0))
			ELSE actual_seconds END), 0),
		COALESCE(SUM(offline), 0)
		FROM watch_sessions WHERE device_id = ? AND started_at >= ?
		GROUP BY d`, deviceID, since)
	if err != nil {
		return nil, err
	}
	byDay := map[string]DeviceUsageDay{}
	for rows.Next() {
		var d DeviceUsageDay
		if err := rows.Scan(&d.Date, &d.Sessions, &d.WatchedSeconds, &d.OfflineSessions); err != nil {
			rows.Close()
			return nil, err
		}
		byDay[d.Date] = d
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}

	// SetMaxOpenConns(1) 下必须先关 rows 再算日期，避免后续查询自锁。
	out := make([]DeviceUsageDay, 0, days)
	today := Now().In(shanghai)
	for i := days - 1; i >= 0; i-- {
		key := today.AddDate(0, 0, -i).Format(dayLayout)
		if d, ok := byDay[key]; ok {
			out = append(out, d)
		} else {
			out = append(out, DeviceUsageDay{Date: key})
		}
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// TV 客户端版本发布
// ---------------------------------------------------------------------------

// AppRelease 一条发布记录。force_update 对应 StudyOnTV 更新说明里的 [force]。
type AppRelease struct {
	ID          string `json:"id"`
	Platform    string `json:"platform"`
	Version     string `json:"version"`
	VersionCode int    `json:"version_code"`
	Notes       string `json:"notes"`
	ForceUpdate bool   `json:"force_update"`
	DownloadURL string `json:"download_url"`
	SHA256      string `json:"sha256"`
	MinSDK      int    `json:"min_sdk"`
	Status      string `json:"status"`
	PublishedAt string `json:"published_at"`
	CreatedBy   string `json:"created_by"`
	CreatedAt   string `json:"created_at"`
}

const releaseColumns = `id, platform, version, version_code, notes, force_update, download_url,
	sha256, min_sdk, status, published_at, created_by, created_at`

func scanRelease(row interface{ Scan(dest ...any) error }) (*AppRelease, error) {
	var r AppRelease
	var force int
	err := row.Scan(&r.ID, &r.Platform, &r.Version, &r.VersionCode, &r.Notes, &force,
		&r.DownloadURL, &r.SHA256, &r.MinSDK, &r.Status, &r.PublishedAt, &r.CreatedBy, &r.CreatedAt)
	if err != nil {
		return nil, err
	}
	r.ForceUpdate = force == 1
	return &r, nil
}

// LatestAppRelease 取该平台已发布的最高版本；version_code 相同时以发布时间靠后的为准。
func (s *Store) LatestAppRelease(platform string) (*AppRelease, error) {
	row := s.DB.QueryRow(`SELECT `+releaseColumns+` FROM app_releases
		WHERE platform = ? AND status = 'published'
		ORDER BY version_code DESC, published_at DESC, created_at DESC LIMIT 1`, platform)
	r, err := scanRelease(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return r, err
}

func (s *Store) AppRelease(id string) (*AppRelease, error) {
	row := s.DB.QueryRow(`SELECT `+releaseColumns+` FROM app_releases WHERE id = ?`, id)
	return scanRelease(row)
}

func (s *Store) ListAppReleases(platform string, limit int) ([]AppRelease, error) {
	if limit < 1 || limit > 100 {
		limit = 30
	}
	where := "1=1"
	var args []any
	if p := strings.TrimSpace(platform); p != "" {
		where += " AND platform = ?"
		args = append(args, p)
	}
	args = append(args, limit)
	rows, err := s.DB.Query(`SELECT `+releaseColumns+` FROM app_releases WHERE `+where+
		` ORDER BY version_code DESC, created_at DESC LIMIT ?`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AppRelease{}
	for rows.Next() {
		r, err := scanRelease(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *r)
	}
	return out, rows.Err()
}

// CreateAppRelease 写入一条发布记录；status=published 时同时打发布时间。
func (s *Store) CreateAppRelease(r *AppRelease, actor string) error {
	r.ID = uuid.NewString()
	r.CreatedBy = actor
	r.CreatedAt = TS(Now())
	if r.Status == "published" && r.PublishedAt == "" {
		r.PublishedAt = r.CreatedAt
	}
	_, err := s.DB.Exec(`INSERT INTO app_releases (`+releaseColumns+`) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		r.ID, r.Platform, r.Version, r.VersionCode, r.Notes, boolInt(r.ForceUpdate), r.DownloadURL,
		r.SHA256, r.MinSDK, r.Status, r.PublishedAt, r.CreatedBy, r.CreatedAt)
	return err
}

// UpdateAppRelease 全量更新可编辑字段；下线时保留历史，不物理删除。
func (s *Store) UpdateAppRelease(r *AppRelease) error {
	if r.Status == "published" && r.PublishedAt == "" {
		r.PublishedAt = TS(Now())
	}
	res, err := s.DB.Exec(`UPDATE app_releases SET platform = ?, version = ?, version_code = ?, notes = ?,
		force_update = ?, download_url = ?, sha256 = ?, min_sdk = ?, status = ?, published_at = ? WHERE id = ?`,
		r.Platform, r.Version, r.VersionCode, r.Notes, boolInt(r.ForceUpdate), r.DownloadURL,
		r.SHA256, r.MinSDK, r.Status, r.PublishedAt, r.ID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("release not found")
	}
	return nil
}
