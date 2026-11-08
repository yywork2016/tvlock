package api

import (
	"testing"

	"kidslock/server/internal/store"
)

func TestCompareVersion(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"1.2.0", "1.1.9", 1},
		{"v1.2.0", "1.2.0", 0},
		{"0.1.0-m0", "0.1.0-m1", 0},
		{"0.2.0", "0.10.0", -1},
		{"1.2", "1.2.0", 0},
	}
	for _, c := range cases {
		if got := compareVersion(c.a, c.b); got != c.want {
			t.Fatalf("compareVersion(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestReleaseViewForceOnlyWhenOutdated(t *testing.T) {
	r := &store.AppRelease{Version: "1.2.0", ForceUpdate: true}
	if v := releaseView(r, "1.2.0"); v["force_update"] != false || v["update_available"] != false {
		t.Fatalf("up-to-date client must not be forced: %+v", v)
	}
	if v := releaseView(r, "1.1.0"); v["force_update"] != true || v["update_available"] != true {
		t.Fatalf("outdated client must be forced: %+v", v)
	}
}
