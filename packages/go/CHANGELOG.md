# Changelog

## 未发布

### Added

- provider 通用层落地：`pkg/httpx`、`pkg/config`、`pkg/server`、`pkg/storage`（`Storage` 接口 + `file` 驱动）、`pkg/storage/oss`、`pkg/repo`（`repo/memory`）、`pkg/crud`、`pkg/upstream`
- 各子包 table-driven 单测：响应形状、配置读取、路由/健康检查/优雅启停、集合面与对象面存储、泛型仓储、CRUD 生命周期、上游客户端错误映射
- 持久层统一命名 Storage，`storage.New` 按驱动工厂选择，OSS 驱动拆为独立子包

### Added（首版）

- 首版骨架（`0.1.0-alpha.1`）：`packages/go` 只留包声明，无实现
