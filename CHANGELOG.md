# Changelog

本文件只记录主仓库级事件（改名、结构、约定、跨包变更）；各语言包的版本变更见各包自己的 CHANGELOG。

## [Unreleased]

### Changed

- **仓库改名**：`quanttide-index-toolkit` → `quanttide-core-toolkit`（GitHub 保留旧名重定向）
- **包名改 `quanttide-core`**：Python 包由 `quanttide` 改为 `quanttide-core`（导入名 `quanttide_core`），版本接着 0.2.0 走到 `0.3.0`；代码转入 `src/quanttide_core/`
- **定位重写**：原「统一入口库」撤掉——索引不是库，找库的入口是元仓库 `quanttide-toolkit` 的包清单。core 只放各应用都要自己写一遍的机制（本地目录、标准字段），不依赖任何 toolkit

### Added

- 新增 Go 包 `packages/go`（`0.1.0-alpha.1`）、TypeScript 包 `packages/typescript`（`0.1.0-alpha.1`）、Dart 包 `packages/dart`（`0.1.0-alpha.1`）、Rust 包 `packages/rust`（`0.1.0-alpha.1`）、React 绑定包 `packages/react`（`0.1.0-alpha.1`）：一律空骨架，只留包声明与空入口，无实现
- 新增质量门禁 `verify-{go,typescript,dart,rust,react}.yml`
- 补仓库根 `LICENSE`（Apache-2.0，与各包一致）
- 新增 Go 服务端核心框架规划 [`docs/dev-guide/go.md`](docs/dev-guide/go.md)：收口 provider 的 router / handler / storage 等样板（`httpx`、`config`、`server`、`storage`、`storage/oss`、`repo`、`crud`、`upstream`），持久层统一命名 Storage
- Go 包落地 provider 通用层（P0）：`packages/go/pkg/{httpx,config,server,storage,storage/oss,repo,crud,upstream}`，带 table-driven 单测；`go build/vet/test` 全绿

### Removed

- 五个新语言包中原先照搬 python 旧方案的实现全部清掉（六类目录、平台默认路径、环境变量覆写、`vendor` 选项及其测试）——旧方案不往新语言上搬，等 core 的新方案定下来再收
- 移除本地规划文件 `packages/python/TODO.md` 与 `packages/flutter/TODO.md`（未决项迁至 provider plan：`quanttide-core-toolkit` / `python` / `v0.3.0` 与 `flutter` / `v0.2.0-alpha.2`）

### Notes

- `packages/django`、`packages/flutter` 不属于六种语言，原样保留、各自版本线不动，去留待定
- `docs/{spec,dev,user}` 三份本地目录文档与 `packages/python/docs` 重复，且写的是改名前的包名，待清
- `packages/python` 仍是旧方案的实现（`LocalStorage` 与标准字段，29 个用例），清不清待定
