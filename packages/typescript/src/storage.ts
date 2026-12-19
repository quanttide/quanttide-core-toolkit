// 量潮核心标准库：跨平台本地目录。六类目录对齐 Python 包的 LocalStorage。
import { chmodSync, mkdirSync } from 'node:fs'
import { homedir, platform } from 'node:os'
import { join } from 'node:path'

/** 六类标准目录。 */
export type Category = 'config' | 'data' | 'state' | 'cache' | 'log' | 'runtime'

export const CATEGORIES: Category[] = ['config', 'data', 'state', 'cache', 'log', 'runtime']

export interface StorageOptions {
  /** 厂商名，目录层级里的上一级；默认 quanttide。 */
  vendor?: string
  /** 取环境变量，默认 process.env；测试用。 */
  env?: NodeJS.ProcessEnv
}

/** 某类目录的覆写环境变量名：应用名大写、连字符换下划线，再拼类别。 */
export function envKey(app: string, category: Category): string {
  return `${app.toUpperCase().replace(/-/g, '_')}_${category.toUpperCase()}_HOME`
}

/** 平台默认路径，只读平台约定（XDG_* 等），不含覆写键、也不创建目录。 */
export function defaultDir(
  app: string,
  category: Category,
  vendor = 'quanttide',
  env: NodeJS.ProcessEnv = process.env,
): string {
  const home = env.HOME ?? env.USERPROFILE ?? homedir()
  switch (platform()) {
    case 'win32': {
      const appData = env.APPDATA ?? join(home, 'AppData', 'Roaming')
      if (category === 'cache' || category === 'log') {
        return join(env.LOCALAPPDATA ?? join(home, 'AppData', 'Local'), vendor, app, category)
      }
      if (category === 'runtime') return join(appData, vendor, app, 'runtime')
      return join(appData, vendor, app)
    }
    case 'darwin': {
      switch (category) {
        case 'cache':
          return join(home, 'Library', 'Caches', vendor, app)
        case 'log':
          return join(home, 'Library', 'Logs', vendor, app)
        case 'state':
          return join(home, 'Library', 'Application Support', vendor, app, 'state')
        case 'runtime':
          return join(home, 'Library', 'Caches', vendor, app, 'runtime')
        default:
          return join(home, 'Library', 'Application Support', vendor, app)
      }
    }
    default: {
      const xdg = (key: string, fallback: string) => env[key] ?? fallback
      switch (category) {
        case 'config':
          return join(xdg('XDG_CONFIG_HOME', join(home, '.config')), app)
        case 'data':
          return join(xdg('XDG_DATA_HOME', join(home, '.local', 'share')), vendor, app)
        case 'state':
          return join(xdg('XDG_STATE_HOME', join(home, '.local', 'state')), vendor, app)
        case 'cache':
          return join(xdg('XDG_CACHE_HOME', join(home, '.cache')), vendor, app)
        case 'log':
          return join(xdg('XDG_STATE_HOME', join(home, '.local', 'state')), vendor, app, 'log')
        default: {
          const runtime = env.XDG_RUNTIME_DIR
          if (runtime) return join(runtime, vendor, app)
          return join(xdg('XDG_CACHE_HOME', join(home, '.cache')), vendor, app, 'run')
        }
      }
    }
  }
}

/** 取目录并创建（权限 0700）；已存在时也设一次权限，文件系统不支持则忽略。 */
function makeDir(path: string): string {
  mkdirSync(path, { recursive: true, mode: 0o700 })
  try {
    chmodSync(path, 0o700)
  } catch {
    // 文件系统不支持改权限时忽略
  }
  return path
}

/**
 * 本地目录：配置、数据、状态、缓存、日志、运行时六个标准目录，
 * 遵循各平台规范（XDG、macOS、Windows），首次取用即创建。
 */
export class LocalStorage {
  readonly app: string
  readonly vendor: string
  private readonly env: NodeJS.ProcessEnv

  constructor(app: string, options: StorageOptions = {}) {
    this.app = app
    this.vendor = options.vendor ?? 'quanttide'
    this.env = options.env ?? process.env
  }

  envKey(category: Category): string {
    return envKey(this.app, category)
  }

  /** 平台默认路径，不读环境变量覆写、不建目录。 */
  defaultDir(category: Category): string {
    return defaultDir(this.app, category, this.vendor, this.env)
  }

  /** 取某类目录：环境变量覆写在先，平台默认在后；取用即创建。 */
  dir(category: Category): string {
    const override = this.env[this.envKey(category)]
    return makeDir(override || this.defaultDir(category))
  }

  get configDir(): string { return this.dir('config') }
  get dataDir(): string { return this.dir('data') }
  get stateDir(): string { return this.dir('state') }
  get cacheDir(): string { return this.dir('cache') }
  get logDir(): string { return this.dir('log') }
  get runtimeDir(): string { return this.dir('runtime') }
}
