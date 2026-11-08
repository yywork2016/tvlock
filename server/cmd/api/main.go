package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"kidslock/server/internal/api"
	"kidslock/server/internal/config"
	"kidslock/server/internal/realtime"
	"kidslock/server/internal/store"
)

func main() {
	cfg := config.Load()

	// 在打开数据库之前就拒绝默认口令启动：否则进程会先建库/迁移再退出，
	// 线上还可能因为「重启即失败」而反复拉起一个半初始化实例。
	if cfg.AdminDefaultCred && !cfg.AllowDefaultAdmin {
		// 默认口令等于没有口令：后台能改规则、看孩子数据、解绑设备。
		log.Fatalf("admin credentials are still the defaults (%s/%s); set KIDSLOCK_ADMIN_USER and KIDSLOCK_ADMIN_PASSWORD, or set KIDSLOCK_ALLOW_DEFAULT_ADMIN=true for local development",
			cfg.AdminUser, cfg.AdminPassword)
	}
	if cfg.AdminDefaultCred {
		log.Printf("WARNING: admin credentials use dev defaults (%s/%s); this must never reach a public server", cfg.AdminUser, cfg.AdminPassword)
	}
	// 证书/私钥必须成对出现：只配一半时拒绝启动，避免「以为开了 HTTPS」。
	if cfg.TLSMisconfigured() {
		log.Fatalf("KIDSLOCK_TLS_CERT and KIDSLOCK_TLS_KEY must be set together (one of them is empty)")
	}

	st, err := store.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	defer st.Close()
	if err := st.SeedBuiltin(); err != nil {
		log.Fatalf("seed questions: %v", err)
	}

	hub := realtime.NewHub()
	handler := api.New(st, cfg, hub)

	// 定时清理过期指令与未被领取的明文设备令牌。
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			if n, err := st.ExpireCommands(store.Now()); err == nil && n > 0 {
				log.Printf("expired %d commands", n)
			}
			st.ExpireIssuedTokens()
			st.ExpirePairings()
		}
	}()

	// 支付兜底：发货推送可能丢失（用户杀进程、网络抖动、回调超时），
	// 定时把「已付款但未发货」的订单查回来；顺手关掉超时未支付的单，避免 pending 堆积。
	if cfg.PayReady() {
		go func() {
			ticker := time.NewTicker(5 * time.Minute)
			defer ticker.Stop()
			for range ticker.C {
				ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
				handler.SweepPendingOrders(ctx, 2*time.Minute)
				cancel()
				if n, err := st.CloseStaleOrders(store.Now().Add(-30 * time.Minute)); err == nil && n > 0 {
					log.Printf("closed %d stale unpaid orders", n)
				}
			}
		}()
	}

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler.Router(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       90 * time.Second,
	}
	if cfg.JWTSecretGenerated {
		log.Printf("WARNING: KIDSLOCK_JWT_SECRET is not set; using a random per-process secret (all tokens invalidate on restart)")
	}
	if cfg.DevLoginEnabled {
		log.Printf("WARNING: KIDSLOCK_DEV_LOGIN=true exposes an unauthenticated login endpoint; never enable it in production")
	}
	if cfg.ExposeAnswer {
		log.Printf("WARNING: KIDSLOCK_EXPOSE_ANSWER=true sends correct answers to the TV in plaintext; local compatibility only")
	}
	if !cfg.PayReady() {
		log.Printf("NOTICE: WeChat virtual pay is not configured; /v1/subscriptions/create returns 501 until KIDSLOCK_PAY_* are set")
	} else if cfg.PayEnv == 1 {
		log.Printf("WARNING: WeChat pay runs in SANDBOX (env=1); no real money moves")
	}
	if !cfg.EnforceEntitlements {
		log.Printf("NOTICE: M2 free pilot mode - Pro feature gates are disabled; set KIDSLOCK_ENTITLEMENTS_ENFORCE=true after WeChat pay is wired")
	}
	scheme := "http"
	if cfg.TLSEnabled() {
		scheme = "https"
	}
	log.Printf("kidslock server listening on %s (%s, db=%s, admin=/admin/)", cfg.Addr, scheme, cfg.DBPath)
	// TLS 打开时监听同一地址的 HTTPS：iOS ATS 与 PWA Service Worker 都要求 TLS。
	// 未配置证书时继续走明文 HTTP，历史部署与小程序不受影响。
	serveErr := error(nil)
	if cfg.TLSEnabled() {
		serveErr = srv.ListenAndServeTLS(cfg.TLSCert, cfg.TLSKey)
	} else {
		serveErr = srv.ListenAndServe()
	}
	if serveErr != nil && serveErr != http.ErrServerClosed {
		log.Fatalf("listen: %v", serveErr)
	}
}
