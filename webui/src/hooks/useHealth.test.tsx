import { QueryClientProvider } from '@tanstack/react-query'
import { renderHook, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import { setAuthToken } from '@/services/apiClient'
import { createAppQueryClient } from '@/services/queryClient'
import {
  healthQueryOptions,
  readinessQueryOptions,
  useHealthQuery,
  useReadinessQuery,
} from './useHealth'

const fetchMock = vi.fn<typeof fetch>()

beforeEach(() => {
  fetchMock.mockReset()
  setAuthToken(null)
  vi.stubGlobal('fetch', fetchMock)
})

afterEach(() => {
  setAuthToken(null)
  vi.unstubAllGlobals()
})

function createWrapper() {
  const client = createAppQueryClient({
    defaultOptions: {
      queries: { retry: false },
    },
  })
  return function Wrapper({ children }: { children: ReactNode }) {
    return <QueryClientProvider client={client}>{children}</QueryClientProvider>
  }
}

describe('useHealth hooks (openapi-react-query)', () => {
  it('fetches /healthz and exposes typed OpenAPI data', async () => {
    fetchMock.mockResolvedValue(
      new Response(JSON.stringify({ status: 'ok' }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    )

    expect(healthQueryOptions().queryKey).toEqual(['get', '/healthz'])
    expect(readinessQueryOptions().queryKey).toEqual(['get', '/readyz'])

    const { result } = renderHook(() => useHealthQuery(), { wrapper: createWrapper() })

    await waitFor(() => {
      expect(result.current.isSuccess).toBe(true)
    })
    expect(result.current.data).toEqual({ status: 'ok' })
  })

  it('forwards the configured Bearer token through apiQueryClient', async () => {
    setAuthToken('query-jwt')
    fetchMock.mockResolvedValue(
      new Response(JSON.stringify({ status: 'ok' }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    )

    const { result } = renderHook(() => useReadinessQuery(), { wrapper: createWrapper() })

    await waitFor(() => {
      expect(result.current.isSuccess).toBe(true)
    })

    const [req] = fetchMock.mock.calls[0] ?? []
    expect((req as Request).headers.get('Authorization')).toBe('Bearer query-jwt')
  })

  it('surfaces typed backend ErrorResponse on 503 JSON failures', async () => {
    fetchMock.mockResolvedValue(
      new Response(
        JSON.stringify({
          error: { code: 'UNAVAILABLE', message: 'database offline' },
        }),
        { status: 503, headers: { 'Content-Type': 'application/json' } },
      ),
    )

    const { result } = renderHook(() => useReadinessQuery(), { wrapper: createWrapper() })

    await waitFor(() => {
      expect(result.current.isError).toBe(true)
    })
    expect(result.current.error).toEqual({
      error: { code: 'UNAVAILABLE', message: 'database offline' },
    })
  })

  it('normalizes non-JSON and empty HTTP failures into ErrorResponse envelopes', async () => {
    fetchMock.mockResolvedValueOnce(
      new Response('<html>bad gateway</html>', {
        status: 502,
        statusText: 'Bad Gateway',
        headers: { 'Content-Type': 'text/html' },
      }),
    )

    const first = renderHook(() => useReadinessQuery(), { wrapper: createWrapper() })
    await waitFor(() => {
      expect(first.result.current.isError).toBe(true)
    })
    expect(first.result.current.error).toEqual({
      error: { code: 'UNKNOWN', message: 'Bad Gateway' },
    })

    fetchMock.mockResolvedValueOnce(
      new Response('', {
        status: 500,
        statusText: 'Internal Server Error',
      }),
    )

    const second = renderHook(() => useHealthQuery(), { wrapper: createWrapper() })
    await waitFor(() => {
      expect(second.result.current.isError).toBe(true)
    })
    expect(second.result.current.error).toEqual({
      error: { code: 'UNKNOWN', message: 'Internal Server Error' },
    })
  })
})
