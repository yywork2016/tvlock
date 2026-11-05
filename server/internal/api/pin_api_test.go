package api_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// B7：手机与电视共用一套 PIN，且改 / 删都要先验旧 PIN。
func TestPINSyncsToDevicesAndRequiresOldPIN(t *testing.T) {
	ts := newTestServer(t)
	parent, device, _, _ := bindDeviceForTest(t, ts, "pin-sync-parent", "tv-pin-sync")

	// 首次设置不需要旧 PIN。
	ts.mustCall("PUT", "/v1/family/pin", parent, gin.H{"pin": "135790"}, 200)

	env := ts.mustCall("GET", "/v1/device/config", device, nil, 200)
	var cfg struct {
		PINVerifier string `json:"pin_verifier"`
		Version     int    `json:"version"`
	}
	if err := json.Unmarshal(env.Data, &cfg); err != nil {
		t.Fatalf("device config decode: %v", err)
	}
	parts := strings.Split(cfg.PINVerifier, ":")
	if len(parts) != 3 || parts[0] != "20000" {
		t.Fatalf("device did not receive a pbkdf2 verifier: %q", cfg.PINVerifier)
	}

	// 不带旧 PIN 直接改：必须拒绝，防止孩子拿到家长手机改掉。
	ts.mustCall("PUT", "/v1/family/pin", parent, gin.H{"pin": "246800"}, 403)
	// 旧 PIN 错误同样拒绝。
	ts.mustCall("PUT", "/v1/family/pin", parent, gin.H{"pin": "246800", "old_pin": "000000"}, 403)
	// 旧 PIN 正确则改成功，并能用新 PIN 验过。
	ts.mustCall("PUT", "/v1/family/pin", parent, gin.H{"pin": "246800", "old_pin": "135790"}, 200)
	env = ts.mustCall("POST", "/v1/family/pin/verify", parent, gin.H{"pin": "246800"}, 200)
	var verified struct {
		Valid bool `json:"valid"`
	}
	if err := json.Unmarshal(env.Data, &verified); err != nil || !verified.Valid {
		t.Fatalf("new pin not accepted: %s (%v)", env.Data, err)
	}

	// 改完 PIN 后设备端 verifier 必须跟着换，否则电视仍认旧口令。
	env = ts.mustCall("GET", "/v1/device/config", device, nil, 200)
	var updated struct {
		PINVerifier string `json:"pin_verifier"`
		Version     int    `json:"version"`
	}
	if err := json.Unmarshal(env.Data, &updated); err != nil {
		t.Fatalf("device config decode: %v", err)
	}
	if updated.PINVerifier == cfg.PINVerifier || updated.PINVerifier == "" {
		t.Fatal("device verifier was not rotated with the family pin")
	}
	// 电视靠心跳比对配置版本才会重新拉配置，改 PIN 必须推进版本号。
	if updated.Version <= cfg.Version {
		t.Fatalf("config version not bumped after pin change: %d -> %d", cfg.Version, updated.Version)
	}

	// 关闭 PIN 同样需要旧 PIN。
	ts.mustCall("PUT", "/v1/family/pin", parent, gin.H{"pin": ""}, 403)
	ts.mustCall("PUT", "/v1/family/pin", parent, gin.H{"pin": "", "old_pin": "246800"}, 200)
	env = ts.mustCall("GET", "/v1/family/pin", parent, nil, 200)
	var state struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.Unmarshal(env.Data, &state); err != nil || state.Enabled {
		t.Fatalf("pin should be disabled: %s (%v)", env.Data, err)
	}
}

// B7：连续 5 次错误锁定 10 分钟，锁定期间即使密码正确也拒绝。
func TestPINLocksAfterFiveFailures(t *testing.T) {
	ts := newTestServer(t)
	parent, _, _, _ := bindDeviceForTest(t, ts, "pin-lock-parent", "tv-pin-lock")

	ts.mustCall("PUT", "/v1/family/pin", parent, gin.H{"pin": "112233"}, 200)

	for i := 0; i < 4; i++ {
		env := ts.mustCall("POST", "/v1/family/pin/verify", parent, gin.H{"pin": "999999"}, 200)
		var data struct {
			Valid             bool `json:"valid"`
			RemainingAttempts int  `json:"remaining_attempts"`
		}
		if err := json.Unmarshal(env.Data, &data); err != nil {
			t.Fatalf("verify decode: %v", err)
		}
		if data.Valid {
			t.Fatalf("wrong pin accepted at attempt %d", i+1)
		}
		if want := 4 - i; data.RemainingAttempts != want {
			t.Fatalf("remaining attempts = %d, want %d", data.RemainingAttempts, want)
		}
	}

	// 第 5 次触发锁定。
	ts.mustCall("POST", "/v1/family/pin/verify", parent, gin.H{"pin": "999999"}, 429)
	// 锁定期间正确 PIN 也不放行，且状态接口要如实反馈。
	ts.mustCall("POST", "/v1/family/pin/verify", parent, gin.H{"pin": "112233"}, 429)
	env := ts.mustCall("GET", "/v1/family/pin", parent, nil, 200)
	var state struct {
		Locked     bool `json:"locked"`
		RetryAfter int  `json:"retry_after"`
	}
	if err := json.Unmarshal(env.Data, &state); err != nil || !state.Locked || state.RetryAfter <= 0 {
		t.Fatalf("pin lock state not reported: %s (%v)", env.Data, err)
	}
}

// 设备在配对时即拿到 PIN；未设置 PIN 时不下发 verifier。
func TestDeviceConfigOmitsVerifierWithoutPIN(t *testing.T) {
	ts := newTestServer(t)
	_, device, _, _ := bindDeviceForTest(t, ts, "pin-none-parent", "tv-pin-none")

	env := ts.mustCall("GET", "/v1/device/config", device, nil, 200)
	var cfg map[string]any
	if err := json.Unmarshal(env.Data, &cfg); err != nil {
		t.Fatalf("device config decode: %v", err)
	}
	if v, ok := cfg["pin_verifier"]; ok && v != "" {
		t.Fatalf("verifier leaked without pin: %v", v)
	}
}
