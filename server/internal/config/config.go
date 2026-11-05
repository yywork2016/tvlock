package config

import (
	"os"
	"strconv"
	"time"
)

// Config 是服务端运行配置，全部通过环境变量注入，默认值只用于本地开发。
type Config struct {
	Addr             string
	DBPath           string
	JWTSecret        string
	ParentTokenTTL   time.Duration
	AdminTokenTTL    time.Duration
	PairingTTL       time.Duration
	CommandTTL       time.Duration
	AdminUser        string
	AdminPassword    string
	AdminDefaultCred bool
	WxAppID          string
	WxAppSecret      string
}

func Load() Config {
	adminUser := env("KIDSLOCK_ADMIN_USER", "admin")
	adminPassword := env("KIDSLOCK_ADMIN_PASSWORD", "admin123")
	_, userSet := lookupEnv("KIDSLOCK_ADMIN_USER")
	_, passSet := lookupEnv("KIDSLOCK_ADMIN_PASSWORD")
	return Config{
		Addr:             env("KIDSLOCK_ADDR", ":8080"),
		DBPath:           env("KIDSLOCK_DB", "./data/kidslock.db"),
		JWTSecret:        env("KIDSLOCK_JWT_SECRET", "dev-secret-change-me"),
		ParentTokenTTL:   time.Duration(envInt("KIDSLOCK_PARENT_TOKEN_HOURS", 12)) * time.Hour,
		AdminTokenTTL:    time.Duration(envInt("KIDSLOCK_ADMIN_TOKEN_HOURS", 8)) * time.Hour,
		PairingTTL:       time.Duration(envInt("KIDSLOCK_PAIRING_TTL_MINUTES", 5)) * time.Minute,
		CommandTTL:       time.Duration(envInt("KIDSLOCK_COMMAND_TTL_MINUTES", 10)) * time.Minute,
		AdminUser:        adminUser,
		AdminPassword:    adminPassword,
		AdminDefaultCred: !userSet || !passSet,
		WxAppID:          env("KIDSLOCK_WX_APPID", ""),
		WxAppSecret:      env("KIDSLOCK_WX_APPSECRET", ""),
	}
}

func lookupEnv(key string) (string, bool) {
	v, ok := os.LookupEnv(key)
	return v, ok && v != ""
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}
