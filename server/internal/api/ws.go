package api

import (
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"

	"kidslock/server/internal/realtime"
	"kidslock/server/internal/store"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// 原生 TV / 小程序通常不带 Origin；浏览器来源必须与 Host 同源，
	// 否则任意站点都能用窃取的 token 发起跨站 WebSocket 劫持。
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		if origin == "" {
			return true
		}
		u, err := url.Parse(origin)
		if err != nil {
			return false
		}
		return strings.EqualFold(u.Host, r.Host)
	},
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
		c.AbortWithStatusJSON(http.StatusUnauthorized, envelope{Code: codeUnauthorized, Message: "invalid device token", RequestID: requestID(c)})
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
		// 设备重连时新连接已经接管（Register 会替换旧 client），
		// 旧连接的 defer 不能把家长端显示成「离线」。
		if h.hub.Online(device.ID) {
			return
		}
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
			// 只允许未终结的指令被 ack，且回执不能覆盖指令原始 payload。
			if cmd.Status != "pending" && cmd.Status != "delivered" {
				continue
			}
			result := "{}"
			if len(msg.Data) > 0 && len(msg.Data) <= 4096 {
				result = string(msg.Data)
			}
			if strings.Contains(result, `"unsupported"`) {
				if err := h.st.FailCommand(cmd.ID, result); err == nil {
					h.publishCommandEvent(device.ID, "failed", cmd.ID, "failed")
				}
			} else if err := h.st.AckCommand(cmd.ID, result); err == nil {
				h.publishCommandEvent(device.ID, "acked", cmd.ID, "acked")
			}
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
			if len(req.Attempts) > 200 {
				_ = conn.WriteJSON(gin.H{"type": "error", "message": "at most 200 attempts per batch"})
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
