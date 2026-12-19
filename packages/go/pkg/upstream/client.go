// Package upstream 提供 provider 调用上游服务的统一 JSON HTTP 客户端骨架：
// 超时、Bearer 注入与错误映射。各 provider 只保留自己的 DTO 与错误映射表。
package upstream

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/config"
)

// Config 是客户端配置。
type Config struct {
	BaseURL     string        // 上游基址
	Token       string        // 可选；为空不发
	TokenHeader string        // 令牌头，默认 Authorization
	Timeout     time.Duration // 默认 5s
	HTTP        *http.Client  // 可选；给了 Timeout 时忽略其 Timeout 设置
}

// Client 是 JSON 上游客户端。
type Client struct {
	baseURL     string
	token       string
	tokenHeader string
	http        *http.Client
}

// New 创建客户端。
func New(cfg Config) *Client {
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	h := cfg.HTTP
	if h == nil {
		h = &http.Client{Timeout: timeout}
	}
	header := cfg.TokenHeader
	if header == "" {
		header = "Authorization"
	}
	return &Client{
		baseURL:     strings.TrimRight(cfg.BaseURL, "/"),
		token:       cfg.Token,
		tokenHeader: header,
		http:        h,
	}
}

// APIError 保留上游的状态码、错误码与响应体，交 handler 决定映射成
// 404/409/502/503。
type APIError struct {
	StatusCode int
	Code       string
	Message    string
	Body       []byte
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("upstream: %d %s: %s", e.StatusCode, e.Code, e.Message)
	}
	return fmt.Sprintf("upstream: status %d", e.StatusCode)
}

// Do 发起请求：body 非 nil 时按 JSON 发送，out 非 nil 时解析 JSON 响应。
// 上游非 2xx 回 *APIError。
func (c *Client) Do(ctx context.Context, method, path string, body, out any) error {
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("upstream: marshal body: %w", err)
		}
		reader = bytes.NewReader(raw)
	}

	req, err := http.NewRequestWithContext(ctx, method, config.Join(c.baseURL, path), reader)
	if err != nil {
		return fmt.Errorf("upstream: new request: %w", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.token != "" {
		value := c.token
		if strings.EqualFold(c.tokenHeader, "Authorization") && !strings.HasPrefix(strings.ToLower(value), "bearer ") {
			value = "Bearer " + value
		}
		req.Header.Set(c.tokenHeader, value)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("upstream: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		return &APIError{
			StatusCode: resp.StatusCode,
			Code:       errorCode(raw),
			Message:    string(raw),
			Body:       raw,
		}
	}

	if out == nil {
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("upstream: decode response: %w", err)
	}
	return nil
}

// GetJSON 发起 GET 并解析响应到 out。
func (c *Client) GetJSON(ctx context.Context, path string, out any) error {
	return c.Do(ctx, http.MethodGet, path, nil, out)
}

// PostJSON 发起 POST。
func (c *Client) PostJSON(ctx context.Context, path string, body, out any) error {
	return c.Do(ctx, http.MethodPost, path, body, out)
}

// errorCode 从常见错误体 {"error":"code"} 或 {"error":{"code":"..."}} 取错误码。
func errorCode(raw []byte) string {
	var flat struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(raw, &flat) == nil && flat.Error != "" {
		return flat.Error
	}
	var nested struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if json.Unmarshal(raw, &nested) == nil {
		return nested.Error.Code
	}
	return ""
}
