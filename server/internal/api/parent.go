package api

import (
	"crypto/subtle"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"kidslock/server/internal/realtime"
	"kidslock/server/internal/store"
)

// 家长掌控端接口：与 utils/api.js 一一对应，返回体统一走 response.go 信封。

func notFoundOrInternal(c *gin.Context, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		fail(c, notFound("记录不存在或不属于当前家庭"))
		return
	}
	fail(c, err)
}

// ---------------------------------------------------------------------------
// 家庭 / PIN / 订阅
// ---------------------------------------------------------------------------

func (h *Handler) getFamily(c *gin.Context) {
	familyID := h.familyFromCtx(c)
	family, err := h.st.FamilyByOwner(h.userFromCtx(c))
	if err != nil {
		fail(c, err)
		return
	}
	children, err := h.st.ListChildren(familyID)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"family": family, "children": children, "user_id": h.userFromCtx(c)})
}

type familyReq struct {
	Name string `json:"name"`
}

func (h *Handler) putFamily(c *gin.Context) {
	var req familyReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, badRequest("invalid json body"))
		return
	}
	name := strings.TrimSpace(req.Name)
	if n := utf8.RuneCountInString(name); n == 0 || n > 30 {
		fail(c, badRequest("家庭名称需为 1-30 个字符"))
		return
	}
	family, err := h.st.RenameFamily(h.familyFromCtx(c), name)
	if err != nil {
		notFoundOrInternal(c, err)
		return
	}
	h.audit("parent", h.userFromCtx(c), "family.rename", family.ID, gin.H{"name": name}, c.ClientIP())
	ok(c, family)
}

func (h *Handler) getPIN(c *gin.Context) {
	settings, err := h.st.FamilySettings(h.familyFromCtx(c))
	if err != nil {
		fail(c, err)
		return
	}
	locked := pinLockedFor(settings)
	ok(c, gin.H{
		"enabled":            settings.PINHash != "",
		"length":             6,
		"locked":             locked > 0,
		"retry_after":        int(locked.Seconds()),
		"remaining_attempts": pinRemainingAttempts(settings),
	})
}

type pinReq struct {
	PIN    string `json:"pin"`
	OldPIN string `json:"old_pin"`
}

func validPIN(pin string) bool {
	if len(pin) != 6 {
		return false
	}
	for _, r := range pin {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// checkPIN 校验当前 PIN。兼容老库的单轮摘要，命中后由调用方改写成新 verifier。
func checkPIN(familyID, pin, stored string) bool {
	if stored == "" {
		return true
	}
	if verifyPINVerifier(pin, stored) {
		return true
	}
	legacy := legacyPINHash(familyID, pin)
	return subtle.ConstantTimeCompare([]byte(legacy), []byte(stored)) == 1
}

type pinCheck int

const (
	pinOK pinCheck = iota
	pinWrong
	pinLocked
)

// checkPINAttempt 校验当前 PIN 并维护失败计数。
// 返回剩余可试次数与锁定剩余时长，由调用方决定是回 200、403 还是 429。
func (h *Handler) checkPINAttempt(c *gin.Context, familyID string, settings *store.FamilySettings, pin string) (pinCheck, int, time.Duration) {
	if locked := pinLockedFor(settings); locked > 0 {
		return pinLocked, 0, locked
	}
	if settings.PINHash == "" || checkPIN(familyID, pin, settings.PINHash) {
		if settings.PINFailCount > 0 || settings.PINLockedUntil != "" {
			_ = h.st.ResetPINFailures(familyID)
		}
		return pinOK, maxPINAttempts, 0
	}
	failures := settings.PINFailCount + 1
	if failures >= maxPINAttempts {
		lockUntil := store.TS(store.Now().Add(pinLockPeriod))
		_ = h.st.RecordPINFailure(familyID, 0, lockUntil)
		h.audit("parent", h.userFromCtx(c), "family.pin.locked", familyID, nil, c.ClientIP())
		return pinLocked, 0, pinLockPeriod
	}
	_ = h.st.RecordPINFailure(familyID, failures, "")
	return pinWrong, maxPINAttempts - failures, 0
}

func lockMessage(d time.Duration) string {
	minutes := int(d.Minutes())
	if minutes < 1 {
		minutes = 1
	}
	return fmt.Sprintf("PIN 已锁定，请 %d 分钟后再试", minutes)
}

func (h *Handler) setPIN(c *gin.Context) {
	var req pinReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, badRequest("invalid json body"))
		return
	}
	pin := strings.TrimSpace(req.PIN)
	if pin != "" && !validPIN(pin) {
		fail(c, badRequest("PIN 必须为 6 位数字"))
		return
	}
	familyID := h.familyFromCtx(c)
	settings, err := h.st.FamilySettings(familyID)
	if err != nil {
		fail(c, err)
		return
	}
	// 已设置 PIN 时，改或删都必须先验旧 PIN：孩子拿到家长手机也改不掉。
	if settings.PINHash != "" {
		switch result, remaining, locked := h.checkPINAttempt(c, familyID, settings, strings.TrimSpace(req.OldPIN)); result {
		case pinLocked:
			fail(c, tooMany(lockMessage(locked)))
			return
		case pinWrong:
			fail(c, forbidden(fmt.Sprintf("原 PIN 不正确，还可尝试 %d 次", remaining)))
			return
		}
	}
	verifier := ""
	if pin != "" {
		verifier, err = makePINVerifier(pin)
		if err != nil {
			fail(c, err)
			return
		}
	}
	if err := h.st.SetPIN(familyID, verifier); err != nil {
		fail(c, err)
		return
	}
	// 手机与电视共用一套 PIN：改完立即同步到家庭下所有设备。
	if err := h.st.SetFamilyDevicePINVerifier(familyID, verifier); err != nil {
		fail(c, err)
		return
	}
	h.audit("parent", h.userFromCtx(c), "family.pin.update", familyID, nil, c.ClientIP())
	ok(c, gin.H{"enabled": verifier != ""})
}

func (h *Handler) verifyPIN(c *gin.Context) {
	var req pinReq
	_ = c.ShouldBindJSON(&req)
	familyID := h.familyFromCtx(c)
	settings, err := h.st.FamilySettings(familyID)
	if err != nil {
		fail(c, err)
		return
	}
	if settings.PINHash == "" {
		ok(c, gin.H{"valid": true, "skipped": true, "remaining_attempts": maxPINAttempts})
		return
	}
	switch result, remaining, locked := h.checkPINAttempt(c, familyID, settings, strings.TrimSpace(req.PIN)); result {
	case pinLocked:
		fail(c, tooMany(lockMessage(locked)))
	case pinWrong:
		ok(c, gin.H{"valid": false, "skipped": false, "remaining_attempts": remaining})
	default:
		ok(c, gin.H{"valid": true, "skipped": false, "remaining_attempts": maxPINAttempts})
	}
}

var subscriptionPlans = []gin.H{
	{"key": "monthly", "name": "月付", "price": "¥9.9 / 月"},
	{"key": "yearly", "name": "年付", "price": "¥99 / 年", "note": "约 ¥8.25 / 月"},
}

func (h *Handler) getSubscription(c *gin.Context) {
	settings, err := h.st.FamilySettings(h.familyFromCtx(c))
	if err != nil {
		fail(c, err)
		return
	}
	paid := settings.Plan != "free" && settings.Plan != ""
	ok(c, gin.H{
		"plan": settings.Plan,
		"features": gin.H{
			"custom_questions": paid,
			"wrong_book":       paid,
			"full_report":      paid,
			"remote_capture":   paid,
		},
		"plans": subscriptionPlans,
	})
}

type subscriptionReq struct {
	Plan string `json:"plan"`
}

// putSubscription 不允许家长自助改档：套餐只能由微信支付回调或运营后台写入，
// 否则任意登录用户都能把自己提成付费用户（§19）。
func (h *Handler) putSubscription(c *gin.Context) {
	fail(c, forbidden("套餐变更需通过微信支付或运营后台完成，暂不开放自助改档"))
}

// adminSetPlan 供运营后台在支付/试用开通后写入套餐，家长端无此能力。
func (h *Handler) adminSetPlan(c *gin.Context) {
	var req subscriptionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, badRequest("invalid json body"))
		return
	}
	if req.Plan != "free" && req.Plan != "monthly" && req.Plan != "yearly" {
		fail(c, badRequest("plan must be free/monthly/yearly"))
		return
	}
	familyID := strings.TrimSpace(c.Param("id"))
	if familyID == "" {
		fail(c, badRequest("family id required"))
		return
	}
	if err := h.st.SetPlan(familyID, req.Plan); err != nil {
		fail(c, err)
		return
	}
	h.audit("admin", h.userFromCtx(c), "family.subscription", familyID, gin.H{"plan": req.Plan}, c.ClientIP())
	ok(c, gin.H{"family_id": familyID, "plan": req.Plan})
}

// ---------------------------------------------------------------------------
// 孩子档案
// ---------------------------------------------------------------------------

type childReq struct {
	Name   string `json:"name"`
	Grade  int    `json:"grade"`
	Avatar string `json:"avatar"`
}

func (r childReq) validate() (string, int, string, error) {
	name := strings.TrimSpace(r.Name)
	if n := utf8.RuneCountInString(name); n == 0 || n > 20 {
		return "", 0, "", badRequest("孩子昵称需为 1-20 个字符")
	}
	if r.Grade < 0 || r.Grade > 7 {
		return "", 0, "", badRequest("grade must be 0-7")
	}
	avatar := strings.TrimSpace(r.Avatar)
	if utf8.RuneCountInString(avatar) > 8 {
		return "", 0, "", badRequest("avatar too long")
	}
	return name, r.Grade, avatar, nil
}

func (h *Handler) listChildren(c *gin.Context) {
	items, err := h.st.ListChildren(h.familyFromCtx(c))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"items": items, "total": len(items)})
}

func (h *Handler) createChild(c *gin.Context) {
	children, err := h.st.ListChildren(h.familyFromCtx(c))
	if err != nil {
		fail(c, err)
		return
	}
	if !h.requireQuota(c, "multi_child", len(children), 1, 3) {
		return
	}
	var req childReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, badRequest("invalid json body"))
		return
	}
	name, grade, avatar, err := req.validate()
	if err != nil {
		fail(c, err)
		return
	}
	child, err := h.st.CreateChild(h.familyFromCtx(c), name, grade, avatar)
	if err != nil {
		fail(c, err)
		return
	}
	h.audit("parent", h.userFromCtx(c), "child.create", child.ID, gin.H{"name": name, "grade": grade}, c.ClientIP())
	h.publishFamilyEvent(c, "children.updated", gin.H{"child_id": child.ID})
	ok(c, child)
}

func (h *Handler) updateChild(c *gin.Context) {
	var req childReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, badRequest("invalid json body"))
		return
	}
	name, grade, avatar, err := req.validate()
	if err != nil {
		fail(c, err)
		return
	}
	child, err := h.st.UpdateChild(h.familyFromCtx(c), c.Param("id"), name, grade, avatar)
	if err != nil {
		notFoundOrInternal(c, err)
		return
	}
	h.audit("parent", h.userFromCtx(c), "child.update", child.ID, gin.H{"name": name, "grade": grade}, c.ClientIP())
	h.publishFamilyEvent(c, "children.updated", gin.H{"child_id": child.ID})
	ok(c, child)
}

func (h *Handler) deleteChild(c *gin.Context) {
	if err := h.st.DeleteChild(h.familyFromCtx(c), c.Param("id")); err != nil {
		notFoundOrInternal(c, err)
		return
	}
	h.audit("parent", h.userFromCtx(c), "child.delete", c.Param("id"), nil, c.ClientIP())
	h.publishFamilyEvent(c, "children.updated", gin.H{"child_id": c.Param("id")})
	ok(c, gin.H{"id": c.Param("id")})
}

// ---------------------------------------------------------------------------
// 题库
// ---------------------------------------------------------------------------

type parentQuestionReq struct {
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

func (r parentQuestionReq) validate() (store.QuestionInput, error) {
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
		return in, badRequest("subject must be math/pinyin/english/poetry")
	}
	if in.Grade < 0 || in.Grade > 7 {
		return in, badRequest("grade must be 0-7")
	}
	if in.Type == "" {
		in.Type = "choice"
	}
	if in.Type != "choice" && in.Type != "judge" {
		return in, badRequest("type must be choice/judge")
	}
	if n := utf8.RuneCountInString(in.Stem); n == 0 || n > 200 {
		return in, badRequest("stem must be 1-200 characters")
	}
	if len(r.Options) < 2 || len(r.Options) > 6 {
		return in, badRequest("options must be 2-6 items")
	}
	options := make([]string, 0, len(r.Options))
	for _, opt := range r.Options {
		opt = strings.TrimSpace(opt)
		if n := utf8.RuneCountInString(opt); n == 0 || n > 80 {
			return in, badRequest("each option must be 1-80 characters")
		}
		options = append(options, opt)
	}
	in.Options = options
	if in.CorrectIndex < 0 || in.CorrectIndex >= len(options) {
		return in, badRequest("correct_index out of range")
	}
	if utf8.RuneCountInString(in.Explanation) > 500 {
		return in, badRequest("explanation must be at most 500 characters")
	}
	if in.Difficulty != "" && in.Difficulty != "easy" && in.Difficulty != "normal" && in.Difficulty != "hard" {
		return in, badRequest("difficulty must be easy/normal/hard")
	}
	if in.Status == "" {
		in.Status = "active"
	}
	if in.Status != "active" && in.Status != "disabled" && in.Status != "inactive" {
		return in, badRequest("status must be active/disabled")
	}
	return in, nil
}

func (h *Handler) listParentQuestions(c *gin.Context) {
	grade, _ := strconv.Atoi(c.Query("grade"))
	page, _ := strconv.Atoi(c.Query("page"))
	pageSize, _ := strconv.Atoi(c.Query("page_size"))
	if pageSize <= 0 {
		pageSize = 50
	}
	if pageSize > 200 {
		pageSize = 200
	}
	if page <= 0 {
		page = 1
	}
	filter := store.ParentQuestionFilter{
		FamilyID: h.familyFromCtx(c),
		Source:   c.Query("source"),
		Subject:  c.Query("subject"),
		Grade:    grade,
		Keyword:  c.Query("keyword"),
		Page:     page,
		PageSize: pageSize,
	}
	total, err := h.st.CountParentQuestions(filter)
	if err != nil {
		fail(c, err)
		return
	}
	items, err := h.st.ListParentQuestions(filter)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{
		"items":     items,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
		"has_more":  page*pageSize < total,
	})
}

// getParentQuestion 按 ID 取单题，编辑页与详情页不再依赖列表遍历。
func (h *Handler) getParentQuestion(c *gin.Context) {
	q, err := h.st.ParentQuestion(h.familyFromCtx(c), c.Param("id"))
	if err != nil {
		notFoundOrInternal(c, err)
		return
	}
	ok(c, q)
}

// listCustomQuestions 是 /v1/custom-questions 的语义别名，等价于 /v1/questions?source=custom。
func (h *Handler) listCustomQuestions(c *gin.Context) {
	query := c.Request.URL.Query()
	query.Set("source", "custom")
	c.Request.URL.RawQuery = query.Encode()
	h.listParentQuestions(c)
}

func (h *Handler) createCustomQuestion(c *gin.Context) {
	if !h.requireFeature(c, "custom_questions") {
		return
	}
	var req parentQuestionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, badRequest("invalid json body"))
		return
	}
	in, err := req.validate()
	if err != nil {
		fail(c, err)
		return
	}
	q, err := h.st.CreateCustomQuestion(h.familyFromCtx(c), in)
	if err != nil {
		fail(c, err)
		return
	}
	h.audit("parent", h.userFromCtx(c), "question.create", q.ID, gin.H{"stem": q.Stem}, c.ClientIP())
	h.publishFamilyEvent(c, "questions.updated", gin.H{"question_id": q.ID})
	ok(c, q)
}

func (h *Handler) updateCustomQuestion(c *gin.Context) {
	if !h.requireFeature(c, "custom_questions") {
		return
	}
	var req parentQuestionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, badRequest("invalid json body"))
		return
	}
	in, err := req.validate()
	if err != nil {
		fail(c, err)
		return
	}
	q, err := h.st.UpdateCustomQuestion(h.familyFromCtx(c), c.Param("id"), in)
	if err != nil {
		notFoundOrInternal(c, err)
		return
	}
	h.audit("parent", h.userFromCtx(c), "question.update", q.ID, gin.H{"stem": q.Stem}, c.ClientIP())
	h.publishFamilyEvent(c, "questions.updated", gin.H{"question_id": q.ID})
	ok(c, q)
}

func (h *Handler) deleteCustomQuestion(c *gin.Context) {
	if err := h.st.DeleteCustomQuestion(h.familyFromCtx(c), c.Param("id")); err != nil {
		notFoundOrInternal(c, err)
		return
	}
	h.audit("parent", h.userFromCtx(c), "question.delete", c.Param("id"), nil, c.ClientIP())
	h.publishFamilyEvent(c, "questions.updated", gin.H{"question_id": c.Param("id")})
	ok(c, gin.H{"id": c.Param("id")})
}

func (h *Handler) toggleCustomQuestion(c *gin.Context) {
	if !h.requireFeature(c, "custom_questions") {
		return
	}
	q, err := h.st.ToggleCustomQuestion(h.familyFromCtx(c), c.Param("id"))
	if err != nil {
		notFoundOrInternal(c, err)
		return
	}
	h.audit("parent", h.userFromCtx(c), "question.toggle", q.ID, gin.H{"status": q.Status}, c.ClientIP())
	h.publishFamilyEvent(c, "questions.updated", gin.H{"question_id": q.ID})
	ok(c, q)
}

// ---------------------------------------------------------------------------
// 错题本
// ---------------------------------------------------------------------------

func (h *Handler) listWrongQuestions(c *gin.Context) {
	items, err := h.st.ListWrongQuestions(
		h.familyFromCtx(c),
		c.Query("child_id"),
		c.Query("subject"),
		c.Query("include_archived") == "true",
	)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"items": items, "total": len(items)})
}

type wrongActionReq struct {
	Action string `json:"action"`
}

func (h *Handler) updateWrongQuestion(c *gin.Context) {
	if !h.requireFeature(c, "wrong_book") {
		return
	}
	var req wrongActionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, badRequest("invalid json body"))
		return
	}
	switch req.Action {
	case "pin", "mastered", "archive", "restore":
	default:
		fail(c, badRequest("unsupported action"))
		return
	}
	item, err := h.st.UpdateWrongQuestion(h.familyFromCtx(c), c.Param("id"), req.Action)
	if err != nil {
		notFoundOrInternal(c, err)
		return
	}
	h.audit("parent", h.userFromCtx(c), "wrong_question."+req.Action, item.ID, nil, c.ClientIP())
	h.publishFamilyEvent(c, "wrong_questions.updated", gin.H{"id": item.ID})
	ok(c, item)
}

// ---------------------------------------------------------------------------
// 报表 / 指令历史
// ---------------------------------------------------------------------------

func (h *Handler) todayReport(c *gin.Context) {
	report, err := h.st.TodayReport(h.familyFromCtx(c), c.Query("child_id"))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, report)
}

func (h *Handler) recentAttempts(c *gin.Context) {
	if !h.requireFeature(c, "full_report") {
		return
	}
	limit, _ := strconv.Atoi(c.Query("limit"))
	items, err := h.st.RecentAttempts(h.familyFromCtx(c), c.Query("child_id"), limit)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"items": items, "total": len(items)})
}

func (h *Handler) listCommands(c *gin.Context) {
	device, err := h.deviceForFamily(c, c.Param("id"))
	if err != nil {
		fail(c, err)
		return
	}
	limit, _ := strconv.Atoi(c.Query("limit"))
	items, err := h.st.ListCommandsByDevice(device.ID, limit)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"items": items, "total": len(items)})
}

// ---------------------------------------------------------------------------
// 账号注销（方案 §07 APP-15）
// ---------------------------------------------------------------------------

// deleteAccount 注销账号：要求二次确认文案 + 现有 PIN，
// 解绑全部电视并删除该家庭的所有数据后返回；客户端随即清本地会话。
func (h *Handler) deleteAccount(c *gin.Context) {
	var req struct {
		Confirm string `json:"confirm"`
		PIN     string `json:"pin"`
	}
	_ = c.ShouldBindJSON(&req)
	if strings.TrimSpace(req.Confirm) != "注销" {
		fail(c, badRequest("请输入「注销」以确认"))
		return
	}
	familyID := h.familyFromCtx(c)
	settings, err := h.st.FamilySettings(familyID)
	if err != nil {
		fail(c, err)
		return
	}
	if settings.PINHash != "" {
		switch result, _, locked := h.checkPINAttempt(c, familyID, settings, strings.TrimSpace(req.PIN)); result {
		case pinLocked:
			fail(c, tooMany(lockMessage(locked)))
			return
		case pinWrong:
			fail(c, forbidden("家长 PIN 不正确"))
			return
		}
	}
	devices, _ := h.st.DevicesByFamily(familyID)
	if err := h.st.DeleteAccount(h.userFromCtx(c)); err != nil {
		fail(c, err)
		return
	}
	for i := range devices {
		h.hub.Send(devices[i].ID, realtime.Message{Type: "device.revoked", ServerTime: store.TS(store.Now())})
		h.hub.DisconnectDevice(devices[i].ID)
	}
	h.audit("parent", h.userFromCtx(c), "account.delete", familyID, nil, c.ClientIP())
	ok(c, gin.H{"status": "deleted"})
}
