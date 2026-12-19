// Package quanttide_core 是量潮核心标准库的 Go 实现：跨平台本地目录与标准字段。
package quanttide_core

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Storage 给出配置、数据、状态、缓存、日志、运行时六个标准目录，
// 遵循各平台规范（XDG、macOS、Windows），首次取用即创建（权限 0700）。
type Storage struct {
	app    string
	vendor string
}

// NewStorage 以应用名创建 Storage，vendor 默认 quanttide。
func NewStorage(app string, opts ...Option) *Storage {
	s := &Storage{app: app, vendor: "quanttide"}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// Option 覆写 Storage 的默认值。
type Option func(*Storage)

// WithVendor 覆写厂商名（目录层级里的上一级）。
func WithVendor(vendor string) Option {
	return func(s *Storage) { s.vendor = vendor }
}

// 六类目录。
func (s *Storage) ConfigDir() (string, error)  { return s.dir("config") }
func (s *Storage) DataDir() (string, error)    { return s.dir("data") }
func (s *Storage) StateDir() (string, error)   { return s.dir("state") }
func (s *Storage) CacheDir() (string, error)   { return s.dir("cache") }
func (s *Storage) LogDir() (string, error)     { return s.dir("log") }
func (s *Storage) RuntimeDir() (string, error) { return s.dir("runtime") }

// EnvKey 给出某类目录的覆写环境变量名：应用名大写、连字符换下划线，再拼类别。
func (s *Storage) EnvKey(category string) string {
	app := strings.ToUpper(strings.ReplaceAll(s.app, "-", "_"))
	return app + "_" + strings.ToUpper(category) + "_HOME"
}

// Dir 按类别给出目录：config / data / state / cache / log / runtime。
func (s *Storage) Dir(category string) (string, error) { return s.dir(category) }

// DefaultDir 给出某类目录的平台默认路径，不含环境变量覆写、也不创建目录。
func (s *Storage) DefaultDir(category string) string { return s.defaultDir(category) }

func (s *Storage) dir(category string) (string, error) {
	if v := os.Getenv(s.EnvKey(category)); v != "" {
		return makeDir(v)
	}
	return makeDir(s.defaultDir(category))
}

func (s *Storage) defaultDir(category string) string {
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "windows":
		appData := os.Getenv("APPDATA")
		if appData == "" {
			appData = filepath.Join(home, "AppData", "Roaming")
		}
		switch category {
		case "cache", "log":
			local := os.Getenv("LOCALAPPDATA")
			if local == "" {
				local = filepath.Join(home, "AppData", "Local")
			}
			return filepath.Join(local, s.vendor, s.app, category)
		case "runtime":
			return filepath.Join(appData, s.vendor, s.app, "runtime")
		default:
			return filepath.Join(appData, s.vendor, s.app)
		}
	case "darwin":
		switch category {
		case "config":
			return filepath.Join(home, "Library", "Application Support", s.vendor, s.app)
		case "data":
			return filepath.Join(home, "Library", "Application Support", s.vendor, s.app)
		case "cache":
			return filepath.Join(home, "Library", "Caches", s.vendor, s.app)
		case "log":
			return filepath.Join(home, "Library", "Logs", s.vendor, s.app)
		case "state":
			return filepath.Join(home, "Library", "Application Support", s.vendor, s.app, "state")
		default:
			return filepath.Join(home, "Library", "Caches", s.vendor, s.app, "runtime")
		}
	default:
		switch category {
		case "config":
			return filepath.Join(xdg("XDG_CONFIG_HOME", filepath.Join(home, ".config")), s.app)
		case "data":
			return filepath.Join(xdg("XDG_DATA_HOME", filepath.Join(home, ".local", "share")), s.vendor, s.app)
		case "state":
			return filepath.Join(xdg("XDG_STATE_HOME", filepath.Join(home, ".local", "state")), s.vendor, s.app)
		case "cache":
			return filepath.Join(xdg("XDG_CACHE_HOME", filepath.Join(home, ".cache")), s.vendor, s.app)
		case "log":
			return filepath.Join(xdg("XDG_STATE_HOME", filepath.Join(home, ".local", "state")), s.vendor, s.app, "log")
		default:
			if v := os.Getenv("XDG_RUNTIME_DIR"); v != "" {
				return filepath.Join(v, s.vendor, s.app)
			}
			return filepath.Join(xdg("XDG_CACHE_HOME", filepath.Join(home, ".cache")), s.vendor, s.app, "run")
		}
	}
}

func xdg(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func makeDir(path string) (string, error) {
	if err := os.MkdirAll(path, 0o700); err != nil {
		return "", err
	}
	// 目录已存在时 MkdirAll 不改权限，这里显式设一次；文件系统不支持时忽略。
	_ = os.Chmod(path, 0o700)
	return path, nil
}
