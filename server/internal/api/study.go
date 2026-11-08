package api

import (
	"fmt"

	"github.com/gin-gonic/gin"

	"kidslock/server/internal/realtime"
	"kidslock/server/internal/store"
)

// validateStudyPlan 对家长/后台下发的学习计划做硬校验。
// 与 store.StudyPlan.Normalize 不同：这里不静默纠正，非法值直接 400，
// 避免家长在界面上填了 0 组却被悄悄改成 3 组还以为保存成功。
func validateStudyPlan(p store.StudyPlan) string {
	switch p.Mode {
	case "free", "streak", "group":
	default:
		return "study_plan.mode must be free/streak/group"
	}
	if p.DailyGroups < 1 || p.DailyGroups > 20 {
		return "study_plan.daily_groups must be 1-20"
	}
	if p.GroupSize < 1 || p.GroupSize > 20 {
		return "study_plan.group_size must be 1-20"
	}
	if p.PassRatio <= 0 || p.PassRatio > 1 {
		return "study_plan.pass_ratio must be (0,1]"
	}
	if p.PracticeWrongThreshold < 0 || p.PracticeWrongThreshold > 50 {
		return "study_plan.practice_wrong_threshold must be 0-50"
	}
	if p.PracticeAddCount < 1 || p.PracticeAddCount > 10 {
		return "study_plan.practice_add_count must be 1-10"
	}
	for i, m := range p.StarMinutes {
		if m < 0 || m > 60 {
			return fmt.Sprintf("study_plan.star_minutes[%d] must be 0-60", i+1)
		}
	}
	if p.GroupRewardMinutes < 0 || p.GroupRewardMinutes > 120 {
		return "study_plan.group_reward_minutes must be 0-120"
	}
	return ""
}

// studyView 是 TV / 小程序 / 后台共用的今日计划快照。
// checkStudyDailyGate 是可选的「每日组数上限熔断」。
// 只在家长显式打开 EnforceDailyGroups 时生效，且加练池有欠账时仍允许还债。
// 读计划失败不阻断出题，避免附加能力把孩子锁在屏外。
func (h *Handler) checkStudyDailyGate(childID string, cfg *store.Config) error {
	if !cfg.StudyPlan.Enabled() || !cfg.StudyPlan.EnforceDailyGroups {
		return nil
	}
	today, err := h.st.StudyToday(childID, cfg.QuestionGroupID, cfg.StudyPlan, store.Now())
	if err != nil {
		return nil
	}
	if today.DailyLimitHit && today.PracticePending == 0 {
		return dailyLimitErr("daily study groups completed")
	}
	return nil
}

func (h *Handler) studyView(childID string, cfg *store.Config) (gin.H, error) {
	today, err := h.st.StudyToday(childID, cfg.QuestionGroupID, cfg.StudyPlan, store.Now())
	if err != nil {
		return nil, err
	}
	return gin.H{
		"today":          today,
		"plan":           cfg.StudyPlan,
		"config_version": cfg.Version,
		"server_time":    store.TS(store.Now()),
	}, nil
}

// studyConfigForParent 取家长所选设备的学习计划配置；未指定设备时取家庭第一台，
// 家庭还没有设备时返回默认配置（全部关闭），保证后台首次进入也能正常渲染。
func (h *Handler) studyConfigForParent(c *gin.Context) (*store.Config, error) {
	deviceID := c.Query("device_id")
	familyID := h.familyFromCtx(c)
	if deviceID == "" {
		devices, err := h.st.DevicesByFamily(familyID)
		if err != nil {
			return nil, err
		}
		if len(devices) > 0 {
			deviceID = devices[0].ID
		}
	}
	if deviceID == "" {
		cfg := store.DefaultConfig()
		return &cfg, nil
	}
	device, err := h.st.Device(deviceID)
	if err != nil || device.FamilyID == nil || *device.FamilyID != familyID {
		return nil, badRequest("device not found in this family")
	}
	return h.st.Config(deviceID)
}

func (h *Handler) studyChildFromQuery(c *gin.Context) (*store.Child, error) {
	childID := c.Query("child_id")
	if childID == "" {
		return nil, badRequest("child_id required")
	}
	child, err := h.st.Child(h.familyFromCtx(c), childID)
	if err != nil {
		return nil, notFound("child not found")
	}
	return child, nil
}

// 家长端：今日学习计划与规则。
func (h *Handler) parentStudyToday(c *gin.Context) {
	child, err := h.studyChildFromQuery(c)
	if err != nil {
		fail(c, err)
		return
	}
	cfg, err := h.studyConfigForParent(c)
	if err != nil {
		fail(c, err)
		return
	}
	view, err := h.studyView(child.ID, cfg)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, view)
}

// 家长端：间隔重复复习排期。
func (h *Handler) parentStudyReviews(c *gin.Context) {
	child, err := h.studyChildFromQuery(c)
	if err != nil {
		fail(c, err)
		return
	}
	items, err := h.st.StudyReviews(child.ID, 50)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"items": items, "total": len(items)})
}

// 设备端：TV / 小程序展示今日进度，不改动既有 /device/config 结构。
func (h *Handler) deviceStudyToday(c *gin.Context) {
	device, err := h.deviceFromCtx(c)
	if err != nil {
		fail(c, unauthorized("device not found"))
		return
	}
	child, err := h.resolveChild(device, c.Query("child_id"))
	if err != nil {
		fail(c, err)
		return
	}
	cfg, err := h.st.Config(device.ID)
	if err != nil {
		fail(c, err)
		return
	}
	view, err := h.studyView(child.ID, cfg)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, view)
}

// 运营后台：一次性给出设备/孩子下拉数据、当前规则与今日进度。
func (h *Handler) adminStudyOverview(c *gin.Context) {
	devices, _, err := h.st.ListAdminDevices("", 100, 0)
	if err != nil {
		fail(c, err)
		return
	}
	children, err := h.st.StudyChildren(100)
	if err != nil {
		fail(c, err)
		return
	}
	deviceID := c.Query("device_id")
	if deviceID == "" && len(devices) > 0 {
		deviceID = devices[0].ID
	}
	childID := c.Query("child_id")
	if childID == "" && len(children) > 0 {
		childID = children[0].ID
	}
	cfg := store.DefaultConfig()
	if deviceID != "" {
		loaded, err := h.st.Config(deviceID)
		if err != nil {
			fail(c, err)
			return
		}
		cfg = *loaded
	}
	view := gin.H{
		"devices": devices, "children": children,
		"device_id": deviceID, "child_id": childID,
		"plan": cfg.StudyPlan, "config_version": cfg.Version,
	}
	if childID != "" {
		snapshot, err := h.studyView(childID, &cfg)
		if err != nil {
			fail(c, err)
			return
		}
		for k, v := range snapshot {
			view[k] = v
		}
	}
	ok(c, view)
}

// 运营后台：保存某台设备的学习计划规则，并立即把新版本推给设备。
func (h *Handler) adminStudyPlanSave(c *gin.Context) {
	deviceID := c.Query("device_id")
	if deviceID == "" {
		fail(c, badRequest("device_id required"))
		return
	}
	if _, err := h.st.Device(deviceID); err != nil {
		fail(c, notFound("device not found"))
		return
	}
	var plan store.StudyPlan
	if err := c.ShouldBindJSON(&plan); err != nil {
		fail(c, badRequest("invalid json body"))
		return
	}
	if msg := validateStudyPlan(plan); msg != "" {
		fail(c, badRequest(msg))
		return
	}
	plan.Normalize()
	cfg, err := h.st.Config(deviceID)
	if err != nil {
		fail(c, err)
		return
	}
	cfg.StudyPlan = plan
	if err := h.st.SaveConfig(deviceID, cfg); err != nil {
		fail(c, err)
		return
	}
	h.hub.Send(deviceID, realtime.Message{
		Type:       "config.updated",
		Data:       gin.H{"version": cfg.Version, "study_plan": plan},
		ServerTime: store.TS(store.Now()),
	})
	h.audit("admin", h.userFromCtx(c), "study.plan.update", deviceID, plan, c.ClientIP())
	ok(c, gin.H{"plan": plan, "config_version": cfg.Version})
}

// 运营后台：复习排期列表。
func (h *Handler) adminStudyReviews(c *gin.Context) {
	childID := c.Query("child_id")
	if childID == "" {
		fail(c, badRequest("child_id required"))
		return
	}
	items, err := h.st.StudyReviews(childID, 50)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"items": items, "total": len(items)})
}

// 设备端：领取已解锁的时长奖励。幂等，同一组任务只能领一次；
// 加练池未清空时返回 minutes=0，电视不应据此解锁。
func (h *Handler) deviceClaimStudyReward(c *gin.Context) {
	device, err := h.deviceFromCtx(c)
	if err != nil {
		fail(c, unauthorized("device not found"))
		return
	}
	var req quizNextReq
	_ = c.ShouldBindJSON(&req)
	child, err := h.resolveChild(device, req.ChildID)
	if err != nil {
		fail(c, err)
		return
	}
	reward, err := h.st.ClaimStudyReward(child.ID, store.Now())
	if err != nil {
		fail(c, err)
		return
	}
	h.audit("device", device.ID, "study.reward.claim", child.ID,
		gin.H{"minutes": reward.Minutes}, c.ClientIP())
	ok(c, gin.H{"reward": reward, "minutes": reward.Minutes, "server_time": store.TS(store.Now())})
}
