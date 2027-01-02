import { useState } from 'react'
import { Button } from '@/components/ui/button'
import {
  inlineQuestionsAnswer,
  togglePick,
  type InlineQuestion,
} from './inline-question-utils'
import { PICK_FOOTER_CLASS, PickNoteInput, usePickNote } from './PickNote'
import { PickPanel, QuestionRows } from './QuestionRows'

/**
 * Numbered questions that the assistant asked as text, with their options as
 * rows of a panel, and an input for the user's own text. One single-choice
 * question without such text: a click sends "N. option" as the next user
 * message. Otherwise the user picks options and sends them with Send, together
 * with the text. Send needs one pick or a text; questions without a pick are
 * skipped.
 * With parallel work in the same message, ParallelPlanCard shows them instead.
 */
export function InlineQuestionOptions({
  questions,
  sessionId,
  disabled,
  onSend,
}: {
  questions: InlineQuestion[]
  sessionId: string
  disabled: boolean
  onSend: (text: string) => void
}) {
  const [picks, setPicks] = useState<number[][]>([])
  const [note, setNote] = usePickNote(sessionId, questions)
  const ownText = note.trim()
  // Questions without a pick are sent as not answered
  const anyPick = picks.some(selected => selected.length > 0)
  const isSingleChoice = questions.length === 1 && !questions[0]?.multiple
  const sendOnClick = isSingleChoice && !ownText && !anyPick
  const canSend = !disabled && (anyPick || ownText !== '')

  const send = (selected: number[][]) => {
    const answer = selected.some(options => options.length > 0)
      ? inlineQuestionsAnswer(questions, selected)
      : ''
    setNote('')
    onSend([answer, ownText].filter(Boolean).join('\n\n'))
  }

  return (
    <PickPanel title={questions.length === 1 ? 'Question' : 'Questions'}>
      <QuestionRows
        questions={questions}
        picks={picks}
        numbered={isSingleChoice}
        disabled={disabled}
        onPick={(questionIndex, optionIndex) =>
          sendOnClick
            ? send([[optionIndex]])
            : setPicks(current =>
                togglePick(questions, current, questionIndex, optionIndex)
              )
        }
      />
      <div className={PICK_FOOTER_CLASS}>
        <PickNoteInput
          value={note}
          disabled={disabled}
          onChange={setNote}
          onSubmit={() => canSend && send(picks)}
        />
        <Button size="sm" disabled={!canSend} onClick={() => send(picks)}>
          Send
        </Button>
      </div>
    </PickPanel>
  )
}
