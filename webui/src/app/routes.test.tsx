import { QueryClientProvider } from '@tanstack/react-query'
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { createMemoryRouter } from 'react-router'
import { RouterProvider } from 'react-router/dom'
import { createAppQueryClient } from '@/services/queryClient'
import { App } from './App'
import { routes } from './routes'

const fetchMock = vi.fn<typeof fetch>()

function jsonResponse(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

beforeEach(() => {
  fetchMock.mockReset()
  fetchMock.mockResolvedValue(jsonResponse({ status: 'ok' }))
  vi.stubGlobal('fetch', fetchMock)
})

afterEach(() => {
  vi.unstubAllGlobals()
})

function renderAt(path: string) {
  const client = createAppQueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  const router = createMemoryRouter(routes, { initialEntries: [path] })
  render(
    <QueryClientProvider client={client}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  )
  return router
}

describe('routes', () => {
  it('renders the home page at /', async () => {
    renderAt('/')
    expect(screen.getByRole('heading', { name: 'AI B2B SaaS' })).toBeInTheDocument()
    await waitFor(() => {
      expect(screen.getByRole('status')).toHaveTextContent('API status: ok')
    })
  })

  it('shows API unavailable when readiness fails', async () => {
    fetchMock.mockResolvedValue(
      jsonResponse({ error: { code: 'UNAVAILABLE', message: 'not ready' } }, 503),
    )
    renderAt('/')
    await waitFor(() => {
      expect(screen.getByRole('status')).toHaveTextContent('API unavailable: not ready')
    })
  })

  it('renders the not-found page for an unknown path', () => {
    renderAt('/does-not-exist')
    expect(screen.getByRole('heading', { name: 'Page not found' })).toBeInTheDocument()
  })

  it('navigates from the not-found page back home without a reload', async () => {
    const router = renderAt('/missing')
    await userEvent.click(screen.getByRole('link', { name: 'Back to home' }))
    expect(router.state.location.pathname).toBe('/')
    expect(screen.getByRole('heading', { name: 'AI B2B SaaS' })).toBeInTheDocument()
    await waitFor(() => {
      expect(screen.getByRole('status')).toHaveTextContent('API status: ok')
    })
  })

  it('marks the Home link as current on /', () => {
    renderAt('/')
    expect(screen.getByRole('link', { name: 'Home' })).toHaveAttribute('aria-current', 'page')
  })

  it('mounts the root App with QueryClientProvider', async () => {
    render(<App />)
    expect(screen.getByRole('heading', { name: 'AI B2B SaaS' })).toBeInTheDocument()
    await waitFor(() => {
      expect(screen.getByRole('status')).toHaveTextContent('API status: ok')
    })
  })
})
