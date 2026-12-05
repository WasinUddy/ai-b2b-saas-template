import { useReadinessQuery } from '@/hooks/useHealth'
import { getApiErrorMessage } from '@/services/apiError'

function ApiReadinessStatus() {
  const readiness = useReadinessQuery()

  if (readiness.isPending) {
    return (
      <p className="text-slate-600" role="status">
        Checking API status…
      </p>
    )
  }
  if (readiness.isError) {
    return (
      <p className="text-red-700" role="status">
        API unavailable: {getApiErrorMessage(readiness.error)}
      </p>
    )
  }
  return (
    <p className="text-slate-700" role="status">
      API status: {readiness.data.status}
    </p>
  )
}

export function HomePage() {
  return (
    <section className="space-y-2">
      <h1 className="text-2xl font-semibold tracking-tight text-slate-900">AI B2B SaaS</h1>
      <p className="text-slate-600">The frontend is running.</p>
      <ApiReadinessStatus />
    </section>
  )
}
