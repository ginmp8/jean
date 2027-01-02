import { createElement, type PropsWithChildren } from 'react'
import { act, renderHook } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { chatQueryKeys, useCloseSessions } from './chat'
import { useChatStore } from '@/store/chat-store'

const { mockInvoke } = vi.hoisted(() => ({ mockInvoke: vi.fn() }))

vi.mock('@/lib/transport', () => ({ invoke: mockInvoke }))
vi.mock('@/services/projects', () => ({
  isTauri: () => true,
  projectsQueryKeys: { all: ['projects'] },
}))

describe('useCloseSessions', () => {
  beforeEach(() => {
    mockInvoke.mockReset()
    mockInvoke.mockResolvedValue(null)
    useChatStore.setState({
      sendingSessionIds: {},
      waitingForInputSessionIds: {},
    })
  })

  it('stops and closes the whole group in one step', async () => {
    useChatStore.setState({
      sendingSessionIds: { 'child-running': true },
    })
    const queryClient = new QueryClient()
    const wrapper = ({ children }: PropsWithChildren) =>
      createElement(QueryClientProvider, { client: queryClient }, children)
    const { result } = renderHook(() => useCloseSessions(), { wrapper })

    const listKey = chatQueryKeys.sessions('wt')
    queryClient.setQueryData(listKey, {
      worktree_id: 'wt',
      sessions: ['lead', 'child-done', 'child-running', 'other'].map(id => ({
        id,
      })),
    })
    const listed: string[][] = []
    queryClient.getQueryCache().subscribe(() => {
      const data = queryClient.getQueryData<{ sessions: { id: string }[] }>(
        listKey
      )
      listed.push(data?.sessions.map(session => session.id) ?? [])
    })

    await act(() =>
      result.current('wt', '/wt', 'lead', ['child-done', 'child-running'])
    )

    expect(mockInvoke.mock.calls).toEqual([
      [
        'close_session',
        {
          worktreeId: 'wt',
          worktreePath: '/wt',
          sessionId: 'lead',
          subSessionIds: ['child-done', 'child-running'],
          stopSubSessions: true,
        },
      ],
    ])
    // No list state shows the sub-session without its lead.
    expect(
      listed.some(
        ids => !ids.includes('lead') && ids.some(id => id.startsWith('child-'))
      )
    ).toBe(false)
    expect(listed.at(-1)).toEqual(['other'])
  })
})
