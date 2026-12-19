# 变更记录

## [0.3.0] - 未发布

### Changed

- 包名由 `quanttide` 改为 `quanttide-core`（导入名 `quanttide_core`），仓库由 `quanttide-index-toolkit` 改名为 `quanttide-core-toolkit`；版本接着 0.2.0 往下走，不重置
- 定位由「统一入口」改为「核心标准库」：索引不是库，入口由元仓库 `quanttide-toolkit` 的包清单承担；本包只承载机制（本地目录、标准字段）

## [0.2.0] - 2026-08-09

### Changed

- 重新定位为统一入口（break change）：以 `quanttide` 名义发布，各 toolkit 作为可选插件；本版未随定位重写代码，`LocalStorage` 与标准字段原样保留

## [0.1.1] - 2026-05-20

### 新增

- 标准字段模块 `fields/`：IdField, NameField, OrderField, LabelField, TitleField, DescriptionField, CreatedAtField, UpdatedAtField
- 测试覆盖 29 个，100%

### 基础设施

- 补充 PyPI 元信息（urls、keywords、classifiers）
- 修复 README 路径
- 启用 doctest 和 coverage 配置

## [0.1.0] - 2026-05-20

### 初始版本

- `LocalStorage` 类，6 个属性：config/data/state/cache/log/runtime
- 支持环境变量 `<APP>_<CATEGORY>_HOME` 覆写
- 运行时目录回退（`XDG_RUNTIME_DIR` 不可用时退到 cache/run）
- 自动目录创建（权限 0700）
- 标准字段：IdField, NameField, OrderField, LabelField, TitleField, DescriptionField, CreatedAtField, UpdatedAtField
- doctest 嵌入源码文档
- 测试覆盖 100%
