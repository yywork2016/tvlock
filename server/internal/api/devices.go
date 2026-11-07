package api

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"

	"kidslock/server/internal/realtime"
	"kidslock/server/internal/store"
)

func (h *Handler) deviceForFamily(c *gin.Context, id string) (*store.Device, error) {
	device, err := h.st.Device(id)
	if err != nil {
		return nil, notFound("device not found")
	}
	if device.FamilyID == nil || *device.FamilyID != h.familyFromCtx(c) {
		return nil, forbidden("device does not belong to this family")
	}
	return device, nil
}

func (h *Handler) listDevices(c *gin.Context) {
	devices, err := h.st.DevicesByFamily(h.familyFromCtx(c))
	if err != nil {
		fail(c, err)
		return
	}
	plan := h.planForFamily(h.familyFromCtx(c))
	items := make([]gin.H, 0, len(devices))
	for i := range devices {
		d := &devices[i]
		item := gin.H{"device": d, "online": h.hub.Online(d.ID)}
		if st, err := h.st.State(d.ID); err == nil && st != nil {
			item["state"] = st
		}
		// 首页卡片要用 unlock_minutes 计算倒计时进度，列表也带上配置与版本。
		if cfg, err := h.st.Config(d.ID); err == nil {
			item["config"] = h.configView(cfg, plan)
			item["config_version"] = cfg.Version
		}
		items = append(items, item)
	}
	ok(c, gin.H{"items": items})
}

func (h *Handler) getDevice(c *gin.Context) {
	device, err := h.deviceForFamily(c, c.Param("id"))
	if err != nil {
		fail(c, err)
		return
	}
	cfg, err := h.st.Config(device.ID)
	if err != nil {
		fail(c, err)
		return
	}
	resp := gin.H{
		"device":         device,
		"online":         h.hub.Online(device.ID),
		"config":         h.configView(cfg, h.planForFamily(h.familyFromCtx(c))),
		"config_version": cfg.Version,
	}
	if st, err := h.st.State(device.ID); err == nil && st != nil {
		resp["state"] = st
		if st.ChildID != nil {
			if usage, err := h.st.UsageToday(*st.ChildID); err == nil {
				resp["today_usage"] = usage
			}
		}
	}
	children, err := h.st.ListChildren(h.familyFromCtx(c))
	if err == nil {
		resp["children"] = children
	}
	ok(c, resp)
}

func (h *Handler) deleteDevice(c *gin.Context) {
	device, err := h.deviceForFamily(c, c.Param("id"))
	if err != nil {
		fail(c, err)
		return
	}
	if err := h.st.UnbindDevice(device.ID); err != nil {
		fail(c, err)
		return
	}
	h.hub.Send(device.ID, realtime.Message{Type: "device.revoked", ServerTime: store.TS(store.Now())})
	// 立即断开该设备已建立的 WS，避免旧令牌连接继续上报/接收指令。
	h.hub.DisconnectDevice(device.ID)
	h.audit("parent", h.userFromCtx(c), "device.unbind", device.ID, nil, c.ClientIP())
	h.publishFamilyEvent(c, "devices.updated", gin.H{"device_id": device.ID, "status": "unbound"})
	ok(c, gin.H{"device_id": device.ID, "status": "unbound"})
}

func (h *Handler) getDeviceConfig(c *gin.Context) {
	device, err := h.st.Device(c.Param("id"))
	if err != nil {
		fail(c, notFound("device not found"))
		return
	}
	if deviceFromCtx, err := h.deviceFromCtx(c); err == nil && deviceFromCtx != nil {
		if deviceFromCtx.ID != device.ID {
			fail(c, forbidden("device token does not match device"))
			return
		}
	} else if device.FamilyID == nil || *device.FamilyID != h.familyFromCtx(c) {
		fail(c, forbidden("device does not belong to this family"))
		return
	}
	cfg, err := h.st.Config(device.ID)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, h.configView(cfg, h.planForDevice(device.ID)))
}

func (h *Handler) deviceConfig(c *gin.Context) {
	device, err := h.deviceFromCtx(c)
	if err != nil {
		fail(c, unauthorized("device not found"))
		return
	}
	cfg, err := h.st.Config(device.ID)
	if err != nil {
		fail(c, err)
		return
	}
	view := h.configView(cfg, h.planForDevice(device.ID))
	h.attachChildren(view, device)
	// 电视端离线校验家长 PIN 需要 verifier（加盐 PBKDF2，不是明文）。
	if device.FamilyID != nil {
		if verifier, err := h.st.FamilyPINVerifier(*device.FamilyID); err == nil && verifier != "" {
			view["pin_verifier"] = verifier
		}
	}
	ok(c, view)
}

// attachChildren 把真实孩子档案下发给电视端。
// 多孩子场景下取题、状态上报、切换指令都必须用真实 child_id，
// 电视端不能再依赖本地硬编码的演示名单。
func (h *Handler) attachChildren(view gin.H, device *store.Device) {
	if device.FamilyID == nil {
		return
	}
	children, err := h.st.ListChildren(*device.FamilyID)
	if err != nil {
		return
	}
	items := make([]gin.H, 0, len(children))
	for _, ch := range children {
		items = append(items, gin.H{"id": ch.ID, "name": ch.Name, "grade": ch.Grade})
	}
	view["children"] = items
	defaultChild := ""
	if device.DefaultChildID != nil {
		defaultChild = *device.DefaultChildID
	}
	if defaultChild == "" && len(children) > 0 {
		defaultChild = children[0].ID
	}
	view["default_child_id"] = defaultChild
}

type configPatch struct {
	UnlockMinutes     *int                `json:"unlock_minutes"`
	DailyLimitMinutes *int                `json:"daily_limit_minutes"`
	Subjects          *[]string           `json:"subjects"`
	ShowTimer         *string             `json:"show_timer"`
	Difficulty        *string             `json:"difficulty"`
	ExpectedVersion   *int                `json:"expected_version"`
	ShowExplanation   *bool               `json:"show_explanation"`
	WrongReview       *bool               `json:"wrong_review"`
	Cooldown          *bool               `json:"cooldown"`
	RequiredCorrect   *int                `json:"required_correct"`
	WrongReduction    *bool               `json:"wrong_reduction"`
	MasteryThreshold  *int                `json:"mastery_threshold"`
	OfflineRules      *store.OfflineRules `json:"offline_rules"`
	Penalty           *store.Penalty      `json:"penalty"`
	PinnedQuestionID  *string             `json:"pinned_question_id"`
}

// allowedSubjects 是全链路唯一的科目白名单，改动时必须同步：
//
//	miniprogram/config.js SUBJECTS / DEFAULT_CONFIG.subjects
//	server/internal/webui/static/app.js SUBJECT_LABELS 与 index.html 的下拉选项
//	tv/app/src/main/java/com/kidslock/tv/core/Models.kt Subject.fromServer
//
// 前 4 项是小学题科目，后 6 项是 2026 秋新版八上新增的初中科目，均需保留以兼容存量题库。
var allowedSubjects = map[string]bool{
	"math": true, "pinyin": true, "english": true, "poetry": true,
	"chinese": true, "physics": true, "ethics": true,
	"history": true, "geography": true, "biology": true,
}

func (h *Handler) putDeviceConfig(c *gin.Context) {
	device, err := h.deviceForFamily(c, c.Param("id"))
	if err != nil {
		fail(c, err)
		return
	}
	var patch configPatch
	if err := c.ShouldBindJSON(&patch); err != nil {
		fail(c, badRequest("invalid json body"))
		return
	}
	cfg, err := h.st.Config(device.ID)
	if err != nil {
		fail(c, err)
		return
	}
	// 乐观锁：客户端带 expected_version 时，版本落后一律拒绝，避免多家长静默覆盖。
	if patch.ExpectedVersion != nil && *patch.ExpectedVersion != cfg.Version {
		fail(c, conflict("config version conflict, please refresh before saving"))
		return
	}

	if patch.UnlockMinutes != nil {
		switch *patch.UnlockMinutes {
		case 5, 10, 15, 20, 30:
			cfg.UnlockMinutes = *patch.UnlockMinutes
		default:
			fail(c, badRequest("unlock_minutes must be one of 5/10/15/20/30"))
			return
		}
	}
	if patch.DailyLimitMinutes != nil {
		switch *patch.DailyLimitMinutes {
		case 0, 60, 90, 120:
			cfg.DailyLimitMinutes = *patch.DailyLimitMinutes
		default:
			fail(c, badRequest("daily_limit_minutes must be one of 0/60/90/120"))
			return
		}
	}
	if patch.Subjects != nil {
		if len(*patch.Subjects) == 0 {
			fail(c, badRequest("subjects must not be empty"))
			return
		}
		for _, s := range *patch.Subjects {
			if !allowedSubjects[s] {
				fail(c, badRequest("unknown subject: "+s))
				return
			}
		}
		cfg.Subjects = *patch.Subjects
	}
	if patch.ShowTimer != nil {
		switch *patch.ShowTimer {
		case "always", "final60", "hidden":
			cfg.ShowTimer = *patch.ShowTimer
		default:
			fail(c, badRequest("show_timer must be always/final60/hidden"))
			return
		}
	}
	if patch.Difficulty != nil {
		switch *patch.Difficulty {
		case "easy", "normal", "hard":
			cfg.Difficulty = *patch.Difficulty
		default:
			fail(c, badRequest("difficulty must be easy/normal/hard"))
			return
		}
	}
	if patch.ShowExplanation != nil {
		cfg.ShowExplanation = *patch.ShowExplanation
	}
	if patch.WrongReview != nil {
		cfg.WrongReview = *patch.WrongReview
	}
	if patch.Cooldown != nil {
		cfg.Cooldown = *patch.Cooldown
	}
	if patch.RequiredCorrect != nil {
		if *patch.RequiredCorrect < 0 || *patch.RequiredCorrect > 3 {
			fail(c, badRequest("required_correct must be 0-3"))
			return
		}
		cfg.RequiredCorrect = *patch.RequiredCorrect
	}
	if patch.WrongReduction != nil {
		cfg.WrongReduction = *patch.WrongReduction
	}
	if patch.MasteryThreshold != nil {
		if *patch.MasteryThreshold < 1 || *patch.MasteryThreshold > 3 {
			fail(c, badRequest("mastery_threshold must be 1-3"))
			return
		}
		cfg.MasteryThreshold = *patch.MasteryThreshold
	}
	if patch.OfflineRules != nil {
		rules := *patch.OfflineRules
		if rules.DurationScale < 0 || rules.DurationScale > 1 || rules.MaxRoundsPerDay < 0 || rules.MaxRoundsPerDay > 10 {
			fail(c, badRequest("invalid offline_rules"))
			return
		}
		cfg.OfflineRules = rules
	}
	if patch.Penalty != nil {
		p := *patch.Penalty
		if p.MinutesPerWrong < 0 || p.MinutesPerWrong > 10 || p.MinMinutes < 0 || p.MinMinutes > 10 {
			fail(c, badRequest("invalid penalty"))
			return
		}
		cfg.Penalty = p
	}
	if patch.PinnedQuestionID != nil {
		value := strings.TrimSpace(*patch.PinnedQuestionID)
		if value != "" {
			q, err := h.st.QuestionByID(value)
			if err != nil || q.Status != "active" || (q.FamilyID != nil && *q.FamilyID != h.familyFromCtx(c)) {
				fail(c, badRequest("pinned question not found"))
				return
			}
		}
		cfg.PinnedQuestionID = value
	}

	if err := h.st.SaveConfig(device.ID, cfg); err != nil {
		if errors.Is(err, store.ErrConfigConflict) {
			// 读到写之间被另一位家长改过：让前端刷新后重试，不能假装保存成功。
			fail(c, conflict("config version conflict, please refresh before saving"))
			return
		}
		fail(c, err)
		return
	}
	view := h.configView(cfg, h.planForFamily(h.familyFromCtx(c)))
	h.hub.Send(device.ID, realtime.Message{
		Type:       "config.updated",
		Data:       gin.H{"version": cfg.Version, "config": view},
		ServerTime: store.TS(store.Now()),
	})
	h.audit("parent", h.userFromCtx(c), "device.config.update", device.ID, patch, c.ClientIP())
	h.publishFamilyEvent(c, "config.updated", gin.H{"device_id": device.ID, "version": cfg.Version})
	ok(c, view)
}
