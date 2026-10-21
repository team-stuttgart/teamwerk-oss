import { describe, test, expect, vi, beforeEach, afterEach } from 'vitest'
import { renderHook } from '@testing-library/react'
import { act } from 'react'
import { useChatEvents } from './useChatEvents'

let currentUser: { id: number } | null = { id: 7 }
vi.mock('../contexts/AuthContext', () => ({
  useAuth: () => ({ user: currentUser }),
}))

class FakeEventSource {
  static instances: FakeEventSource[] = []
  static get last(): FakeEventSource {
    return FakeEventSource.instances[FakeEventSource.instances.length - 1]
  }
  onmessage: ((e: { data: string }) => void) | null = null
  onerror: (() => void) | null = null
  onopen: (() => void) | null = null
  readyState = 0
  url: string
  closed = false
  constructor(url: string) {
    this.url = url
    FakeEventSource.instances.push(this)
  }
  close() {
    this.closed = true
    this.readyState = 2
  }
}

describe('useChatEvents', () => {
  beforeEach(() => {
    currentUser = { id: 7 }
    FakeEventSource.instances = []
    vi.stubGlobal('EventSource', FakeEventSource as unknown as typeof EventSource)
  })
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  // Regressionsschutz: der Access Token gehört nicht in die URL — der Server
  // wertet ihn nicht aus, Logs speichern ihn trotzdem.
  test('öffnet die Route ohne Query-Parameter', () => {
    renderHook(() => useChatEvents(vi.fn()))

    expect(FakeEventSource.last.url).toBe('/api/chat/events')
    expect(FakeEventSource.last.url).not.toContain('token')
  })

  test('reicht Chat-Ereignisse gebündelt durch', () => {
    vi.useFakeTimers()
    const cb = vi.fn()
    renderHook(() => useChatEvents(cb))

    act(() => { FakeEventSource.last.onmessage?.({ data: 'chat:new-broadcast' }) })
    expect(cb).not.toHaveBeenCalled()
    act(() => { vi.advanceTimersByTime(300) })

    expect(cb).toHaveBeenCalledWith('chat:new-broadcast')
    vi.useRealTimers()
  })

  // Eine Gruppennachricht samt Lesebestätigungen kommt als Burst: je Event-Typ
  // nur ein Callback, sonst lädt jeder Empfänger dieselben Listen mehrfach.
  test('Burst gleicher Ereignisse löst je Typ einen Callback aus', () => {
    vi.useFakeTimers()
    const cb = vi.fn()
    renderHook(() => useChatEvents(cb))
    const es = FakeEventSource.last

    act(() => {
      es.onmessage?.({ data: 'chat:new-message:5' })
      es.onmessage?.({ data: 'chat:read-receipt:5' })
      es.onmessage?.({ data: 'chat:new-message:5' })
      es.onmessage?.({ data: 'chat:new-message:9' })
      vi.advanceTimersByTime(300)
    })

    expect(cb.mock.calls.map((c) => c[0])).toEqual(['chat:new-message:5', 'chat:read-receipt:5', 'chat:new-message:9'])
    vi.useRealTimers()
  })

  test('verbindet ohne angemeldeten Nutzer nicht', () => {
    currentUser = null
    renderHook(() => useChatEvents(vi.fn()))

    expect(FakeEventSource.instances).toHaveLength(0)
  })

  test('baut bei Identitätswechsel neu auf', () => {
    const { rerender } = renderHook(() => useChatEvents(vi.fn()))
    const first = FakeEventSource.last

    currentUser = { id: 42 }
    rerender()

    expect(first.closed).toBe(true)
    expect(FakeEventSource.instances).toHaveLength(2)
  })
})
