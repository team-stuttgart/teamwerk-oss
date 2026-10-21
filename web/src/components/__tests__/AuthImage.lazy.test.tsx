import { describe, test, expect, vi, beforeEach, afterEach } from 'vitest'
import { act, render, waitFor } from '@testing-library/react'
import AuthImage from '../AuthImage'
import { api } from '../../lib/api'

vi.mock('../../lib/api', () => ({
  api: {
    get: vi.fn(() =>
      Promise.resolve({ data: new Blob(['fake-bytes'], { type: 'image/png' }) }),
    ),
  },
}))

// Steuerbarer IntersectionObserver: Tests melden je Rand (Lade- bzw.
// Freigabezone), ob das Element darin liegt.
type Obs = { cb: IntersectionObserverCallback; margin: string; el?: Element }
let observers: Obs[] = []

class FakeIO {
  private o: Obs
  constructor(cb: IntersectionObserverCallback, opts?: IntersectionObserverInit) {
    this.o = { cb, margin: opts?.rootMargin ?? '' }
    observers.push(this.o)
  }
  observe(el: Element) {
    this.o.el = el
  }
  disconnect() {
    observers = observers.filter((o) => o !== this.o)
  }
  unobserve() {}
  takeRecords() {
    return []
  }
}

function report(margin: string, isIntersecting: boolean) {
  act(() => {
    for (const o of observers.filter((x) => x.margin === margin)) {
      o.cb([{ isIntersecting, target: o.el } as IntersectionObserverEntry], o as unknown as IntersectionObserver)
    }
  })
}

const LOAD = '150% 0px'
const RELEASE = '400% 0px'

let revoked: string[] = []
beforeEach(() => {
  observers = []
  revoked = []
  vi.mocked(api.get).mockClear()
  vi.stubGlobal('IntersectionObserver', FakeIO)
  let n = 0
  ;(URL as unknown as { createObjectURL: () => string }).createObjectURL = () => `blob:${++n}`
  ;(URL as unknown as { revokeObjectURL: (u: string) => void }).revokeObjectURL = (u) => {
    revoked.push(u)
  }
})
afterEach(() => {
  vi.unstubAllGlobals()
})

describe('AuthImage — Laden in Sichtnähe, Freigeben fern ab', () => {
  test('mit Server-Maßen lädt es erst in der Ladezone und gibt fern ab frei, ohne dass sich die Box ändert', async () => {
    const { container } = render(
      <AuthImage url="/media/1" naturalWidth={400} naturalHeight={300} className="max-w-full" />,
    )
    const placeholder = container.firstElementChild as HTMLElement
    expect(placeholder.tagName).toBe('DIV')
    expect(api.get).not.toHaveBeenCalled()

    report(LOAD, true)
    await waitFor(() => expect(container.querySelector('img')).not.toBeNull())
    expect(api.get).toHaveBeenCalledTimes(1)
    const img = container.querySelector('img') as HTMLImageElement
    expect(img.getAttribute('style')).toBe(placeholder.getAttribute('style'))

    // Noch in der Freigabezone: bleibt geladen.
    report(LOAD, false)
    expect(container.querySelector('img')).not.toBeNull()

    report(RELEASE, false)
    await waitFor(() => expect(container.querySelector('img')).toBeNull())
    expect(revoked).toContain(img.getAttribute('src'))
    const again = container.firstElementChild as HTMLElement
    expect(again.getAttribute('style')).toBe(img.getAttribute('style'))

    report(LOAD, true)
    await waitFor(() => expect(container.querySelector('img')).not.toBeNull())
    expect(api.get).toHaveBeenCalledTimes(2)
  })

  test('fill (Album-Kachel) ist ebenfalls verzögert', () => {
    render(<AuthImage url="/media/2" fill />)
    expect(api.get).not.toHaveBeenCalled()
  })

  test('ein fehlschlagendes Bild lädt nicht in Schleife neu', async () => {
    vi.mocked(api.get).mockImplementation(() => Promise.reject(new Error('404')))
    const { findByText } = render(<AuthImage url="/media/9" naturalWidth={10} naturalHeight={10} />)
    report(LOAD, true)
    await findByText('Bild nicht verfügbar')
    // Die Fehlermeldung ist das beobachtete Element; sie liegt im Sichtbereich.
    report(RELEASE, true)
    report(LOAD, true)
    await new Promise((r) => setTimeout(r, 20))
    expect(api.get).toHaveBeenCalledTimes(1)
    vi.mocked(api.get).mockImplementation(() =>
      Promise.resolve({ data: new Blob(['x'], { type: 'image/png' }) }),
    )
  })

  test('ohne Server-Maße lädt es sofort und ignoriert den Sichtbereich', async () => {
    render(<AuthImage url="/media/3" />)
    expect(api.get).toHaveBeenCalledTimes(1)
    expect(observers).toHaveLength(0)
  })

  test('ohne IntersectionObserver lädt es sofort', () => {
    vi.stubGlobal('IntersectionObserver', undefined)
    render(<AuthImage url="/media/4" naturalWidth={10} naturalHeight={10} />)
    expect(api.get).toHaveBeenCalledTimes(1)
  })
})
