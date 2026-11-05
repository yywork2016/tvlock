package api

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"

	"kidslock/server/internal/realtime"
	"kidslock/server/internal/store"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

type wsIncoming struct {
	Type      string          `json:"type"`
	CommandID string          `json:"command_id"`
	Data      json.RawMessage `json:"data"`
}

// wsDevice 是 TV 端唯一的长连接入口；鉴权用 ?token= 设备令牌。
func (h *Handler) wsDevice(c *gin.Context) {
	raw := c.Query("token")
	if raw == "" {
		raw = bearerToken(c)
	}
	device, err := h.st.DeviceByTokenHash(hashToken(raw))
	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, envelope{Code: codeUnauthorized, Message: "invalid device token"})
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("ws upgrade failed: %v", err)
		return
	}
	client := h.hub.Register(device.ID, conn)
	defer func() {
		h.hub.Unregister(client)
		h.publishDeviceOnline(device, false)
	}()
	h.st.TouchDevice(device.ID)
	h.publishDeviceOnline(device, true)

	cfgVersion := 0
	if cfg, err := h.st.Config(device.ID); err == nil {
		cfgVersion = cfg.Version
	}
	h.hub.Send(device.ID, realtime.Message{
		Type:       "hello",
		Data:       gin.H{"server_time": store.TS(store.Now()), "config_version": cfgVersion},
		ServerTime: store.TS(store.Now()),
	})

	// 断线期间积压的指令在连接建立后补发。
	if pending, err := h.st.PendingCommands(device.ID, store.Now()); err == nil {
		for _, cmd := range pending {
			var data any
			_ = json.Unmarshal([]byte(cmd.PayloadJSON), &data)
			sent := h.hub.Send(device.ID, realtime.Message{
				Type:       "command." + cmd.Type,
				CommandID:  cmd.ID,
				Data:       data,
				ServerTime: store.TS(store.Now()),
			})
			if sent {
				h.st.MarkCommandDelivered(cmd.ID)
			}
		}
	}

	conn.SetReadLimit(1 << 20)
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

		var msg wsIncoming
		if err := json.Unmarshal(payload, &msg); err != nil {
			_ = conn.WriteJSON(gin.H{"type": "error", "message": "invalid json"})
			continue
		}

		switch msg.Type {
		case "heartbeat":
			h.st.TouchDevice(device.ID)
		case "command.ack":
			cmd, err := h.st.Command(msg.CommandID)
			if err != nil || cmd.DeviceID != device.ID {
				continue
			}
			result := "{}"
			if len(msg.Data) > 0 {
				result = string(msg.Data)
			}
			_ = h.st.AckCommand(cmd.ID, result)
			h.publishCommandEvent(device.ID, "acked", cmd.ID, "acked")
		case "state.report":
			var in stateInput
			if err := json.Unmarshal(msg.Data, &in); err != nil {
				_ = conn.WriteJSON(gin.H{"type": "error", "message": "invalid state.report"})
				continue
			}
			if err := h.reportState(device, in); err != nil {
				_ = conn.WriteJSON(gin.H{"type": "error", "message": err.Error()})
			}
		case "attempt.batch":
			var req batchAttemptsReq
			if err := json.Unmarshal(msg.Data, &req); err != nil {
				_ = conn.WriteJSON(gin.H{"type": "error", "message": "invalid attempt.batch"})
				continue
			}
			results := make([]attemptResult, 0, len(req.Attempts))
			for _, in := range req.Attempts {
				if r, err := h.submitAttempt(device, in); err == nil {
					results = append(results, *r)
				}
			}
			_ = conn.WriteJSON(gin.H{"type": "attempts.ack", "data": results, "server_time": store.TS(store.Now())})
		}
	}
}
