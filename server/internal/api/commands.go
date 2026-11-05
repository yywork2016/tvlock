package api

import (
	"encoding/json"
	"time"

	"github.com/gin-gonic/gin"

	"kidslock/server/internal/realtime"
	"kidslock/server/internal/store"
)

var allowedCommands = map[string]bool{
	"lock":                true,
	"release_parent_lock": true,
	"verify":              true,
	"temp_unlock":         true,
	"end_temp_unlock":     true,
	"switch_child":        true,
	"capture":             true,
}

type commandReq struct {
	Type             string          `json:"type"`
	Payload          json.RawMessage `json:"payload"`
	ExpiresInSeconds int             `json:"expires_in_seconds"`
}

func (h *Handler) createCommand(c *gin.Context) {
	device, err := h.deviceForFamily(c, c.Param("id"))
	if err != nil {
		fail(c, err)
		return
	}
	var req commandReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, badRequest("invalid json body"))
		return
	}
	if !allowedCommands[req.Type] {
		fail(c, badRequest("unsupported command type"))
		return
	}
	payload := string(req.Payload)
	if payload == "" || payload == "null" {
		payload = "{}"
	}
	ttl := h.cfg.CommandTTL
	if req.ExpiresInSeconds > 0 {
		if req.ExpiresInSeconds < 30 || req.ExpiresInSeconds > 3600 {
			fail(c, badRequest("expires_in_seconds must be 30-3600"))
			return
		}
		ttl = time.Duration(req.ExpiresInSeconds) * time.Second
	}

	cmd, err := h.st.CreateCommand(device.ID, req.Type, payload, h.userFromCtx(c), ttl)
	if err != nil {
		fail(c, err)
		return
	}

	var data any
	_ = json.Unmarshal([]byte(payload), &data)
	msg := realtime.Message{
		Type:       "command." + req.Type,
		CommandID:  cmd.ID,
		Data:       data,
		ServerTime: store.TS(store.Now()),
	}
	delivered := h.hub.Send(device.ID, msg)
	if delivered {
		h.st.MarkCommandDelivered(cmd.ID)
		cmd.Status = "delivered"
	}
	h.audit("parent", h.userFromCtx(c), "device.command", device.ID, gin.H{"type": req.Type, "payload": data}, c.ClientIP())
	h.publishCommandEvent(device.ID, "created", cmd.ID, cmd.Status)

	ok(c, gin.H{
		"command_id": cmd.ID,
		"type":       cmd.Type,
		"status":     cmd.Status,
		"expires_at": cmd.ExpiresAt,
	})
}

func (h *Handler) getCommand(c *gin.Context) {
	cmd, err := h.st.Command(c.Param("id"))
	if err != nil {
		fail(c, notFound("command not found"))
		return
	}
	device, err := h.deviceForFamily(c, cmd.DeviceID)
	if err != nil {
		fail(c, err)
		return
	}
	var payload any
	_ = json.Unmarshal([]byte(cmd.PayloadJSON), &payload)
	ok(c, gin.H{"command": cmd, "payload": payload, "device_online": h.hub.Online(device.ID)})
}
