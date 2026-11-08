package config

import "testing"

// TLS 是「上 iOS」的前置条件（ATS 拒绝明文 HTTP），因此这里把三种组合钉死：
// 都不配 = 历史 HTTP 行为；配一半 = 拒绝启动；配对 = HTTPS。
func TestTLSState(t *testing.T) {
	cases := []struct {
		name        string
		cert        string
		key         string
		wantEnabled bool
		wantBroken  bool
	}{
		{name: "都未配置走 HTTP", cert: "", key: "", wantEnabled: false, wantBroken: false},
		{name: "只有证书", cert: "/etc/kidslock/fullchain.pem", key: "", wantEnabled: false, wantBroken: true},
		{name: "只有私钥", cert: "", key: "/etc/kidslock/privkey.pem", wantEnabled: false, wantBroken: true},
		{name: "证书私钥齐全", cert: "/etc/kidslock/fullchain.pem", key: "/etc/kidslock/privkey.pem", wantEnabled: true, wantBroken: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := Config{TLSCert: tc.cert, TLSKey: tc.key}
			if got := cfg.TLSEnabled(); got != tc.wantEnabled {
				t.Fatalf("TLSEnabled() = %v, want %v", got, tc.wantEnabled)
			}
			if got := cfg.TLSMisconfigured(); got != tc.wantBroken {
				t.Fatalf("TLSMisconfigured() = %v, want %v", got, tc.wantBroken)
			}
		})
	}
}

// Load 必须把两个环境变量透传进来，且默认值为空（默认不改变现有部署形态）。
func TestLoadTLSEmptyByDefault(t *testing.T) {
	t.Setenv("KIDSLOCK_TLS_CERT", "")
	t.Setenv("KIDSLOCK_TLS_KEY", "")
	cfg := Load()
	if cfg.TLSEnabled() || cfg.TLSMisconfigured() {
		t.Fatalf("default config must keep plain HTTP: enabled=%v misconfigured=%v", cfg.TLSEnabled(), cfg.TLSMisconfigured())
	}
}

func TestLoadTLSPaths(t *testing.T) {
	t.Setenv("KIDSLOCK_TLS_CERT", "/etc/kidslock/fullchain.pem")
	t.Setenv("KIDSLOCK_TLS_KEY", "/etc/kidslock/privkey.pem")
	cfg := Load()
	if !cfg.TLSEnabled() {
		t.Fatalf("expected TLS enabled, got cert=%q key=%q", cfg.TLSCert, cfg.TLSKey)
	}
	if cfg.TLSCert != "/etc/kidslock/fullchain.pem" || cfg.TLSKey != "/etc/kidslock/privkey.pem" {
		t.Fatalf("cert/key not loaded: %q %q", cfg.TLSCert, cfg.TLSKey)
	}
}
