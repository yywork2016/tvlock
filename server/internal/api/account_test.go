package api_test

import (
	"testing"

	"github.com/gin-gonic/gin"
)

// B6：注销账号必须二次确认 + 校验 PIN，并把设备、孩子、题目一并清干净。
func TestDeleteAccountCleansFamilyData(t *testing.T) {
	ts := newTestServer(t)
	parent, device, deviceID, childID := bindDeviceForTest(t, ts, "delete-parent", "tv-delete")

	ts.mustCall("PUT", "/v1/family/pin", parent, gin.H{"pin": "778899"}, 200)
	ts.mustCall("POST", "/v1/custom-questions", parent, gin.H{
		"subject":       "math",
		"grade":         1,
		"type":          "choice",
		"stem":          "1+1=?",
		"options":       []string{"1", "2", "3", "4"},
		"correct_index": 1,
	}, 200)

	// 确认文案不对 → 400；PIN 不对 → 403。
	ts.mustCall("DELETE", "/v1/account", parent, gin.H{"confirm": "delete"}, 400)
	ts.mustCall("DELETE", "/v1/account", parent, gin.H{"confirm": "注销", "pin": "000000"}, 403)

	ts.mustCall("DELETE", "/v1/account", parent, gin.H{"confirm": "注销", "pin": "778899"}, 200)

	// 数据级联清理：家庭、孩子、设备、自定义题都不该留下。
	var count int
	for _, query := range []string{
		`SELECT COUNT(*) FROM users WHERE wx_openid = 'delete-parent'`,
		`SELECT COUNT(*) FROM children WHERE id = '` + childID + `'`,
		`SELECT COUNT(*) FROM devices WHERE id = '` + deviceID + `'`,
		`SELECT COUNT(*) FROM device_configs WHERE device_id = '` + deviceID + `'`,
		`SELECT COUNT(*) FROM questions WHERE stem = '1+1=?'`,
	} {
		if err := ts.st.DB.QueryRow(query).Scan(&count); err != nil {
			t.Fatalf("count query %q: %v", query, err)
		}
		if count != 0 {
			t.Fatalf("leftover rows for %q: %d", query, count)
		}
	}

	// 设备令牌立即失效，令牌对应的 WS/上报都不该再被接受。
	ts.mustCall("POST", "/v1/device/heartbeat", device, gin.H{}, 401)
}
