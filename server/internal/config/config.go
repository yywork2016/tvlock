package config

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config 是服务端运行配置，全部通过环境变量注入，默认值只用于本地开发。
type Config struct {
	Addr               string
	DBPath             string
	JWTSecret          string
	JWTSecretGenerated bool
	ParentTokenTTL     time.Duration
	AdminTokenTTL      time.Duration
	PairingTTL         time.Duration
	CommandTTL         time.Duration
	AdminUser          string
	AdminPassword      string
	AdminDefaultCred   bool
	// AllowDefaultAdmin 允许在仍使用默认口令时继续启动，仅限本地开发。
	AllowDefaultAdmin bool
	WxAppID           string
	WxAppSecret       string
	// DevLoginEnabled 默认关闭：dev-login 接受任意 openid，只能用于本地联调。
	DevLoginEnabled bool
	// ExposeAnswer 默认关闭：开启后 quiz/next 会明文下发正确答案下标，仅供旧版 TV 兼容。
	ExposeAnswer bool
	// EnforceEntitlements 控制 §19 的 Pro 功能服务端门禁。
	// 方案明确 M2 为「免费家庭试点」，因此默认关闭；接入微信虚拟支付后置为 true 即全量生效。
	EnforceEntitlements bool

	// 微信小程序虚拟支付（§19）。全部留空时支付通道视为未开通：
	// 接口返回明确错误，绝不静默降级成「假装付款成功」。
	PayOfferID string
	// PayAppKey 是虚拟支付「现网 AppKey」，PaySandboxKey 是沙箱 AppKey。
	// paySig 必须与 env 匹配，沙箱环境配现网 key 是最高频的签名失败原因。
	PayAppKey     string
	PaySandboxKey string
	// PayEnv 0=现网 1=沙箱，直接透传给微信。
	PayEnv int
	// 道具 ID 与售价（分）必须与虚拟支付后台「道具管理」完全一致，
	// 金额不符时发货推送会被拒绝。
	PayProductMonthly string
	PayProductYearly  string
	PayPriceMonthly   int
	PayPriceYearly    int
	// 消息推送（发货通知）安全模式所需：Token 参与签名，EncodingAESKey 参与解密。
	PayNotifyToken    string
	PayEncodingAESKey string
	// PayBaseURL 默认走微信官方域名，留出覆盖口子便于本地 mock 与故障切换。
	PayBaseURL string

	// AI 出题 / 审题（OpenAI 兼容接口，DeepSeek 为默认预设）。
	// API Key 只从环境变量注入，绝不写进数据库、日志或任何接口响应。
	// 留空时相关接口返回明确的「未配置」错误，不会静默降级成假数据。
	DeepSeekAPIKey  string
	DeepSeekBaseURL string
	DeepSeekModel   string
	AITimeoutSec    int

	// TLS 证书与私钥路径。两者都留空时仍按 HTTP 启动，与历史行为完全一致。
	// 之所以需要这一项：iOS 原生 App 的 ATS 默认拒绝对明文 HTTP 域名的请求，
	// PWA 的 Service Worker 也只在 HTTPS 下可用，所以「上 iOS」绕不开 TLS。
	TLSCert string
	TLSKey  string
}

// TLSEnabled 表示已同时提供证书与私钥，进程应以 HTTPS 启动。
func (c Config) TLSEnabled() bool { return c.TLSCert != "" && c.TLSKey != "" }

// TLSMisconfigured 表示证书与私钥只配了一半。这种情况必须拒绝启动：
// 否则运维会以为已开启 HTTPS，实际仍在明文传输家长令牌与设备凭据。
func (c Config) TLSMisconfigured() bool {
	return (c.TLSCert == "") != (c.TLSKey == "")
}

// AIReady 判断 AI 出题/审题是否可用；未配置 Key 时所有生成接口一律拒绝。
func (c Config) AIReady() bool { return c.DeepSeekAPIKey != "" }

// PayReady 判断虚拟支付是否已具备可用配置：缺任何一项都不开放下单。
func (c Config) PayReady() bool {
	return c.WxAppID != "" && c.WxAppSecret != "" &&
		c.PayOfferID != "" && c.PayAppKey != "" &&
		c.PayProductMonthly != "" && c.PayProductYearly != "" &&
		c.PayNotifyToken != "" && c.PayEncodingAESKey != ""
}

// PayKey 返回当前 env 对应的 AppKey。
func (c Config) PayKey() string {
	if c.PayEnv == 1 && c.PaySandboxKey != "" {
		return c.PaySandboxKey
	}
	return c.PayAppKey
}

func Load() Config {
	adminUser := env("KIDSLOCK_ADMIN_USER", "admin")
	adminPassword := env("KIDSLOCK_ADMIN_PASSWORD", "admin123")
	_, userSet := lookupEnv("KIDSLOCK_ADMIN_USER")
	_, passSet := lookupEnv("KIDSLOCK_ADMIN_PASSWORD")
	secret, generated := loadJWTSecret()
	return Config{
		Addr:                env("KIDSLOCK_ADDR", ":8080"),
		DBPath:              env("KIDSLOCK_DB", "./data/kidslock.db"),
		JWTSecret:           secret,
		JWTSecretGenerated:  generated,
		ParentTokenTTL:      time.Duration(envInt("KIDSLOCK_PARENT_TOKEN_HOURS", 12)) * time.Hour,
		AdminTokenTTL:       time.Duration(envInt("KIDSLOCK_ADMIN_TOKEN_HOURS", 8)) * time.Hour,
		PairingTTL:          time.Duration(envInt("KIDSLOCK_PAIRING_TTL_MINUTES", 5)) * time.Minute,
		CommandTTL:          time.Duration(envInt("KIDSLOCK_COMMAND_TTL_MINUTES", 10)) * time.Minute,
		AdminUser:           adminUser,
		AdminPassword:       adminPassword,
		AdminDefaultCred:    !userSet || !passSet,
		AllowDefaultAdmin:   envBool("KIDSLOCK_ALLOW_DEFAULT_ADMIN", false),
		WxAppID:             env("KIDSLOCK_WX_APPID", ""),
		WxAppSecret:         env("KIDSLOCK_WX_APPSECRET", ""),
		DevLoginEnabled:     envBool("KIDSLOCK_DEV_LOGIN", false),
		ExposeAnswer:        envBool("KIDSLOCK_EXPOSE_ANSWER", false),
		EnforceEntitlements: envBool("KIDSLOCK_ENTITLEMENTS_ENFORCE", false),

		PayOfferID:        env("KIDSLOCK_PAY_OFFER_ID", ""),
		PayAppKey:         env("KIDSLOCK_PAY_APPKEY", ""),
		PaySandboxKey:     env("KIDSLOCK_PAY_SANDBOX_APPKEY", ""),
		PayEnv:            envIntAllowZero("KIDSLOCK_PAY_ENV", 0),
		PayProductMonthly: env("KIDSLOCK_PAY_PRODUCT_MONTHLY", ""),
		PayProductYearly:  env("KIDSLOCK_PAY_PRODUCT_YEARLY", ""),
		PayPriceMonthly:   envInt("KIDSLOCK_PAY_PRICE_MONTHLY", 990),
		PayPriceYearly:    envInt("KIDSLOCK_PAY_PRICE_YEARLY", 9900),
		PayNotifyToken:    env("KIDSLOCK_PAY_NOTIFY_TOKEN", ""),
		PayEncodingAESKey: env("KIDSLOCK_PAY_AEK", ""),
		PayBaseURL:        env("KIDSLOCK_PAY_BASEURL", ""),

		DeepSeekAPIKey:  env("KIDSLOCK_DEEPSEEK_API_KEY", ""),
		DeepSeekBaseURL: env("KIDSLOCK_DEEPSEEK_BASE_URL", "https://api.deepseek.com"),
		DeepSeekModel:   env("KIDSLOCK_DEEPSEEK_MODEL", "deepseek-chat"),
		AITimeoutSec:    envInt("KIDSLOCK_AI_TIMEOUT_SECONDS", 90),

		TLSCert: env("KIDSLOCK_TLS_CERT", ""),
		TLSKey:  env("KIDSLOCK_TLS_KEY", ""),
	}
}

// loadJWTSecret 未显式配置时生成一次性随机密钥，避免任何可预测的默认值。
// 代价是重启后旧 token 失效；生产必须设置 KIDSLOCK_JWT_SECRET。
func loadJWTSecret() (string, bool) {
	if v, ok := lookupEnv("KIDSLOCK_JWT_SECRET"); ok {
		return v, false
	}
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return hex.EncodeToString([]byte(strconv.FormatInt(time.Now().UnixNano(), 10))), true
	}
	return hex.EncodeToString(buf), true
}

func envBool(key string, fallback bool) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(key))) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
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

// envIntAllowZero 与 envInt 的区别：0 是合法值（支付 env=0 表示现网）。
func envIntAllowZero(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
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
