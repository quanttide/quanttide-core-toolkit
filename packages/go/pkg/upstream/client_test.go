package upstream_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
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
