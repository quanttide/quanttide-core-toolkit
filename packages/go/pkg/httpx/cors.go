package httpx

import (
	"net/http"
	"net/url"
	"strings"
)

// CORS 是跨域响应的统一配置。
//
// AllowedOrigins 为空时回显任意 Origin（对齐 qtclass 的开发口径）；
// 非空时做精确匹配，并始终放行 localhost / 127.0.0.1。
// CORS 只是浏览器同源策略的配套，不是安全边界，鉴权仍靠凭据本身。
type CORS struct {
	AllowedOrigins []string
	AllowHeaders   []string
	AllowMethods   []string
	MaxAge         string
	Envelope       Envelope // 预检 403 的错误体形状，零值为 Flat
}

func (c CORS) headers() []string {
	if len(c.AllowHeaders) > 0 {
		return c.AllowHeaders
	}
	return []string{"Authorization", "Content-Type", "If-Match"}
}

func (c CORS) methods() string {
	if len(c.AllowMethods) > 0 {
		return strings.Join(c.AllowMethods, ", ")
	}
	return "GET, POST, PUT, PATCH, DELETE, OPTIONS"
}

func (c CORS) maxAge() string {
	if c.MaxAge != "" {
		return c.MaxAge
	}
	return "600"
}

// originAllowed 判定来源是否放行。
func (c CORS) originAllowed(origin string) bool {
	if origin == "" {
		return false
	}
	if len(c.AllowedOrigins) == 0 {
		return true
	}
	for _, o := range c.AllowedOrigins {
		if o == origin {
			return true
		}
	}
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	host := u.Hostname()
	return host == "localhost" || host == "127.0.0.1"
}

// apply 在来源放行时写回跨域头。
func (c CORS) apply(w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	if !c.originAllowed(origin) {
		return
	}
	w.Header().Set("Access-Control-Allow-Origin", origin)
	w.Header().Add("Vary", "Origin")
	w.Header().Set("Access-Control-Allow-Methods", c.methods())
	w.Header().Set("Access-Control-Allow-Headers", strings.Join(c.headers(), ", "))
	w.Header().Set("Access-Control-Max-Age", c.maxAge())
}

// Preflight 处理 OPTIONS 预检：来源不在白名单回 403，否则回 204。
func (c CORS) Preflight(w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	if origin != "" && !c.originAllowed(origin) {
		WriteError(w, c.Envelope, http.StatusForbidden, "forbidden", "origin 不在白名单")
		return
	}
	c.apply(w, r)
	w.WriteHeader(http.StatusNoContent)
}

// Middleware 为每个响应写跨域头，并短路 OPTIONS 预检。
func (c CORS) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			c.Preflight(w, r)
			return
		}
		c.apply(w, r)
		next.ServeHTTP(w, r)
	})
}
