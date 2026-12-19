package upstream_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/upstream"
)

func TestGetJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			_ = json.NewEncoder(w).Encode(map[string]any{"x": 1})
		case "/fail":
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "not_found"})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := upstream.New(upstream.Config{BaseURL: srv.URL})
	var out struct {
		X int `json:"x"`
	}
	if err := c.GetJSON(context.Background(), "/ok", &out); err != nil || out.X != 1 {
		t.Fatalf("GetJSON = %+v, %v", out, err)
	}

	err := c.GetJSON(context.Background(), "/fail", &out)
	var apiErr *upstream.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("期望 APIError，得到 %v", err)
	}
	if apiErr.StatusCode != http.StatusNotFound || apiErr.Code != "not_found" {
		t.Fatalf("APIError = %+v", apiErr)
	}
}

func TestPostJSONAndToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer secret" {
			t.Errorf("Authorization = %q", got)
		}
		var in map[string]string
		_ = json.NewDecoder(r.Body).Decode(&in)
		_ = json.NewEncoder(w).Encode(map[string]string{"echo": in["name"]})
	}))
	defer srv.Close()

	c := upstream.New(upstream.Config{BaseURL: srv.URL, Token: "secret"})
	var out struct {
		Echo string `json:"echo"`
	}
	if err := c.PostJSON(context.Background(), "/echo", map[string]string{"name": "hi"}, &out); err != nil {
		t.Fatalf("PostJSON: %v", err)
	}
	if out.Echo != "hi" {
		t.Fatalf("echo = %q", out.Echo)
	}
}

func TestTokenSourceAndFallback(t *testing.T) {
	var gotAuth, gotLegacy string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotLegacy = r.Header.Get("X-Legacy-Token")
		_ = json.NewEncoder(w).Encode(map[string]string{"ok": "1"})
	}))
	defer srv.Close()

	c := upstream.New(upstream.Config{
		BaseURL:     srv.URL,
		Token:       "legacy",
		TokenHeader: "X-Legacy-Token",
		TokenSource: func(context.Context) (string, error) { return "svc-jwt", nil },
	})
	if err := c.GetJSON(context.Background(), "/x", &map[string]string{}); err != nil {
		t.Fatal(err)
	}
	if gotAuth != "Bearer svc-jwt" || gotLegacy != "" {
		t.Fatalf("动态令牌优先失败: Authorization=%q legacy=%q", gotAuth, gotLegacy)
	}

	// 动态令牌取空时回退静态令牌头
	c = upstream.New(upstream.Config{
		BaseURL:     srv.URL,
		Token:       "legacy",
		TokenHeader: "X-Legacy-Token",
		TokenSource: func(context.Context) (string, error) { return "", nil },
	})
	if err := c.GetJSON(context.Background(), "/x", &map[string]string{}); err != nil {
		t.Fatal(err)
	}
	if gotAuth != "" || gotLegacy != "legacy" {
		t.Fatalf("回退静态令牌头失败: Authorization=%q legacy=%q", gotAuth, gotLegacy)
	}
}

func TestDoRawQueryHeaderAndError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/raw":
			if r.URL.Query().Get("workspace") != "daily" {
				t.Errorf("query = %q", r.URL.RawQuery)
			}
			if r.Header.Get("Accept") != "text/event-stream" {
				t.Errorf("Accept = %q", r.Header.Get("Accept"))
			}
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = w.Write([]byte("event: token\ndata: {}\n\n"))
		case "/raw-body":
			body, _ := io.ReadAll(r.Body)
			_, _ = w.Write(body)
		case "/nested-error":
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":{"code":"not_found","message":"工作区不存在"}}`))
		}
	}))
	defer srv.Close()

	c := upstream.New(upstream.Config{BaseURL: srv.URL})
	resp, err := c.DoRaw(context.Background(), upstream.Request{
		Method: http.MethodGet,
		Path:   "/raw",
		Query:  url.Values{"workspace": {"daily"}},
		Header: http.Header{"Accept": {"text/event-stream"}},
	})
	if err != nil {
		t.Fatalf("DoRaw: %v", err)
	}
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(raw), "event: token") {
		t.Fatalf("raw = %q", raw)
	}

	// RawBody 原样发送，不重新编码
	resp, err = c.DoRaw(context.Background(), upstream.Request{
		Method:  http.MethodPost,
		Path:    "/raw-body",
		RawBody: []byte(`{"x":1}`),
	})
	if err != nil {
		t.Fatalf("DoRaw raw body: %v", err)
	}
	echo, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if string(echo) != `{"x":1}` {
		t.Fatalf("raw body echo = %q", echo)
	}

	err = c.GetJSON(context.Background(), "/nested-error", &map[string]string{})
	var apiErr *upstream.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("期望 APIError，得到 %v", err)
	}
	if apiErr.StatusCode != http.StatusNotFound || apiErr.Code != "not_found" || apiErr.Message != "工作区不存在" {
		t.Fatalf("APIError = %+v", apiErr)
	}
}
