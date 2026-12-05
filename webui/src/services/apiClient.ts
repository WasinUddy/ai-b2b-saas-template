import createFetchClient, { type Middleware } from 'openapi-fetch'
import createOpenApiQueryClient from 'openapi-react-query'
import type { paths } from '@/types/api.gen'
import {
  ApiError,
  buildApiError,
  isErrorEnvelope,
  type ApiErrorDetail,
  type ApiErrorResponse,
  type ApiPaths,
  type ApiSchemas,
  type ErrorEnvelope,
} from './apiError'

export { ApiError, type ApiErrorDetail, type ApiErrorResponse, type ApiPaths, type ApiSchemas }

let bearerToken: string | null = null

export function setAuthToken(token: string | null): void {
  bearerToken = token
}

export function getAuthToken(): string | null {
  return bearerToken
}

const authMiddleware: Middleware = {
  onRequest({ request }) {
    if (bearerToken && !request.headers.has('Authorization')) {
      request.headers.set('Authorization', `Bearer ${bearerToken}`)
    }
    return request
  },
}

function parseJsonSafe(raw: string): unknown {
  if (!raw) {
    return undefined
  }
  try {
    const parsed: unknown = JSON.parse(raw)
    return parsed
  } catch {
    return undefined
  }
}

const queryErrorNormalizerMiddleware: Middleware = {
  async onResponse({ response }) {
    if (response.ok) {
      return undefined
    }
    const raw = await response.clone().text()
    if (isErrorEnvelope(parseJsonSafe(raw))) {
      return undefined
    }
    const fallback: ErrorEnvelope = {
      error: {
        code: 'UNKNOWN',
        message: response.statusText || 'Request failed',
      },
    }
    return new Response(JSON.stringify(fallback), {
      status: response.status,
      statusText: response.statusText,
      headers: { 'Content-Type': 'application/json' },
    })
  },
}

const defaultBaseUrl =
  typeof window !== 'undefined' &&
  typeof window.location?.origin === 'string' &&
  window.location.origin.startsWith('http')
    ? window.location.origin
    : 'http://localhost'

const sharedClientOptions = {
  baseUrl: defaultBaseUrl,
  headers: { Accept: 'application/json' },
  fetch: (input: Request) => globalThis.fetch(input),
}

export const apiClient = createFetchClient<paths>(sharedClientOptions)
apiClient.use(authMiddleware)

const queryFetchClient = createFetchClient<paths>(sharedClientOptions)
queryFetchClient.use(authMiddleware, queryErrorNormalizerMiddleware)

export const apiQueryClient = createOpenApiQueryClient(queryFetchClient)

export function unwrapApiResponse<T>(result: { data?: T; error?: unknown; response: Response }): T {
  if (!result.response.ok || result.data === undefined) {
    throw buildApiError(result.response, result.error)
  }
  return result.data
}

export function unwrapNoContent(result: { error?: unknown; response: Response }): void {
  if (!result.response.ok) {
    throw buildApiError(result.response, result.error)
  }
}

export interface StreamEvent {
  event: string
  data: string
}

export interface StreamApiOptions {
  method?: 'GET' | 'POST'
  body?: unknown
  headers?: HeadersInit
  signal?: AbortSignal
  onEvent: (event: StreamEvent) => void
}

function buildStreamHeaders(options: StreamApiOptions, hasBody: boolean): Headers {
  const headers = new Headers(options.headers)
  headers.set('Accept', 'text/event-stream')
  if (bearerToken && !headers.has('Authorization')) {
    headers.set('Authorization', `Bearer ${bearerToken}`)
  }
  if (hasBody && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json')
  }
  return headers
}

async function throwStreamError(response: Response): Promise<never> {
  const raw = await response.text()
  throw buildApiError(response, parseJsonSafe(raw))
}

export async function streamApiEvents(path: keyof paths, options: StreamApiOptions): Promise<void> {
  const hasBody = options.body !== undefined && options.body !== null
  const response = await fetch(String(path), {
    method: options.method ?? 'GET',
    headers: buildStreamHeaders(options, hasBody),
    body: hasBody ? JSON.stringify(options.body) : undefined,
    signal: options.signal,
  })
  if (!response.ok) {
    await throwStreamError(response)
  }
  if (!response.body) {
    return
  }

  const reader = response.body.getReader()
  const decoder = new TextDecoder()
  let buffer = ''

  for (;;) {
    const { done, value } = await reader.read()
    if (done) {
      break
    }
    buffer += decoder.decode(value, { stream: true })
    buffer = flushSSEFrames(buffer, options.onEvent)
  }
  buffer += decoder.decode()
  flushSSEFrames(buffer, options.onEvent)
}

function flushSSEFrames(buffer: string, onEvent: (event: StreamEvent) => void): string {
  const normalized = buffer.replace(/\r\n/g, '\n')
  const frames = normalized.split('\n\n')
  const remainder = frames.pop() ?? ''

  for (const frame of frames) {
    let eventName = 'message'
    const dataLines: string[] = []
    for (const line of frame.split('\n')) {
      if (line === '' || line.startsWith(':')) {
        continue
      }
      if (line.startsWith('event:')) {
        eventName = line.slice('event:'.length).trim()
      } else if (line.startsWith('data:')) {
        dataLines.push(line.slice('data:'.length).trimStart())
      }
    }
    if (dataLines.length > 0) {
      onEvent({ event: eventName, data: dataLines.join('\n') })
    }
  }
  return remainder
}
