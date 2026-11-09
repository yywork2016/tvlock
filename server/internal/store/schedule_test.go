package store

import "testing"

func TestParseClock(t *testing.T) {
	cases := []struct {
		in   string
		want int
		ok   bool
	}{
		{"17:00", 17 * 60, true},
		{"00:00", 0, true},
		{"23:59", 23*60 + 59, true},
		{" 8:30 ", 0, false}, // 长度不足，必须补零
		{"08:30", 8*60 + 30, true},
		{"24:00", 0, false},
		{"12:60", 0, false},
		{"", 0, false},
		{"abc", 0, false},
	}
	for _, c := range cases {
		got, ok := ParseClock(c.in)
		if ok != c.ok || (ok && got != c.want) {
			t.Fatalf("ParseClock(%q) = (%d,%v), want (%d,%v)", c.in, got, ok, c.want, c.ok)
		}
	}
}

func TestWithinSchedule(t *testing.T) {
	cases := []struct {
		start, end string
		minute     int
		want       bool
	}{
		// 普通区间：17:00-20:00，左闭右开。
		{"17:00", "20:00", 16*60 + 59, false},
		{"17:00", "20:00", 17 * 60, true},
		{"17:00", "20:00", 19*60 + 59, true},
		{"17:00", "20:00", 20 * 60, false},
		// 跨零点：22:00-06:00。
		{"22:00", "06:00", 23 * 60, true},
		{"22:00", "06:00", 2 * 60, true},
		{"22:00", "06:00", 12 * 60, false},
		// 起止相同 = 全天。
		{"08:00", "08:00", 3 * 60, true},
		// 脏数据回落到默认时段。
		{"", "", 18 * 60, true},
		{"", "", 9 * 60, false},
	}
	for _, c := range cases {
		if got := WithinSchedule(c.start, c.end, c.minute); got != c.want {
			t.Fatalf("WithinSchedule(%q,%q,%d) = %v, want %v", c.start, c.end, c.minute, got, c.want)
		}
	}
}

func TestNormalizeSchedule(t *testing.T) {
	if s, e := NormalizeSchedule("", ""); s != DefaultScheduleStart || e != DefaultScheduleEnd {
		t.Fatalf("empty schedule = (%q,%q)", s, e)
	}
	if s, e := NormalizeSchedule("25:00", "20:00"); s != DefaultScheduleStart || e != "20:00" {
		t.Fatalf("bad start = (%q,%q)", s, e)
	}
	if s, e := NormalizeSchedule("17:30", "20:30"); s != "17:30" || e != "20:30" {
		t.Fatalf("valid schedule mutated = (%q,%q)", s, e)
	}
}
