package main

import (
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

	// 定时清理过期指令，避免离线设备永远收到过期事件。
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			if n, err := st.ExpireCommands(store.Now()); err == nil && n > 0 {
				log.Printf("expired %d commands", n)
			}
		}
	}()

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler.Router(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	if cfg.AdminDefaultCred {
		log.Printf("WARNING: admin credentials use dev defaults (%s/%s), set KIDSLOCK_ADMIN_USER / KIDSLOCK_ADMIN_PASSWORD before deployment", cfg.AdminUser, cfg.AdminPassword)
	}
	log.Printf("kidslock server listening on %s (db=%s, admin=/admin/)", cfg.Addr, cfg.DBPath)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("listen: %v", err)
	}
}
