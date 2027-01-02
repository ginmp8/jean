import { useState } from 'react'
import { Textarea } from '@/components/ui/textarea'
import { useIsMobile } from '@/hooks/use-mobile'

/** Unsent notes, so that a switch to another session does not lose the text. */
const drafts = new Map<string, string>()

/**
 * The user's own text for a `PickPanel`. The session and the content that the
 * panel shows identify its draft.
 */
export function usePickNote(
  sessionId: string,
  shown: unknown
): [note: string, setNote: (text: string) => void] {
  const [panelKey] = useState(() => `${sessionId}:${JSON.stringify(shown)}`)
  const [note, setNote] = useState(() => drafts.get(panelKey) ?? '')
  return [
    note,
    text => {
      if (text) drafts.set(panelKey, text)
      else drafts.delete(panelKey)
      setNote(text)
    },
  ]
}

/** Enter sends, as in the composer. On mobile, it starts a new line. */
export function PickNoteInput({
  value,
  disabled,
  onChange,
  onSubmit,
}: {
  value: string
  disabled: boolean
  onChange: (text: string) => void
  onSubmit: () => void
}) {
  const isMobile = useIsMobile()
  return (
    <Textarea
      rows={1}
      value={value}
      disabled={disabled}
      aria-label="Your own instructions"
      placeholder="Add your own instructions…"
      onChange={event => onChange(event.target.value)}
      onKeyDown={event => {
        if (
          event.key !== 'Enter' ||
          event.shiftKey ||
          isMobile ||
          event.nativeEvent.isComposing
        )
          return
        event.preventDefault()
        onSubmit()
      }}
      className="max-h-40 min-h-8 flex-1 resize-none overflow-y-auto py-1.5 shadow-none md:py-1"
    />
  )
}

/** The last row of a `PickPanel`: the note and the buttons that send it. */
export const PICK_FOOTER_CLASS =
  'flex items-end gap-2 border-t border-border/40 px-4 py-2.5 max-md:flex-col max-md:items-stretch'
