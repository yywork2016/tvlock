package store

import (
	"testing"
	"time"
)

// S9：客户端补传的 answered_at 常带毫秒，解析失败会被上层静默改写成「现在」。
func TestParseTSAcceptsMillisAndOffsets(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  time.Time
	}{
		{"seconds utc", "2026-11-05T10:20:30Z", time.Date(2026, 11, 5, 10, 20, 30, 0, time.UTC)},
		{"millis utc", "2026-11-05T10:20:30.123Z", time.Date(2026, 11, 5, 10, 20, 30, 123e6, time.UTC)},
		{"offset", "2026-11-05T18:20:30+08:00", time.Date(2026, 11, 5, 10, 20, 30, 0, time.UTC)},
	}
	for _, tc := range cases {
		got, err := ParseTS(tc.input)
		if err != nil {
			t.Fatalf("%s: parse %q: %v", tc.name, tc.input, err)
		}
		if !got.Equal(tc.want) {
			t.Fatalf("%s: got %s, want %s", tc.name, got, tc.want)
		}
	}

	if _, err := ParseTS("not-a-time"); err == nil {
		t.Fatal("garbage input must return an error, not a zero time")
	}
}
