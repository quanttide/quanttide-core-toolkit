# Changelog

本文件只记录主仓库级事件（改名、结构、约定、跨包变更）；各语言包的版本变更见各包自己的 CHANGELOG。

## [Unreleased]

### Changed

- **仓库改名**：`quanttide-index-toolkit` → `quanttide-core-toolkit`（GitHub 保留旧名重定向）
- **包名改 `quanttide-core`**：Python 包由 `quanttide` 改为 `quanttide-core`（导入名 `quanttide_core`），版本接着 0.2.0 走到 `0.3.0`；代码转入 `src/quanttide_core/`
- **定位重写**：原「统一入口库」撤掉——索引不是库，找库的入口是元仓库 `quanttide-toolkit` 的包清单。core 只放各应用都要自己写一遍的机制（本地目录、标准字段），不依赖任何 toolkit

### Added

- 新增 Go 包 `packages/go`（`Storage` 六类目录、平台默认路径、环境变量覆写、`WithVendor`）
- 新增 TypeScript 包 `packages/typescript`（npm `quanttide-core`，`LocalStorage` 同套六类目录）
- 新增 Dart 包 `packages/dart`（`quanttide_core`，同套六类目录）
- 新增 Rust 包 `packages/rust`（crate `quanttide-core`，同套六类目录）
- 新增 React 绑定包 `packages/react`（npm `react-quanttide-core`）：占位骨架，core 目前没有需要 React 封装的界面行为
- 新增质量门禁 `verify-{go,typescript,dart,rust,react}.yml`
- 补仓库根 `LICENSE`（Apache-2.0，与各包一致）

### Notes

- `packages/django`、`packages/flutter` 不属于六种语言，原样保留、各自版本线不动，去留待定
- `docs/{spec,dev,user}` 三份本地目录文档与 `packages/python/docs` 重复，且写的是改名前的包名，待清
