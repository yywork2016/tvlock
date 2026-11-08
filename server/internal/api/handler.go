package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"kidslock/server/internal/ai"
	"kidslock/server/internal/config"
	"kidslock/server/internal/pay"
	"kidslock/server/internal/quiz"
	"kidslock/server/internal/realtime"
	"kidslock/server/internal/store"
	"kidslock/server/internal/webui"
)

type Handler struct {
	st             *store.Store
	cfg            config.Config
	hub            *realtime.Hub
	quiz           *quiz.Service
	pairingLimiter *rateLimiter
	pairLimiter    *rateLimiter
	adminAttempts  *loginGuard
	// wxPay 全局复用一个客户端：access_token 有缓存，每次新建会白白多取一次。
	wxPay *pay.Client
	// aiSvc 复用一个带超时与密钥的 AI 客户端；未配置 Key 时接口明确报未配置。
	aiSvc *ai.Service
}

func New(st *store.Store, cfg config.Config, hub *realtime.Hub) *Handler {
	payClient := pay.NewClient(cfg.WxAppID, cfg.WxAppSecret, cfg.PayKey(), cfg.PayEnv)
	if cfg.PayBaseURL != "" {
		payClient.BaseURL = cfg.PayBaseURL
	}
	return &Handler{
		st:             st,
		cfg:            cfg,
		hub:            hub,
		quiz:           quiz.New(st),
		pairingLimiter: newRateLimiter(time.Minute),
		pairLimiter:    newRateLimiter(5 * time.Second),
		adminAttempts:  newLoginGuard(5, 5*time.Minute),
		wxPay:          payClient,
		aiSvc:          ai.NewService(ai.New(cfg)),
	}
}

func (h *Handler) Router() *gin.Engine {
	r := gin.New()
	// 不信任任何代理头：否则任何人都能伪造 X-Forwarded-For 绕过 IP 限流
	// （配对码爆破、admin 登录爆破都靠 IP 维度兜底）。
	// 部署在 Nginx 之后时，再按实际反代地址显式 SetTrustedProxies。
	_ = r.SetTrustedProxies(nil)
	r.Use(SafeLogger(), gin.Recovery(), RequestID())

	r.GET("/healthz", func(c *gin.Context) { ok(c, gin.H{"status": "ok"}) })
	r.GET("/v1/health", func(c *gin.Context) {
		ok(c, gin.H{"status": "ok", "server_time": store.TS(store.Now()), "api_version": "v1"})
	})

	// 运营后台静态页与 /v1/admin API 同源托管，单二进制部署。
	r.GET("/", func(c *gin.Context) { c.Redirect(http.StatusFound, "/admin/") })
	r.GET("/admin", func(c *gin.Context) { c.Redirect(http.StatusFound, "/admin/") })
	r.StaticFS("/admin", http.FS(webui.FS()))

	v1 := r.Group("/v1")
	{
		v1.POST("/auth/dev-login", h.devLogin)
		v1.POST("/auth/wx-login", h.wxLogin)
		v1.POST("/admin/login", h.adminLogin)

		admin := v1.Group("/admin", h.AdminAuth())
		{
			admin.GET("/stats", h.adminStats)
			admin.GET("/users", h.adminUsers)
			admin.GET("/families", h.adminFamilies)
			admin.GET("/devices", h.adminDevices)
			admin.GET("/app-releases", h.adminListReleases)
			admin.POST("/app-releases", h.adminCreateRelease)
			admin.PUT("/app-releases/:id", h.adminUpdateRelease)
			admin.GET("/audits", h.adminAudits)
			admin.GET("/questions", h.adminQuestions)
			admin.POST("/questions", h.createQuestion)
			admin.PUT("/questions/:id", h.updateQuestion)
			admin.DELETE("/questions/:id", h.deleteQuestion)
			admin.PUT("/families/:id/subscription", h.adminSetPlan)
			registerGroupRoutes(admin, h, "")
			registerAIRoutes(admin, h, "")
			admin.GET("/study/overview", h.adminStudyOverview)
			admin.PUT("/study/plan", h.adminStudyPlanSave)
			admin.GET("/study/reviews", h.adminStudyReviews)
			// 订单：查询、主动查单补发、退款。退款不可撤销，故单独成组并强制确认单号。
			admin.GET("/orders", h.listAdminOrders)
			admin.GET("/orders/:no", h.getAdminOrder)
			admin.POST("/orders/:no/sync", h.syncAdminOrder)
			admin.POST("/orders/:no/refund", h.refundAdminOrder)
		}

		// 订阅与支付：plans/notify 必须公开（微信服务器不带 JWT）。
		v1.GET("/subscriptions/plans", h.listPlans)
		v1.GET("/subscriptions/notify", h.verifySubscriptionNotifyURL)
		v1.POST("/subscriptions/notify", h.subscriptionNotify)

		v1.POST("/devices/pairing-tokens", h.pairingTokens)
		v1.POST("/device/pairing-status", h.pairingStatus)
		v1.GET("/devices/:id/config", h.AnyAuth(), h.getDeviceConfig)

		parent := v1.Group("", h.ParentAuth())
		{
			parent.POST("/devices/pair", h.pairDevice)
			parent.GET("/devices", h.listDevices)
			parent.GET("/devices/:id", h.getDevice)
			parent.PATCH("/devices/:id", h.patchDevice)
			parent.DELETE("/devices/:id", h.deleteDevice)
			parent.PUT("/devices/:id/config", h.putDeviceConfig)
			parent.POST("/devices/:id/commands", h.createCommand)
			parent.GET("/devices/:id/commands", h.listCommands)
			parent.GET("/devices/:id/usage", h.deviceUsage)
			parent.GET("/devices/:id/health", h.deviceHealth)
			parent.GET("/app-releases/latest", h.parentLatestRelease)
			parent.GET("/commands/:id", h.getCommand)

			parent.DELETE("/account", h.deleteAccount)

			parent.GET("/family", h.getFamily)
			parent.PUT("/family", h.putFamily)
			parent.GET("/family/pin", h.getPIN)
			parent.PUT("/family/pin", h.setPIN)
			parent.POST("/family/pin/verify", h.verifyPIN)

			parent.GET("/children", h.listChildren)
			parent.POST("/children", h.createChild)
			parent.PUT("/children/:id", h.updateChild)
			parent.DELETE("/children/:id", h.deleteChild)

			parent.GET("/questions", h.listParentQuestions)
			parent.GET("/questions/:id", h.getParentQuestion)
			parent.GET("/custom-questions", h.listCustomQuestions)
			parent.POST("/custom-questions", h.createCustomQuestion)
			parent.PUT("/custom-questions/:id", h.updateCustomQuestion)
			parent.DELETE("/custom-questions/:id", h.deleteCustomQuestion)
			parent.POST("/custom-questions/:id/toggle", h.toggleCustomQuestion)

			parent.GET("/wrong-questions", h.listWrongQuestions)
			parent.POST("/wrong-questions/:id/actions", h.updateWrongQuestion)

			parent.GET("/reports/today", h.todayReport)
			parent.GET("/reports/recent-attempts", h.recentAttempts)
			parent.GET("/subscription", h.getSubscription)
			parent.PUT("/subscription", h.putSubscription)
			parent.GET("/subscriptions/current", h.currentSubscription)
			parent.POST("/subscriptions/create", h.createSubscriptionOrder)
			parent.GET("/subscriptions/orders", h.listSubscriptionOrders)
			parent.GET("/subscriptions/orders/:no", h.subscriptionOrder)
			parent.POST("/subscriptions/cancel", h.cancelSubscription)
			registerGroupRoutes(parent, h, "family")
			registerAIRoutes(parent, h, "family")
			parent.GET("/study/today", h.parentStudyToday)
			parent.GET("/study/reviews", h.parentStudyReviews)
		}

		device := v1.Group("", h.DeviceAuth())
		{
			device.GET("/device/config", h.deviceConfig)
			device.POST("/device/quiz/next", h.quizNext)
			device.POST("/device/quiz/group", h.quizGroup)
			device.POST("/attempts", h.submitAttemptREST)
			device.POST("/device/attempts/batch", h.submitAttemptBatch)
			device.POST("/device/attempts/check", h.checkAttempt)
			device.POST("/device/state", h.reportStateREST)
			device.POST("/device/heartbeat", h.heartbeat)
			device.GET("/device/study/today", h.deviceStudyToday)
			device.POST("/device/study/reward", h.deviceClaimStudyReward)
			device.GET("/device/releases/latest", h.deviceLatestRelease)
		}

		v1.GET("/ws/device", h.wsDevice)
		v1.GET("/ws/parent", h.wsParent)
	}

	return r
}

func (h *Handler) audit(actorType, actorID, action, target string, payload any, ip string) {
	payloadJSON := "null"
	if payload != nil {
		payloadJSON = mustJSON(payload)
	}
	_, _ = h.st.DB.Exec(`INSERT INTO audit_logs (id, actor_type, actor_id, action, target, payload_json, ip, created_at)
		VALUES (?,?,?,?,?,?,?,?)`,
		randomID("aud"), actorType, actorID, action, target, payloadJSON, ip, store.TS(store.Now()))
	return
}

func mustJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "null"
	}
	return string(b)
}
