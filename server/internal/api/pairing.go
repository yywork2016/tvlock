package api

import (
	"database/sql"
	"strings"

	"github.com/gin-gonic/gin"

	"kidslock/server/internal/store"
)

type pairingTokensReq struct {
	ClientID       string `json:"client_id"`
	Model          string `json:"model"`
	Brand          string `json:"brand"`
	AndroidVersion string `json:"android_version"`
	SDKInt         *int   `json:"sdk_int"`
	AppVersion     string `json:"app_version"`
	Capabilities   any    `json:"capabilities"`
}

// pairingTokens 对应 TV 端首次启动展示二维码：生成短时配对令牌与 6 位码。
func (h *Handler) pairingTokens(c *gin.Context) {
	var req pairingTokensReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, badRequest("invalid json body"))
		return
	}
	req.ClientID = strings.TrimSpace(req.ClientID)
	if len(req.ClientID) < 6 || len(req.ClientID) > 128 {
		fail(c, badRequest("client_id must be 6-128 chars"))
		return
	}
	// 限流键必须用 IP：client_id 是请求体里自报的，换一个就得到新的计数窗口，
	// 等于没有限流（会被人刷爆 pairing_codes 表）。
	if !h.pairingLimiter.allow(c.ClientIP()) {
		fail(c, tooMany("pairing token requested too frequently"))
		return
	}

	// 已绑定设备也允许重新申请票据：device_token 丢失时 TV 可以自愈。
	// 是否换发令牌由 pairDevice 校验家庭归属，避免被别的家庭抢绑。
	caps := ""
	if req.Capabilities != nil {
		caps = mustJSON(req.Capabilities)
	}
	device, err := h.st.UpsertDevice(req.ClientID, store.DeviceMeta{
		Model:            req.Model,
		Brand:            req.Brand,
		AndroidVersion:   req.AndroidVersion,
		SDKInt:           req.SDKInt,
		AppVersion:       req.AppVersion,
		CapabilitiesJSON: caps,
	})
	if err != nil {
		fail(c, err)
		return
	}

	token, err := randomToken(32)
	if err != nil {
		fail(c, err)
		return
	}
	code, err := pairingCode()
	if err != nil {
		fail(c, err)
		return
	}
	expiresAt := store.TS(store.Now().Add(h.cfg.PairingTTL))
	pairing, err := h.st.CreatePairing(device.ID, hashToken(token), code, expiresAt)
	if err != nil {
		fail(c, err)
		return
	}

	ok(c, gin.H{
		"device_id":     device.ID,
		"pairing_token": token,
		"pairing_code":  code,
		"qr_payload":    mustJSON(gin.H{"v": 1, "type": "kidslock.pairing", "token": token, "code": code}),
		"expires_at":    pairing.ExpiresAt,
		"expires_in":    int(h.cfg.PairingTTL.Seconds()),
	})
}

type pairDeviceReq struct {
	PairingToken string `json:"pairing_token"`
	PairingCode  string `json:"pairing_code"`
	ChildID      string `json:"child_id"`
	DeviceName   string `json:"device_name"`
}

// pairDevice 由家长端发起：绑定设备到家庭、下发长期设备令牌（由 TV 通过 pairing-status 领取）。
func (h *Handler) pairDevice(c *gin.Context) {
	// 6 位码空间只有 90 万，必须限速，否则可被穷举抢绑他人设备。
	if !h.pairLimiter.allow(c.ClientIP()) {
		fail(c, tooMany("pairing attempts too frequent, please retry later"))
		return
	}
	var req pairDeviceReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, badRequest("invalid json body"))
		return
	}
	if req.PairingToken == "" && req.PairingCode == "" {
		fail(c, badRequest("pairing_token or pairing_code required"))
		return
	}
	// 免费版只允许 1 台电视，Pro 允许 2 台；在真正消费配对码之前拦截。
	devices, devicesErr := h.st.DevicesByFamily(h.familyFromCtx(c))
	if devicesErr != nil {
		fail(c, devicesErr)
		return
	}
	if !h.requireQuota(c, "multi_device", len(devices), 1, 2) {
		return
	}

	var pairing *store.Pairing
	var err error
	if req.PairingToken != "" {
		pairing, err = h.st.PairingByTokenHash(hashToken(req.PairingToken))
	} else {
		pairing, err = h.st.ActivePairingByCode(strings.TrimSpace(req.PairingCode))
	}
	if err != nil {
		fail(c, notFound("pairing code not found or expired"))
		return
	}
	if pairing.UsedAt != nil {
		fail(c, conflict("pairing code already used"))
		return
	}
	if pairing.ExpiresAt <= store.TS(store.Now()) {
		fail(c, expiredErr("pairing code expired"))
		return
	}
	if pairing.Attempts >= maxPairingAttempts {
		fail(c, tooMany("too many failed attempts for this pairing code"))
		return
	}

	device, err := h.st.Device(pairing.DeviceID)
	if err != nil {
		fail(c, notFound("device not found"))
		return
	}

	familyID := h.familyFromCtx(c)
	// 同一家庭重新扫码 = 自愈换发令牌；别的家庭扫码 = 抢绑，直接拒绝。
	if device.Status == "bound" && device.FamilyID != nil && *device.FamilyID != familyID {
		fail(c, conflict("device already bound to another family; unbind it first"))
		return
	}
	children, err := h.st.ListChildren(familyID)
	if err != nil {
		fail(c, err)
		return
	}
	if len(children) == 0 {
		h.st.BumpPairingAttempts(pairing.ID)
		fail(c, conflict("family has no child profile"))
		return
	}
	childID := req.ChildID
	if childID == "" {
		childID = children[0].ID
	}
	child, err := h.st.Child(familyID, childID)
	if err != nil {
		h.st.BumpPairingAttempts(pairing.ID)
		fail(c, notFound("child not found in this family"))
		return
	}

	deviceToken, err := randomToken(32)
	if err != nil {
		fail(c, err)
		return
	}
	if err := h.st.BindDevice(device.ID, familyID, child.ID, hashToken(deviceToken), req.DeviceName); err != nil {
		fail(c, err)
		return
	}
	// 配对完成后立刻把家长 PIN 同步到这台电视，避免「手机上设了 PIN 电视上无效」。
	if verifier, err := h.st.FamilyPINVerifier(familyID); err == nil && verifier != "" {
		_ = h.st.SetDevicePINVerifier(device.ID, verifier)
	}
	if err := h.st.MarkPairingBound(pairing.ID, deviceToken); err != nil {
		fail(c, err)
		return
	}
	h.audit("parent", h.userFromCtx(c), "device.pair", device.ID, gin.H{"child_id": child.ID}, c.ClientIP())
	h.publishFamilyEvent(c, "devices.updated", gin.H{"device_id": device.ID, "status": "bound"})

	cfg, err := h.st.Config(device.ID)
	if err != nil {
		fail(c, err)
		return
	}
	bound, _ := h.st.Device(device.ID)
	ok(c, gin.H{
		"device":         bound,
		"child":          child,
		"config":         h.configView(cfg, h.planForFamily(familyID)),
		"config_version": cfg.Version,
	})
}

const maxPairingAttempts = 5

type pairingStatusReq struct {
	ClientID     string `json:"client_id"`
	PairingToken string `json:"pairing_token"`
}

// pairingStatus 让未登录的 TV 轮询绑定结果，并一次性领取设备令牌。
// client_id 必填：二维码里的 pairing_token 不足以领取长期令牌，防止第三方抢领。
func (h *Handler) pairingStatus(c *gin.Context) {
	var req pairingStatusReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, badRequest("invalid json body"))
		return
	}
	if req.PairingToken == "" {
		fail(c, badRequest("pairing_token required"))
		return
	}
	if strings.TrimSpace(req.ClientID) == "" {
		fail(c, badRequest("client_id required"))
		return
	}

	pairing, err := h.st.PairingByTokenHash(hashToken(req.PairingToken))
	if err != nil {
		fail(c, notFound("pairing session not found"))
		return
	}
	device, err := h.st.Device(pairing.DeviceID)
	if err != nil {
		fail(c, notFound("device not found"))
		return
	}
	if device.ClientID != req.ClientID {
		fail(c, forbidden("client_id does not match pairing session"))
		return
	}

	resp := gin.H{"status": "pending", "expires_at": pairing.ExpiresAt}
	if pairing.BoundAt != nil || pairing.UsedAt != nil {
		resp["status"] = "bound"
		resp["device_id"] = device.ID
		// 过期票据不再补发长期令牌，避免明文 token 长期留在库里被领取。
		if pairing.ExpiresAt > store.TS(store.Now()) {
			if token, err := h.st.ConsumeIssuedToken(pairing.ID); err == nil {
				resp["device_token"] = token
			}
		}
		if cfg, err := h.st.Config(device.ID); err == nil {
			resp["config_version"] = cfg.Version
		}
		ok(c, resp)
		return
	}
	if pairing.ExpiresAt <= store.TS(store.Now()) {
		resp["status"] = "expired"
	}
	ok(c, resp)
}

// configView 给设备/家长返回配置；plan 由调用方按家庭真实档位传入。
func (h *Handler) configView(cfg *store.Config, plan ...string) gin.H {
	p := "free"
	if len(plan) > 0 && plan[0] != "" {
		p = plan[0]
	}
	paid := p == "monthly" || p == "yearly"
	return gin.H{
		"unlock_minutes":      cfg.UnlockMinutes,
		"daily_limit_minutes": cfg.DailyLimitMinutes,
		"subjects":            cfg.Subjects,
		"show_timer":          cfg.ShowTimer,
		"show_explanation":    cfg.ShowExplanation,
		"wrong_review":        cfg.WrongReview,
		"cooldown":            cfg.Cooldown,
		"required_correct":    cfg.RequiredCorrect,
		"wrong_reduction":     cfg.WrongReduction,
		"mastery_threshold":   cfg.MasteryThreshold,
		"difficulty":          cfg.Difficulty,
		"offline_rules":       cfg.OfflineRules,
		"penalty":             cfg.Penalty,
		"question_group_id":   cfg.QuestionGroupID,
		"group_size":          cfg.GroupSize,
		"pass_ratio":          cfg.PassRatio,
		"study_plan":          cfg.StudyPlan,
		"schedule_enabled":    cfg.ScheduleEnabled,
		"schedule_start":      cfg.ScheduleStart,
		"schedule_end":        cfg.ScheduleEnd,
		"version":             cfg.Version,
		"updated_at":          cfg.UpdatedAt,
		"entitlements": gin.H{
			"plan": p,
			"features": gin.H{
				"remote_capture":   paid,
				"full_report":      paid,
				"custom_questions": paid,
			},
		},
	}
}

func (h *Handler) planForDevice(deviceID string) string {
	var plan sql.NullString
	err := h.st.DB.QueryRow(`SELECT fs.plan FROM devices d
		LEFT JOIN family_settings fs ON fs.family_id = d.family_id WHERE d.id = ?`, deviceID).Scan(&plan)
	if err != nil || !plan.Valid || plan.String == "" {
		return "free"
	}
	return plan.String
}

// planForFamily 返回「当前仍然有效」的套餐。
// 必须带上到期时间判断：只读 plan 字段会让过期用户永久保留 Pro 功能，
// 而到期不需要任何定时任务，读的时候按 now 比一次就够了。
func (h *Handler) planForFamily(familyID string) string {
	active, st, _ := h.st.ActiveSubscription(familyID, store.Now())
	if !active || st == nil {
		return "free"
	}
	if st.Plan == "" {
		return "free"
	}
	return st.Plan
}
