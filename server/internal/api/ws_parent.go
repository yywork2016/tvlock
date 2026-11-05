package api

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"kidslock/server/internal/realtime"
	"kidslock/server/internal/store"
)

// publishFamilyEvent 把家长端的写操作广播给同家庭的其它在线端。
func (h *Handler) publishFamilyEvent(c *gin.Context, typ string, data any) {
	h.hub.BroadcastFamily(h.familyFromCtx(c), realtime.Message{
		Type:       typ,
		Data:       data,
		ServerTime: store.TS(store.Now()),
	})
}

// publishDeviceState 在 TV 上报运行态后推送最新快照。
func (h *Handler) publishDeviceState(device *store.Device) {
	if device == nil || device.FamilyID == nil {
		return
	}
	st, err := h.st.State(device.ID)
	if err != nil {
		return
	}
	h.hub.BroadcastFamily(*device.FamilyID, realtime.Message{
		Type: "device.state",
		Data: gin.H{
			"device_id": device.ID,
			"online":    h.hub.Online(device.ID),
			"state":     st,
		},
		ServerTime: store.TS(store.Now()),
	})
}

func (h *Handler) publishDeviceOnline(device *store.Device, online bool) {
	if device == nil || device.FamilyID == nil {
		return
	}
	st, _ := h.st.State(device.ID)
	h.hub.BroadcastFamily(*device.FamilyID, realtime.Message{
		Type: "device.online",
		Data: gin.H{
			"device_id": device.ID,
			"online":    online,
			"state":     st,
		},
		ServerTime: store.TS(store.Now()),
	})
}

// publishCommandEvent 让家长端不必轮询指令回执。
func (h *Handler) publishCommandEvent(deviceID, typ, commandID, status string) {
	device, err := h.st.Device(deviceID)
	if err != nil || device.FamilyID == nil {
		return
	}
	h.hub.BroadcastFamily(*device.FamilyID, realtime.Message{
		Type: "command." + typ,
		Data: gin.H{
			"device_id":  deviceID,
			"command_id": commandID,
			"status":     status,
		},
		ServerTime: store.TS(store.Now()),
	})
}

// wsParent 是家长端唯一的长连接入口；鉴权用 ?token= 或 Authorization: Bearer。
func (h *Handler) wsParent(c *gin.Context) {
	raw := c.Query("token")
	if raw == "" {
		raw = bearerToken(c)
	}
	if err := h.setParent(c, raw); err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, envelope{Code: codeUnauthorized, Message: "invalid parent token", RequestID: requestID(c)})
		return
	}
	familyID := h.familyFromCtx(c)

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("parent ws upgrade failed: %v", err)
		return
	}
	client := h.hub.RegisterParent(familyID, conn)
	defer h.hub.UnregisterParent(client)

	h.hub.SendTo(client, realtime.Message{
		Type:       "hello",
		Data:       gin.H{"family_id": familyID, "server_time": store.TS(store.Now())},
		ServerTime: store.TS(store.Now()),
	})

	// 首帧全量快照，避免长连接期间的状态依赖一次额外 HTTP 拉取。
	if devices, err := h.st.DevicesByFamily(familyID); err == nil {
		views := make([]gin.H, 0, len(devices))
		for i := range devices {
			d := &devices[i]
			st, _ := h.st.State(d.ID)
			views = append(views, gin.H{
				"device": d,
				"online": h.hub.Online(d.ID),
				"state":  st,
			})
		}
		h.hub.SendTo(client, realtime.Message{
			Type:       "snapshot",
			Data:       gin.H{"items": views},
			ServerTime: store.TS(store.Now()),
		})
	}

	conn.SetReadLimit(1 << 16)
	_ = conn.SetReadDeadline(time.Now().Add(75 * time.Second))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(75 * time.Second))
	})

	for {
		_, payload, err := conn.ReadMessage()
		if err != nil {
			break
		}
		_ = conn.SetReadDeadline(time.Now().Add(75 * time.Second))
		var msg struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(payload, &msg); err != nil {
			continue
		}
		if msg.Type == "ping" {
			h.hub.SendTo(client, realtime.Message{Type: "pong", ServerTime: store.TS(store.Now())})
		}
	}
}
