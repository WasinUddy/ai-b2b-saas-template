import { QueryClient, type QueryClientConfig } from '@tanstack/react-query'
import { ApiError, isErrorEnvelope } from './apiError'

const HTTP_CLIENT_ERROR_MIN = 400
const HTTP_CLIENT_ERROR_MAX = 499
const DEFAULT_STALE_TIME_MS = 30_000
const MAX_TRANSIENT_RETRIES = 1

const NON_RETRYABLE_CODES = new Set([
  'INVALID_ARGUMENT',
  'UNAUTHENTICATED',
  'PERMISSION_DENIED',
  'NOT_FOUND',
  'CONFLICT',
  'FAILED_PRECONDITION',
  'PAYLOAD_TOO_LARGE',
  'UNPROCESSABLE',
  'RESOURCE_EXHAUSTED',
])

export function isNonRetryableApiFailure(error: unknown): boolean {
  if (error instanceof ApiError) {
    return error.status >= HTTP_CLIENT_ERROR_MIN && error.status <= HTTP_CLIENT_ERROR_MAX
  }
  if (isErrorEnvelope(error)) {
    return NON_RETRYABLE_CODES.has(error.error.code)
  }
  return false
}

export function createAppQueryClient(config?: QueryClientConfig): QueryClient {
  return new QueryClient({
    ...config,
    defaultOptions: {
      ...config?.defaultOptions,
      queries: {
        staleTime: DEFAULT_STALE_TIME_MS,
        refetchOnWindowFocus: false,
        retry: (failureCount, error) =>
          !isNonRetryableApiFailure(error) && failureCount < MAX_TRANSIENT_RETRIES,
        ...config?.defaultOptions?.queries,
      },
      mutations: {
        retry: false,
        ...config?.defaultOptions?.mutations,
      },
    },
  })
}

export const queryClient = createAppQueryClient()
