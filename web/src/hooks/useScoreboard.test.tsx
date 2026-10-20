import { afterEach, beforeEach, describe, expect, test, vi } from 'vitest'
import { act, renderHook, waitFor } from '@testing-library/react'
import { useScoreboard } from './useScoreboard'
import { scoreboardState } from '../test/scoreboardFixture'

const mockGet = vi.fn()
const mockPost = vi.fn()
const mockDelete = vi.fn()
vi.mock('../lib/api', () => ({
  api: {
    get: (...a: unknown[]) => mockGet(...a),
    post: (...a: unknown[]) => mockPost(...a),
    put: vi.fn(),
    delete: (...a: unknown[]) => mockDelete(...a),
  },
}))
let liveCallback: (ev: string) => void = () => {}
vi.mock('./useLiveUpdates', () => ({
  useLiveUpdates: (cb: (ev: string) => void) => { liveCallback = cb },
}))

const networkError = () => Object.assign(new Error('Network Error'), { isAxiosError: true })

beforeEach(() => {
  mockGet.mockReset(); mockPost.mockReset(); mockDelete.mockReset()
  localStorage.clear()
  mockGet.mockResolvedValue({ data: scoreboardState() })
})
afterEach(() => vi.useRealTimers())

describe('useScoreboard', () => {
  test('lädt den Stand und lädt bei scoreboard-changed neu', async () => {
    const { result } = renderHook(() => useScoreboard(7))
    await waitFor(() => expect(result.current.state?.home.score).toBe(2))
    expect(mockGet).toHaveBeenCalledWith('/games/7/scoreboard')

    mockGet.mockResolvedValue({ data: scoreboardState({ home: { ...scoreboardState().home, score: 3 } }) })
    act(() => liveCallback('scoreboard-changed'))
    await waitFor(() => expect(result.current.state?.home.score).toBe(3))

    mockGet.mockClear()
    act(() => liveCallback('games'))
    expect(mockGet).not.toHaveBeenCalled()
  })

  test('ein Ereignis geht mit der Uhrzeit an den Server und der Stand kommt zurück', async () => {
    const { result } = renderHook(() => useScoreboard(7))
    await waitFor(() => expect(result.current.state).not.toBeNull())
    mockPost.mockResolvedValue({ data: scoreboardState({ home: { ...scoreboardState().home, score: 3 } }) })

    act(() => result.current.addEvent('home', 'goal'))
    await waitFor(() => expect(result.current.pending).toBe(0))
    expect(result.current.state?.home.score).toBe(3)
    expect(mockPost).toHaveBeenCalledWith('/games/7/scoreboard/events', { side: 'home', kind: 'goal', clock_sec: 754 })
  })

  test('im Funkloch wartet das Ereignis, zählt schon im Stand und geht später raus', async () => {
    const { result } = renderHook(() => useScoreboard(7))
    await waitFor(() => expect(result.current.state).not.toBeNull())
    mockPost.mockRejectedValueOnce(networkError())

    act(() => result.current.addEvent('away', 'seven_m_goal'))
    await waitFor(() => expect(mockPost).toHaveBeenCalledTimes(1))
    expect(result.current.pending).toBe(1)
    expect(result.current.state?.away.score).toBe(2) // 1 vom Server + 1 wartend
    expect(JSON.parse(localStorage.getItem('scoreboard-pending-7')!)).toHaveLength(1)

    mockPost.mockResolvedValue({ data: scoreboardState({ away: { ...scoreboardState().away, score: 2 } }) })
    act(() => { window.dispatchEvent(new Event('online')) })
    await waitFor(() => expect(result.current.pending).toBe(0))
    expect(localStorage.getItem('scoreboard-pending-7')).toBeNull()
    expect(result.current.state?.away.score).toBe(2)
  })

  test('ein abgelehntes Ereignis wird verworfen und gemeldet, nicht wiederholt', async () => {
    const { result } = renderHook(() => useScoreboard(7))
    await waitFor(() => expect(result.current.state).not.toBeNull())
    mockPost.mockRejectedValueOnce(Object.assign(new Error('x'), {
      isAxiosError: true, response: { status: 409, data: { error: 'scoreboard_closed' } },
    }))

    act(() => result.current.addEvent('home', 'goal'))
    await waitFor(() => expect(result.current.error).toMatch(/Spieltag ist vorbei/))
    expect(result.current.pending).toBe(0)
    expect(mockPost).toHaveBeenCalledTimes(1)
  })

  test('Rückgängig nimmt zuerst ein wartendes Ereignis zurück, sonst das jüngste des Servers', async () => {
    const { result } = renderHook(() => useScoreboard(7))
    await waitFor(() => expect(result.current.state).not.toBeNull())
    mockPost.mockRejectedValue(networkError())
    act(() => result.current.addEvent('home', 'goal'))
    await waitFor(() => expect(result.current.pending).toBe(1))

    await act(async () => { await result.current.undoLast() })
    expect(result.current.pending).toBe(0)
    expect(mockDelete).not.toHaveBeenCalled()

    mockDelete.mockResolvedValue({ data: scoreboardState() })
    await act(async () => { await result.current.undoLast() })
    expect(mockDelete).toHaveBeenCalledWith('/games/7/scoreboard/events/3')
  })

  test('Uhr starten schickt den lokalen Stand mit', async () => {
    const { result } = renderHook(() => useScoreboard(7))
    await waitFor(() => expect(result.current.state).not.toBeNull())
    mockPost.mockResolvedValue({ data: scoreboardState({ clock_running: true, clock_started_at: new Date().toISOString() }) })
    await act(async () => { await result.current.startClock() })
    expect(mockPost).toHaveBeenCalledWith('/games/7/scoreboard/clock', { action: 'start', clock_sec: 754 })
  })

  test('409 vom Server lädt den echten Stand nach', async () => {
    const { result } = renderHook(() => useScoreboard(7))
    await waitFor(() => expect(result.current.state).not.toBeNull())
    mockPost.mockRejectedValue(Object.assign(new Error('x'), {
      isAxiosError: true, response: { status: 409, data: { error: 'operator_busy' } },
    }))
    mockGet.mockClear()
    await act(async () => { await result.current.stopClock() })
    expect(result.current.error).toMatch(/anderer Zeitnehmer/)
    expect(mockGet).toHaveBeenCalled()
  })
})
