import { describe, expect, it, vi } from 'vitest'
import { render, screen, fireEvent } from '@/test/test-utils'
import { InlineQuestionOptions } from './InlineQuestionOptions'

describe('InlineQuestionOptions', () => {
  it('sends one single-choice answer on click', () => {
    const onSend = vi.fn()
    render(
      <InlineQuestionOptions
        questions={[{ question: 'Q?', options: ['A', 'B'], multiple: false }]}
        sessionId="s"
        disabled={false}
        onSend={onSend}
      />
    )
    expect(screen.getByRole('button', { name: 'Send' })).toBeDisabled()
    fireEvent.click(screen.getByRole('button', { name: /B/ }))
    expect(onSend).toHaveBeenCalledWith('2. B')
  })

  it('sends all answers with Send', () => {
    const onSend = vi.fn()
    render(
      <InlineQuestionOptions
        questions={[
          { question: 'Mode?', options: ['Hash', 'Full'], multiple: false },
          {
            question: 'Timeouts?',
            options: ['Local', 'Remote'],
            multiple: true,
          },
        ]}
        sessionId="s"
        disabled={false}
        onSend={onSend}
      />
    )
    const send = screen.getByRole('button', { name: 'Send' })
    const mode = screen.getByRole('group', { name: 'Mode?' })
    const timeouts = screen.getByRole('group', { name: /Timeouts\?/ })
    const option = (group: HTMLElement, name: string) =>
      Array.from(group.querySelectorAll('button')).find(b =>
        b.textContent?.includes(name)
      ) as HTMLElement

    expect(send).toBeDisabled()
    fireEvent.click(option(mode, 'Hash'))
    fireEvent.click(option(mode, 'Full'))
    fireEvent.click(option(timeouts, 'Remote'))
    fireEvent.click(option(timeouts, 'Local'))
    expect(onSend).not.toHaveBeenCalled()
    fireEvent.click(send)
    expect(onSend).toHaveBeenCalledWith(
      'Mode?\n2. Full\n\nTimeouts?\n1. Local\n2. Remote'
    )
  })

  it('clears a single-choice pick on a second click', () => {
    const onSend = vi.fn()
    render(
      <InlineQuestionOptions
        questions={[
          { question: 'Mode?', options: ['Hash', 'Full'], multiple: false },
          { question: 'Scope?', options: ['All', 'Some'], multiple: false },
        ]}
        sessionId="s"
        disabled={false}
        onSend={onSend}
      />
    )
    const send = screen.getByRole('button', { name: 'Send' })
    const mode = screen.getByRole('group', { name: 'Mode?' })
    const scope = screen.getByRole('group', { name: 'Scope?' })
    const hash = Array.from(mode.querySelectorAll('button')).find(b =>
      b.textContent?.includes('Hash')
    ) as HTMLElement
    const all = Array.from(scope.querySelectorAll('button')).find(b =>
      b.textContent?.includes('All')
    ) as HTMLElement

    fireEvent.click(all)
    fireEvent.click(hash)
    expect(hash).toHaveAttribute('aria-pressed', 'true')
    expect(send).toBeEnabled()
    fireEvent.click(hash)
    expect(hash).toHaveAttribute('aria-pressed', 'false')
    // Scope still has a pick
    expect(send).toBeEnabled()
    fireEvent.click(all)
    expect(send).toBeDisabled()
    expect(onSend).not.toHaveBeenCalled()
  })

  it('sends one answered question and marks the other as not answered', () => {
    const onSend = vi.fn()
    render(
      <InlineQuestionOptions
        questions={[
          { question: 'Mode?', options: ['Hash', 'Full'], multiple: false },
          {
            question: 'Timeouts?',
            options: ['Local', 'Remote'],
            multiple: true,
          },
        ]}
        sessionId="s"
        disabled={false}
        onSend={onSend}
      />
    )
    fireEvent.click(screen.getByRole('button', { name: /Full/ }))
    fireEvent.click(screen.getByRole('button', { name: 'Send' }))
    expect(onSend).toHaveBeenCalledWith(
      'Mode?\n2. Full\n\nTimeouts?\nNo answer'
    )
  })

  describe('with own text', () => {
    const questions = [
      { question: 'Own?', options: ['A', 'B'], multiple: false },
    ]
    const renderPanel = () => {
      const onSend = vi.fn()
      const view = render(
        <InlineQuestionOptions
          questions={questions}
          sessionId="own"
          disabled={false}
          onSend={onSend}
        />
      )
      return { onSend, ...view }
    }
    const type = (value: string) =>
      fireEvent.change(screen.getByRole('textbox'), { target: { value } })

    it('sends the text together with the picked option', () => {
      const { onSend } = renderPanel()
      type('but only for Linux')
      fireEvent.click(screen.getByRole('button', { name: /B/ }))
      expect(onSend).not.toHaveBeenCalled()
      fireEvent.click(screen.getByRole('button', { name: 'Send' }))
      expect(onSend).toHaveBeenCalledWith('2. B\n\nbut only for Linux')
    })

    it('sends the text alone with Enter, and keeps it until then', () => {
      const first = renderPanel()
      type('neither')
      first.unmount()
      const { onSend } = renderPanel()
      const input = screen.getByRole('textbox')
      expect(input).toHaveValue('neither')
      fireEvent.keyDown(input, { key: 'Enter', shiftKey: true })
      expect(onSend).not.toHaveBeenCalled()
      fireEvent.keyDown(input, { key: 'Enter' })
      expect(onSend).toHaveBeenCalledWith('neither')
      expect(input).toHaveValue('')
    })
  })
})
