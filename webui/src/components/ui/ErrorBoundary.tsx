import { Component, type ErrorInfo, type ReactNode } from 'react'
import { Button } from './Button'

export interface ErrorBoundaryProps {
  children: ReactNode
  fallback?: ReactNode
  onError?: (error: Error, info: ErrorInfo) => void
}

interface ErrorBoundaryState {
  error: Error | null
}

export class ErrorBoundary extends Component<ErrorBoundaryProps, ErrorBoundaryState> {
  override state: ErrorBoundaryState = { error: null }

  static getDerivedStateFromError(error: Error): ErrorBoundaryState {
    return { error }
  }

  override componentDidCatch(error: Error, info: ErrorInfo): void {
    this.props.onError?.(error, info)
  }

  private readonly handleReset = (): void => {
    this.setState({ error: null })
  }

  override render(): ReactNode {
    if (this.state.error === null) {
      return this.props.children
    }
    if (this.props.fallback !== undefined) {
      return this.props.fallback
    }
    return (
      <div
        role="alert"
        className="space-y-3 rounded-lg border border-red-200 bg-red-50 p-4 text-sm text-red-900"
      >
        <p className="font-semibold">Something went wrong while rendering this view.</p>
        <p className="text-red-800">{this.state.error.message || 'Unexpected UI error'}</p>
        <Button variant="secondary" onClick={this.handleReset}>
          Try again
        </Button>
      </div>
    )
  }
}
