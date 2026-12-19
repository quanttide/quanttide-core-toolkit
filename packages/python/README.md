# quanttide-core

量潮核心标准库的 Python SDK：跨平台本地目录与标准字段，供各应用与工具复用。

## 安装

```bash
pip install quanttide-core
```

## 本地目录

`LocalStorage` 给出配置、数据、状态、缓存、日志、运行时六个标准目录，遵循各平台规范（XDG、macOS、Windows），首次取用即创建（权限 0700）：

```python
from quanttide_core import LocalStorage

store = LocalStorage("my-app")
data_dir = store.data_dir

# Linux:   ~/.local/share/quanttide/my-app/
# macOS:   ~/Library/Application Support/quanttide/my-app/
# Windows: %APPDATA%/quanttide/my-app/
```

环境变量可覆写任一类目录（应用名大写、连字符换下划线）：`MY_APP_DATA_HOME`、`MY_APP_CONFIG_HOME`、`MY_APP_STATE_HOME`、`MY_APP_CACHE_HOME`、`MY_APP_LOG_HOME`、`MY_APP_RUNTIME_HOME`。运行时目录不可用时回退到 `cache/run`。

## 标准字段

标准字段与 Pydantic 模型搭配使用：

```python
from pydantic import BaseModel
from quanttide_core import IdField, NameField, TitleField

class Project(BaseModel):
    id: IdField
    name: NameField
    title: TitleField
```

## 开发

```bash
uv sync --dev
uv run ruff check src/ tests/
uv run pytest --cov=src/
```

## 许可

[Apache-2.0](https://github.com/quanttide/quanttide-core-toolkit/blob/main/LICENSE)
