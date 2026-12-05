import path from 'node:path'
import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { loadEnv } from 'vite'
import { defineConfig } from 'vitest/config'

const defaultApiTarget = 'http://localhost:8080'

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')
  const apiTarget =
    [process.env.API_PROXY_TARGET, env.API_PROXY_TARGET].find((value) => value) ?? defaultApiTarget
  const apiProxy = {
    target: apiTarget,
    changeOrigin: true,
  }

  return {
    plugins: [react(), tailwindcss()],
    resolve: {
      alias: { '@': path.resolve(import.meta.dirname, 'src') },
    },
    server: {
      proxy: {
        '/api': apiProxy,
        '/healthz': apiProxy,
        '/readyz': apiProxy,
      },
    },
    test: {
      environment: 'jsdom',
      globals: true,
      setupFiles: ['./src/test/setup.ts'],
      coverage: {
        enabled: true,
        provider: 'v8',
        reporter: ['text'],
        include: ['src/**/*.{ts,tsx}'],
        exclude: ['src/**/*.test.{ts,tsx}', 'src/test/**', 'src/types/**', 'src/main.tsx'],
        thresholds: {
          statements: 80,
          branches: 80,
          functions: 80,
          lines: 80,
          perFile: true,
        },
      },
    },
  }
})
