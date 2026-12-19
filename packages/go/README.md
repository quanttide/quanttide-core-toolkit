# quanttide-core Go 包

量潮核心标准库的 Go 实现：跨平台本地目录，供各应用与工具复用。

## 安装

```bash
go get github.com/quanttide/quanttide-core-toolkit/packages/go@v0.1.0
```

> 本包标签带完整子路径前缀 `packages/go/vX.Y.Z`（Go 子目录模块要求）。

## 本地目录

`Storage` 给出配置、数据、状态、缓存、日志、运行时六个标准目录，遵循各平台规范（XDG、macOS、Windows），首次取用即创建（权限 0700）：

```go
import core "github.com/quanttide/quanttide-core-toolkit/packages/go/pkg"

store := core.NewStorage("my-app")
dir, err := store.DataDir()
```

环境变量可覆写任一类目录（应用名大写、连字符换下划线）：`MY_APP_DATA_HOME`、`MY_APP_CONFIG_HOME`、`MY_APP_STATE_HOME`、`MY_APP_CACHE_HOME`、`MY_APP_LOG_HOME`、`MY_APP_RUNTIME_HOME`。`XDG_RUNTIME_DIR` 不可用时运行时目录回退到 `cache/run`。

厂商名默认 `quanttide`，用 `core.WithVendor("acme")` 覆写。类别也走 `store.Dir("data")` 取；`store.DefaultDir("data")` 只算平台默认路径，不读环境变量、不建目录。

## 开发

```bash
go test ./...
go vet ./...
```

## 许可

本项目采用 [Apache License 2.0](../../LICENSE)。
