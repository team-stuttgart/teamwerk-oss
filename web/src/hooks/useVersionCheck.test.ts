import { describe, test, expect, vi, beforeEach, afterEach } from 'vitest'
import { renderHook } from '@testing-library/react'
import { act } from 'react'

// Versionskanal: hängt am geteilten /api/events (useEventStream) und verbindet
// sich nach einem endgültigen Abbruch neu — vorher blieb er nach einem
// Server-Neustart (502) tot und der Update-Banner fehlte nach dem Deployment.

vi.mock('../contexts/AuthContext', () => ({ useAuth: () => ({ user: { id: 7 } }) }))

class FakeEventSource {
  static instances: FakeEventSource[] = []
  static get last() { return FakeEventSource.instances[FakeEventSource.instances.length - 1] }
  onmessage: ((e: { data: string }) => void) | null = null
  onerror: (() => void) | null = null
  onopen: (() => void) | null = null
  readyState = 0
  url: string
  constructor(url: string) { this.url = url; FakeEventSource.instances.push(this) }
  emit(data: string) { this.onmessage?.({ data }) }
  failFatally() { this.readyState = 2; this.onerror?.() }
  close() { this.readyState = 2 }
}

describe('useVersionCheck', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    vi.stubEnv('DEV', false)
    FakeEventSource.instances = []
    vi.stubGlobal('EventSource', FakeEventSource as unknown as typeof EventSource)
  })
  afterEach(() => {
    vi.useRealTimers()
    vi.unstubAllEnvs()
    vi.unstubAllGlobals()
  })

  test('meldet nach Neuverbindung eine neue Version als Update', async () => {
    const { useVersionCheck } = await import('./useVersionCheck')
    const { result } = renderHook(() => useVersionCheck())
    expect(FakeEventSource.instances).toHaveLength(1)
    expect(FakeEventSource.last.url).toBe('/api/events')

    act(() => { FakeEventSource.last.emit('__version:1.0.0') })
    expect(result.current.version).toBe('1.0.0')
    expect(result.current.updateAvailable).toBe(false)

    // Neustart hinter nginx: 502 → EventSource CLOSED → Neuverbindung nach 1 s.
    act(() => { FakeEventSource.last.failFatally() })
    act(() => { vi.advanceTimersByTime(1000) })
    expect(FakeEventSource.instances).toHaveLength(2)

    act(() => { FakeEventSource.last.emit('__version:1.1.0') })
    expect(result.current.version).toBe('1.0.0')
    expect(result.current.latestVersion).toBe('1.1.0')
    expect(result.current.updateAvailable).toBe(true)
  })

  test('ignoriert normale Live-Ereignisse', async () => {
    const { useVersionCheck } = await import('./useVersionCheck')
    const { result } = renderHook(() => useVersionCheck())
    act(() => { FakeEventSource.last.emit('games') })
    expect(result.current.version).toBeNull()
  })
})
