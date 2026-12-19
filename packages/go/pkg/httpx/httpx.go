// Package httpx 提供 provider 的 HTTP 响应与错误体统一封装。
//
// 各服务只引入本包，不再各自写 writeJSON / writeError。错误体有两种对外形状，
// 由各服务按既有契约选一种，升级不改线上响应：
//
//   - Flat：{"error":"<code>"}，对齐 qtclass。
//   - Nested：{"error":{"code","message"}}，对齐 qtcloud。
package httpx

import (
	"encoding/json"
	"net/http"
)

// Envelope 是错误体的形状。
type Envelope int

const (
	// Flat 是 {"error":"<code>"}。
	Flat Envelope = iota
	// Nested 是 {"error":{"code","message"}}。
	Nested
)

// WriteJSON 写入 JSON 响应（含 Content-Type）并结束请求。
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if status == http.StatusNoContent {
		return
	}
	_ = json.NewEncoder(w).Encode(v)
}

// WriteRaw 原样写入一段字节（已是合法 JSON 或自定义内容），不重新编码。
func WriteRaw(w http.ResponseWriter, status int, contentType string, raw []byte) {
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(status)
	_, _ = w.Write(raw)
}

// WriteError 按 Envelope 写错误体。Flat 只发 code；Nested 发 code 与 message。
func WriteError(w http.ResponseWriter, env Envelope, status int, code, message string) {
	if env == Nested {
		WriteJSON(w, status, map[string]any{
			"error": map[string]string{"code": code, "message": message},
		})
		return
	}
	WriteJSON(w, status, map[string]string{"error": code})
}

// WriteNoContent 写 204。
func WriteNoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

// ErrorMapper 把错误映射成 HTTP 状态码与错误码、文案。
//
// quanttide-auth-toolkit 的 identity.ErrorMapper 的 Map 方法签名与本接口一致，
// 可直接作为实现传入；core 因此不必 import 任何 toolkit。
type ErrorMapper interface {
	Map(err error) (status int, code, message string)
}

// WriteMapped 用 mapper 映射错误并写错误体；mapper 为 nil 时回 500 internal_error。
func WriteMapped(w http.ResponseWriter, env Envelope, mapper ErrorMapper, err error) {
	if mapper == nil {
		WriteError(w, env, http.StatusInternalServerError, "internal_error", errText(err))
		return
	}
	status, code, message := mapper.Map(err)
	WriteError(w, env, status, code, message)
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
