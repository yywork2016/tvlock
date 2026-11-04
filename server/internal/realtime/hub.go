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
	clients map[string]*Client
}

func NewHub() *Hub {
	return &Hub{clients: map[string]*Client{}}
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
