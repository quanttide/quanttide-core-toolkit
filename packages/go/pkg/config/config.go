// Package config 提供环境变量读取与网关基址派生，取代各服务自写的 getEnv。
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Env 是环境变量读取器；变量查找可注入，便于测试。
type Env struct {
	lookup func(string) (string, bool)
}

// OS 返回读进程环境变量的 Env。
func OS() Env {
	return Env{lookup: os.LookupEnv}
}

// FromMap 用给定映射构造 Env（测试用）。
func FromMap(m map[string]string) Env {
	return Env{lookup: func(key string) (string, bool) {
		v, ok := m[key]
		return v, ok
	}}
}

func (e Env) get(key string) (string, bool) {
	if e.lookup == nil {
		return "", false
	}
	return e.lookup(key)
}

// String 读字符串，缺失或空串时返回 fallback。
func (e Env) String(key, fallback string) string {
	if v, ok := e.get(key); ok && v != "" {
		return v
	}
	return fallback
}

// Required 读必填字符串，缺失或空串时报错。
func (e Env) Required(key string) (string, error) {
	v, ok := e.get(key)
	if !ok || v == "" {
		return "", fmt.Errorf("config: 缺少必填环境变量 %s", key)
	}
	return v, nil
}

// Bool 读布尔，解析失败回 fallback。
func (e Env) Bool(key string, fallback bool) bool {
	if v, ok := e.get(key); ok && v != "" {
		if b, err := strconv.ParseBool(strings.TrimSpace(v)); err == nil {
			return b
		}
	}
	return fallback
}

// Int 读整数，解析失败回 fallback。
func (e Env) Int(key string, fallback int) int {
	if v, ok := e.get(key); ok && v != "" {
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			return n
		}
	}
	return fallback
}

// Duration 读时长（time.ParseDuration 口径，如 "5s"），解析失败回 fallback。
func (e Env) Duration(key string, fallback time.Duration) time.Duration {
	if v, ok := e.get(key); ok && v != "" {
		if d, err := time.ParseDuration(strings.TrimSpace(v)); err == nil {
			return d
		}
	}
	return fallback
}

// BaseURL 读基址并去尾斜杠，缺失时返回 fallback（同样去尾斜杠）。
func (e Env) BaseURL(key, fallback string) string {
	return strings.TrimRight(e.String(key, fallback), "/")
}

// Join 拼接基址与路径：去基址尾斜杠、去路径前斜杠，空段直接返回另一段。
// 基址为空时原样返回路径（保留其前导斜杠）。
func Join(base, path string) string {
	base = strings.TrimRight(base, "/")
	if base == "" {
		return path
	}
	path = strings.TrimLeft(path, "/")
	if path == "" {
		return base
	}
	return base + "/" + path
}
