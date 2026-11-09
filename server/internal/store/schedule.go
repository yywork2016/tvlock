package store

import (
	"fmt"
	"strconv"
	"strings"
)

// 答题解锁时段的默认口径：17:00–20:00。
//
// 这是「主卧小米电视」的默认值：孩子放学回家到晚饭后是主要看电视时间，
// 这段时间要求答题解锁；其余时间整机静默（不锁屏、不拦应用）。
const (
	DefaultScheduleStart = "17:00"
	DefaultScheduleEnd   = "20:00"
)

// ParseClock 解析 "HH:MM"（24 小时制）为「一天中的第几分钟」。
func ParseClock(value string) (int, bool) {
	value = strings.TrimSpace(value)
	if len(value) != 5 || value[2] != ':' {
		return 0, false
	}
	hour, errHour := strconv.Atoi(value[:2])
	minute, errMinute := strconv.Atoi(value[3:])
	if errHour != nil || errMinute != nil || hour < 0 || hour > 23 || minute < 0 || minute > 59 {
		return 0, false
	}
	return hour*60 + minute, true
}

// FormatClock 把分钟数格式化成 "HH:MM"，越界值会被夹到 0..1439。
func FormatClock(minute int) string {
	if minute < 0 {
		minute = 0
	}
	if minute > 23*60+59 {
		minute = 23*60 + 59
	}
	return fmt.Sprintf("%02d:%02d", minute/60, minute%60)
}

// NormalizeSchedule 兜底非法值：解析不出来的起止时间回落到默认时段。
// 老库补列后的空字符串、"25:00" 之类脏数据都在这里被吃掉。
func NormalizeSchedule(start, end string) (string, string) {
	if _, ok := ParseClock(start); !ok {
		start = DefaultScheduleStart
	}
	if _, ok := ParseClock(end); !ok {
		end = DefaultScheduleEnd
	}
	return start, end
}

// WithinSchedule 判断某个时刻是否落在时段内。
//
// 三种情况：
//   - 起止相同：视为全天生效（家长想 24 小时都要求答题时用）；
//   - 起 < 止：普通区间 [start, end)；
//   - 起 > 止：跨零点，如 22:00–06:00 表示 [22:00, 24:00) ∪ [00:00, 06:00)。
//
// 结束时刻本身不算在内，避免 20:00 整点仍显示锁屏。
func WithinSchedule(start, end string, minuteOfDay int) bool {
	from, okFrom := ParseClock(start)
	to, okTo := ParseClock(end)
	if !okFrom || !okTo {
		from, to = 17*60, 20*60
	}
	if from == to {
		return true
	}
	if from < to {
		return minuteOfDay >= from && minuteOfDay < to
	}
	return minuteOfDay >= from || minuteOfDay < to
}
