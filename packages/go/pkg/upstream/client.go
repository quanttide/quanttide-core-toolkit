// Package upstream 提供 provider 调用上游服务的统一 HTTP 客户端骨架：
// 超时、令牌注入、查询参数/请求头与错误映射。各 provider 只保留自己的 DTO
// 与错误映射表。
package upstream

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/config"
)

// TokenSource 提供动态令牌（如身份云 client_credentials 服务 JWT）。
type TokenSource func(ctx context.Context) (string, error)

// Config 是客户端配置。
type Config struct {
	BaseURL     string        // 上游基址
	Token       string        // 静态令牌；TokenSource 优先，取不到时回退
	TokenHeader string        // 静态令牌头，默认 Authorization；动态令牌固定走 Authorization
	TokenSource TokenSource   // 可选；动态令牌以 Authorization: Bearer 发送
	Timeout     time.Duration // 默认 5s（未给 HTTP 时用它建 http.Client）
	HTTP        *http.Client  // 可选；给了则按原样使用（流式响应不设超时）
}

// Client 是上游 JSON 客户端。
type Client struct {
	baseURL     string
	token       string
	tokenHeader string
	tokenSource TokenSource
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
		tokenSource: cfg.TokenSource,
		http:        h,
	}
}

// Request 描述一次上游请求。
type Request struct {
	Method  string      // HTTP 方法；空串按 GET
	Path    string      // 相对路径，可含前导斜杠
	Query   url.Values  // 可选查询参数
	Body    any         // 非 nil 时按 JSON 发送
	RawBody []byte      // 原始请求体（优先于 Body，不重新编码）
	Header  http.Header // 可选额外请求头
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

// DoRaw 发起请求并返回原始响应；非 2xx 时读取并关闭响应体，返回 *APIError。
// 成功时调用方负责关闭返回的响应体（流式响应用这个入口）。
func (c *Client) DoRaw(ctx context.Context, req Request) (*http.Response, error) {
	method := req.Method
	if method == "" {
		method = http.MethodGet
	}
	var reader io.Reader
	switch {
	case req.RawBody != nil:
		reader = bytes.NewReader(req.RawBody)
	case req.Body != nil:
		raw, err := json.Marshal(req.Body)
		if err != nil {
			return nil, fmt.Errorf("upstream: marshal body: %w", err)
		}
		reader = bytes.NewReader(raw)
	}

	target := config.Join(c.baseURL, req.Path)
	if len(req.Query) > 0 {
		sep := "?"
		if strings.Contains(target, "?") {
			sep = "&"
		}
		target += sep + req.Query.Encode()
	}
	httpReq, err := http.NewRequestWithContext(ctx, method, target, reader)
	if err != nil {
		return nil, fmt.Errorf("upstream: new request: %w", err)
	}
	if req.Body != nil || req.RawBody != nil {
		httpReq.Header.Set("Content-Type", "application/json")
	}
	for key, values := range req.Header {
		for _, value := range values {
			httpReq.Header.Add(key, value)
		}
	}
	if err := c.applyAuth(ctx, httpReq); err != nil {
		return nil, err
	}

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("upstream: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		resp.Body.Close()
		return nil, parseAPIError(resp.StatusCode, raw)
	}
	return resp, nil
}

// DoJSON 发起请求并把成功响应解析为 JSON 到 out；out 为 nil 时丢弃响应体。
func (c *Client) DoJSON(ctx context.Context, req Request, out any) error {
	resp, err := c.DoRaw(ctx, req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if out == nil {
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("upstream: decode response: %w", err)
	}
	return nil
}

// Do 发起请求：body 非 nil 时按 JSON 发送，out 非 nil 时解析 JSON 响应。
// 上游非 2xx 回 *APIError。
func (c *Client) Do(ctx context.Context, method, path string, body, out any) error {
	return c.DoJSON(ctx, Request{Method: method, Path: path, Body: body}, out)
}

// GetJSON 发起 GET 并解析响应到 out。
func (c *Client) GetJSON(ctx context.Context, path string, out any) error {
	return c.Do(ctx, http.MethodGet, path, nil, out)
}

// PostJSON 发起 POST。
func (c *Client) PostJSON(ctx context.Context, path string, body, out any) error {
	return c.Do(ctx, http.MethodPost, path, body, out)
}

// applyAuth 写凭据头：有动态令牌源时优先 Authorization: Bearer；
// 取不到令牌时回退到静态 Token（按 TokenHeader 发送）。
func (c *Client) applyAuth(ctx context.Context, req *http.Request) error {
	if c.tokenSource != nil {
		token, err := c.tokenSource(ctx)
		if err != nil {
			return err
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
			return nil
		}
	}
	if c.token != "" {
		value := c.token
		if strings.EqualFold(c.tokenHeader, "Authorization") && !strings.HasPrefix(strings.ToLower(value), "bearer ") {
			value = "Bearer " + value
		}
		req.Header.Set(c.tokenHeader, value)
	}
	return nil
}

// parseAPIError 解析错误响应：兼容 {"error":"code"} 与
// {"error":{"code":"...","message":"..."}} 两种错误体，取不到时回原始响应文本。
func parseAPIError(status int, raw []byte) *APIError {
	e := &APIError{StatusCode: status, Body: raw}
	var nested struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(raw, &nested) == nil && (nested.Error.Code != "" || nested.Error.Message != "") {
		e.Code = nested.Error.Code
		e.Message = nested.Error.Message
		if e.Message == "" {
			e.Message = strings.TrimSpace(string(raw))
		}
		return e
	}
	var flat struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(raw, &flat) == nil && flat.Error != "" {
		e.Code = flat.Error
		e.Message = strings.TrimSpace(string(raw))
		return e
	}
	text := strings.TrimSpace(string(raw))
	e.Code = text
	e.Message = text
	if len(e.Message) > 4096 {
		e.Message = e.Message[:4096]
	}
	return e
}
