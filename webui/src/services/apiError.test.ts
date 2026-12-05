import {
  ApiError,
  buildApiError,
  getApiErrorMessage,
  getApiErrorRequestId,
  getFieldErrors,
  isErrorEnvelope,
} from './apiError'

describe('buildApiError', () => {
  it('preserves fieldless ErrorDetail items and requestId from body or header', () => {
    const response = new Response(null, {
      status: 422,
      headers: { 'X-Request-Id': 'hdr-id' },
    })
    const err = buildApiError(response, {
      error: {
        code: 'UNPROCESSABLE',
        message: 'quota exceeded',
        requestId: 'body-id',
        details: [
          { reason: 'workspace limit reached' },
          { field: 'seats', reason: 'must be <= 10' },
          { field: 123, reason: 'invalid detail ignored' },
          null,
        ],
      },
    })

    expect(err.status).toBe(422)
    expect(err.code).toBe('UNPROCESSABLE')
    expect(err.requestId).toBe('body-id')
    expect(err.details).toEqual([
      { reason: 'workspace limit reached' },
      { field: 'seats', reason: 'must be <= 10' },
    ])
    expect(getFieldErrors(err)).toEqual({ seats: 'must be <= 10' })
    expect(getApiErrorRequestId(err)).toBe('body-id')
  })

  it('falls back to X-Request-Id header and statusText on non-envelope errors', () => {
    const response = new Response(null, {
      status: 502,
      statusText: 'Bad Gateway',
      headers: { 'X-Request-Id': 'edge-trace-99' },
    })
    const err = buildApiError(response, { error: 'not-an-object' })
    expect(err.code).toBe('UNKNOWN')
    expect(err.message).toBe('Bad Gateway')
    expect(err.requestId).toBe('edge-trace-99')
  })
})

describe('getFieldErrors & getApiErrorRequestId', () => {
  it('maps ApiError details to field keys', () => {
    const error = new ApiError(
      400,
      'VALIDATION',
      'invalid',
      [
        { field: 'pageSize', reason: 'must be at most 100' },
        { field: 'name', reason: 'required' },
      ],
      'req-1',
    )
    expect(getFieldErrors(error)).toEqual({
      pageSize: 'must be at most 100',
      name: 'required',
    })
    expect(getApiErrorRequestId(error)).toBe('req-1')
  })

  it('maps ErrorEnvelope details and requestId when validated', () => {
    const envelope = {
      error: {
        code: 'VALIDATION',
        message: 'invalid',
        requestId: 'req-env-2',
        details: [{ field: 'email', reason: 'must be valid' }],
      },
    }
    expect(isErrorEnvelope(envelope)).toBe(true)
    expect(getFieldErrors(envelope)).toEqual({ email: 'must be valid' })
    expect(getApiErrorRequestId(envelope)).toBe('req-env-2')
  })

  it('returns empty defaults for unknown errors', () => {
    expect(getFieldErrors(new Error('boom'))).toEqual({})
    expect(getFieldErrors({ error: { code: 'X', message: 'no details' } })).toEqual({})
    expect(getFieldErrors({ error: { code: 1, message: 'x' } })).toEqual({})
    expect(getApiErrorRequestId(new Error('boom'))).toBeUndefined()
  })
})

describe('getApiErrorMessage', () => {
  it('reads ApiError, envelope, Error, and fallback messages', () => {
    expect(getApiErrorMessage(new ApiError(503, 'X', 'down'))).toBe('down')
    expect(getApiErrorMessage({ error: { code: 'X', message: 'from envelope' } })).toBe(
      'from envelope',
    )
    expect(getApiErrorMessage(new Error('plain error'))).toBe('plain error')
    expect(getApiErrorMessage(null, 'custom fallback')).toBe('custom fallback')
  })
})
