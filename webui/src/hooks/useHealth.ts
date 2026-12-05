import { apiQueryClient } from '@/services/apiClient'

export interface HealthQueryHookOptions {
  enabled?: boolean
}

export function healthQueryOptions() {
  return apiQueryClient.queryOptions('get', '/healthz')
}

export function readinessQueryOptions() {
  return apiQueryClient.queryOptions('get', '/readyz')
}

export function useHealthQuery(options?: HealthQueryHookOptions) {
  return apiQueryClient.useQuery('get', '/healthz', undefined, options)
}

export function useReadinessQuery(options?: HealthQueryHookOptions) {
  return apiQueryClient.useQuery('get', '/readyz', undefined, options)
}
