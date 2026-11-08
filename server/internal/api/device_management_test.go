package api_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"kidslock/server/internal/store"
)

// 家长可以改名/备注；其它家庭不能改；TV 心跳上报的能力经白名单收敛后可读。
func TestDeviceProfileAndHealthAPI(t *testing.T) {
	ts := newTestServer(t)
	parent, device, deviceID, _ := bindDeviceForTest(t, ts, "device-mgmt-parent", "tv-mgmt-1")
	// 配对令牌按 IP 限流，第二个家庭只登录、不再走配对，避免测试互相干扰。
	otherLogin := ts.mustCall("POST", "/v1/auth/dev-login", "",
		gin.H{"openid": "device-mgmt-other", "nickname": "另一家庭"}, 200)
	var other struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(otherLogin.Data, &other); err != nil || other.AccessToken == "" {
		t.Fatalf("other family login: %s", otherLogin.Data)
	}
	otherParent := other.AccessToken

	created := ts.mustCall("PATCH", "/v1/devices/"+deviceID, parent,
		gin.H{"name": "卧室电视", "note": "老人房间，仅晚间使用"}, 200)
	if !strings.Contains(string(created.Data), "卧室电视") {
		t.Fatalf("rename not applied: %s", created.Data)
	}

	detail := ts.mustCall("GET", "/v1/devices/"+deviceID, parent, nil, 200)
	var got struct {
		Device struct {
			Name *string `json:"name"`
		} `json:"device"`
		Profile struct {
			Note   string `json:"note"`
			Health *struct {
				Permissions map[string]bool `json:"permissions"`
			} `json:"health"`
		} `json:"profile"`
	}
	if err := json.Unmarshal(detail.Data, &got); err != nil {
		t.Fatalf("decode device detail: %v", err)
	}
	if got.Device.Name == nil || *got.Device.Name != "卧室电视" || got.Profile.Note != "老人房间，仅晚间使用" {
		t.Fatalf("profile not persisted: %s", detail.Data)
	}
	if got.Profile.Health != nil {
		t.Fatal("health should be empty before the TV reports it")
	}

	// 跨家庭改写必须拒绝；非法字符也要挡在服务端，不能靠前端输入限制。
	ts.mustCall("PATCH", "/v1/devices/"+deviceID, otherParent, gin.H{"name": "被抢走的电视"}, 403)
	ts.mustCall("PATCH", "/v1/devices/"+deviceID, parent, gin.H{"name": "坏\n名字"}, 400)
	ts.mustCall("PATCH", "/v1/devices/"+deviceID, parent, gin.H{}, 400)

	// 空名字表示恢复默认名；只改备注时名字保持不变。
	ts.mustCall("PATCH", "/v1/devices/"+deviceID, parent, gin.H{"name": "", "note": "仅周末可用"}, 200)
	cleared := ts.mustCall("GET", "/v1/devices/"+deviceID, parent, nil, 200)
	if strings.Contains(string(cleared.Data), "卧室电视") {
		t.Fatalf("name should be reset: %s", cleared.Data)
	}

	// 旧版 TV 的空心跳不能被解析失败打断。
	ts.mustCall("POST", "/v1/device/heartbeat", device, gin.H{}, 200)

	beat := ts.mustCall("POST", "/v1/device/heartbeat", device, gin.H{
		"app_version":     "0.2.0",
		"android_version": "9",
		"sdk_int":         28,
		"permissions": gin.H{
			"overlay":        true,
			"accessibility":  false,
			"notifications":  true,
			"device_admin":   false,
			"evil_arbitrary": true,
		},
	}, 200)
	if !strings.Contains(string(beat.Data), `"health_saved":true`) {
		t.Fatalf("health not saved: %s", beat.Data)
	}

	health := ts.mustCall("GET", "/v1/devices/"+deviceID+"/health", parent, nil, 200)
	var hv struct {
		Health struct {
			AppVersion  string          `json:"app_version"`
			Permissions map[string]bool `json:"permissions"`
		} `json:"health"`
		HealthAt string `json:"health_at"`
	}
	if err := json.Unmarshal(health.Data, &hv); err != nil {
		t.Fatalf("decode health: %v", err)
	}
	if hv.Health.AppVersion != "0.2.0" || hv.Health.Permissions["overlay"] != true ||
		hv.Health.Permissions["accessibility"] != false || hv.HealthAt == "" {
		t.Fatalf("unexpected health snapshot: %s", health.Data)
	}
	if _, exists := hv.Health.Permissions["evil_arbitrary"]; exists {
		t.Fatal("unknown permission key must be dropped")
	}
	ts.mustCall("GET", "/v1/devices/"+deviceID+"/health", otherParent, nil, 403)
}

// 近 7 天使用记录：按设备会话聚合，缺数据的日期补 0，跨家庭不可读。
func TestDeviceUsageAPI(t *testing.T) {
	ts := newTestServer(t)
	parent, _, deviceID, childID := bindDeviceForTest(t, ts, "device-usage-parent", "tv-usage-1")

	insertSession := func(start time.Time, seconds int, offline bool) {
		t.Helper()
		_, err := ts.st.DB.Exec(`INSERT INTO watch_sessions
			(id, device_id, child_id, started_at, ended_at, granted_seconds, actual_seconds, end_reason, source, offline)
			VALUES (?,?,?,?,?,?,?,?,?,?)`,
			"ws-"+start.Format("20060102150405"), deviceID, childID, store.TS(start),
			store.TS(start.Add(time.Duration(seconds)*time.Second)), seconds, seconds,
			"state_change", "app", offline)
		if err != nil {
			t.Fatalf("insert session: %v", err)
		}
	}
	insertSession(time.Now().UTC().Add(-10*time.Minute), 120, false)
	insertSession(time.Now().UTC().AddDate(0, 0, -3).Add(-10*time.Minute), 60, true)

	usage := ts.mustCall("GET", "/v1/devices/"+deviceID+"/usage?days=7", parent, nil, 200)
	var data struct {
		Days   int    `json:"days"`
		Source string `json:"source"`
		Items  []struct {
			Date            string `json:"date"`
			Sessions        int    `json:"sessions"`
			WatchedSeconds  int    `json:"watched_seconds"`
			OfflineSessions int    `json:"offline_sessions"`
		} `json:"items"`
	}
	if err := json.Unmarshal(usage.Data, &data); err != nil {
		t.Fatalf("decode usage: %v", err)
	}
	if data.Days != 7 || len(data.Items) != 7 || data.Source != "watch_sessions" {
		t.Fatalf("unexpected usage envelope: %s", usage.Data)
	}
	if data.Items[6].Sessions != 1 || data.Items[6].WatchedSeconds != 120 {
		t.Fatalf("today session missing: %+v", data.Items[6])
	}
	if data.Items[3].Sessions != 1 || data.Items[3].OfflineSessions != 1 {
		t.Fatalf("3-days-ago session missing: %+v", data.Items[3])
	}
	if data.Items[0].Sessions != 0 {
		t.Fatalf("empty day should be zero-filled: %+v", data.Items[0])
	}
	ts.mustCall("GET", "/v1/devices/"+deviceID+"/usage", "", nil, 401)
}

const testSHA256 = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

// 运营发布版本 → 家长端/设备端检查更新 → 下线后不再提示；非法发布内容一律 400。
func TestAppReleaseLifecycleAPI(t *testing.T) {
	ts := newTestServer(t)
	admin := adminLogin(t, ts)
	parent, device, _, _ := bindDeviceForTest(t, ts, "release-parent", "tv-release-1")

	none := ts.mustCall("GET", "/v1/app-releases/latest?current=0.1.0", parent, nil, 200)
	if !strings.Contains(string(none.Data), `"update_available":false`) {
		t.Fatalf("should not advertise an update without a release: %s", none.Data)
	}

	req := gin.H{
		"platform":     "tv",
		"version":      "1.2.0",
		"version_code": 120,
		"notes":        "修复锁屏偶发不弹出\n新增管控能力上报",
		"force_update": true,
		"download_url": "https://example.com/kidslock-tv-1.2.0.apk",
		"sha256":       testSHA256,
		"min_sdk":      21,
	}
	ts.mustCall("POST", "/v1/admin/app-releases", admin,
		gin.H{"version": "1.0.0", "download_url": "http://lan/apk.apk", "sha256": testSHA256}, 400)
	ts.mustCall("POST", "/v1/admin/app-releases", admin,
		gin.H{"version": "1.0.0", "download_url": "https://example.com/a.apk", "sha256": "short"}, 400)
	created := ts.mustCall("POST", "/v1/admin/app-releases", admin, req, 200)
	var release struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(created.Data, &release); err != nil || release.ID == "" {
		t.Fatalf("create release: %s", created.Data)
	}
	ts.mustCall("POST", "/v1/admin/app-releases", admin, req, 409)

	old := ts.mustCall("GET", "/v1/app-releases/latest?current=1.1.0", parent, nil, 200)
	if !strings.Contains(string(old.Data), `"update_available":true`) ||
		!strings.Contains(string(old.Data), `"force_update":true`) {
		t.Fatalf("older client should be forced to update: %s", old.Data)
	}
	current := ts.mustCall("GET", "/v1/app-releases/latest?current=1.2.0", parent, nil, 200)
	if !strings.Contains(string(current.Data), `"update_available":false`) ||
		!strings.Contains(string(current.Data), `"force_update":false`) {
		t.Fatalf("up-to-date client must not be nagged: %s", current.Data)
	}

	devView := ts.mustCall("GET", "/v1/device/releases/latest", device, nil, 200)
	if !strings.Contains(string(devView.Data), `"version":"1.2.0"`) {
		t.Fatalf("device release view: %s", devView.Data)
	}
	// 心跳也顺带带回发布信息，TV 无需二次请求。
	beat := ts.mustCall("POST", "/v1/device/heartbeat", device, gin.H{"app_version": "1.1.0"}, 200)
	if !strings.Contains(string(beat.Data), `"version":"1.2.0"`) ||
		!strings.Contains(string(beat.Data), `"update_available":true`) {
		t.Fatalf("heartbeat release hint missing: %s", beat.Data)
	}

	list := ts.mustCall("GET", "/v1/admin/app-releases?platform=tv", admin, nil, 200)
	if !strings.Contains(string(list.Data), `"total":1`) {
		t.Fatalf("admin release list: %s", list.Data)
	}
	req["status"] = "retired"
	ts.mustCall("PUT", "/v1/admin/app-releases/"+release.ID, admin, req, 200)
	retired := ts.mustCall("GET", "/v1/app-releases/latest?current=1.1.0", parent, nil, 200)
	if !strings.Contains(string(retired.Data), `"update_available":false`) {
		t.Fatalf("retired release must not be advertised: %s", retired.Data)
	}
}
