package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

const deviceColumns = `id, family_id, client_id, default_child_id, name, model, brand, android_version, sdk_int, app_version, status, last_seen_at, capabilities_json, created_at`

func scanDevice(row interface{ Scan(dest ...any) error }) (*Device, error) {
	var d Device
	var familyID, defaultChild, name, model, brand, androidVersion, appVersion, lastSeen, caps sql.NullString
	var sdk sql.NullInt64
	if err := row.Scan(&d.ID, &familyID, &d.ClientID, &defaultChild, &name, &model, &brand,
		&androidVersion, &sdk, &appVersion, &d.Status, &lastSeen, &caps, &d.CreatedAt); err != nil {
		return nil, err
	}
	d.FamilyID = ns(familyID)
	d.DefaultChildID = ns(defaultChild)
	d.Name = ns(name)
	d.Model = ns(model)
	d.Brand = ns(brand)
	d.AndroidVersion = ns(androidVersion)
	d.AppVersion = ns(appVersion)
	d.SDKInt = ni(sdk)
	d.LastSeenAt = ns(lastSeen)
	d.CapabilitiesJSON = ns(caps)
	return &d, nil
}

type DeviceMeta struct {
	Model            string
	Brand            string
	AndroidVersion   string
	SDKInt           *int
	AppVersion       string
	CapabilitiesJSON string
}

// UpsertDevice 以 client_id 为设备主键；已存在时只刷新元数据与最近活跃时间。
func (s *Store) UpsertDevice(clientID string, meta DeviceMeta) (*Device, error) {
	d, err := s.DeviceByClientID(clientID)
	if err == nil {
		now := TS(Now())
		_, err = s.DB.Exec(`UPDATE devices SET model = COALESCE(NULLIF(?,''), model), brand = COALESCE(NULLIF(?,''), brand),
			android_version = COALESCE(NULLIF(?,''), android_version), sdk_int = COALESCE(?, sdk_int),
			app_version = COALESCE(NULLIF(?,''), app_version), capabilities_json = COALESCE(NULLIF(?,''), capabilities_json),
			last_seen_at = ? WHERE id = ?`,
			meta.Model, meta.Brand, meta.AndroidVersion, meta.SDKInt, meta.AppVersion, meta.CapabilitiesJSON, now, d.ID)
		if err != nil {
			return nil, err
		}
		return s.Device(d.ID)
	}
	if err != sql.ErrNoRows {
		return nil, err
	}

	now := TS(Now())
	devID := uuid.NewString()
	_, err = s.DB.Exec(`INSERT INTO devices (id, client_id, model, brand, android_version, sdk_int, app_version,
		status, last_seen_at, capabilities_json, created_at) VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
		devID, clientID, meta.Model, meta.Brand, meta.AndroidVersion, meta.SDKInt, meta.AppVersion,
		"unbound", now, meta.CapabilitiesJSON, now)
	if err != nil {
		return nil, err
	}
	return s.Device(devID)
}

func (s *Store) Device(id string) (*Device, error) {
	row := s.DB.QueryRow(`SELECT `+deviceColumns+` FROM devices WHERE id = ?`, id)
	return scanDevice(row)
}

func (s *Store) DeviceByClientID(clientID string) (*Device, error) {
	row := s.DB.QueryRow(`SELECT `+deviceColumns+` FROM devices WHERE client_id = ?`, clientID)
	return scanDevice(row)
}

func (s *Store) DeviceByTokenHash(hash string) (*Device, error) {
	row := s.DB.QueryRow(`SELECT `+deviceColumns+` FROM devices WHERE token_hash = ? AND status = 'bound'`, hash)
	return scanDevice(row)
}

func (s *Store) DevicesByFamily(familyID string) ([]Device, error) {
	rows, err := s.DB.Query(`SELECT `+deviceColumns+` FROM devices WHERE family_id = ? ORDER BY created_at`, familyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Device
	for rows.Next() {
		d, err := scanDevice(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *d)
	}
	return out, rows.Err()
}

func (s *Store) TouchDevice(id string) {
	_, _ = s.DB.Exec(`UPDATE devices SET last_seen_at = ? WHERE id = ?`, TS(Now()), id)
}

func (s *Store) BindDevice(deviceID, familyID, defaultChildID, tokenHash, name string) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	now := TS(Now())
	res, err := tx.Exec(`UPDATE devices SET family_id = ?, default_child_id = NULLIF(?,''), status = 'bound',
		token_hash = ?, name = COALESCE(NULLIF(?,''), name) WHERE id = ?`,
		familyID, defaultChildID, tokenHash, name, deviceID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("device not found")
	}

	rows, err := tx.Query(`SELECT id FROM children WHERE family_id = ?`, familyID)
	if err != nil {
		return err
	}
	var childIDs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		childIDs = append(childIDs, id)
	}
	rows.Close()
	for _, cid := range childIDs {
		if _, err := tx.Exec(`INSERT OR IGNORE INTO device_children (device_id, child_id, enabled, created_at) VALUES (?,?,1,?)`,
			deviceID, cid, now); err != nil {
			return err
		}
	}

	var exists int
	if err := tx.QueryRow(`SELECT COUNT(1) FROM device_configs WHERE device_id = ?`, deviceID).Scan(&exists); err != nil {
		return err
	}
	if exists == 0 {
		cfg := DefaultConfig()
		if _, err := tx.Exec(`INSERT INTO device_configs (device_id, unlock_minutes, daily_limit_minutes, subjects_json,
			show_timer, show_explanation, wrong_review, cooldown, required_correct, wrong_reduction, mastery_threshold,
			offline_rules_json, penalty_json, version, updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			deviceID, cfg.UnlockMinutes, cfg.DailyLimitMinutes, mustJSON(cfg.Subjects), cfg.ShowTimer,
			boolInt(cfg.ShowExplanation), boolInt(cfg.WrongReview), boolInt(cfg.Cooldown), cfg.RequiredCorrect,
			boolInt(cfg.WrongReduction), cfg.MasteryThreshold, mustJSON(cfg.OfflineRules), mustJSON(cfg.Penalty),
			cfg.Version, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) UnbindDevice(deviceID string) error {
	_, err := s.DB.Exec(`UPDATE devices SET family_id = NULL, default_child_id = NULL, status = 'unbound', token_hash = NULL WHERE id = ?`, deviceID)
	return err
}

func (s *Store) CreatePairing(deviceID, tokenHash, code, expiresAt string) (*Pairing, error) {
	now := TS(Now())
	// 同一设备只保留最新一条可用配对记录，旧码立即失效。
	_, _ = s.DB.Exec(`UPDATE pairing_codes SET expires_at = ? WHERE device_id = ? AND used_at IS NULL AND expires_at > ?`,
		now, deviceID, now)

	p := &Pairing{ID: uuid.NewString(), DeviceID: deviceID, Code: code, ExpiresAt: expiresAt, CreatedAt: now}
	_, err := s.DB.Exec(`INSERT INTO pairing_codes (id, device_id, token_hash, code, expires_at, created_at) VALUES (?,?,?,?,?,?)`,
		p.ID, p.DeviceID, tokenHash, p.Code, p.ExpiresAt, p.CreatedAt)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func scanPairing(row interface{ Scan(dest ...any) error }) (*Pairing, error) {
	var p Pairing
	var used, bound, issued sql.NullString
	if err := row.Scan(&p.ID, &p.DeviceID, &p.Code, &p.ExpiresAt, &used, &bound, &p.Attempts, &issued, &p.CreatedAt); err != nil {
		return nil, err
	}
	p.UsedAt = ns(used)
	p.BoundAt = ns(bound)
	p.IssuedToken = ns(issued)
	return &p, nil
}

const pairingColumns = `id, device_id, code, expires_at, used_at, bound_at, attempts, issued_token, created_at`

func (s *Store) PairingByTokenHash(hash string) (*Pairing, error) {
	row := s.DB.QueryRow(`SELECT `+pairingColumns+` FROM pairing_codes WHERE token_hash = ?`, hash)
	return scanPairing(row)
}

func (s *Store) ActivePairingByCode(code string) (*Pairing, error) {
	row := s.DB.QueryRow(`SELECT `+pairingColumns+` FROM pairing_codes WHERE code = ? AND used_at IS NULL AND expires_at > ? ORDER BY created_at DESC LIMIT 1`,
		code, TS(Now()))
	return scanPairing(row)
}

func (s *Store) BumpPairingAttempts(id string) {
	_, _ = s.DB.Exec(`UPDATE pairing_codes SET attempts = attempts + 1 WHERE id = ?`, id)
}

func (s *Store) MarkPairingBound(id, issuedToken string) error {
	now := TS(Now())
	_, err := s.DB.Exec(`UPDATE pairing_codes SET used_at = ?, bound_at = ?, issued_token = ? WHERE id = ?`, now, now, issuedToken, id)
	return err
}

// ConsumeIssuedToken 让 TV 只能领取一次设备令牌。
func (s *Store) ConsumeIssuedToken(id string) (string, error) {
	var token sql.NullString
	if err := s.DB.QueryRow(`SELECT issued_token FROM pairing_codes WHERE id = ?`, id).Scan(&token); err != nil {
		return "", err
	}
	if !token.Valid || token.String == "" {
		return "", sql.ErrNoRows
	}
	if _, err := s.DB.Exec(`UPDATE pairing_codes SET issued_token = NULL WHERE id = ?`, id); err != nil {
		return "", err
	}
	return token.String, nil
}

func (s *Store) Config(deviceID string) (*Config, error) {
	var (
		cfg                                   Config
		subjects, offline, penalty, studyPlan string
		showExp, wrongRev, cooldown, wrongRed int
		schedEnabled                          int
		pinned                                sql.NullString
	)
	err := s.DB.QueryRow(`SELECT unlock_minutes, daily_limit_minutes, subjects_json, show_timer, difficulty, show_explanation,
		wrong_review, cooldown, required_correct, wrong_reduction, mastery_threshold, offline_rules_json,
		penalty_json, pinned_question_id, question_group_id, group_size, pass_ratio, study_plan_json,
		version, updated_at, schedule_enabled, schedule_start, schedule_end FROM device_configs WHERE device_id = ?`, deviceID).
		Scan(&cfg.UnlockMinutes, &cfg.DailyLimitMinutes, &subjects, &cfg.ShowTimer, &cfg.Difficulty, &showExp, &wrongRev, &cooldown,
			&cfg.RequiredCorrect, &wrongRed, &cfg.MasteryThreshold, &offline, &penalty, &pinned,
			&cfg.QuestionGroupID, &cfg.GroupSize, &cfg.PassRatio, &studyPlan,
			&cfg.Version, &cfg.UpdatedAt, &schedEnabled, &cfg.ScheduleStart, &cfg.ScheduleEnd)
	if err == sql.ErrNoRows {
		cfg = DefaultConfig()
		cfg.UpdatedAt = TS(Now())
		if _, err := s.DB.Exec(`INSERT INTO device_configs (device_id, unlock_minutes, daily_limit_minutes, subjects_json,
			show_timer, show_explanation, wrong_review, cooldown, required_correct, wrong_reduction, mastery_threshold,
			offline_rules_json, penalty_json, question_group_id, group_size, pass_ratio, version, updated_at,
			schedule_enabled, schedule_start, schedule_end)
			VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			deviceID, cfg.UnlockMinutes, cfg.DailyLimitMinutes, mustJSON(cfg.Subjects), cfg.ShowTimer,
			boolInt(cfg.ShowExplanation), boolInt(cfg.WrongReview), boolInt(cfg.Cooldown), cfg.RequiredCorrect,
			boolInt(cfg.WrongReduction), cfg.MasteryThreshold, mustJSON(cfg.OfflineRules), mustJSON(cfg.Penalty),
			cfg.QuestionGroupID, cfg.GroupSize, cfg.PassRatio, cfg.Version, cfg.UpdatedAt,
			boolInt(cfg.ScheduleEnabled), cfg.ScheduleStart, cfg.ScheduleEnd); err != nil {
			return nil, err
		}
		return &cfg, nil
	}
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal([]byte(subjects), &cfg.Subjects)
	_ = json.Unmarshal([]byte(offline), &cfg.OfflineRules)
	_ = json.Unmarshal([]byte(penalty), &cfg.Penalty)
	cfg.StudyPlan = DefaultStudyPlan()
	if studyPlan != "" {
		var parsed StudyPlan
		if json.Unmarshal([]byte(studyPlan), &parsed) == nil {
			cfg.StudyPlan = parsed
		}
	}
	cfg.StudyPlan.Normalize()
	cfg.ShowExplanation = showExp == 1
	cfg.WrongReview = wrongRev == 1
	cfg.Cooldown = cooldown == 1
	cfg.WrongReduction = wrongRed == 1
	cfg.ScheduleEnabled = schedEnabled == 1
	cfg.ScheduleStart, cfg.ScheduleEnd = NormalizeSchedule(cfg.ScheduleStart, cfg.ScheduleEnd)
	if pinned.Valid {
		cfg.PinnedQuestionID = pinned.String
	}
	// 老库补列前的行可能带 0 值，读出来后归一到默认口径，避免按组下发 0 题。
	if cfg.GroupSize <= 0 {
		cfg.GroupSize = 5
	}
	if cfg.PassRatio <= 0 || cfg.PassRatio > 1 {
		cfg.PassRatio = 0.6
	}
	return &cfg, nil
}

// ErrConfigConflict 表示配置在读取之后被其他家长改过（乐观锁失败）。
var ErrConfigConflict = errors.New("config version conflict")

// SaveConfig 以 cfg.Version 为期望版本做 CAS 写入：
// UPDATE 带 version 条件，并发双写时后到的一方会得到 ErrConfigConflict，
// 而不是静默覆盖对方的修改。
func (s *Store) SaveConfig(deviceID string, cfg *Config) error {
	expected := cfg.Version
	cfg.Version = expected + 1
	cfg.UpdatedAt = TS(Now())
	var pinned any
	if cfg.PinnedQuestionID == "" {
		pinned = nil
	} else {
		pinned = cfg.PinnedQuestionID
	}
	res, err := s.DB.Exec(`UPDATE device_configs SET unlock_minutes = ?, daily_limit_minutes = ?, subjects_json = ?,
		show_timer = ?, difficulty = ?, show_explanation = ?, wrong_review = ?, cooldown = ?, required_correct = ?,
		wrong_reduction = ?, mastery_threshold = ?, offline_rules_json = ?, penalty_json = ?, pinned_question_id = ?,
		question_group_id = ?, group_size = ?, pass_ratio = ?, study_plan_json = ?,
		schedule_enabled = ?, schedule_start = ?, schedule_end = ?,
		version = ?, updated_at = ? WHERE device_id = ? AND version = ?`,
		cfg.UnlockMinutes, cfg.DailyLimitMinutes, mustJSON(cfg.Subjects), cfg.ShowTimer, cfg.Difficulty, boolInt(cfg.ShowExplanation),
		boolInt(cfg.WrongReview), boolInt(cfg.Cooldown), cfg.RequiredCorrect, boolInt(cfg.WrongReduction),
		cfg.MasteryThreshold, mustJSON(cfg.OfflineRules), mustJSON(cfg.Penalty), pinned,
		cfg.QuestionGroupID, cfg.GroupSize, cfg.PassRatio, mustJSON(cfg.StudyPlan),
		boolInt(cfg.ScheduleEnabled), cfg.ScheduleStart, cfg.ScheduleEnd,
		cfg.Version, cfg.UpdatedAt, deviceID, expected)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		// 回滚内存里的版本号，让调用方还能用于返回当前值。
		cfg.Version = expected
		return ErrConfigConflict
	}
	return nil
}

// ExpireIssuedTokens 清理过期 / 长期未被领取的明文设备令牌，
// 只保留仍在有效期且未绑定完成的票据可领取。
func (s *Store) ExpireIssuedTokens() {
	_, _ = s.DB.Exec(`UPDATE pairing_codes SET issued_token = NULL
		WHERE issued_token IS NOT NULL AND (expires_at <= ? OR created_at <= ?)`,
		TS(Now()), TS(Now().Add(-time.Hour)))
}

// ExpirePairings 删除一天前的历史票据，避免匿名接口被刷时把表撑爆。
func (s *Store) ExpirePairings() {
	_, _ = s.DB.Exec(`DELETE FROM pairing_codes WHERE created_at <= ?`, TS(Now().Add(-24*time.Hour)))
}

func (s *Store) ClearPinnedQuestion(deviceID string) {
	_, _ = s.DB.Exec(`UPDATE device_configs SET pinned_question_id = NULL WHERE device_id = ?`, deviceID)
}

// SetDevicePINVerifier 把家长 PIN 的 verifier 写到设备上，供电视离线校验。
func (s *Store) SetDevicePINVerifier(deviceID, verifier string) error {
	_, err := s.DB.Exec(`UPDATE devices SET pin_verifier = ? WHERE id = ?`, nullIfEmptyPIN(verifier), deviceID)
	return err
}

// SetFamilyDevicePINVerifier 让家庭下所有设备与手机端同一套 PIN。
// verifier 为空表示家长关闭了 PIN，需要一并清空，避免电视继续用旧口令。
// 同时推进配置版本号：电视靠心跳比对 version 才会重新拉配置，
// 否则改完 PIN 要等下一次配置变更才生效。
func (s *Store) SetFamilyDevicePINVerifier(familyID, verifier string) error {
	if _, err := s.DB.Exec(`UPDATE devices SET pin_verifier = ? WHERE family_id = ?`,
		nullIfEmptyPIN(verifier), familyID); err != nil {
		return err
	}
	_, err := s.DB.Exec(`UPDATE device_configs SET version = version + 1, updated_at = ?
		WHERE device_id IN (SELECT id FROM devices WHERE family_id = ?)`,
		TS(Now()), familyID)
	return err
}

// FamilyPINVerifier 取家庭 PIN 的 verifier，配对完成后立即下发给新设备。
func (s *Store) FamilyPINVerifier(familyID string) (string, error) {
	var verifier sql.NullString
	err := s.DB.QueryRow(`SELECT pin_hash FROM family_settings WHERE family_id = ?`, familyID).Scan(&verifier)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return verifier.String, nil
}

func nullIfEmptyPIN(v string) any {
	if v == "" {
		return nil
	}
	return v
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
