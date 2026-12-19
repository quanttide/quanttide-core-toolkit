package httpx

import (
	"net/http"
	"strings"
)

// normalizeETag 去掉可选双引号并统一大写，便于比较。
func normalizeETag(etag string) string {
	return strings.ToUpper(strings.Trim(strings.TrimSpace(etag), `"`))
}

// IfMatchOK 校验乐观并发护栏：请求未带 If-Match 或为 "*" 时放行；
// 带了但与当前 ETag 不一致时返回 false。
func IfMatchOK(r *http.Request, etag string) bool {
	im := strings.TrimSpace(r.Header.Get("If-Match"))
	if im == "" || im == "*" {
		return true
	}
	if etag == "" {
		return false
	}
	return normalizeETag(im) == normalizeETag(etag)
}

// WritePreconditionFailed 写 412 错误体。
func WritePreconditionFailed(w http.ResponseWriter, env Envelope) {
	WriteError(w, env, http.StatusPreconditionFailed, "etag_mismatch", "etag mismatch")
}
