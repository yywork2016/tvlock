package api

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"kidslock/server/internal/store"
)

const (
	ctxRequestID = "request_id"
	ctxUserID    = "user_id"
	ctxFamilyID  = "family_id"
	ctxDeviceID  = "device_id"
	ctxAdminUser = "admin_user"
)

func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader("X-Request-Id")
		if id == "" {
			id = "req_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:20]
		}
		c.Set(ctxRequestID, id)
		c.Header("X-Request-Id", id)
		c.Next()
	}
}

// SafeLogger 替代 gin.Logger()：WS 的 ?token= 与 ?code= 不能直接写进访问日志，
// 否则家长 JWT / 设备令牌会明文落到 stdout 或日志文件里。
func SafeLogger() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(p gin.LogFormatterParams) string {
		return fmt.Sprintf("[GIN] %v |%3d |%13v |%15s |%-7s %s\n",
			p.TimeStamp.Format("2006/01/02 - 15:04:05"),
			p.StatusCode,
			p.Latency,
			p.ClientIP,
			p.Method,
			redactQuery(p.Path),
		)
	})
}

func redactQuery(rawPath string) string {
	i := strings.IndexByte(rawPath, '?')
	if i < 0 {
		return rawPath
	}
	query, err := url.ParseQuery(rawPath[i+1:])
	if err != nil {
		return rawPath[:i] + "?<redacted>"
	}
	for key := range query {
		switch strings.ToLower(key) {
		case "token", "access_token", "code", "secret", "pairing_code":
			query.Set(key, "REDACTED")
		}
	}
	return rawPath[:i] + "?" + query.Encode()
}

func bearerToken(c *gin.Context) string {
	auth := c.GetHeader("Authorization")
	if !strings.HasPrefix(auth, "Bearer ") {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
}

func (h *Handler) setParent(c *gin.Context, raw string) error {
	if raw == "" || strings.Count(raw, ".") != 2 {
		return unauthorized("missing or invalid parent token")
	}
	token, err := jwt.Parse(raw, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return []byte(h.cfg.JWTSecret), nil
	})
	if err != nil || !token.Valid {
		return unauthorized("invalid parent token")
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return unauthorized("invalid parent token claims")
	}
	typ, _ := claims["typ"].(string)
	sub, _ := claims["sub"].(string)
	if typ != "parent" || sub == "" {
		return unauthorized("invalid parent token type")
	}
	user, err := h.st.UserByID(sub)
	if err != nil {
		return unauthorized("user not found")
	}
	family, err := h.st.FamilyByOwner(user.ID)
	if err != nil {
		return forbidden("family not found")
	}
	c.Set(ctxUserID, user.ID)
	c.Set(ctxFamilyID, family.ID)
	return nil
}

func (h *Handler) setDevice(c *gin.Context, raw string) error {
	if raw == "" {
		return unauthorized("missing device token")
	}
	device, err := h.st.DeviceByTokenHash(hashToken(raw))
	if err != nil {
		return unauthorized("invalid device token")
	}
	c.Set(ctxDeviceID, device.ID)
	if device.FamilyID != nil {
		c.Set(ctxFamilyID, *device.FamilyID)
	}
	return nil
}

func (h *Handler) ParentAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := h.setParent(c, bearerToken(c)); err != nil {
			fail(c, err)
			return
		}
		c.Next()
	}
}

func (h *Handler) DeviceAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := h.setDevice(c, bearerToken(c)); err != nil {
			fail(c, err)
			return
		}
		c.Next()
	}
}

// AnyAuth 允许家长 JWT 或设备令牌；配置读取接口共用。
func (h *Handler) AnyAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := bearerToken(c)
		var err error
		if raw != "" && strings.Count(raw, ".") == 2 {
			err = h.setParent(c, raw)
		} else {
			err = h.setDevice(c, raw)
		}
		if err != nil {
			fail(c, err)
			return
		}
		c.Next()
	}
}

// AdminAuth 校验运营端 JWT，token 必须在登录时注入且 typ=admin。
func (h *Handler) AdminAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := bearerToken(c)
		if raw == "" {
			fail(c, unauthorized("missing admin token"))
			return
		}
		token, err := jwt.Parse(raw, func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method")
			}
			return []byte(h.cfg.JWTSecret), nil
		})
		if err != nil || !token.Valid {
			fail(c, unauthorized("invalid admin token"))
			return
		}
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			fail(c, unauthorized("invalid admin token claims"))
			return
		}
		typ, _ := claims["typ"].(string)
		sub, _ := claims["sub"].(string)
		if typ != "admin" || sub != h.cfg.AdminUser {
			fail(c, unauthorized("invalid admin token type"))
			return
		}
		c.Set(ctxAdminUser, sub)
		c.Next()
	}
}

func (h *Handler) adminFromCtx(c *gin.Context) string {
	v, _ := c.Get(ctxAdminUser)
	s, _ := v.(string)
	return s
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func (h *Handler) deviceFromCtx(c *gin.Context) (*store.Device, error) {
	v, ok := c.Get(ctxDeviceID)
	if !ok {
		return nil, unauthorized("device context missing")
	}
	id, _ := v.(string)
	return h.st.Device(id)
}

func (h *Handler) familyFromCtx(c *gin.Context) string {
	v, _ := c.Get(ctxFamilyID)
	s, _ := v.(string)
	return s
}

func (h *Handler) userFromCtx(c *gin.Context) string {
	v, _ := c.Get(ctxUserID)
	s, _ := v.(string)
	return s
}

// loginGuard 记录登录失败次数，避免暴力尝试，同时不打搅正常的重试。
type loginGuard struct {
	mu       sync.Mutex
	failures map[string][]time.Time
	limit    int
	window   time.Duration
}

func newLoginGuard(limit int, window time.Duration) *loginGuard {
	return &loginGuard{failures: map[string][]time.Time{}, limit: limit, window: window}
}

func (g *loginGuard) blocked(key string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now()
	kept := g.failures[key][:0]
	for _, at := range g.failures[key] {
		if now.Sub(at) < g.window {
			kept = append(kept, at)
		}
	}
	g.failures[key] = kept
	return len(kept) >= g.limit
}

func (g *loginGuard) fail(key string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.failures[key] = append(g.failures[key], time.Now())
	if len(g.failures) > 5000 {
		now := time.Now()
		for k, times := range g.failures {
			if len(times) == 0 || now.Sub(times[len(times)-1]) >= g.window {
				delete(g.failures, k)
			}
		}
	}
}

func (g *loginGuard) reset(key string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.failures, key)
}

// rateLimiter 是单实例内存限流，足够家庭级并发；多实例部署时换 Redis。
type rateLimiter struct {
	mu     sync.Mutex
	last   map[string]time.Time
	window time.Duration
}

func newRateLimiter(window time.Duration) *rateLimiter {
	return &rateLimiter{last: map[string]time.Time{}, window: window}
}

func (r *rateLimiter) allow(key string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	if at, ok := r.last[key]; ok && now.Sub(at) < r.window {
		return false
	}
	r.last[key] = now
	if len(r.last) > 5000 {
		for k, v := range r.last {
			if now.Sub(v) > r.window {
				delete(r.last, k)
			}
		}
	}
	return true
}
