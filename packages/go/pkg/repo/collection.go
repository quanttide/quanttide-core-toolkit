package repo

import (
	"encoding/json"
	"fmt"

	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage"
)

// Collection 是某个集合的泛型仓储，实体需带 JSON 字段 "id"。
type Collection[T any] struct {
	st   storage.Storage
	name string
}

// NewCollection 构造集合仓储。
func NewCollection[T any](st storage.Storage, name string) *Collection[T] {
	return &Collection[T]{st: st, name: name}
}

// List 返回集合内全部实体；集合为空时回空切片而非 nil。
func (c *Collection[T]) List() ([]*T, error) {
	raw, err := c.st.List(c.name)
	if err != nil {
		return nil, err
	}
	out := make([]*T, 0)
	if len(raw) == 0 {
		return out, nil
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("repo: 解析集合 %s: %w", c.name, err)
	}
	return out, nil
}

// Get 按 ID 取实体；不存在时原样返回 storage.ErrNotFound。
func (c *Collection[T]) Get(id string) (*T, error) {
	raw, err := c.st.Get(c.name, id)
	if err != nil {
		return nil, err
	}
	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("repo: 解析 %s/%s: %w", c.name, id, err)
	}
	return &out, nil
}

// Create 分配新 ID、写回实体（ID 注入 JSON），返回带 ID 的副本。
func (c *Collection[T]) Create(v *T) (*T, error) {
	id := storage.NewID()
	raw, err := withID(v, id)
	if err != nil {
		return nil, err
	}
	if err := c.st.Put(c.name, id, raw); err != nil {
		return nil, err
	}
	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("repo: 解析新建实体: %w", err)
	}
	return &out, nil
}

// Update 覆盖已存在实体；不存在报 storage.ErrNotFound。
func (c *Collection[T]) Update(id string, v *T) (*T, error) {
	if _, err := c.st.Get(c.name, id); err != nil {
		return nil, err
	}
	raw, err := withID(v, id)
	if err != nil {
		return nil, err
	}
	if err := c.st.Put(c.name, id, raw); err != nil {
		return nil, err
	}
	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("repo: 解析更新实体: %w", err)
	}
	return &out, nil
}

// Put 按指定 ID 写入（不存在则建），供种子或自定义键使用。
func (c *Collection[T]) Put(id string, v *T) error {
	raw, err := withID(v, id)
	if err != nil {
		return err
	}
	return c.st.Put(c.name, id, raw)
}

// Delete 删除实体；不存在报 storage.ErrNotFound。
func (c *Collection[T]) Delete(id string) error {
	return c.st.Delete(c.name, id)
}

// withID 把实体编成 JSON 对象并写入 "id" 字段。
func withID[T any](v *T, id string) ([]byte, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("repo: 编码实体: %w", err)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("repo: 实体不是 JSON 对象: %w", err)
	}
	idJSON, err := json.Marshal(id)
	if err != nil {
		return nil, err
	}
	m["id"] = idJSON
	return json.Marshal(m)
}
