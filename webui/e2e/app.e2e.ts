import { expect, test } from './fixtures.ts'

test('home page is served by the compiled API', async ({ page }) => {
  const response = await page.goto('/')
  expect(response?.ok()).toBeTruthy()
  await expect(page).toHaveTitle('AI B2B SaaS')
  await expect(page.getByRole('heading', { level: 1, name: 'AI B2B SaaS' })).toBeVisible()
  await expect(page.getByText('The frontend is running.')).toBeVisible()
  await expect(page.getByRole('navigation', { name: 'Main' })).toBeVisible()
  await expect(page.getByRole('status')).toContainText('ok')
})

test('unknown routes serve the SPA shell and survive a reload', async ({ page }) => {
  const response = await page.goto('/does-not-exist')
  expect(response?.status()).toBe(200)
  expect(response?.headers()['content-type'] ?? '').toContain('text/html')
  await expect(page.getByRole('heading', { level: 1, name: 'Page not found' })).toBeVisible()

  const reloaded = await page.reload()
  expect([200, 304]).toContain(reloaded?.status())
  await expect(page.getByRole('heading', { level: 1, name: 'Page not found' })).toBeVisible()
})

test('not-found page links back home', async ({ page }) => {
  await page.goto('/missing')
  await page.getByRole('link', { name: 'Back to home' }).click()
  await expect(page).toHaveURL(/\/$/)
  await expect(page.getByRole('heading', { level: 1, name: 'AI B2B SaaS' })).toBeVisible()
})

test('health routes use the migrated database and /api stays JSON', async ({ request }) => {
  const live = await request.get('/healthz')
  expect(live.ok()).toBeTruthy()
  expect(await live.json()).toEqual({ status: 'ok' })

  const ready = await request.get('/readyz')
  expect(ready.ok()).toBeTruthy()
  expect(await ready.json()).toEqual({ status: 'ok' })

  const missing = await request.get('/api/v1/missing')
  expect(missing.status()).toBe(404)
  expect(missing.headers()['content-type'] ?? '').toContain('application/json')
  const requestId = missing.headers()['x-request-id']
  expect(requestId).toBeTruthy()
  expect(await missing.json()).toEqual({
    error: { code: 'NOT_FOUND', message: 'not found', requestId },
  })
})
