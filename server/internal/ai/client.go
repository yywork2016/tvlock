// Package ai 提供 AI 出题 / 审题能力，走 OpenAI 兼容的 chat/completions 协议。
// 默认预设为 DeepSeek；任何兼容该协议的服务（含本地 Ollama、通义、Kimi）
// 只要改 BaseURL / Model 即可接入，不需要改业务代码。
//
// 安全约定：API Key 只在进程内存中，从环境变量注入；不落库、不写日志、
// 不出现在任何 HTTP 响应里。题目与解析会发送给所配置的服务，审题/出题前
// 家长应知悉这一点。
package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"kidslock/server/internal/config"
)

type Client struct {
	HTTP    *http.Client
	BaseURL string
	APIKey  string
	Model   string
}

func New(cfg config.Config) *Client {
	timeout := time.Duration(cfg.AITimeoutSec) * time.Second
	if timeout <= 0 {
		timeout = 90 * time.Second
	}
	return &Client{
		HTTP:    &http.Client{Timeout: timeout},
		BaseURL: strings.TrimRight(cfg.DeepSeekBaseURL, "/"),
		APIKey:  cfg.DeepSeekAPIKey,
		Model:   cfg.DeepSeekModel,
	}
}

func (c *Client) endpoint() string {
	if strings.HasSuffix(c.BaseURL, "/chat/completions") {
		return c.BaseURL
	}
	return c.BaseURL + "/chat/completions"
}

// Ready 只暴露「是否已配置」，不返回密钥内容。
func (c *Client) Ready() bool { return c != nil && c.APIKey != "" && c.BaseURL != "" }

func (c *Client) ModelName() string {
	if c == nil || c.Model == "" {
		return "deepseek-chat"
	}
	return c.Model
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model          string          `json:"model"`
	Messages       []chatMessage   `json:"messages"`
	Temperature    float64         `json:"temperature"`
	Stream         bool            `json:"stream"`
	ResponseFormat json.RawMessage `json:"response_format"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error"`
}

// chatJSON 调用模型并要求返回 JSON 对象，解析到 out。
// 模型偶尔会用 ```json 包裹内容，这里做一次容错清洗。
func (c *Client) chatJSON(ctx context.Context, system, user string, temperature float64, out any) error {
	if !c.Ready() {
		return fmt.Errorf("AI service is not configured")
	}
	body, err := json.Marshal(chatRequest{
		Model:          c.ModelName(),
		Messages:       []chatMessage{{Role: "system", Content: system}, {Role: "user", Content: user}},
		Temperature:    temperature,
		Stream:         false,
		ResponseFormat: json.RawMessage(`{"type":"json_object"}`),
	})
	if err != nil {
		return fmt.Errorf("encode AI request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint(), bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build AI request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.APIKey)

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("AI request failed: %w", err)
	}
	defer resp.Body.Close()
	// 限制读取量，避免异常响应把内存打满。
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return fmt.Errorf("read AI response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("AI service returned HTTP %d: %s", resp.StatusCode, truncate(string(raw), 300))
	}
	var cr chatResponse
	if err := json.Unmarshal(raw, &cr); err != nil {
		return fmt.Errorf("decode AI response: %w", err)
	}
	if cr.Error != nil && cr.Error.Message != "" {
		return fmt.Errorf("AI service error: %s", truncate(cr.Error.Message, 200))
	}
	if len(cr.Choices) == 0 || strings.TrimSpace(cr.Choices[0].Message.Content) == "" {
		return fmt.Errorf("AI service returned an empty completion")
	}
	content := stripCodeFence(cr.Choices[0].Message.Content)
	if err := json.Unmarshal([]byte(content), out); err != nil {
		return fmt.Errorf("AI returned invalid JSON: %w", err)
	}
	return nil
}

func stripCodeFence(s string) string {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "```") {
		return s
	}
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[i+1:]
	}
	s = strings.TrimSpace(s)
	if j := strings.LastIndex(s, "```"); j >= 0 {
		s = strings.TrimSpace(s[:j])
	}
	return s
}

func truncate(s string, n int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len([]rune(s)) <= n {
		return s
	}
	return string([]rune(s)[:n]) + "..."
}
