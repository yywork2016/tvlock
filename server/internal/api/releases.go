package api

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"kidslock/server/internal/store"
)

// ---------------------------------------------------------------------------
// TV 版本发布与检查更新
//
// 借鉴 StudyOnTV docs/update.md：只有更高版本才提示、force 标记强制更新、
// 下载前校验 SHA-256。差异：本项目是云端多家庭，发布清单由运营在自家后台
// 登记，不让 TV/小程序直连第三方 Release API，也不在服务端代下载 APK。
// ---------------------------------------------------------------------------

var (
	releaseVersionRE = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+\-]{0,31}$`)
	releaseSHA256RE  = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)
)

type releaseReq struct {
	Platform    string `json:"platform"`
	Version     string `json:"version"`
	VersionCode int    `json:"version_code"`
	Notes       string `json:"notes"`
	ForceUpdate bool   `json:"force_update"`
	DownloadURL string `json:"download_url"`
	SHA256      string `json:"sha256"`
	MinSDK      int    `json:"min_sdk"`
	Status      string `json:"status"`
}

func (r releaseReq) toRelease() *store.AppRelease {
	platform := strings.TrimSpace(strings.ToLower(r.Platform))
	if platform == "" {
		platform = "tv"
	}
	status := strings.TrimSpace(r.Status)
	if status == "" {
		status = "published"
	}
	return &store.AppRelease{
		Platform:    platform,
		Version:     strings.TrimSpace(r.Version),
		VersionCode: r.VersionCode,
		Notes:       strings.TrimSpace(r.Notes),
		ForceUpdate: r.ForceUpdate,
		DownloadURL: strings.TrimSpace(r.DownloadURL),
		SHA256:      strings.TrimSpace(r.SHA256),
		MinSDK:      r.MinSDK,
		Status:      status,
	}
}

func validateRelease(r *store.AppRelease) string {
	switch r.Platform {
	case "tv", "mobile":
	default:
		return "platform must be tv/mobile"
	}
	if !releaseVersionRE.MatchString(r.Version) {
		return "version must be 1-32 chars of letters/digits/._+-"
	}
	if r.VersionCode < 0 || r.VersionCode > 1000000 {
		return "version_code must be 0-1000000"
	}
	if len(r.Notes) > 2000 {
		return "notes too long"
	}
	if r.DownloadURL != "" {
		if !strings.HasPrefix(r.DownloadURL, "https://") {
			return "download_url must start with https://"
		}
		if !releaseSHA256RE.MatchString(r.SHA256) {
			return "sha256 must be 64 hex chars when download_url is set"
		}
	} else if r.SHA256 != "" && !releaseSHA256RE.MatchString(r.SHA256) {
		return "sha256 must be 64 hex chars"
	}
	if r.MinSDK < 0 || r.MinSDK > 40 {
		return "min_sdk must be 0-40"
	}
	switch r.Status {
	case "published", "draft", "retired":
	default:
		return "status must be published/draft/retired"
	}
	return ""
}

// versionParts 抽版本号里的数字段，兼容 0.3.1 / v1.2.3 / 0.1.0-m0。
func versionParts(v string) []int {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(strings.TrimPrefix(v, "v"), "V")
	fields := strings.FieldsFunc(v, func(r rune) bool {
		return r == '.' || r == '-' || r == '+' || r == '_' || r == ' '
	})
	parts := make([]int, 0, len(fields))
	for _, f := range fields {
		digits := ""
		for _, r := range f {
			if r < '0' || r > '9' {
				break
			}
			digits += string(r)
		}
		if digits == "" {
			break
		}
		n, _ := strconv.Atoi(digits)
		parts = append(parts, n)
	}
	return parts
}

// compareVersion 返回 1 表示 a 比 b 新。纯文本后缀无法比较时退回字典序。
func compareVersion(a, b string) int {
	pa, pb := versionParts(a), versionParts(b)
	if len(pa) == 0 || len(pb) == 0 {
		return strings.Compare(a, b)
	}
	n := len(pa)
	if len(pb) > n {
		n = len(pb)
	}
	for i := 0; i < n; i++ {
		x, y := 0, 0
		if i < len(pa) {
			x = pa[i]
		}
		if i < len(pb) {
			y = pb[i]
		}
		if x > y {
			return 1
		}
		if x < y {
			return -1
		}
	}
	return 0
}

// releaseView 是家长端/设备端共用的「检查更新」结果。
// force_update 只在确实需要升级时为 true，避免已经是最新版还被强更。
func releaseView(r *store.AppRelease, current string) gin.H {
	available := current == "" || compareVersion(r.Version, current) > 0
	view := gin.H{
		"id":               r.ID,
		"platform":         r.Platform,
		"version":          r.Version,
		"version_code":     r.VersionCode,
		"notes":            r.Notes,
		"force_update":     r.ForceUpdate && available,
		"download_url":     r.DownloadURL,
		"sha256":           r.SHA256,
		"min_sdk":          r.MinSDK,
		"status":           r.Status,
		"published_at":     r.PublishedAt,
		"current_version":  current,
		"update_available": available,
	}
	return view
}

// GET /v1/app-releases/latest?platform=tv&current=0.1.0
func (h *Handler) parentLatestRelease(c *gin.Context) {
	platform := strings.TrimSpace(c.Query("platform"))
	if platform == "" {
		platform = "tv"
	}
	if platform != "tv" && platform != "mobile" {
		fail(c, badRequest("platform must be tv/mobile"))
		return
	}
	release, err := h.st.LatestAppRelease(platform)
	if err != nil {
		fail(c, err)
		return
	}
	if release == nil {
		ok(c, gin.H{"platform": platform, "latest": nil, "update_available": false, "force_update": false})
		return
	}
	view := releaseView(release, strings.TrimSpace(c.Query("current")))
	view["latest"] = release
	ok(c, view)
}

// GET /v1/device/releases/latest —— TV 只带设备令牌即可检查更新。
func (h *Handler) deviceLatestRelease(c *gin.Context) {
	device, err := h.deviceFromCtx(c)
	if err != nil {
		fail(c, unauthorized("device not found"))
		return
	}
	release, err := h.st.LatestAppRelease("tv")
	if err != nil {
		fail(c, err)
		return
	}
	current := strings.TrimSpace(c.Query("current"))
	if current == "" && device.AppVersion != nil {
		current = *device.AppVersion
	}
	if release == nil {
		ok(c, gin.H{"latest": nil, "update_available": false, "force_update": false, "current_version": current})
		return
	}
	view := releaseView(release, current)
	view["latest"] = release
	// 设备系统版本太低时即便有新版也不能装，交给 TV 决定是否提示。
	compatible := device.SDKInt == nil || release.MinSDK <= *device.SDKInt
	view["compatible"] = compatible
	ok(c, view)
}

// GET /v1/admin/app-releases
func (h *Handler) adminListReleases(c *gin.Context) {
	limit := 30
	if raw := c.Query("limit"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			limit = n
		}
	}
	items, err := h.st.ListAppReleases(c.Query("platform"), limit)
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, gin.H{"items": items, "total": len(items)})
}

// POST /v1/admin/app-releases
func (h *Handler) adminCreateRelease(c *gin.Context) {
	var req releaseReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, badRequest("invalid json body"))
		return
	}
	release := req.toRelease()
	if msg := validateRelease(release); msg != "" {
		fail(c, badRequest(msg))
		return
	}
	// 同一平台同一版本号只允许一条，避免家长端在两条记录间反复跳。
	existing, err := h.st.ListAppReleases(release.Platform, 100)
	if err != nil {
		fail(c, err)
		return
	}
	for i := range existing {
		if existing[i].Version == release.Version && existing[i].Status != "retired" {
			fail(c, conflict("version already exists on this platform"))
			return
		}
	}
	if err := h.st.CreateAppRelease(release, h.userFromCtx(c)); err != nil {
		fail(c, err)
		return
	}
	h.audit("admin", h.userFromCtx(c), "app_release.create", release.ID, req, c.ClientIP())
	ok(c, release)
}

// PUT /v1/admin/app-releases/:id —— 改内容或下线（status=retired），不物理删除。
func (h *Handler) adminUpdateRelease(c *gin.Context) {
	old, err := h.st.AppRelease(c.Param("id"))
	if err != nil {
		fail(c, notFound("release not found"))
		return
	}
	var req releaseReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, badRequest("invalid json body"))
		return
	}
	updated := req.toRelease()
	if msg := validateRelease(updated); msg != "" {
		fail(c, badRequest(msg))
		return
	}
	updated.ID = old.ID
	updated.CreatedAt = old.CreatedAt
	updated.CreatedBy = old.CreatedBy
	updated.PublishedAt = old.PublishedAt
	if err := h.st.UpdateAppRelease(updated); err != nil {
		fail(c, err)
		return
	}
	h.audit("admin", h.userFromCtx(c), "app_release.update", updated.ID, req, c.ClientIP())
	ok(c, updated)
}
