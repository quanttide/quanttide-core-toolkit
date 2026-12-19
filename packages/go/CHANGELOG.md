# Changelog

## [0.1.0-alpha.1] - 2026-12-19

首个 alpha：provider 通用层落地。

### Added

- `pkg/httpx`：响应/错误体（`Flat`/`Nested`）、CORS、ETag/If-Match
- `pkg/config`：`Env` 环境变量读取与基址派生 `Join`
- `pkg/server`：`App` 路由注册、`Mount`、`Use` 中间件、`Healthz`、优雅启停 `Run`
- `pkg/storage`：`Storage` 接口（集合面 + 对象面）、`ErrNotFound`/`ErrETagMismatch`、`file` 驱动、驱动工厂 `New`
- `pkg/storage/oss`：阿里云 OSS 驱动（独立子包，按需引 SDK）
- `pkg/repo` 与 `pkg/repo/memory`：泛型仓储 `Collection[T]`
- `pkg/crud`：泛型 CRUD 处理器（合并补丁 + 校验钩子）
- `pkg/upstream`：JSON HTTP 客户端（超时/Bearer/错误映射）
- 各子包 table-driven 单测；持久层统一命名 Storage
