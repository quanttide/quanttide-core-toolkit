# quanttide-core

量潮核心标准库的 TypeScript 包：跨平台本地目录，供各应用与工具复用。

## 安装

```bash
npm install quanttide-core
```

## 本地目录

`LocalStorage` 给出配置、数据、状态、缓存、日志、运行时六个标准目录，遵循各平台规范（XDG、macOS、Windows），首次取用即创建（权限 0700）：

```ts
import { LocalStorage } from 'quanttide-core'

const store = new LocalStorage('my-app')
const dataDir = store.dataDir
```

环境变量可覆写任一类目录（应用名大写、连字符换下划线）：`MY_APP_DATA_HOME`、`MY_APP_CONFIG_HOME`、`MY_APP_STATE_HOME`、`MY_APP_CACHE_HOME`、`MY_APP_LOG_HOME`、`MY_APP_RUNTIME_HOME`。运行时目录在 `XDG_RUNTIME_DIR` 不可用时回退到 `cache/run`。

厂商名默认 `quanttide`，用 `new LocalStorage('my-app', { vendor: 'acme' })` 覆写。类别也走 `store.dir('data')`；`store.defaultDir('data')` 只算平台默认路径，不读覆写、不建目录。

## 开发

```bash
npm ci
npm run typecheck
npm test
npm run build
```

## 许可

本项目采用 [Apache License 2.0](../../LICENSE)。
