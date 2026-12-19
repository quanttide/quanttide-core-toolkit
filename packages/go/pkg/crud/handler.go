// Package crud 提供泛型 CRUD HTTP 处理器：把 List/Get/Create/Update/Delete
// 的样板与合并补丁语义收在一处，仓储用 repo.Repository 做缝。
//
// 各 provider 只保留领域 DTO、校验与错误文案映射，不再各写一套 CRUD handler。
package crud

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/httpx"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/repo"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage"
)

// Options 是处理器配置。
type Options[T any] struct {
	// MergePatch 为真时，PUT 按合并语义：仅覆盖请求体出现的字段。
	MergePatch bool
	// Validate 做业务校验；返回错误即 400 invalid_request。
	Validate func(*T) error
	// Envelope 选错误体形状，零值为 httpx.Flat。
	Envelope httpx.Envelope
	// Mapper 可选；未命中已知错误时用它映射，nil 时回 500 internal_error。
	Mapper httpx.ErrorMapper
}

// Handler 是某个资源的 CRUD 处理器。
type Handler[T any] struct {
	repo repo.Repository[T]
	opts Options[T]
}

// NewHandler 构造处理器。
func NewHandler[T any](r repo.Repository[T], opts Options[T]) *Handler[T] {
	return &Handler[T]{repo: r, opts: opts}
}

// Register 在 base 上挂标准 CRUD 路由：
//
//	GET    base            List
//	POST   base            Create
//	GET    base/{id}       Get
//	PUT    base/{id}       Update
//	DELETE base/{id}       Delete
func (h *Handler[T]) Register(mux *http.ServeMux, base string) {
	base = normalizeBase(base)
	mux.HandleFunc("GET "+base, h.List)
	mux.HandleFunc("POST "+base, h.Create)
	mux.HandleFunc("GET "+base+"/{id}", h.Get)
	mux.HandleFunc("PUT "+base+"/{id}", h.Update)
	mux.HandleFunc("DELETE "+base+"/{id}", h.Delete)
}

// List 返回全部实体。
func (h *Handler[T]) List(w http.ResponseWriter, _ *http.Request) {
	items, err := h.repo.List()
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, items)
}

// Create 新建实体，成功回 201。
func (h *Handler[T]) Create(w http.ResponseWriter, r *http.Request) {
	var entity T
	if err := decodeJSON(r, &entity); err != nil {
		httpx.WriteError(w, h.opts.Envelope, http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON")
		return
	}
	if err := h.validate(&entity); err != nil {
		h.writeError(w, err)
		return
	}
	created, err := h.repo.Create(&entity)
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, created)
}

// Get 按 ID 取实体。
func (h *Handler[T]) Get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	entity, err := h.repo.Get(id)
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, entity)
}

// Update 更新实体；MergePatch 为真时按补丁合并。
func (h *Handler[T]) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var entity T
	if h.opts.MergePatch {
		existing, err := h.repo.Get(id)
		if err != nil {
			h.writeError(w, err)
			return
		}
		merged, err := mergeJSON(existing, r)
		if err != nil {
			httpx.WriteError(w, h.opts.Envelope, http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON")
			return
		}
		if err := json.Unmarshal(merged, &entity); err != nil {
			httpx.WriteError(w, h.opts.Envelope, http.StatusBadRequest, "invalid_request", "合并结果无法解析")
			return
		}
	} else if err := decodeJSON(r, &entity); err != nil {
		httpx.WriteError(w, h.opts.Envelope, http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON")
		return
	}

	if err := h.validate(&entity); err != nil {
		h.writeError(w, err)
		return
	}
	updated, err := h.repo.Update(id, &entity)
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, updated)
}

// Delete 删除实体，成功回 204。
func (h *Handler[T]) Delete(w http.ResponseWriter, r *http.Request) {
	if err := h.repo.Delete(r.PathValue("id")); err != nil {
		h.writeError(w, err)
		return
	}
	httpx.WriteNoContent(w)
}

// validationError 包装 Validate 失败，映射成 400。
type validationError struct{ msg string }

func (e *validationError) Error() string { return e.msg }

func (h *Handler[T]) validate(v *T) error {
	if h.opts.Validate == nil {
		return nil
	}
	if err := h.opts.Validate(v); err != nil {
		return &validationError{msg: err.Error()}
	}
	return nil
}

func (h *Handler[T]) writeError(w http.ResponseWriter, err error) {
	var ve *validationError
	switch {
	case errors.Is(err, storage.ErrNotFound):
		httpx.WriteError(w, h.opts.Envelope, http.StatusNotFound, "not_found", "资源不存在")
	case errors.As(err, &ve):
		httpx.WriteError(w, h.opts.Envelope, http.StatusBadRequest, "invalid_request", ve.msg)
	case h.opts.Mapper != nil:
		httpx.WriteMapped(w, h.opts.Envelope, h.opts.Mapper, err)
	default:
		httpx.WriteError(w, h.opts.Envelope, http.StatusInternalServerError, "internal_error", err.Error())
	}
}

// decodeJSON 解码请求体，限制体积并拒绝尾随内容。
func decodeJSON(r *http.Request, out any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.DisallowUnknownFields()
	return dec.Decode(out)
}

// mergeJSON 把请求体作为补丁合并到现有实体的 JSON 上。
func mergeJSON(existing any, r *http.Request) ([]byte, error) {
	base, err := json.Marshal(existing)
	if err != nil {
		return nil, err
	}
	var merged map[string]json.RawMessage
	if err := json.Unmarshal(base, &merged); err != nil {
		return nil, err
	}
	var patch map[string]json.RawMessage
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&patch); err != nil {
		return nil, err
	}
	for k, v := range patch {
		merged[k] = v
	}
	return json.Marshal(merged)
}

func normalizeBase(base string) string {
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	if base == "" {
		return "/"
	}
	if !strings.HasPrefix(base, "/") {
		base = "/" + base
	}
	if base == "/" {
		return ""
	}
	return base
}
