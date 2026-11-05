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
	if !h.pairingLimiter.allow(req.ClientID) {
		fail(c, tooMany("pairing token requested too frequently"))
		return
	}

	if device, err := h.st.DeviceByClientID(req.ClientID); err == nil && device.Status == "bound" {
		fail(c, conflict("device already bound"))
		return
	} else if err != nil && err != sql.ErrNoRows {
		fail(c, err)
		return
	}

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
	var req pairDeviceReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, badRequest("invalid json body"))
		return
	}
	if req.PairingToken == "" && req.PairingCode == "" {
		fail(c, badRequest("pairing_token or pairing_code required"))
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

	device, err := h.st.Device(pairing.DeviceID)
	if err != nil {
		fail(c, notFound("device not found"))
		return
	}
	if device.Status == "bound" {
		fail(c, conflict("device already bound"))
		return
	}

	familyID := h.familyFromCtx(c)
	children, err := h.st.ListChildren(familyID)
	if err != nil {
		fail(c, err)
		return
	}
	if len(children) == 0 {
		fail(c, conflict("family has no child profile"))
		return
	}
	childID := req.ChildID
	if childID == "" {
		childID = children[0].ID
	}
	child, err := h.st.Child(familyID, childID)
	if err != nil {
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
		"config":         h.configView(cfg),
		"config_version": cfg.Version,
	})
}

type pairingStatusReq struct {
	ClientID     string `json:"client_id"`
	PairingToken string `json:"pairing_token"`
}

// pairingStatus 让未登录的 TV 轮询绑定结果，并一次性领取设备令牌。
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
	if req.ClientID != "" && device.ClientID != req.ClientID {
		fail(c, forbidden("client_id does not match pairing session"))
		return
	}

	resp := gin.H{"status": "pending", "expires_at": pairing.ExpiresAt}
	if pairing.BoundAt != nil || pairing.UsedAt != nil {
		resp["status"] = "bound"
		resp["device_id"] = device.ID
		if token, err := h.st.ConsumeIssuedToken(pairing.ID); err == nil {
			resp["device_token"] = token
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

// configView 给设备/家长返回配置时附加权益占位（§19 订阅），避免后续改协议。
func (h *Handler) configView(cfg *store.Config) gin.H {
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
		"offline_rules":       cfg.OfflineRules,
		"penalty":             cfg.Penalty,
		"version":             cfg.Version,
		"updated_at":          cfg.UpdatedAt,
		"entitlements": gin.H{
			"plan": "free",
			"features": gin.H{
				"remote_capture":   false,
				"full_report":      true,
				"custom_questions": false,
			},
		},
	}
}
