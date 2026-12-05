import { describe, expect, it, afterEach } from 'vitest'
import viteConfig from './vite.config.ts'

describe('vite dev proxy parity', () => {
  const originalTarget = process.env.API_PROXY_TARGET

  afterEach(() => {
    if (originalTarget === undefined) {
      delete process.env.API_PROXY_TARGET
    } else {
      process.env.API_PROXY_TARGET = originalTarget
    }
  })

  it('proxies /api, /healthz, and /readyz to API_PROXY_TARGET so make dev matches make test-e2e', () => {
    process.env.API_PROXY_TARGET = 'http://127.0.0.1:24567'
    const resolved =
      typeof viteConfig === 'function'
        ? viteConfig({ command: 'serve', mode: 'development' })
        : viteConfig
    const proxy = resolved.server?.proxy ?? {}

    expect(proxy).toMatchObject({
      '/api': { target: 'http://127.0.0.1:24567', changeOrigin: true },
      '/healthz': { target: 'http://127.0.0.1:24567', changeOrigin: true },
      '/readyz': { target: 'http://127.0.0.1:24567', changeOrigin: true },
    })
  })
})
