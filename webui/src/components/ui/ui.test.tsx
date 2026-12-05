import { fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { Alert, Button, Dialog, ErrorBoundary, Input } from './index'

describe('UI primitives', () => {
  it('renders Button variants and forwards events', async () => {
    const onClick = vi.fn()
    render(
      <div>
        <Button onClick={onClick}>Primary</Button>
        <Button variant="secondary" className="extra">
          Secondary
        </Button>
        <Button variant="danger" type="submit">
          Danger
        </Button>
        <Button variant="ghost" disabled>
          Ghost
        </Button>
      </div>,
    )

    await userEvent.click(screen.getByRole('button', { name: 'Primary' }))
    expect(onClick).toHaveBeenCalledTimes(1)
    expect(screen.getByRole('button', { name: 'Danger' })).toHaveAttribute('type', 'submit')
    expect(screen.getByRole('button', { name: 'Ghost' })).toBeDisabled()
  })

  it('wires Input labels, hints, and field error alerts accessibly', () => {
    const { rerender } = render(<Input label="Workspace name" hint="Shown to teammates" />)
    const input = screen.getByLabelText('Workspace name')
    expect(input).not.toHaveAttribute('aria-invalid')
    expect(screen.getByText('Shown to teammates')).toBeInTheDocument()

    rerender(
      <Input
        id="slug"
        label="Workspace slug"
        hint="Lowercase letters"
        error="is required"
        className="mono"
      />,
    )
    const slug = screen.getByLabelText('Workspace slug')
    expect(slug).toHaveAttribute('aria-invalid', 'true')
    expect(slug).toHaveAttribute('aria-describedby', 'slug-hint slug-error')
    expect(screen.getByRole('alert')).toHaveTextContent('is required')

    rerender(<Input label="Plain field" />)
    expect(screen.getByLabelText('Plain field')).not.toHaveAttribute('aria-describedby')
  })

  it('renders Alert tones with status and alert semantics', () => {
    render(
      <div>
        <Alert tone="info" title="Notice">
          Informational message
        </Alert>
        <Alert tone="success">Saved</Alert>
        <Alert tone="warning">Careful</Alert>
        <Alert tone="danger" title="Failure">
          Could not save
        </Alert>
      </div>,
    )

    expect(screen.getAllByRole('status')).toHaveLength(3)
    expect(screen.getByRole('alert')).toHaveTextContent('Could not save')
  })

  it('opens and closes Dialog via Escape and backdrop click', async () => {
    const onClose = vi.fn()
    const { rerender } = render(
      <Dialog open={false} title="Confirm" onClose={onClose}>
        Hidden content
      </Dialog>,
    )
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()

    rerender(
      <Dialog open title="Confirm" description="Review before continuing." onClose={onClose}>
        Body text
      </Dialog>,
    )
    expect(screen.getByRole('dialog', { name: 'Confirm' })).toHaveAttribute('aria-modal', 'true')
    expect(screen.getByText('Review before continuing.')).toBeInTheDocument()

    fireEvent.keyDown(document, { key: 'Enter' })
    expect(onClose).not.toHaveBeenCalled()

    fireEvent.keyDown(document, { key: 'Escape' })
    expect(onClose).toHaveBeenCalledTimes(1)

    rerender(
      <Dialog open title="No description" onClose={onClose}>
        Body text
      </Dialog>,
    )
    await userEvent.click(screen.getByRole('button', { name: 'Close dialog backdrop' }))
    expect(onClose).toHaveBeenCalledTimes(2)
  })

  it('catches render errors in ErrorBoundary and supports reset and custom fallback', async () => {
    const spy = vi.spyOn(console, 'error').mockImplementation(() => undefined)
    const onError = vi.fn()
    let shouldCrash = true

    function FlakyView() {
      if (shouldCrash) {
        throw new Error('Widget crashed')
      }
      return <p>Healthy child</p>
    }

    function ThrowEmpty(): never {
      throw new Error('')
    }

    render(
      <ErrorBoundary onError={onError}>
        <FlakyView />
      </ErrorBoundary>,
    )
    expect(onError).toHaveBeenCalledTimes(1)
    expect(screen.getByRole('alert')).toHaveTextContent('Widget crashed')

    shouldCrash = false
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(screen.getByText('Healthy child')).toBeInTheDocument()

    render(
      <ErrorBoundary>
        <ThrowEmpty />
      </ErrorBoundary>,
    )
    expect(screen.getByText('Unexpected UI error')).toBeInTheDocument()

    render(
      <ErrorBoundary fallback={<p>Custom fallback</p>}>
        <ThrowEmpty />
      </ErrorBoundary>,
    )
    expect(screen.getByText('Custom fallback')).toBeInTheDocument()

    spy.mockRestore()
  })
})
