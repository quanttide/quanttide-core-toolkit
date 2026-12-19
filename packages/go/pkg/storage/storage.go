// Package storage 提供 provider 的统一持久层抽象与内建 file 驱动。
//
// 持久层统一叫 Storage（不用 store——它是零售领域词）。接口分两面对外：
//
//   - 集合面（List/Get/Create/Update/Put/Delete）：键映射为 <集合>/<id>.json；
//   - 对象面（GetObject/StatObject/PutObject/PutObjectIfMatch/DeleteObject/
//     DeletePrefix/ListObjects）：键即对象键，按前缀读写与列举。
//
// 对象存储会失联，「读不到」与「读到空」必须在接口层分开表达：
// 缺键报 ErrNotFound，乐观锁冲突报 ErrETagMismatch，其余错误一律上抛。
//
// OSS 驱动在独立子包 storage/oss，避免给纯本地服务引入 SDK 依赖。用它时
// blank import 一下即可让 New 认得 oss：
//
//	import (
//	    "github.com/.../packages/go/pkg/storage"
//	    _ "github.com/.../packages/go/pkg/storage/oss"
//	)
//	s, _ := storage.New(storage.Config{Driver: "oss", Path: "bucket"})
package storage

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// ErrNotFound 表示键不存在。
var ErrNotFound = errors.New("storage: not found")

// ErrETagMismatch 表示乐观锁校验失败（If-Match 与当前对象 ETag 不符）。
var ErrETagMismatch = errors.New("storage: etag mismatch")

// Object 是一个对象（或一条记录）的键与元信息。
type Object struct {
	Key       string    // 完整对象键，不含桶名/根目录
	Size      int64     // 字节数
	ETag      string    // 对象 ETag（大写十六进制）；目录占位为空
	UpdatedAt time.Time // 最后修改时间
}

// Listing 是一次列举的结果：对象与子前缀分开给。
//
// Delimiter 为空时递归列出全部对象（Prefixes 为空）；Delimiter 为 "/" 时只列
// 当前这层，下一层以子前缀落在 Prefixes（都以 / 结尾）。
type Listing struct {
	Objects  []Object
	Prefixes []string
}

// Storage 是持久层的统一接口。
type Storage interface {
	List(collection string) ([]byte, error)
	Get(collection, id string) ([]byte, error)
	Create(collection string, data []byte) (id string, err error)
	Update(collection, id string, data []byte) error
	Put(collection, id string, data []byte) error
	Delete(collection, id string) error

	GetObject(key string) ([]byte, error)
	StatObject(key string) (Object, error)
	PutObject(key string, data []byte) error
	PutObjectIfMatch(key string, data []byte, ifMatch string) (Object, error)
	DeleteObject(key string) error
	DeletePrefix(prefix string) error
	ListObjects(prefix, delimiter string) (Listing, error)

	Close() error
}

// Config 是持久层配置。
type Config struct {
	Driver string // "file"（默认）| "oss"
	Path   string // file: 本地目录；oss: 桶名

	// 仅 oss 驱动使用。
	Endpoint        string
	AccessKeyID     string
	AccessKeySecret string
}

// DriverFunc 根据配置构造一个 Storage。
type DriverFunc func(Config) (Storage, error)

var drivers = map[string]DriverFunc{}

// Register 注册一个驱动；驱动包在自己的 init 里调用。
func Register(name string, fn DriverFunc) {
	if fn == nil {
		return
	}
	drivers[strings.ToLower(strings.TrimSpace(name))] = fn
}

func init() {
	Register("file", newFileStorage)
}

// New 按 Config.Driver 选择驱动；空串按 "file"。
// 未知驱动（如未 blank import storage/oss 就选 oss）当场报错，不静默降级。
func New(cfg Config) (Storage, error) {
	name := strings.ToLower(strings.TrimSpace(cfg.Driver))
	if name == "" {
		name = "file"
	}
	fn, ok := drivers[name]
	if !ok {
		return nil, fmt.Errorf("storage: 未知驱动 %q（oss 需 blank import storage/oss）", cfg.Driver)
	}
	return fn(cfg)
}

// Drivers 返回已注册驱动名，便于诊断。
func Drivers() []string {
	names := make([]string, 0, len(drivers))
	for name := range drivers {
		names = append(names, name)
	}
	return names
}
