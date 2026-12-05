import type { components, paths } from '@/types/api.gen'

export type ApiPaths = paths
export type ApiSchemas = components['schemas']
export type ApiErrorDetail = ApiSchemas['handler.ErrorDetail']
export type ApiErrorResponse = ApiSchemas['handler.ErrorResponse']

export interface ErrorEnvelope {
  error?: {
    code?: string
    message?: string
    requestId?: string
    details?: ApiErrorDetail[]
  }
}

export class ApiError extends Error {
  readonly status: number
  readonly code: string
  readonly details: ApiErrorDetail[]
  readonly requestId?: string

  constructor(
    status: number,
    code: string,
    message: string,
    details: ApiErrorDetail[] = [],
    requestId?: string,
  ) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
    this.details = details
    this.requestId = requestId
  }
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null
}

function isApiErrorDetail(value: unknown): value is ApiErrorDetail {
  if (!isRecord(value)) {
    return false
  }
  const validField = value.field === undefined || typeof value.field === 'string'
  return validField && typeof value.reason === 'string'
}

function readErrorDetails(value: unknown): ApiErrorDetail[] {
  if (!Array.isArray(value)) {
    return []
  }
  const details: ApiErrorDetail[] = []
  for (const item of value) {
    if (isApiErrorDetail(item)) {
      details.push(item)
    }
  }
  return details
}

function optionalString(value: unknown): string | undefined {
  return typeof value === 'string' && value.length > 0 ? value : undefined
}

function readErrorFromBody(body: unknown): ErrorEnvelope['error'] | undefined {
  if (!isRecord(body) || !('error' in body)) {
    return undefined
  }
  const errorValue = body.error
  if (!isRecord(errorValue)) {
    return undefined
  }
  const details = readErrorDetails(errorValue.details)
  return {
    code: optionalString(errorValue.code),
    message: optionalString(errorValue.message),
    requestId: optionalString(errorValue.requestId),
    details: details.length > 0 ? details : undefined,
  }
}

export function buildApiError(response: Response, errorBody: unknown): ApiError {
  const err = readErrorFromBody(errorBody)
  const headerRequestId = optionalString(response.headers.get('X-Request-Id'))
  return new ApiError(
    response.status,
    err?.code ?? 'UNKNOWN',
    err?.message ?? (response.statusText || 'Request failed'),
    err?.details ?? [],
    err?.requestId ?? headerRequestId,
  )
}

export function isErrorEnvelope(value: unknown): value is ApiErrorResponse {
  if (!isRecord(value) || !('error' in value)) {
    return false
  }
  const inner = value.error
  if (!isRecord(inner)) {
    return false
  }
  return typeof inner.code === 'string' && typeof inner.message === 'string'
}

function detailsToFieldErrors(details: ApiErrorDetail[] | undefined): Record<string, string> {
  const out: Record<string, string> = {}
  if (!details) {
    return out
  }
  for (const detail of details) {
    if (detail.field !== undefined) {
      out[detail.field] = detail.reason
    }
  }
  return out
}

export function getFieldErrors(error: unknown): Record<string, string> {
  if (error instanceof ApiError) {
    return detailsToFieldErrors(error.details)
  }
  if (isErrorEnvelope(error)) {
    return detailsToFieldErrors(error.error.details)
  }
  return {}
}

export function getApiErrorRequestId(error: unknown): string | undefined {
  if (error instanceof ApiError) {
    return error.requestId
  }
  if (isErrorEnvelope(error)) {
    return optionalString(error.error.requestId)
  }
  return undefined
}

export function getApiErrorMessage(error: unknown, fallback = 'Request failed'): string {
  if (error instanceof ApiError) {
    return error.message
  }
  if (isErrorEnvelope(error)) {
    return error.error.message
  }
  if (error instanceof Error && error.message) {
    return error.message
  }
  return fallback
}
