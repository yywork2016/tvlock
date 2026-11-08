package api

import (
	"crypto/subtle"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"kidslock/server/internal/store"
)

type adminLoginReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// adminLogin 使用环境变量中的单账号口令，成功后在 JWT 中标记 typ=admin。
func (h *Handler) adminLogin(c *gin.Context) {
	guardKey := "ip:" + c.ClientIP()
	if h.adminAttempts.blocked(guardKey) {
		fail(c, tooMany("登录失败次数过多，请稍后再试"))
		return
	}
	var req adminLoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, badRequest("invalid json body"))
		return
	}
	userOK := subtle.ConstantTimeCompare([]byte(req.Username), []byte(h.cfg.AdminUser)) == 1
	passOK := subtle.ConstantTimeCompare([]byte(req.Password), []byte(h.cfg.AdminPassword)) == 1
	if !userOK || !passOK {
		h.adminAttempts.fail(guardKey)
		h.audit("admin", truncate(req.Username, 64), "admin.login.failed", "", nil, c.ClientIP())
		fail(c, unauthorized("用户名或密码错误"))
		return
	}
	h.adminAttempts.reset(guardKey)

	now := time.Now()
	claims := jwt.MapClaims{
		"sub": h.cfg.AdminUser,
		"typ": "admin",
		"iat": now.Unix(),
		"exp": now.Add(h.cfg.AdminTokenTTL).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(h.cfg.JWTSecret))
	if err != nil {
		fail(c, err)
		return
	}

	h.audit("admin", h.cfg.AdminUser, "admin.login", "", nil, c.ClientIP())
	ok(c, gin.H{
		"access_token": signed,
		"token_type":   "Bearer",
		"expires_in":   int(h.cfg.AdminTokenTTL.Seconds()),
		"admin":        gin.H{"username": h.cfg.AdminUser},
	})
}

func (h *Handler) adminStats(c *gin.Context) {
	st, err := h.st.AdminStats()
	if err != nil {
		fail(c, err)
		return
	}
	accuracy := 0.0
	if st.TodayAttempts > 0 {
		accuracy = math.Round(float64(st.TodayCorrect)/float64(st.TodayAttempts)*1000) / 10
	}
	audits, _, err := h.st.ListAudits("", 8, 0)
	if err != nil {
		fail(c, err)
		return
	}
	// 支付已开通时把订单概览一起返回，总览页不必再单独请求一次。
	orders, err := h.st.OrderOverview(store.Now())
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{
		"date":     st.Date,
		"users":    st.Users,
		"families": st.Families,
		"children": st.Children,
		"devices": gin.H{
			"total":  st.Devices,
			"bound":  st.BoundDevices,
			"online": h.hub.OnlineCount(),
		},
		"today": gin.H{
			"watched_seconds": st.TodayWatchedSec,
			"unlock_count":    st.TodayUnlockCount,
			"attempts":        st.TodayAttempts,
			"correct":         st.TodayCorrect,
			"accuracy":        accuracy,
		},
		"wrong_pending":    st.WrongPending,
		"pending_commands": st.PendingCommands,
		"orders":           orders,
		"recent_audits":    audits,
		"server_time":      store.TS(store.Now()),
	})
}

func (h *Handler) adminUsers(c *gin.Context) {
	page, pageSize, offset := pageParams(c)
	items, total, err := h.st.ListUsers(c.Query("q"), pageSize, offset)
	if err != nil {
		fail(c, err)
		return
	}
	paged(c, items, total, page, pageSize)
}

func (h *Handler) adminFamilies(c *gin.Context) {
	page, pageSize, offset := pageParams(c)
	items, total, err := h.st.ListFamilies(c.Query("q"), pageSize, offset)
	if err != nil {
		fail(c, err)
		return
	}
	paged(c, items, total, page, pageSize)
}

func (h *Handler) adminDevices(c *gin.Context) {
	page, pageSize, offset := pageParams(c)
	items, total, err := h.st.ListAdminDevices(c.Query("q"), pageSize, offset)
	if err != nil {
		fail(c, err)
		return
	}
	views := make([]gin.H, 0, len(items))
	for _, item := range items {
		views = append(views, gin.H{
			"device":      item.Device,
			"family_name": item.FamilyName,
			"online":      h.hub.Online(item.ID),
			"profile":     h.deviceProfileView(item.ID),
		})
	}
	ok(c, gin.H{"items": views, "total": total, "page": page, "page_size": pageSize})
}

func (h *Handler) adminAudits(c *gin.Context) {
	page, pageSize, offset := pageParams(c)
	items, total, err := h.st.ListAudits(c.Query("q"), pageSize, offset)
	if err != nil {
		fail(c, err)
		return
	}
	views := make([]gin.H, 0, len(items))
	for _, item := range items {
		var payload any
		if strings.TrimSpace(item.PayloadJSON) != "" {
			payload = item.PayloadJSON
		}
		views = append(views, gin.H{
			"id":         item.ID,
			"actor_type": item.ActorType,
			"actor_id":   item.ActorID,
			"action":     item.Action,
			"target":     item.Target,
			"payload":    payload,
			"ip":         item.IP,
			"created_at": item.CreatedAt,
		})
	}
	ok(c, gin.H{"items": views, "total": total, "page": page, "page_size": pageSize})
}

func (h *Handler) adminQuestions(c *gin.Context) {
	page, pageSize, offset := pageParams(c)
	grade, _ := strconv.Atoi(c.Query("grade"))
	filter := store.QuestionFilter{
		Subject: c.Query("subject"),
		Grade:   grade,
		Status:  c.Query("status"),
		Keyword: c.Query("q"),
		Limit:   pageSize,
		Offset:  offset,
	}
	items, total, err := h.st.ListQuestions(filter)
	if err != nil {
		fail(c, err)
		return
	}
	paged(c, items, total, page, pageSize)
}

type questionReq struct {
	Subject      string   `json:"subject"`
	Grade        int      `json:"grade"`
	Type         string   `json:"type"`
	Stem         string   `json:"stem"`
	Options      []string `json:"options"`
	CorrectIndex int      `json:"correct_index"`
	Explanation  string   `json:"explanation"`
	Difficulty   string   `json:"difficulty"`
	Status       string   `json:"status"`
}

func (r questionReq) validate() (store.QuestionInput, error) {
	in := store.QuestionInput{
		Subject:      strings.TrimSpace(r.Subject),
		Grade:        r.Grade,
		Type:         strings.TrimSpace(r.Type),
		Stem:         strings.TrimSpace(r.Stem),
		CorrectIndex: r.CorrectIndex,
		Explanation:  strings.TrimSpace(r.Explanation),
		Difficulty:   strings.TrimSpace(r.Difficulty),
		Status:       strings.TrimSpace(r.Status),
	}
	if !allowedSubjects[in.Subject] {
		return in, badRequest("subject is not in allowedSubjects")
	}
	// 年级与家长端对齐：0 = 幼儿，1-6 = 小学，7/8/9 = 初一/初二/初三（八上题目挂在 8）。
	if in.Grade < 0 || in.Grade > 9 {
		return in, badRequest("grade must be 0-9")
	}
	if in.Type == "" {
		in.Type = "choice"
	}
	if in.Type != "choice" {
		return in, badRequest("type must be choice")
	}
	if in.Stem == "" || len([]rune(in.Stem)) > 200 {
		return in, badRequest("stem must be 1-200 characters")
	}
	if len(r.Options) < 2 || len(r.Options) > 6 {
		return in, badRequest("options must be 2-6 items")
	}
	options := make([]string, 0, len(r.Options))
	for _, opt := range r.Options {
		opt = strings.TrimSpace(opt)
		if opt == "" || len([]rune(opt)) > 80 {
			return in, badRequest("each option must be 1-80 characters")
		}
		options = append(options, opt)
	}
	in.Options = options
	if in.CorrectIndex < 0 || in.CorrectIndex >= len(options) {
		return in, badRequest("correct_index out of range")
	}
	if in.Explanation != "" && len([]rune(in.Explanation)) > 500 {
		return in, badRequest("explanation must be at most 500 characters")
	}
	if in.Difficulty != "" && in.Difficulty != "easy" && in.Difficulty != "normal" && in.Difficulty != "hard" {
		return in, badRequest("difficulty must be easy/normal/hard")
	}
	if in.Status == "" {
		in.Status = "active"
	}
	if in.Status != "active" && in.Status != "inactive" {
		return in, badRequest("status must be active/inactive")
	}
	return in, nil
}

func (h *Handler) createQuestion(c *gin.Context) {
	var req questionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, badRequest("invalid json body"))
		return
	}
	in, err := req.validate()
	if err != nil {
		fail(c, err)
		return
	}
	q, err := h.st.CreateQuestion(in)
	if err != nil {
		fail(c, err)
		return
	}
	h.audit("admin", h.adminFromCtx(c), "question.create", q.ID, gin.H{"stem": q.Stem, "subject": q.Subject, "grade": q.Grade}, c.ClientIP())
	ok(c, q)
}

func (h *Handler) updateQuestion(c *gin.Context) {
	id := c.Param("id")
	if _, err := h.st.QuestionByID(id); err != nil {
		fail(c, notFound("question not found"))
		return
	}
	var req questionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, badRequest("invalid json body"))
		return
	}
	in, err := req.validate()
	if err != nil {
		fail(c, err)
		return
	}
	if err := h.st.UpdateQuestion(id, in); err != nil {
		fail(c, err)
		return
	}
	h.audit("admin", h.adminFromCtx(c), "question.update", id, gin.H{"stem": in.Stem, "status": in.Status}, c.ClientIP())
	q, err := h.st.QuestionByID(id)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, q)
}

func (h *Handler) deleteQuestion(c *gin.Context) {
	id := c.Param("id")
	if _, err := h.st.QuestionByID(id); err != nil {
		fail(c, notFound("question not found"))
		return
	}
	if err := h.st.DeactivateQuestion(id); err != nil {
		fail(c, err)
		return
	}
	h.audit("admin", h.adminFromCtx(c), "question.deactivate", id, nil, c.ClientIP())
	ok(c, gin.H{"id": id, "status": "inactive"})
}

func pageParams(c *gin.Context) (page, pageSize, offset int) {
	page = intParam(c.Query("page"), 1, 1, 100000)
	pageSize = intParam(c.Query("page_size"), 20, 1, 100)
	offset = (page - 1) * pageSize
	return
}

func intParam(raw string, fallback, min, max int) int {
	v, err := strconv.Atoi(raw)
	if err != nil || v < min {
		return fallback
	}
	if v > max {
		return max
	}
	return v
}

func paged(c *gin.Context, items any, total, page, pageSize int) {
	if items == nil {
		items = []any{}
	}
	ok(c, gin.H{"items": items, "total": total, "page": page, "page_size": pageSize})
}

func truncate(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max])
}
