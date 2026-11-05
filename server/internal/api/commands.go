package api

import (
	"encoding/json"
	"strings"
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
	ClientRequestID  string          `json:"client_request_id"`
}

// clientRequestKey 只允许可打印的安全字符，避免把任意长的内容写进唯一索引。
func clientRequestKey(raw string) (string, error) {
	key := strings.TrimSpace(raw)
	if key == "" {
		return "", nil
	}
	if len(key) > 128 {
		return "", badRequest("client_request_id too long")
	}
	for _, r := range key {
		if !(r >= 'a' && r <= 'z') && !(r >= 'A' && r <= 'Z') && !(r >= '0' && r <= '9') && r != '_' && r != '-' {
			return "", badRequest("client_request_id contains invalid characters")
		}
	}
	return key, nil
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
	if req.Type == "capture" && !h.requireFeature(c, "remote_capture") {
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

	requestKey, err := clientRequestKey(req.ClientRequestID)
	if err != nil {
		fail(c, err)
		return
	}
	cmd, duplicate, err := h.st.CreateCommand(device.ID, req.Type, payload, h.userFromCtx(c), requestKey, ttl)
	if err != nil {
		fail(c, err)
		return
	}
	if duplicate {
		// 幂等重放：只回原来的指令，不再向设备推送、不再广播，避免重复执行。
		ok(c, gin.H{
			"command_id":        cmd.ID,
			"type":              cmd.Type,
			"status":            cmd.Status,
			"expires_at":        cmd.ExpiresAt,
			"duplicate":         true,
			"client_request_id": cmd.ClientRequestID,
		})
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
		"command_id":        cmd.ID,
		"type":              cmd.Type,
		"status":            cmd.Status,
		"expires_at":        cmd.ExpiresAt,
		"client_request_id": cmd.ClientRequestID,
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
	var payload, result any
	_ = json.Unmarshal([]byte(cmd.PayloadJSON), &payload)
	if cmd.ResultJSON != "" {
		_ = json.Unmarshal([]byte(cmd.ResultJSON), &result)
	}
	ok(c, gin.H{
		"command":       cmd,
		"payload":       payload,
		"result":        result,
		"device_online": h.hub.Online(device.ID),
	})
}
