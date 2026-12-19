# quanttide-core Go 包

量潮核心标准库的 Go 包：各 provider 共用的服务端机制（HTTP 骨架、配置、持久层、通用 CRUD、上游客户端）。

## 现状

provider 通用层已落地（规划见 [`docs/dev-guide/go.md`](../../docs/dev-guide/go.md)）。子包按需引入，互不强制：

| 包 | 职责 |
|----|------|
| `pkg/httpx` | 响应/错误体（`Flat`/`Nested`）、CORS、ETag/If-Match |
| `pkg/config` | 环境变量读取与网关基址派生 |
| `pkg/server` | `App` 路由注册、健康检查、优雅启停 |
| `pkg/storage` | `Storage` 接口（集合面 + 对象面）、`file` 驱动、`ErrNotFound`/`ErrETagMismatch` |
| `pkg/storage/oss` | 阿里云 OSS 驱动（独立子包，按需引 SDK） |
| `pkg/repo` | 基于 `storage` 的泛型仓储 `Collection[T]` |
| `pkg/repo/memory` | 内存版仓储（测试/示例） |
| `pkg/crud` | 泛型 CRUD 处理器（合并补丁 + 校验钩子） |
| `pkg/upstream` | JSON HTTP 客户端（超时/Bearer/错误映射） |

持久层统一叫 **Storage**（不用 `store`）。OSS 驱动在子包，纯本地服务不会被迫引入 SDK；用 OSS 时 blank import 一下：

```go
import (
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage"
	_ "github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage/oss"
)

st, err := storage.New(storage.Config{Driver: "oss", Path: "bucket"})
```

## 最小服务

```go
func main() {
	app := server.New()
	app.Healthz(nil)
	app.Handle("GET /hello", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"hello": "world"})
	})
	if err := app.Run(context.Background(), ":8080"); err != nil {
		log.Fatal(err)
	}
}
```

## 开发

```bash
go build ./...
go vet ./...
go test ./...
```

## 许可

本项目采用 [Apache License 2.0](../../LICENSE)。
