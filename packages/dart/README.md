# quanttide_core

量潮核心标准库的 Dart 包：跨平台本地目录，供各应用与工具复用。

## 安装

```yaml
dependencies:
  quanttide_core:
    git:
      url: https://github.com/quanttide/quanttide-core-toolkit.git
      path: packages/dart
```

## 本地目录

`LocalStorage` 给出配置、数据、状态、缓存、日志、运行时六个标准目录，遵循各平台规范（XDG、macOS、Windows），首次取用即创建：

```dart
import 'package:quanttide_core/quanttide_core.dart';

final store = LocalStorage('my-app');
final dataDir = store.dataDir;
```

环境变量可覆写任一类目录（应用名大写、连字符换下划线）：`MY_APP_DATA_HOME`、`MY_APP_CONFIG_HOME`、`MY_APP_STATE_HOME`、`MY_APP_CACHE_HOME`、`MY_APP_LOG_HOME`、`MY_APP_RUNTIME_HOME`。运行时目录在 `XDG_RUNTIME_DIR` 不可用时回退到 `cache/run`。

厂商名默认 `quanttide`，用 `LocalStorage('my-app', vendor: 'acme')` 覆写。类别也走 `store.dir(StorageCategory.data)`；`store.defaultDirOf(...)` 只算平台默认路径，不读覆写、不建目录。

## 开发

```bash
dart pub get
dart analyze
dart test
```

## 许可

本项目采用 [Apache License 2.0](../../LICENSE)。
