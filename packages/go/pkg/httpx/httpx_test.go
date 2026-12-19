package httpx_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/httpx"
)

func TestWriteError(t *testing.T) {
	cases := []struct {
		name string
		env  httpx.Envelope
		want string
	}{
		{"flat", httpx.Flat, `{"error":"not_found"}` + "\n"},
		{"nested", httpx.Nested, `{"error":{"code":"not_found","message":"资源不存在"}}` + "\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			httpx.WriteError(rec, tc.env, http.StatusNotFound, "not_found", "资源不存在")
			if rec.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want 404", rec.Code)
			}
			if got := rec.Body.String(); got != tc.want {
				t.Fatalf("body = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestWriteJSONNoContent(t *testing.T) {
	rec := httptest.NewRecorder()
	httpx.WriteJSON(rec, http.StatusNoContent, map[string]string{"x": "y"})
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("204 不应有 body，got %q", rec.Body.String())
	}
}

func TestWriteMappedNil(t *testing.T) {
	rec := httptest.NewRecorder()
	httpx.WriteMapped(rec, httpx.Flat, nil, errString("boom"))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
}

func TestWriteMapped(t *testing.T) {
	rec := httptest.NewRecorder()
	httpx.WriteMapped(rec, httpx.Flat, mapperFunc(func(error) (int, string, string) {
		return http.StatusTeapot, "teapot", "short and stout"
	}), errString("x"))
	if rec.Code != http.StatusTeapot {
		t.Fatalf("status = %d, want 418", rec.Code)
	}
}

func TestCORS(t *testing.T) {
	cases := []struct {
		name     string
		allowed  []string
		origin   string
		wantCode int
		wantACAO string
	}{
		{"exact allow", []string{"https://a.example"}, "https://a.example", 204, "https://a.example"},
		{"deny other", []string{"https://a.example"}, "https://evil.example", 403, ""},
		{"empty allowlist echoes", nil, "https://any.example", 204, "https://any.example"},
		{"localhost allowed", []string{"https://a.example"}, "http://localhost:3000", 204, "http://localhost:3000"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cors := httpx.CORS{AllowedOrigins: tc.allowed}
			req := httptest.NewRequest(http.MethodOptions, "/", nil)
			req.Header.Set("Origin", tc.origin)
			rec := httptest.NewRecorder()
			cors.Preflight(rec, req)
			if rec.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantCode)
			}
			if got := rec.Header().Get("Access-Control-Allow-Origin"); got != tc.wantACAO {
				t.Fatalf("ACAO = %q, want %q", got, tc.wantACAO)
			}
		})
	}
}

func TestCORSPreflightEnvelope(t *testing.T) {
	cors := httpx.CORS{
		AllowedOrigins: []string{"https://a.example"},
		Envelope:       httpx.Nested,
	}
	req := httptest.NewRequest(http.MethodOptions, "/", nil)
	req.Header.Set("Origin", "https://evil.example")
	rec := httptest.NewRecorder()
	cors.Preflight(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
	want := `{"error":{"code":"forbidden","message":"origin 不在白名单"}}` + "\n"
	if got := rec.Body.String(); got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
}

func TestCORSMiddlewareOptions(t *testing.T) {
	cors := httpx.CORS{
		AllowedOrigins: []string{"https://a.example"},
		AllowHeaders:   []string{"Authorization", "X-Qtcloud-Tenant"},
	}
	h := cors.Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Fatal("OPTIONS 应被中间件短路")
	}))
	req := httptest.NewRequest(http.MethodOptions, "/apps", nil)
	req.Header.Set("Origin", "https://a.example")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Headers"); got != "Authorization, X-Qtcloud-Tenant" {
		t.Fatalf("Allow-Headers = %q", got)
	}
}

func TestIfMatchOK(t *testing.T) {
	cases := []struct {
		name   string
		header string
		etag   string
		want   bool
	}{
		{"no header", "", `"ABC"`, true},
		{"star", "*", `"ABC"`, true},
		{"match quoted", `"abc"`, `"ABC"`, true},
		{"match raw", `ABC`, `"ABC"`, true},
		{"mismatch", `"DEF"`, `"ABC"`, false},
		{"empty etag", `"ABC"`, "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPut, "/", nil)
			if tc.header != "" {
				req.Header.Set("If-Match", tc.header)
			}
			if got := httpx.IfMatchOK(req, tc.etag); got != tc.want {
				t.Fatalf("IfMatchOK = %v, want %v", got, tc.want)
			}
		})
	}
}

type errString string

func (e errString) Error() string { return string(e) }

type mapperFunc func(error) (int, string, string)

func (f mapperFunc) Map(err error) (int, string, string) { return f(err) }
