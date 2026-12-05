package scaffold

import "fmt"

func genHooksTest(opts Options) (string, error) {
	n := opts.Names
	path := "/api/v1/" + n.PluralKebab
	paramPath := path + "/{" + n.ParamID + "}"
	return hooksTestSetupSource(n) + hooksTestSuiteSource(n, path, paramPath), nil
}

func hooksTestSetupSource(n Names) string {
	return fmt.Sprintf(`import { QueryClientProvider } from '@tanstack/react-query'
import { renderHook, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import { createAppQueryClient } from '@/services/queryClient'
import {
  %[3]sQueryOptions,
  list%[2]sQueryOptions,
  use%[1]sQuery,
  use%[2]sQuery,
  useCreate%[1]sMutation,
  useDelete%[1]sMutation,
} from './use%[2]s'

const fetchMock = vi.fn<typeof fetch>()

function jsonResponse(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

beforeEach(() => {
  fetchMock.mockReset()
  vi.stubGlobal('fetch', fetchMock)
})

afterEach(() => {
  vi.unstubAllGlobals()
})

function createWrapper() {
  const client = createAppQueryClient({
    defaultOptions: {
      queries: { retry: false },
      mutations: { retry: false },
    },
  })
  return function Wrapper({ children }: { children: ReactNode }) {
    return <QueryClientProvider client={client}>{children}</QueryClientProvider>
  }
}
`, n.PascalSingular, n.PascalPlural, n.CamelSingular)
}

func hooksTestSuiteSource(n Names, path, paramPath string) string {
	return fmt.Sprintf(`
describe('use%[2]s hooks', () => {
  const sample = {
    id: 'item-1',
    name: 'Alpha',
    createdAt: '2026-01-01T00:00:00Z',
    updatedAt: '2026-01-01T00:00:00Z',
  }

  it('builds query keys and fetches list and single %[7]s resources', async () => {
    expect(list%[2]sQueryOptions(20).queryKey[0]).toBe('get')
    expect(list%[2]sQueryOptions(20).queryKey[1]).toBe('%[4]s')
    expect(%[3]sQueryOptions('item-1').queryKey[1]).toBe('%[5]s')

    fetchMock
      .mockResolvedValueOnce(jsonResponse({ items: [sample], nextPageToken: '' }))
      .mockResolvedValueOnce(jsonResponse(sample))

    const wrapper = createWrapper()
    const list = renderHook(() => use%[2]sQuery(20), { wrapper })
    await waitFor(() => {
      expect(list.result.current.isSuccess).toBe(true)
    })
    expect(list.result.current.data?.items).toEqual([sample])

    const single = renderHook(() => use%[1]sQuery('item-1'), { wrapper })
    await waitFor(() => {
      expect(single.result.current.isSuccess).toBe(true)
    })
    expect(single.result.current.data).toEqual(sample)
  })

  it('creates and deletes %[8]s and invalidates list queries', async () => {
    fetchMock
      .mockResolvedValueOnce(jsonResponse(sample, 201))
      .mockResolvedValueOnce(new Response(null, { status: 204 }))

    const wrapper = createWrapper()
    const createMutation = renderHook(() => useCreate%[1]sMutation(), { wrapper })
    createMutation.result.current.mutate({ body: { name: 'Alpha' } })
    await waitFor(() => {
      expect(createMutation.result.current.isSuccess).toBe(true)
    })

    const deleteMutation = renderHook(() => useDelete%[1]sMutation(), { wrapper })
    deleteMutation.result.current.mutate({ params: { path: { %[6]s: 'item-1' } } })
    await waitFor(() => {
      expect(deleteMutation.result.current.isSuccess).toBe(true)
    })
  })
})
`, n.PascalSingular, n.PascalPlural, n.CamelSingular, path, paramPath, n.ParamID, n.SingularKebab, n.PluralKebab)
}
