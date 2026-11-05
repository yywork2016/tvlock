package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// 方案 §19：Pro 功能必须服务端判定，前端禁用按钮只是 UX 优化。
// 未开通时返回 403 + code=40302 / message=upgrade_required，
// 小程序 utils/request.js 会把它映射成 UPGRADE_REQUIRED 并弹出权益入口。
const codeUpgradeRequired = 40302

var featureNames = map[string]string{
	"custom_questions": "自定义题目",
	"wrong_book":       "错题本管理",
	"full_report":      "完整报告",
	"remote_capture":   "远程抓拍",
	"multi_child":      "多孩子档案",
	"multi_device":     "多台电视",
}

func (h *Handler) paidPlan(familyID string) bool {
	plan := h.planForFamily(familyID)
	return plan == "monthly" || plan == "yearly"
}

func featureName(feature string) string {
	if name, ok := featureNames[feature]; ok {
		return name
	}
	return feature
}

func (h *Handler) upgradeRequired(c *gin.Context, feature string) {
	name := featureName(feature)
	c.AbortWithStatusJSON(http.StatusForbidden, envelope{
		Code:      codeUpgradeRequired,
		Message:   "upgrade_required",
		Data:      gin.H{"feature": feature, "feature_name": name, "plan": h.planForFamily(h.familyFromCtx(c))},
		RequestID: requestID(c),
	})
}

// requireFeature 在写操作入口检查 Pro 权益；门禁未启用或已订阅时直接放行。
func (h *Handler) requireFeature(c *gin.Context, feature string) bool {
	if !h.cfg.EnforceEntitlements || h.paidPlan(h.familyFromCtx(c)) {
		return true
	}
	h.upgradeRequired(c, feature)
	return false
}

// requireQuota 按 §19 矩阵限制免费版孩子数(1)/电视数(1)与 Pro 上限(3/2)。
func (h *Handler) requireQuota(c *gin.Context, feature string, current, freeLimit, paidLimit int) bool {
	if !h.cfg.EnforceEntitlements {
		return true
	}
	limit := freeLimit
	if h.paidPlan(h.familyFromCtx(c)) {
		limit = paidLimit
	}
	if current < limit {
		return true
	}
	h.upgradeRequired(c, feature)
	return false
}
