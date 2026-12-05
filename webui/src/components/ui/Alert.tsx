import type { ReactNode } from 'react'

export type AlertTone = 'info' | 'success' | 'warning' | 'danger'

export interface AlertProps {
  tone?: AlertTone
  title?: string
  children: ReactNode
}

function toneClasses(tone: AlertTone): string {
  switch (tone) {
    case 'info':
      return 'border-sky-200 bg-sky-50 text-sky-900'
    case 'success':
      return 'border-emerald-200 bg-emerald-50 text-emerald-900'
    case 'warning':
      return 'border-amber-200 bg-amber-50 text-amber-900'
    case 'danger':
      return 'border-red-200 bg-red-50 text-red-900'
  }
}

export function Alert({ tone = 'info', title, children }: AlertProps) {
  const role = tone === 'danger' ? 'alert' : 'status'

  return (
    <div role={role} className={`rounded-md border px-4 py-3 text-sm ${toneClasses(tone)}`}>
      {title ? <p className="mb-1 font-semibold">{title}</p> : null}
      <div>{children}</div>
    </div>
  )
}
