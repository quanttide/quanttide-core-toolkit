// Package memory 提供不落盘的泛型仓储，供测试、示例与无持久化需求的服务使用。
package memory

import (
	"encoding/json"
	"fmt"
	"sync"

	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage"
)

// Collection 是内存版集合仓储，实体需带 JSON 字段 "id"。
type Collection[T any] struct {
	mu     sync.RWMutex
	data   map[string]*T
	seq    int
	prefix string
}

// NewCollection 构造内存仓储；prefix 用于生成自增 ID（如 "class" → "class-1"）。
func NewCollection[T any](prefix string) *Collection[T] {
	return &Collection[T]{data: map[string]*T{}, seq: 1, prefix: prefix}
}

// List 返回全部实体。
func (c *Collection[T]) List() ([]*T, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]*T, 0, len(c.data))
	for _, v := range c.data {
		out = append(out, v)
	}
	return out, nil
}

// Get 按 ID 取实体；不存在报 storage.ErrNotFound。
func (c *Collection[T]) Get(id string) (*T, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.data[id]
	if !ok {
		return nil, fmt.Errorf("memory: %s: %w", id, storage.ErrNotFound)
	}
	return v, nil
}

// Create 分配自增 ID 并存入，返回带 ID 的副本。
func (c *Collection[T]) Create(v *T) (*T, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	id := fmt.Sprintf("%s-%d", c.prefix, c.seq)
	c.seq++
	out, err := cloneWithID(v, id)
	if err != nil {
		return nil, err
	}
	c.data[id] = out
	return out, nil
}

// Update 覆盖已存在实体；不存在报 storage.ErrNotFound。
func (c *Collection[T]) Update(id string, v *T) (*T, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.data[id]; !ok {
		return nil, fmt.Errorf("memory: %s: %w", id, storage.ErrNotFound)
	}
	out, err := cloneWithID(v, id)
	if err != nil {
		return nil, err
	}
	c.data[id] = out
	return out, nil
}

// Put 按指定 ID 写入（不存在则建）。
func (c *Collection[T]) Put(id string, v *T) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	out, err := cloneWithID(v, id)
	if err != nil {
		return err
	}
	c.data[id] = out
	return nil
}

// Delete 删除实体；不存在报 storage.ErrNotFound。
func (c *Collection[T]) Delete(id string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.data[id]; !ok {
		return fmt.Errorf("memory: %s: %w", id, storage.ErrNotFound)
	}
	delete(c.data, id)
	return nil
}

func cloneWithID[T any](v *T, id string) (*T, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("memory: 编码实体: %w", err)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("memory: 实体不是 JSON 对象: %w", err)
	}
	idJSON, _ := json.Marshal(id)
	m["id"] = idJSON
	merged, err := json.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("memory: 编码实体: %w", err)
	}
	var out T
	if err := json.Unmarshal(merged, &out); err != nil {
		return nil, fmt.Errorf("memory: 解码实体: %w", err)
	}
	return &out, nil
}
