package realtime

import (
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Message 是服务端 → 设备的统一 WS 消息结构。
type Message struct {
	Type       string `json:"type"`
	CommandID  string `json:"command_id,omitempty"`
	Data       any    `json:"data,omitempty"`
	ServerTime string `json:"server_time,omitempty"`
}

type Client struct {
	DeviceID string
	FamilyID string // 仅家长连接使用；设备连接为空
	conn     *websocket.Conn
	send     chan []byte
	mu       sync.Mutex
	closed   bool
}

// Close 幂等关闭，避免重复 close(send) 触发 panic。
func (c *Client) Close() {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.closed = true
	close(c.send)
	c.mu.Unlock()
	_ = c.conn.Close()
}

func (c *Client) trySend(payload []byte) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return false
	}
	select {
	case c.send <- payload:
		return true
	default:
		return false
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()
	for {
		select {
		case payload, ok := <-c.send:
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.TextMessage, payload); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

type Hub struct {
	mu      sync.RWMutex
	clients map[string]*Client              // deviceID -> 设备长连接（每台设备一条）
	parents map[string]map[*Client]struct{} // familyID -> 家长长连接（可多路）
}

func NewHub() *Hub {
	return &Hub{
		clients: map[string]*Client{},
		parents: map[string]map[*Client]struct{}{},
	}
}

func (h *Hub) Register(deviceID string, conn *websocket.Conn) *Client {
	c := &Client{DeviceID: deviceID, conn: conn, send: make(chan []byte, 32)}

	h.mu.Lock()
	old := h.clients[deviceID]
	h.clients[deviceID] = c
	h.mu.Unlock()
	if old != nil {
		old.Close()
	}

	go c.writePump()
	return c
}

func (h *Hub) Unregister(c *Client) {
	h.mu.Lock()
	if h.clients[c.DeviceID] == c {
		delete(h.clients, c.DeviceID)
	}
	h.mu.Unlock()
	c.Close()
}

// DisconnectDevice 主动断开指定设备的长连接并立即从在线表移除，
// 用于家长解绑/吊销后阻止旧令牌连接继续上报状态或接收指令。
func (h *Hub) DisconnectDevice(deviceID string) {
	h.mu.Lock()
	c := h.clients[deviceID]
	delete(h.clients, deviceID)
	h.mu.Unlock()
	if c != nil {
		c.Close()
	}
}

func (h *Hub) Online(deviceID string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	_, ok := h.clients[deviceID]
	return ok
}

// OnlineCount 返回当前保持 WS 连接的设备数，供运营总览统计。
func (h *Hub) OnlineCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// RegisterParent 允许同一家庭多个家长端同时订阅状态变更。
func (h *Hub) RegisterParent(familyID string, conn *websocket.Conn) *Client {
	c := &Client{FamilyID: familyID, conn: conn, send: make(chan []byte, 32)}
	h.mu.Lock()
	if h.parents[familyID] == nil {
		h.parents[familyID] = map[*Client]struct{}{}
	}
	h.parents[familyID][c] = struct{}{}
	h.mu.Unlock()
	go c.writePump()
	return c
}

func (h *Hub) UnregisterParent(c *Client) {
	h.mu.Lock()
	if group := h.parents[c.FamilyID]; group != nil {
		delete(group, c)
		if len(group) == 0 {
			delete(h.parents, c.FamilyID)
		}
	}
	h.mu.Unlock()
	c.Close()
}

// BroadcastFamily 把服务端事件推给该家庭所有在线家长端，返回实际送达数。
func (h *Hub) BroadcastFamily(familyID string, msg Message) int {
	payload, err := json.Marshal(msg)
	if err != nil {
		log.Printf("ws parent marshal failed: %v", err)
		return 0
	}
	h.mu.RLock()
	group := h.parents[familyID]
	targets := make([]*Client, 0, len(group))
	for c := range group {
		targets = append(targets, c)
	}
	h.mu.RUnlock()

	sent := 0
	for _, c := range targets {
		if c.trySend(payload) {
			sent++
		}
	}
	return sent
}

func (h *Hub) ParentCount(familyID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.parents[familyID])
}

// Send 向指定设备推送消息；设备不在线时返回 false，由调用方决定是否重试。
func (h *Hub) Send(deviceID string, msg Message) bool {
	payload, err := json.Marshal(msg)
	if err != nil {
		log.Printf("ws marshal failed: %v", err)
		return false
	}
	h.mu.RLock()
	c := h.clients[deviceID]
	h.mu.RUnlock()
	if c == nil {
		return false
	}
	return c.trySend(payload)
}

// SendTo 向单个连接（家长或设备）发消息，用于连接建立后的首帧快照。
func (h *Hub) SendTo(c *Client, msg Message) bool {
	payload, err := json.Marshal(msg)
	if err != nil {
		log.Printf("ws marshal failed: %v", err)
		return false
	}
	return c.trySend(payload)
}
