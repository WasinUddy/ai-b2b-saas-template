import { test as base, expect } from '@playwright/test'
import { collectAxeViolations, saveFailureScreenshot, trackBrowserErrors } from './browser.ts'
import { startApi, type RunningApi } from './server.ts'

interface WorkerFixtures {
  api: RunningApi
}

export const test = base.extend<Record<never, never>, WorkerFixtures>({
  api: [
    async ({}, use, workerInfo) => {
      const api = await startApi(workerInfo.workerIndex)
      await use(api)
      await api.stop()
    },
    { scope: 'worker' },
  ],
  baseURL: async ({ api }, use) => {
    await use(api.baseURL)
  },
  page: async ({ page }, use, testInfo) => {
    const errors = trackBrowserErrors(page)
    await use(page)
    const failures = [...errors(), ...(await collectAxeViolations(page))]
    if (failures.length === 0) {
      return
    }
    const screenshot = await saveFailureScreenshot(page, testInfo, 'failure')
    throw new Error(`${failures.join('\n')}\nscreenshot: ${screenshot}`)
  },
})

export { expect }
