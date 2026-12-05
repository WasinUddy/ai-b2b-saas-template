import { ApiError, getApiErrorMessage, isErrorEnvelope } from './apiError'
import { createAppQueryClient, isNonRetryableApiFailure } from './queryClient'

describe('apiError helpers', () => {
  it('detects backend ErrorResponse envelopes and extracts readable messages', () => {
    const envelope = { error: { code: 'NOT_FOUND', message: 'project not found' } }
    expect(isErrorEnvelope(envelope)).toBe(true)
    expect(isErrorEnvelope({ error: { code: 123 } })).toBe(false)
    expect(isErrorEnvelope({ error: null })).toBe(false)
    expect(isErrorEnvelope({ error: 'bad' })).toBe(false)
    expect(isErrorEnvelope('plain string')).toBe(false)

    expect(getApiErrorMessage(envelope)).toBe('project not found')
    expect(getApiErrorMessage(new ApiError(400, 'INVALID_ARGUMENT', 'bad input'))).toBe('bad input')
    expect(getApiErrorMessage(new Error('network down'))).toBe('network down')
    expect(getApiErrorMessage(null, 'fallback')).toBe('fallback')
  })
})

describe('createAppQueryClient', () => {
  it('treats 4xx ApiError and 4xx error codes as non-retryable while allowing 5xx retries', () => {
    expect(isNonRetryableApiFailure(new ApiError(404, 'NOT_FOUND', 'missing'))).toBe(true)
    expect(isNonRetryableApiFailure(new ApiError(503, 'UNAVAILABLE', 'busy'))).toBe(false)
    expect(
      isNonRetryableApiFailure({ error: { code: 'UNAUTHENTICATED', message: 'login required' } }),
    ).toBe(true)
    expect(isNonRetryableApiFailure({ error: { code: 'INTERNAL', message: 'boom' } })).toBe(false)
    expect(isNonRetryableApiFailure(new Error('network'))).toBe(false)
    expect(isNonRetryableApiFailure('offline')).toBe(false)
  })

  it('skips retries on 4xx ApiError and retries once on transient 5xx failures', async () => {
    const client = createAppQueryClient({
      defaultOptions: {
        queries: { retryDelay: 0 },
      },
    })

    let clientErrorAttempts = 0
    await expect(
      client.fetchQuery({
        queryKey: ['test-404'],
        queryFn: () => {
          clientErrorAttempts += 1
          return Promise.reject(new ApiError(404, 'NOT_FOUND', 'missing'))
        },
      }),
    ).rejects.toMatchObject({ status: 404, code: 'NOT_FOUND' })
    expect(clientErrorAttempts).toBe(1)

    let serverErrorAttempts = 0
    await expect(
      client.fetchQuery({
        queryKey: ['test-503'],
        queryFn: () => {
          serverErrorAttempts += 1
          return Promise.reject(new ApiError(503, 'UNAVAILABLE', 'busy'))
        },
      }),
    ).rejects.toMatchObject({ status: 503, code: 'UNAVAILABLE' })
    expect(serverErrorAttempts).toBe(2)
  })
})
