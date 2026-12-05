import {
  ApiError,
  apiClient,
  getAuthToken,
  setAuthToken,
  streamApiEvents,
  unwrapApiResponse,
  unwrapNoContent,
  type StreamEvent,
} from './apiClient'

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

function jsonResponse(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

describe('apiClient', () => {
  it('calls generated OpenAPI endpoints and unwraps typed JSON', async () => {
    fetchMock.mockResolvedValue(jsonResponse({ status: 'ok' }, 200))

    const health = unwrapApiResponse(await apiClient.GET('/healthz'))

    expect(health.status).toBe('ok')
    const [req] = fetchMock.mock.calls[0] ?? []
    expect(req).toBeInstanceOf(Request)
    expect((req as Request).url).toContain('/healthz')
  })

  it('attaches the Bearer token when configured', async () => {
    setAuthToken('secret-jwt')
    expect(getAuthToken()).toBe('secret-jwt')
    fetchMock.mockResolvedValue(jsonResponse({ status: 'ok' }))

    const ready = unwrapApiResponse(await apiClient.GET('/readyz'))
    expect(ready.status).toBe('ok')

    const [req] = fetchMock.mock.calls[0] ?? []
    expect((req as Request).headers.get('Authorization')).toBe('Bearer secret-jwt')
  })

  it('throws an ApiError built from the backend error shape', async () => {
    const details = [{ field: 'pageSize', reason: 'must be at most 100' }]
    fetchMock.mockResolvedValue(
      jsonResponse({ error: { code: 'UNAVAILABLE', message: 'not ready', details } }, 503),
    )

    const result = await apiClient.GET('/readyz')

    expect(() => unwrapApiResponse(result)).toThrow(ApiError)
    try {
      unwrapApiResponse(result)
    } catch (error: unknown) {
      expect(error).toMatchObject({
        status: 503,
        code: 'UNAVAILABLE',
        message: 'not ready',
        details,
      })
    }
  })

  it('throws when the response is ok but data is missing', () => {
    const response = new Response(null, { status: 200, statusText: 'OK' })
    expect(() => unwrapApiResponse({ data: undefined, response })).toThrow(ApiError)
  })

  it('unwrapNoContent accepts 204 responses and throws on failure', () => {
    const ok = new Response(null, { status: 204 })
    expect(() => unwrapNoContent({ response: ok })).not.toThrow()

    const fail = jsonResponse({ error: { code: 'CONFLICT', message: 'duplicate' } }, 409)
    const body = { error: { code: 'CONFLICT', message: 'duplicate' } }
    expect(() => unwrapNoContent({ response: fail, error: body })).toThrow(ApiError)
  })

  it('falls back when the error body is not JSON', async () => {
    fetchMock.mockResolvedValue(
      new Response('<html>bad gateway</html>', {
        status: 502,
        statusText: 'Bad Gateway',
        headers: { 'Content-Type': 'text/html' },
      }),
    )

    const result = await apiClient.GET('/readyz')
    try {
      unwrapApiResponse(result)
      expect.unreachable('should have thrown')
    } catch (error: unknown) {
      expect(error).toBeInstanceOf(ApiError)
      expect(error).toMatchObject({ status: 502, code: 'UNKNOWN', message: 'Bad Gateway' })
    }
  })
})

describe('streamApiEvents', () => {
  it('parses SSE event frames and attaches bearer auth', async () => {
    setAuthToken('stream-token')
    const encoder = new TextEncoder()
    const stream = new ReadableStream<Uint8Array>({
      start(controller) {
        controller.enqueue(encoder.encode(': keepalive\n\nevent: delta\ndata: {"token":"hi"}\n\n'))
        controller.enqueue(encoder.encode('data: done\n\n'))
        controller.close()
      },
    })
    fetchMock.mockResolvedValue(
      new Response(stream, { status: 200, headers: { 'Content-Type': 'text/event-stream' } }),
    )

    const received: StreamEvent[] = []
    await streamApiEvents('/healthz', {
      onEvent: (ev) => received.push(ev),
    })

    expect(received).toEqual([
      { event: 'delta', data: '{"token":"hi"}' },
      { event: 'message', data: 'done' },
    ])
    const [, init] = fetchMock.mock.calls[0] ?? []
    expect(new Headers(init?.headers).get('Authorization')).toBe('Bearer stream-token')
  })

  it('posts a JSON body and skips auth and content-type when already set', async () => {
    const encoder = new TextEncoder()
    const stream = new ReadableStream<Uint8Array>({
      start(controller) {
        controller.enqueue(encoder.encode('event: ping\r\n\r\ndata: ok\r\n\r\n'))
        controller.close()
      },
    })
    fetchMock.mockResolvedValue(
      new Response(stream, { status: 200, headers: { 'Content-Type': 'text/event-stream' } }),
    )

    const received: StreamEvent[] = []
    await streamApiEvents('/healthz', {
      method: 'POST',
      body: { prompt: 'hi' },
      headers: { Authorization: 'Bearer preset', 'Content-Type': 'text/plain' },
      onEvent: (ev) => received.push(ev),
    })

    expect(received).toEqual([{ event: 'message', data: 'ok' }])
    const [, init] = fetchMock.mock.calls[0] ?? []
    const headers = new Headers(init?.headers)
    expect(init?.method).toBe('POST')
    expect(init?.body).toBe(JSON.stringify({ prompt: 'hi' }))
    expect(headers.get('Authorization')).toBe('Bearer preset')
    expect(headers.get('Content-Type')).toBe('text/plain')
  })

  it('sets content-type for a JSON body when the caller did not', async () => {
    fetchMock.mockResolvedValue(new Response(null, { status: 204 }))

    await streamApiEvents('/healthz', {
      method: 'POST',
      body: { prompt: 'hi' },
      onEvent: () => {
        throw new Error('empty body should not emit events')
      },
    })

    const [, init] = fetchMock.mock.calls[0] ?? []
    expect(new Headers(init?.headers).get('Content-Type')).toBe('application/json')
    expect(new Headers(init?.headers).get('Authorization')).toBeNull()
  })

  it('throws ApiError for JSON and non-JSON stream failures', async () => {
    fetchMock.mockResolvedValueOnce(
      jsonResponse({ error: { code: 'UNAVAILABLE', message: 'stream down' } }, 503),
    )
    await expect(
      streamApiEvents('/healthz', {
        onEvent: () => {
          throw new Error('should not emit')
        },
      }),
    ).rejects.toMatchObject({ status: 503, code: 'UNAVAILABLE', message: 'stream down' })

    fetchMock.mockResolvedValueOnce(
      new Response('plain', { status: 502, statusText: 'Bad Gateway' }),
    )
    await expect(streamApiEvents('/healthz', { onEvent: () => undefined })).rejects.toMatchObject({
      status: 502,
      code: 'UNKNOWN',
      message: 'Bad Gateway',
    })
  })
})
