# 量潮核心标准库（quanttide-core-toolkit）

量潮核心标准库——各应用与工具共用的底层机制。方案待定，包先占位。

## 定位

core 只放「每个应用都要自己写一遍、写出来还各不相同」的机制，不放领域模型，也不做索引。找库的入口是元仓库 [quanttide-toolkit](https://github.com/quanttide/quanttide-toolkit) 的包清单——索引不是库，不需要单独一个包。

- 上游：无。core 不依赖任何 toolkit。
- 下游：各领域 toolkit 与各应用按需依赖，可选、模块化，不是强制基础。

## 包清单

| 包 | 语言 | 包名 | 版本 | 现状 |
|---|---|---|---|---|
| [`packages/go`](packages/go) | Go | `quanttide_core` | `0.1.0-alpha.1` | provider 通用层（httpx / config / server / storage / repo / crud / upstream） |
| [`packages/typescript`](packages/typescript) | TypeScript | `quanttide-core` | `0.1.0-alpha.1` | 空骨架（空入口） |
| [`packages/dart`](packages/dart) | Dart | `quanttide_core` | `0.1.0-alpha.1` | 空骨架（只有库声明） |
| [`packages/rust`](packages/rust) | Rust | `quanttide-core` | `0.1.0-alpha.1` | 空骨架（只有库声明） |
| [`packages/react`](packages/react) | React | `react-quanttide-core` | `0.1.0-alpha.1` | 空骨架（空入口） |
| [`packages/python`](packages/python) | Python | `quanttide-core` | `0.3.0` | 旧方案实现仍在（`LocalStorage` 与标准字段），待清 |

五个新包一律留空：旧方案（base / index 时期的 storage、fields）不再往新语言上搬，等 core 的新方案定下来再收实现。各语言包独立发布、互不依赖。

## 历史包

`packages/django`（`django-quanttide`）与 `packages/flutter`（`flutter_quanttide`）是本仓改名前的遗留包，不属于上表六种语言，各自独立版本线，去留待定。

## 项目结构

```
quanttide-core-toolkit/
├── .github/workflows/   # 各语言包的质量门禁（verify-{语言}.yml）
├── docs/                # 本地目录的历史文档（与 packages/python/docs 重复，待清）
├── packages/            # 各语言包（见上表）
├── LICENSE
└── README.md
```

## 开发

各包自带 README 与 CHANGELOG，命令在包内跑：

```bash
cd packages/python && uv sync --dev && uv run pytest
cd packages/go && go vet ./...
cd packages/typescript && npm ci && npm run typecheck
cd packages/dart && dart pub get && dart analyze
cd packages/rust && cargo clippy --all-targets -- -D warnings
```

五个新包无实现，故无测试；python 仍是旧方案的实现，`pytest` 跑它的 29 个用例。

## 命名沿革

本仓由 `quanttide-base-toolkit` 改名 `quanttide-index-toolkit`（2026-08-09，定位为统一入口），再改名 `quanttide-core-toolkit`：入口不是库，core 只留机制，包名由 `quanttide` 改为 `quanttide-core`。

## 许可

本项目采用 [Apache License 2.0](LICENSE)。
