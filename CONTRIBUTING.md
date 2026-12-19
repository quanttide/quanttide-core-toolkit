# 项目约定

## 目录结构

```
quanttide-core-toolkit/
├── packages/
│   ├── python/       # Python SDK（quanttide-core）
│   ├── go/           # Go SDK（github.com/quanttide/quanttide-core-toolkit/packages/go）
│   ├── typescript/   # TypeScript SDK（npm quanttide-core）
│   ├── dart/         # Dart SDK（pub quanttide_core）
│   ├── rust/         # Rust SDK（crate quanttide-core）
│   └── react/        # React 绑定（npm react-quanttide-core）
└── CONTRIBUTING.md
```

## 新增语言包

在 `packages/{语言}/` 下独立建包，各自 `README.md` / `CHANGELOG.md` / `AGENTS.md` / `LICENSE` 齐全，自带质量命令（lint / test / build），并配一份 `.github/workflows/verify-{语言}.yml`。包与包之间互不依赖，同一份机制在各语言上一个口径。

## 版本发布规范

### Tag 命名

同一仓库内包含多语言包，tag 使用 `{lang}/v{version}` 格式避免冲突：`python/v0.3.0`、`typescript/v0.1.0`、`react/v0.1.0`、`dart/v0.1.0`、`rust/v0.1.0`。Go 包在 `go/vX.Y.Z` 之外必须同 commit 追加 `packages/go/X.Y.Z` 别名标签（Go 子目录模块解析的硬性要求）。

版本号接着各自那条线往下走，不因改名重置；npm 与 crate 的版本号不带 `v` 前缀。

## 提交

遵循 Conventional Commits（`feat:` / `fix:` / `docs:` / `chore:`），提交后推送。
