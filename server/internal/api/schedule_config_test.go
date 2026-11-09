package api_test

import (
	"encoding/json"
	"testing"

	"github.com/gin-gonic/gin"
)

// 答题时段：默认不下发时不该改变行为（enabled=false、17:00-20:00），
// 写入后必须能读回，非法 HH:MM 要被拒绝而不是静默落库。
func TestDeviceScheduleConfig(t *testing.T) {
	ts := newTestServer(t)
	parent, _, deviceID, _ := bindDeviceForTest(t, ts, "sched-parent", "tv-sched")

	type scheduleView struct {
		Enabled bool   `json:"schedule_enabled"`
		Start   string `json:"schedule_start"`
		End     string `json:"schedule_end"`
	}
	read := func() scheduleView {
		env := ts.mustCall("GET", "/v1/devices/"+deviceID, parent, nil, 200)
		var detail struct {
			Config scheduleView `json:"config"`
		}
		if err := json.Unmarshal(env.Data, &detail); err != nil {
			t.Fatalf("device detail: %v", err)
		}
		return detail.Config
	}

	// 默认值：不启用，但起止时间已是 17:00-20:00，家长改一次开关即可生效。
	if got := read(); got.Enabled || got.Start != "17:00" || got.End != "20:00" {
		t.Fatalf("default schedule = %+v", got)
	}

	// 打开并把结束时间改到 21:30。
	ts.mustCall("PUT", "/v1/devices/"+deviceID+"/config", parent, gin.H{
		"schedule_enabled": true,
		"schedule_start":   "17:00",
		"schedule_end":     "21:30",
	}, 200)
	if got := read(); !got.Enabled || got.Start != "17:00" || got.End != "21:30" {
		t.Fatalf("schedule after save = %+v", got)
	}

	// 跨零点时段也要接受。
	ts.mustCall("PUT", "/v1/devices/"+deviceID+"/config", parent, gin.H{
		"schedule_start": "22:00",
		"schedule_end":   "06:00",
	}, 200)
	if got := read(); got.Start != "22:00" || got.End != "06:00" {
		t.Fatalf("overnight schedule = %+v", got)
	}

	// 非法格式必须 400，且不能把上一版合法值写脏。
	ts.mustCall("PUT", "/v1/devices/"+deviceID+"/config", parent, gin.H{
		"schedule_start": "25:00",
	}, 400)
	if got := read(); got.Start != "22:00" || got.End != "06:00" {
		t.Fatalf("invalid schedule leaked: %+v", got)
	}
}
