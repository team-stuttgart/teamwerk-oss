import { describe, expect, it, vi } from 'vitest'
import { installChunkReload } from '../chunkReload'

function fakeWindow() {
  const target = new EventTarget()
  const store = new Map<string, string>()
  const reload = vi.fn()
  const win = {
    addEventListener: target.addEventListener.bind(target),
    sessionStorage: {
      getItem: (k: string) => store.get(k) ?? null,
      setItem: (k: string, v: string) => void store.set(k, v),
    },
    location: { reload },
  } as unknown as Window
  const fire = () => {
    const ev = new Event('vite:preloadError', { cancelable: true })
    target.dispatchEvent(ev)
    return ev
  }
  return { win, reload, fire }
}

describe('installChunkReload', () => {
  it('lädt bei einem Chunk-Ladefehler einmal neu und unterdrückt den Fehler', () => {
    const { win, reload, fire } = fakeWindow()
    installChunkReload(win, () => 1_000_000)
    const ev = fire()
    expect(reload).toHaveBeenCalledTimes(1)
    expect(ev.defaultPrevented).toBe(true)
  })

  it('lädt nicht in einer Schleife: zweiter Fehler kurz danach läuft normal weiter', () => {
    const { win, reload, fire } = fakeWindow()
    let t = 1_000_000
    installChunkReload(win, () => t)
    fire()
    t += 2_000
    const ev = fire()
    expect(reload).toHaveBeenCalledTimes(1)
    expect(ev.defaultPrevented).toBe(false)
  })

  it('lädt nach Ablauf der Sperre wieder neu (nächstes Release)', () => {
    const { win, reload, fire } = fakeWindow()
    let t = 1_000_000
    installChunkReload(win, () => t)
    fire()
    t += 60_000
    fire()
    expect(reload).toHaveBeenCalledTimes(2)
  })
})
