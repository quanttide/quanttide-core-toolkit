# Changelog

## [0.1.0-alpha.7] - 2026-12-31

### Fixed

- `pkg/storage/oss` 集合 `List` 改为固定 16 并发读取对象（结果按 key 排序、任一读取失败返回首个错误）：修复记录数增长后逐个串行 `GetObject` 造成的列表延迟（provider 经网关约 1s 超时截断的 504）

## [0.1.0-alpha.6] - 2026-12-21

### Changed

- `pkg/storage` `NewID` 改为生成 UUID v4，不再返回 32 位十六进制：规格里的记录 id 一律是 UUID，`repo.Collection.Create`、`storage.Create` 与 OSS 驱动的临时键都跟着换成 UUID

## [0.1.0-alpha.5] - 2026-12-19

### Changed

- `pkg/repo` `Collection` 改为依赖最小集存储接口 `repo.Storage`（List/Get/Put/Delete），`storage.Storage` 仍满足；服务可保留旧快照持久化适配器
- `pkg/crud` `Options.Mapper` 设置后接管全部错误（含校验、解码与未命中）；新增 `ValidationError`、`ErrInvalidBody`、`ErrPreconditionFailed` 供 `errors.As`/`errors.Is` 识别
- `pkg/crud` `Options.ETag`：响应带 `ETag` 头，`Update` 按 `If-Match` 校验

## [0.1.0-alpha.4] - 2026-12-19

### Added

- `pkg/upstream` `Request.RawBody`：原始请求体原样转发（不重新 JSON 编码），优先级高于 `Body`

## [0.1.0-alpha.3] - 2026-12-19

### Added

- `pkg/upstream`：`TokenSource` 动态令牌源（优先 `Authorization: Bearer`，取空回退静态 `Token`/`TokenHeader`）、`Request` + `DoRaw`/`DoJSON` 支持查询参数、额外请求头与流式原始响应
- `pkg/upstream` `APIError` 解析补齐：嵌套错误体同时取 `message`，非 JSON 错误回文本并限长

## [0.1.0-alpha.2] - 2026-12-19

### Fixed

- `pkg/storage` file 驱动 `ListObjects` 与对象存储语义对齐：目录占位（键以 `/` 结尾）进入对象列表，支持非 `/` 结尾的部分前缀匹配

### Added

- `pkg/httpx` `CORS.Envelope` 可选预检 403 错误体形状（默认 `Flat`，qtcloud 用 `Nested`）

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
