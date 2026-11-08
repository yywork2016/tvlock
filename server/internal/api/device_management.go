package api

import (
	"encoding/json"
	"io"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"kidslock/server/internal/store"
)

// ---------------------------------------------------------------------------
// 应用端设备管理（参考 StudyOnTV 家长面板）
//
// 单机 App 的设备信息放在本机；本项目是云端多家庭，所以：
//   - 名称/备注由家长在小程序编辑，服务端做归属校验与审计；
//   - 型号/系统/权限由 TV 心跳上报，服务端只接受白名单字段；
//   - 使用记录从 watch_sessions 按 device_id 聚合，不用按孩子聚合的 daily_usage；
//   - 版本发布由运营在后台登记，家长端和 TV 端只读。
// ---------------------------------------------------------------------------

type deviceProfilePatch struct {
	Name *string `json:"name"`
	Note *string `json:"note"`
}

func cleanProfileText(raw string, maxRunes int, label string) (string, *apiError) {
	value := strings.TrimSpace(raw)
	if utf8.RuneCountInString(value) > maxRunes {
		return "", badRequest(label + " too long")
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return "", badRequest(label + " contains control characters")
		}
	}
	return value, nil
}

// PATCH /v1/devices/:id —— 重命名与备注。设备元数据不接受家长写入。
func (h *Handler) patchDevice(c *gin.Context) {
	device, err := h.deviceForFamily(c, c.Param("id"))
	if err != nil {
		fail(c, err)
		return
	}
	var patch deviceProfilePatch
	if err := c.ShouldBindJSON(&patch); err != nil {
		fail(c, badRequest("invalid json body"))
		return
	}
	if patch.Name == nil && patch.Note == nil {
		fail(c, badRequest("name or note is required"))
		return
	}
	if patch.Name != nil {
		clean, e := cleanProfileText(*patch.Name, 24, "name")
		if e != nil {
			fail(c, e)
			return
		}
		patch.Name = &clean
	}
	if patch.Note != nil {
		clean, e := cleanProfileText(*patch.Note, 100, "note")
		if e != nil {
			fail(c, e)
			return
		}
		patch.Note = &clean
	}
	if err := h.st.UpdateDeviceProfile(device.ID, patch.Name, patch.Note); err != nil {
		fail(c, err)
		return
	}
	updated, err := h.st.Device(device.ID)
	if err != nil {
		fail(c, err)
		return
	}
	profile, err := h.st.DeviceProfile(device.ID)
	if err != nil {
		fail(c, err)
		return
	}
	h.audit("parent", h.userFromCtx(c), "device.profile.update", device.ID, patch, c.ClientIP())
	h.publishFamilyEvent(c, "devices.updated", gin.H{"device_id": device.ID, "status": "renamed"})
	ok(c, gin.H{"device": updated, "profile": profile})
}

// deviceProfileView 给设备列表/详情附带档案与健康快照。
// 单条查询失败不拖垮整个列表（老库刚升级时字段可能尚未写入）。
func (h *Handler) deviceProfileView(deviceID string) gin.H {
	p, err := h.st.DeviceProfile(deviceID)
	if err != nil || p == nil {
		return gin.H{"note": "", "health": nil, "health_at": ""}
	}
	view := gin.H{"note": p.Note, "health_at": p.HealthAt, "health": p.Health}
	if p.Health != nil && p.Health.HealthStale(store.Now(), healthTTL) {
		view["health_stale"] = true
	}
	return view
}

// 心跳间隔为分钟级，10 分钟没更新就把能力状态标成「未知」而不是「正常」。
const healthTTL = 10 * time.Minute

// GET /v1/devices/:id/usage?days=7 —— 近 N 天设备观看记录。
func (h *Handler) deviceUsage(c *gin.Context) {
	device, err := h.deviceForFamily(c, c.Param("id"))
	if err != nil {
		fail(c, err)
		return
	}
	days := 7
	if raw := c.Query("days"); raw != "" {
		if n, e := strconv.Atoi(raw); e == nil {
			days = n
		} else {
			fail(c, badRequest("days must be an integer"))
			return
		}
	}
	if days < 1 || days > 31 {
		days = 7
	}
	items, err := h.st.DeviceUsage(device.ID, days)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"items": items, "days": len(items), "source": "watch_sessions"})
}

// ---------------------------------------------------------------------------
// TV 心跳里的管控能力上报
// ---------------------------------------------------------------------------

type heartbeatInput struct {
	AppVersion     string         `json:"app_version"`
	AndroidVersion string         `json:"android_version"`
	SDKInt         int            `json:"sdk_int"`
	Permissions    map[string]any `json:"permissions"`
}

// parseHeartbeatInput 兼容旧版 TV 的空请求体/空 JSON；只有带了健康字段才落库。
// 字段白名单收敛在系统侧，设备不能把任意内容写进 devices 表。
func parseHeartbeatInput(c *gin.Context) (store.DeviceHealth, bool, *apiError) {
	var out store.DeviceHealth
	if c.Request.Body == nil {
		return out, false, nil
	}
	raw, err := io.ReadAll(io.LimitReader(c.Request.Body, 8192))
	if err != nil {
		return out, false, badRequest("cannot read heartbeat body")
	}
	body := strings.TrimSpace(string(raw))
	if body == "" || body == "{}" || body == "null" {
		return out, false, nil
	}
	var in heartbeatInput
	if err := json.Unmarshal([]byte(body), &in); err != nil {
		return out, false, badRequest("invalid heartbeat json body")
	}
	out.AppVersion = strings.TrimSpace(in.AppVersion)
	out.AndroidVersion = strings.TrimSpace(in.AndroidVersion)
	if len(out.AppVersion) > 64 {
		out.AppVersion = out.AppVersion[:64]
	}
	if len(out.AndroidVersion) > 64 {
		out.AndroidVersion = out.AndroidVersion[:64]
	}
	if in.SDKInt > 0 && in.SDKInt <= 100 {
		out.SDKInt = in.SDKInt
	}
	out.Permissions = map[string]bool{}
	for k, v := range in.Permissions {
		if !store.IsHealthPermission(k) {
			continue
		}
		switch value := v.(type) {
		case bool:
			out.Permissions[k] = value
		case float64:
			out.Permissions[k] = value != 0
		}
	}
	return out, true, nil
}

// 家长端不需要也不能上报设备能力；这里保留一个只读入口方便接入诊断页。
// GET /v1/devices/:id/health
func (h *Handler) deviceHealth(c *gin.Context) {
	device, err := h.deviceForFamily(c, c.Param("id"))
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, h.deviceProfileView(device.ID))
}
