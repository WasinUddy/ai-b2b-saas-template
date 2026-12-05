import AxeBuilder from '@axe-core/playwright'
import type { Page, TestInfo } from '@playwright/test'

export function trackBrowserErrors(page: Page): () => readonly string[] {
  const issues: string[] = []
  page.on('console', (message) => {
    if (message.type() === 'error') {
      issues.push(`console: ${message.text()}`)
    }
  })
  page.on('pageerror', (error) => {
    issues.push(`pageerror: ${error.message}`)
  })
  return () => issues
}

export async function collectAxeViolations(page: Page): Promise<string[]> {
  if (page.isClosed() || !page.url().startsWith('http')) {
    return []
  }
  try {
    const results = await new AxeBuilder({ page }).analyze()
    return results.violations.map((violation) => {
      const impact = violation.impact ?? 'unknown'
      return `axe ${impact} ${violation.id}: ${violation.help} (${violation.nodes.length})`
    })
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error)
    return [`axe: ${message}`]
  }
}

export async function saveFailureScreenshot(
  page: Page,
  testInfo: TestInfo,
  name: string,
): Promise<string> {
  const path = testInfo.outputPath(`${name}.png`)
  if (!page.isClosed()) {
    await page.screenshot({ path, fullPage: true }).catch(() => undefined)
    await testInfo.attach(name, { path, contentType: 'image/png' }).catch(() => undefined)
  }
  return path
}
