import { describe, test, expect, afterEach, vi } from 'vitest'
import { renderHook, waitFor, cleanup, act } from '@testing-library/react'
import { useDutyNudges } from './useDutyNudges'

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

const item = { id: 3, kind: 'teamziel', team_id: 1, team: 'mD1', slots: [{ id: 1 }], helpers: 4 }

afterEach(() => {
  cleanup()
  mockGet.mockReset()
  mockPost.mockReset()
  liveHandler = null
})

describe('useDutyNudges', () => {
  test('lädt beim Start Einladungen und Danke-Schalter', async () => {
    mockGet.mockResolvedValue({ data: { items: [item], thanks_enabled: true } })
    const { result } = renderHook(() => useDutyNudges())
    await waitFor(() => expect(result.current.items).toHaveLength(1))
    expect(result.current.thanksEnabled).toBe(true)
    expect(mockGet).toHaveBeenCalledWith('/duty-nudges/pending')
  })

  test('respond nimmt die Einladung heraus und meldet sie', async () => {
    mockGet.mockResolvedValue({ data: { items: [item], thanks_enabled: true } })
    mockPost.mockResolvedValue({})
    const { result } = renderHook(() => useDutyNudges())
    await waitFor(() => expect(result.current.items).toHaveLength(1))
    await act(async () => { await result.current.respond(3, 'declined') })
    expect(result.current.items).toHaveLength(0)
    expect(mockPost).toHaveBeenCalledWith('/duty-nudges/3/respond', { response: 'declined' })
    // Ein später Abruf mit der alten Liste bringt sie nicht zurück.
    await act(async () => { liveHandler?.('duty-nudges') })
    await waitFor(() => expect(mockGet).toHaveBeenCalledTimes(2))
    expect(result.current.items).toHaveLength(0)
  })

  test('SSE duty-nudges lädt neu, andere Ereignisse nicht', async () => {
    mockGet.mockResolvedValue({ data: { items: [], thanks_enabled: false } })
    renderHook(() => useDutyNudges())
    await waitFor(() => expect(mockGet).toHaveBeenCalledTimes(1))
    act(() => { liveHandler?.('members') })
    act(() => { liveHandler?.('duty-nudges') })
    await waitFor(() => expect(mockGet).toHaveBeenCalledTimes(2))
  })
})
