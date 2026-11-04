package store

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

func (s *Store) State(deviceID string) (*DeviceState, error) {
	var st DeviceState
	var child sql.NullString
	err := s.DB.QueryRow(`SELECT device_id, phase, child_id, remaining_seconds, daily_used_seconds, updated_at
		FROM device_states WHERE device_id = ?`, deviceID).
		Scan(&st.DeviceID, &st.Phase, &child, &st.RemainingSeconds, &st.DailyUsedSeconds, &st.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	st.ChildID = ns(child)
	return &st, nil
}

// ReportState 记录锁屏运行态，并在「观看中 → 非观看中」切换时结算观看时段。
func (s *Store) ReportState(deviceID, childID, phase string, remaining, dailyUsed int, sessionStartedAt, source string, offline bool) error {
	prev, err := s.State(deviceID)
	if err != nil {
		return err
	}
	now := Now()

	effectiveChild := childID
	if effectiveChild == "" && prev != nil && prev.ChildID != nil {
		effectiveChild = *prev.ChildID
	}

	if prev != nil && prev.Phase == "unlocked" && phase != "unlocked" && effectiveChild != "" {
		if err := s.closeWatchSession(deviceID, now); err != nil {
			return err
		}
	}
	if phase == "unlocked" && effectiveChild != "" {
		childChanged := prev == nil || prev.Phase != "unlocked" || (prev.ChildID != nil && *prev.ChildID != effectiveChild)
		if childChanged {
			if err := s.openWatchSession(deviceID, effectiveChild, sessionStartedAt, remaining, source, offline); err != nil {
				return err
			}
		}
	}

	_, err = s.DB.Exec(`INSERT INTO device_states (device_id, phase, child_id, remaining_seconds, daily_used_seconds, updated_at)
		VALUES (?,?,?,?,?,?)
		ON CONFLICT(device_id) DO UPDATE SET phase = excluded.phase,
			child_id = COALESCE(excluded.child_id, device_states.child_id),
			remaining_seconds = excluded.remaining_seconds,
			daily_used_seconds = excluded.daily_used_seconds,
			updated_at = excluded.updated_at`,
		deviceID, phase, nullIfEmpty(effectiveChild), remaining, dailyUsed, TS(now))
	if err != nil {
		return err
	}
	s.TouchDevice(deviceID)
	return nil
}

func nullIfEmpty(v string) any {
	if v == "" {
		return nil
	}
	return v
}

func (s *Store) openWatchSession(deviceID, childID, startedAt string, granted int, source string, offline bool) error {
	t := Now()
	if parsed, err := ParseTS(startedAt); err == nil && !parsed.After(t.Add(time.Minute)) {
		t = parsed
	}
	_, err := s.DB.Exec(`INSERT INTO watch_sessions (id, device_id, child_id, started_at, granted_seconds,
		actual_seconds, source, offline) VALUES (?,?,?,?,?,0,?,?)`,
		uuid.NewString(), deviceID, childID, TS(t), granted, source, boolInt(offline))
	if err != nil {
		return err
	}
	if !offline {
		_, err = s.DB.Exec(`INSERT INTO daily_usage (child_id, usage_date, watched_seconds, unlock_count, offline_unlock_count)
			VALUES (?,?,0,1,0)
			ON CONFLICT(child_id, usage_date) DO UPDATE SET unlock_count = daily_usage.unlock_count + 1`,
			childID, DayKey(t))
	} else {
		_, err = s.DB.Exec(`INSERT INTO daily_usage (child_id, usage_date, watched_seconds, unlock_count, offline_unlock_count)
			VALUES (?,?,0,1,1)
			ON CONFLICT(child_id, usage_date) DO UPDATE SET unlock_count = daily_usage.unlock_count + 1,
				offline_unlock_count = daily_usage.offline_unlock_count + 1`,
			childID, DayKey(t))
	}
	return err
}

func (s *Store) closeWatchSession(deviceID string, now time.Time) error {
	var (
		id, childID, started, source sql.NullString
		granted                      int
	)
	err := s.DB.QueryRow(`SELECT id, child_id, started_at, granted_seconds, source FROM watch_sessions
		WHERE device_id = ? AND ended_at IS NULL ORDER BY started_at DESC LIMIT 1`, deviceID).
		Scan(&id, &childID, &started, &granted, &source)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	start, err := ParseTS(started.String)
	if err != nil {
		start = now
	}
	actual := int(now.Sub(start).Seconds())
	if actual < 0 {
		actual = 0
	}
	if granted > 0 && actual > granted {
		actual = granted
	}
	if _, err := s.DB.Exec(`UPDATE watch_sessions SET ended_at = ?, actual_seconds = ?, end_reason = 'state_change' WHERE id = ?`,
		TS(now), actual, id.String); err != nil {
		return err
	}
	_, err = s.DB.Exec(`INSERT INTO daily_usage (child_id, usage_date, watched_seconds, unlock_count, offline_unlock_count)
		VALUES (?,?,?,0,0)
		ON CONFLICT(child_id, usage_date) DO UPDATE SET watched_seconds = daily_usage.watched_seconds + ?`,
		childID.String, DayKey(start), actual, actual)
	return err
}

type DailyUsage struct {
	ChildID            string `json:"child_id"`
	UsageDate          string `json:"usage_date"`
	WatchedSeconds     int    `json:"watched_seconds"`
	UnlockCount        int    `json:"unlock_count"`
	OfflineUnlockCount int    `json:"offline_unlock_count"`
}

func (s *Store) UsageToday(childID string) (*DailyUsage, error) {
	u := DailyUsage{ChildID: childID, UsageDate: DayKey(Now())}
	err := s.DB.QueryRow(`SELECT watched_seconds, unlock_count, offline_unlock_count FROM daily_usage WHERE child_id = ? AND usage_date = ?`,
		childID, u.UsageDate).Scan(&u.WatchedSeconds, &u.UnlockCount, &u.OfflineUnlockCount)
	if err == sql.ErrNoRows {
		return &u, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}
