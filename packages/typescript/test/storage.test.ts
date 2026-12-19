import { mkdtempSync, statSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'

import { CATEGORIES, LocalStorage, envKey } from '../src/index.js'

describe('LocalStorage', () => {
  it('六类目录都建在应用名下', () => {
    const store = new LocalStorage('my-app', { env: {} })
    for (const category of CATEGORIES) {
      const path = store.dir(category)
      expect(path).toContain('my-app')
      expect(statSync(path).isDirectory()).toBe(true)
    }
  })

  it('环境变量覆写优先', () => {
    const override = mkdtempSync(join(tmpdir(), 'quanttide-'))
    const store = new LocalStorage('my-app', { env: { MY_APP_DATA_HOME: override } })
    expect(store.dataDir).toBe(override)
  })

  it('环境变量名把连字符换成下划线', () => {
    expect(envKey('my-app', 'data')).toBe('MY_APP_DATA_HOME')
  })

  it('厂商名可覆写', () => {
    const store = new LocalStorage('my-app', { env: {}, vendor: 'acme' })
    expect(store.defaultDir('data')).toContain('acme')
    expect(store.defaultDir('data')).not.toContain('quanttide')
  })
})
