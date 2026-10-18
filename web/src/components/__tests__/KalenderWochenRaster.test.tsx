import { describe, test, expect, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import KalenderWochenRaster, { type WeekDay, type WeekEvent } from '../KalenderWochenRaster'
import { weekDays } from '../../lib/week'

function ev(over: Partial<WeekEvent> & { key: string }): WeekEvent {
  return {
    domId: `kalender-${over.key}`,
    kind: 'heim',
    label: 'D1',
    start: '18:00',
    title: over.key,
    onClick: () => {},
    ...over,
  }
}

function week(events: Record<number, WeekEvent[]>, allDay: WeekDay['allDay'] = []): WeekDay[] {
  return weekDays('2026-10-19').map((date, i) => ({
    date,
    isToday: false,
    events: events[i] ?? [],
    allDay: i === 3 ? allDay : [],
  }))
}

const px = (el: HTMLElement, prop: 'top' | 'height') => parseFloat(el.style[prop])

describe('KalenderWochenRaster', () => {
  test('offene Dienste, besetzte Dienste und Notiz haben je ein eigenes Symbol', () => {
    render(<KalenderWochenRaster cascade={false} hourPx={60} minHeightPx={40} days={week({
      0: [ev({ key: 'game-1', openSlots: 2, note: 'Trikots weiß' })],
      1: [ev({ key: 'game-2', slotsFilled: true })],
      2: [ev({ key: 'game-3' })],
    })} />)
    const g1 = document.getElementById('kalender-game-1')!
    expect(g1.querySelector('[aria-label="2 Dienste offen"]')).not.toBeNull()
    expect(g1.querySelector('[aria-label="Hinweis vorhanden"]')).not.toBeNull()
    expect(g1.querySelector('svg.lucide-triangle-alert, svg.lucide-alert-triangle')).toBeNull()
    const g2 = document.getElementById('kalender-game-2')!
    expect(g2.querySelector('[aria-label="Dienste besetzt"]')).not.toBeNull()
    const g3 = document.getElementById('kalender-game-3')!
    expect(g3.querySelector('[aria-label$="Dienste offen"], [aria-label="Dienste besetzt"]')).toBeNull()
  })

  test('Position nach Uhrzeit, Höhe nach Dauer, Mindesthöhe wird nicht unterschritten', () => {
    // Bereich 16–21 Uhr (Standard), 60 px je Stunde
    render(<KalenderWochenRaster cascade={false} hourPx={60} minHeightPx={40} days={week({
      0: [ev({ key: 'training-1', kind: 'training', start: '19:00', end: '20:30' })],
      1: [ev({ key: 'training-2', kind: 'training', start: '17:00', end: '17:15' })],
      2: [ev({ key: 'game-3', start: '18:00' })],
    })} />)
    const t1 = document.getElementById('kalender-training-1')!
    expect(px(t1, 'top')).toBe(180)
    expect(px(t1, 'height')).toBe(90)
    const t2 = document.getElementById('kalender-training-2')!
    expect(px(t2, 'height')).toBe(40)
    // Spiel ohne Ende: 2 h ab Anwurf
    expect(px(document.getElementById('kalender-game-3')!, 'height')).toBe(120)
  })

  test('Treffzeit erscheint als Vorlauf über dem Spiel', () => {
    render(<KalenderWochenRaster cascade={false} hourPx={60} minHeightPx={40} days={week({
      0: [ev({ key: 'game-1', start: '18:00', meetTime: '17:00' })],
    })} />)
    const vorlauf = screen.getByTitle('Treff 17:00')
    expect(px(vorlauf, 'top')).toBe(60)
    expect(px(vorlauf, 'height')).toBe(60)
  })

  test('Treffen am Vortag steht in der Kachel statt als Vorlauf', () => {
    render(<KalenderWochenRaster cascade={false} hourPx={60} minHeightPx={40} days={week({
      0: [ev({ key: 'game-1', start: '18:00', meetTime: '23:30', meetPrevDay: true })],
    })} />)
    expect(screen.getByText('23:30 (Vortag)')).toBeInTheDocument()
    expect(screen.queryByTitle(/^Treff /)).toBeNull()
  })

  test('gleichzeitige Termine: Desktop nebeneinander, Handy versetzt übereinander', () => {
    const days = week({ 2: [
      ev({ key: 'training-1', kind: 'training', start: '19:00', end: '20:30' }),
      ev({ key: 'training-2', kind: 'training', start: '19:00', end: '20:30' }),
    ] })
    const { rerender } = render(<KalenderWochenRaster cascade={false} hourPx={60} minHeightPx={40} days={days} />)
    const widths = ['training-1', 'training-2'].map(k => document.getElementById(`kalender-${k}`)!.style.width)
    expect(widths).toEqual(['calc(50% - 4px)', 'calc(50% - 4px)'])
    rerender(<KalenderWochenRaster cascade hourPx={60} minHeightPx={40} days={days} />)
    const lefts = ['training-1', 'training-2'].map(k => document.getElementById(`kalender-${k}`)!.style.left).sort()
    expect(lefts).toEqual(['10px', '2px'])
  })

  test('abgesagtes Training ist durchgestrichen und ohne Zähler', () => {
    render(<KalenderWochenRaster cascade={false} hourPx={60} minHeightPx={40} days={week({
      0: [ev({ key: 'training-1', kind: 'training', start: '19:00', end: '20:30', cancelled: true, confirmed: 7 })],
    })} />)
    const t = document.getElementById('kalender-training-1')!
    expect(t.querySelector('.line-through')).not.toBeNull()
    expect(t.textContent).not.toContain('7')
  })

  test('Ganztagsband und Klick', async () => {
    const onClick = vi.fn()
    render(<KalenderWochenRaster cascade={false} hourPx={60} minHeightPx={40}
      days={week({}, [{ key: 'abs-1', label: 'Urlaub', title: 'Max Mustermann: Urlaub', className: '', onClick }])} />)
    await userEvent.click(screen.getByText('Urlaub'))
    expect(onClick).toHaveBeenCalled()
    // Name nur im Tooltip
    expect(screen.queryByText(/Mustermann/)).toBeNull()
  })

  test('Stundenbereich wächst mit frühen Terminen', () => {
    render(<KalenderWochenRaster cascade={false} hourPx={60} minHeightPx={40} days={week({
      6: [ev({ key: 'training-1', kind: 'training', start: '10:00', end: '11:30' })],
    })} />)
    expect(screen.getByText('11:00')).toBeInTheDocument()
    expect(px(document.getElementById('kalender-training-1')!, 'top')).toBe(0)
  })

  test('Handy: erster Tipp klappt den Tag auf und holt nach vorne, zweiter öffnet', async () => {
    const onA = vi.fn(); const onB = vi.fn()
    render(<KalenderWochenRaster cascade hourPx={60} minHeightPx={40} days={week({ 2: [
      ev({ key: 'training-1', kind: 'training', start: '19:00', end: '20:30', onClick: onA }),
      ev({ key: 'training-2', kind: 'training', start: '19:00', end: '20:30', onClick: onB }),
    ] })} />)
    const col = screen.getByTestId('kalender-tag-2026-10-21')
    const a = document.getElementById('kalender-training-1')!
    const b = document.getElementById('kalender-training-2')!
    // A liegt in Spur 0, also hinten
    await userEvent.click(a)
    expect(onA).not.toHaveBeenCalled()
    expect(col.style.flexGrow).toBe('4')
    expect(screen.getByTestId('kalender-tag-2026-10-19').style.flexGrow).toBe('1')
    expect(a.style.zIndex).toBe('40')
    // B ist jetzt verdeckt: Tipp holt B nach vorne, öffnet nicht
    await userEvent.click(b)
    expect(onB).not.toHaveBeenCalled()
    expect(b.style.zIndex).toBe('40')
    // B ist vorne: Tipp öffnet
    await userEvent.click(b)
    expect(onB).toHaveBeenCalledTimes(1)
    expect(onA).not.toHaveBeenCalled()
  })

  test('Handy: unverdeckter Termin im aufgeklappten Tag öffnet beim zweiten Tipp', async () => {
    const onClick = vi.fn()
    render(<KalenderWochenRaster cascade hourPx={60} minHeightPx={40} days={week({
      0: [ev({ key: 'game-1', start: '18:00', onClick })],
    })} />)
    const g = document.getElementById('kalender-game-1')!
    await userEvent.click(g)
    expect(onClick).not.toHaveBeenCalled()
    await userEvent.click(g)
    expect(onClick).toHaveBeenCalledTimes(1)
  })

  test('Handy: Tageskopf klappt auf und zu', async () => {
    render(<KalenderWochenRaster cascade hourPx={60} minHeightPx={40} days={week({})} />)
    const col = screen.getByTestId('kalender-tag-2026-10-20')
    await userEvent.click(screen.getByRole('button', { name: 'Di 20 aufklappen' }))
    expect(col.style.flexGrow).toBe('4')
    await userEvent.click(screen.getByRole('button', { name: 'Di 20 zuklappen' }))
    expect(col.style.flexGrow).toBe('1')
  })

  test('Desktop: erster Klick öffnet direkt', async () => {
    const onClick = vi.fn()
    render(<KalenderWochenRaster cascade={false} hourPx={60} minHeightPx={40} days={week({
      0: [ev({ key: 'game-1', start: '18:00', onClick })],
    })} />)
    await userEvent.click(document.getElementById('kalender-game-1')!)
    expect(onClick).toHaveBeenCalledTimes(1)
  })

  test('Dauerbalken zeigt das echte Ende kurzer Termine', () => {
    render(<KalenderWochenRaster cascade={false} hourPx={60} minHeightPx={40} days={week({
      0: [ev({ key: 'training-1', kind: 'training', start: '17:30', end: '17:45' })],
      1: [ev({ key: 'training-2', kind: 'training', start: '19:00', end: '20:30' })],
    })} />)
    const kurz = document.getElementById('kalender-training-1')!
    expect(px(kurz, 'height')).toBe(40)
    const bar = kurz.querySelector<HTMLElement>('[data-testid="dauerbalken"]')!
    expect(px(bar, 'height')).toBe(15)
    // schmale Darstellung trägt das Ende in eigener Zeile
    expect(kurz.textContent).toContain('17:45')
    expect(document.getElementById('kalender-training-2')!.querySelector('[data-testid="dauerbalken"]')).toBeNull()
  })
})

