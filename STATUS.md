# 状态

改名与六语言改组后（2026-12-16）：core 只放机制，入口在元仓库 `quanttide-toolkit` 的包清单。

## 包

| 包 | 包名 | 版本 | 已发布 | 内容 |
|---|---|---|---|---|
| `packages/python` | `quanttide-core` | 0.3.0 | 否 | 旧方案实现（`LocalStorage` + 标准字段），待清 |
| `packages/go` | `quanttide_core` | 0.1.0-alpha.1 | 否 | provider 通用层（httpx / config / server / storage / repo / crud / upstream） |
| `packages/typescript` | `quanttide-core` | 0.1.0-alpha.1 | 否 | 空骨架 |
| `packages/dart` | `quanttide_core` | 0.1.0-alpha.1 | 否 | 空骨架 |
| `packages/rust` | `quanttide-core` | 0.1.0-alpha.1 | 否 | 空骨架 |
| `packages/react` | `react-quanttide-core` | 0.1.0-alpha.1 | 否 | 空骨架 |

遗留包不在上表：`packages/django`（`django-quanttide` 0.1.0-beta.6）、`packages/flutter`（`flutter_quanttide` 0.2.0-alpha.2）。

## 缺口

- 五个新包尚无发布工作流（`publish-{go,typescript,dart,rust,react}.yml`），发布前需备 npm / crates.io / pub.dev 凭据
- `docs/{spec,dev,user}` 三份本地目录文档与 `packages/python/docs` 重复，且仍写改名前的包名
- `packages/django`、`packages/flutter` 去留待定
