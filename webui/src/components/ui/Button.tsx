import type { ButtonHTMLAttributes } from 'react'

export type ButtonVariant = 'primary' | 'secondary' | 'danger' | 'ghost'

export interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: ButtonVariant
}

function variantClasses(variant: ButtonVariant): string {
  switch (variant) {
    case 'primary':
      return 'bg-slate-900 text-white hover:bg-slate-800 focus-visible:outline-slate-900'
    case 'secondary':
      return 'border border-slate-300 bg-white text-slate-900 hover:bg-slate-50 focus-visible:outline-slate-600'
    case 'danger':
      return 'bg-red-600 text-white hover:bg-red-700 focus-visible:outline-red-600'
    case 'ghost':
      return 'bg-transparent text-slate-700 hover:bg-slate-100 focus-visible:outline-slate-600'
  }
}

export function Button({
  variant = 'primary',
  type = 'button',
  className = '',
  children,
  ...rest
}: ButtonProps) {
  const base =
    'inline-flex items-center justify-center rounded-md px-3.5 py-2 text-sm font-medium transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 disabled:pointer-events-none disabled:opacity-50'
  const classes = className
    ? `${base} ${variantClasses(variant)} ${className}`
    : `${base} ${variantClasses(variant)}`

  return (
    <button type={type} className={classes} {...rest}>
      {children}
    </button>
  )
}
