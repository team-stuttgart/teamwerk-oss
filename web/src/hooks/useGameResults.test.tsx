import { describe, test, expect, afterEach, vi } from 'vitest'
import { renderHook, waitFor, cleanup, act } from '@testing-library/react'
import { useGameResults } from './useGameResults'

const mockGet = vi.fn()
const mockPost = vi.fn()
vi.mock('../lib/api', () => ({
  api: {
    get: (...args: unknown[]) => mockGet(...args),
    post: (...args: unknown[]) => mockPost(...args),
  },
}))
vi.mock('../contexts/AuthContext', () => ({ useAuth: () => ({ user: { id: 7 } }) }))

let liveHandler: ((event: string) => void) | null = null
vi.mock('./useLiveUpdates', () => ({
  useLiveUpdates: (h: (event: string) => void) => { liveHandler = h },
}))

const item = { id: 3, kind: 'result', scope: 'own', team: 'Männer 2', url: '/termine/spiel/1', isHome: true, goalsFor: 28, goalsAgainst: 24, outcome: 'win' }

afterEach(() => {
  cleanup()
  mockGet.mockReset()
  mockPost.mockReset()
  liveHandler = null
})

describe('useGameResults', () => {
  test('lädt beim Start und liefert die offenen Meldungen', async () => {
    mockGet.mockResolvedValue({ data: { items: [item], latestId: 3 } })
    const { result } = renderHook(() => useGameResults())
    await waitFor(() => expect(result.current.items).toHaveLength(1))
    expect(mockGet).toHaveBeenCalledWith('/game-results/pending')
  })

  test('dismiss leert und bestätigt bis latestId', async () => {
    mockGet.mockResolvedValue({ data: { items: [item], latestId: 5 } })
    mockPost.mockResolvedValue({})
    const { result } = renderHook(() => useGameResults())
    await waitFor(() => expect(result.current.items).toHaveLength(1))
    act(() => result.current.dismiss())
    expect(result.current.items).toHaveLength(0)
    expect(mockPost).toHaveBeenCalledWith('/game-results/ack', { up_to_id: 5 })
  })

  test('fragt bei Rückkehr in den Vordergrund und auf SSE neu ab', async () => {
    mockGet.mockResolvedValue({ data: { items: [], latestId: 0 } })
    renderHook(() => useGameResults())
    await waitFor(() => expect(mockGet).toHaveBeenCalledTimes(1))
    act(() => { document.dispatchEvent(new Event('visibilitychange')) })
    await waitFor(() => expect(mockGet).toHaveBeenCalledTimes(2))
    act(() => liveHandler?.('game-results'))
    await waitFor(() => expect(mockGet).toHaveBeenCalledTimes(3))
    act(() => liveHandler?.('games-updated'))
    expect(mockGet).toHaveBeenCalledTimes(3)
  })

  test('nur ausgeblendete Meldungen werden still bestätigt', async () => {
    mockGet.mockResolvedValue({ data: { items: [], latestId: 9 } })
    mockPost.mockResolvedValue({})
    renderHook(() => useGameResults())
    await waitFor(() => expect(mockPost).toHaveBeenCalledWith('/game-results/ack', { up_to_id: 9 }))
  })

  test('veraltete Antwort öffnet das Modal nach dem Schließen nicht wieder', async () => {
    let resolve: (v: unknown) => void = () => {}
    mockGet.mockReturnValueOnce(new Promise(r => { resolve = r }))
    mockGet.mockResolvedValue({ data: { items: [], latestId: 0 } })
    mockPost.mockResolvedValue({})
    const { result } = renderHook(() => useGameResults())
    act(() => result.current.dismiss())
    await act(async () => { resolve({ data: { items: [item], latestId: 3 } }) })
    expect(result.current.items).toHaveLength(0)
  })

  test('Abruf nach dem Schließen bringt bestätigte Meldungen nicht zurück', async () => {
    mockGet.mockResolvedValue({ data: { items: [item], latestId: 3 } })
    mockPost.mockResolvedValue({})
    const { result } = renderHook(() => useGameResults())
    await waitFor(() => expect(result.current.items).toHaveLength(1))
    act(() => result.current.dismiss())
    act(() => liveHandler?.('game-results'))
    await waitFor(() => expect(mockGet).toHaveBeenCalledTimes(2))
    expect(result.current.items).toHaveLength(0)
  })

  test('Auslöser während eines Abrufs wird nachgeholt', async () => {
    let resolve: (v: unknown) => void = () => {}
    mockGet.mockReturnValueOnce(new Promise(r => { resolve = r }))
    mockGet.mockResolvedValue({ data: { items: [item], latestId: 3 } })
    const { result } = renderHook(() => useGameResults())
    act(() => liveHandler?.('game-results'))
    await act(async () => { resolve({ data: { items: [], latestId: 0 } }) })
    await waitFor(() => expect(result.current.items).toHaveLength(1))
    expect(mockGet).toHaveBeenCalledTimes(2)
  })

  test('ohne offene Meldungen kein Ack', async () => {
    mockGet.mockResolvedValue({ data: { items: [], latestId: 0 } })
    const { result } = renderHook(() => useGameResults())
    await waitFor(() => expect(mockGet).toHaveBeenCalled())
    act(() => result.current.dismiss())
    expect(mockPost).not.toHaveBeenCalled()
  })
})
