import { describe, test, expect, afterEach } from 'vitest'
import { render, screen, cleanup, fireEvent } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import TerminMatrix from './TerminMatrix'
import type { RsvpMatrix } from '../lib/terminMatrix'

// Change aufstellung-status-termine: Spielzellen tragen den Aufstellungsstatus
// als Fläche hinter dem Rückmeldesymbol; Trainings bleiben ohne Fläche.

afterEach(cleanup)

const ev = (kind: 'training' | 'game', id: number, date: string, event_type: 'training' | 'heim') =>
  ({ kind, id, date, time: '18:00', event_type, title: '', cancelled: false, rsvp_require_reason: false })

function matrix(): RsvpMatrix {
  return {
    team_id: 1,
    team_name: 'mB1',
    events: [ev('training', 1, '2099-05-01', 'training'), ev('game', 2, '2099-05-02', 'heim'), ev('game', 3, '2099-05-09', 'heim')],
    members: [
      {
        member_id: 10, name: 'Luca Musterbrenner', extended: false, is_self: false, can_respond: false,
        cells: [
          { status: 'confirmed', is_default: false },
          { status: 'confirmed', is_default: false, lineup: 'in' },
          { status: 'confirmed', is_default: false, lineup: 'open' },
        ],
      },
      {
        member_id: 11, name: 'Paul Musterhahn', extended: false, is_self: false, can_respond: false,
        cells: [
          { status: null, is_default: false },
          { status: null, is_default: false, lineup: 'out' },
          { status: null, is_default: false, lineup: 'open' },
        ],
      },
      {
        member_id: 12, name: 'Tim Musterroth', extended: false, is_self: false, can_respond: false,
        cells: [
          { status: 'declined', is_default: false },
          { status: 'declined', is_default: false, lineup: 'in' },
          { status: 'maybe', is_default: false, lineup: 'in' },
        ],
      },
    ],
  }
}

function renderMatrix() {
  render(
    <MemoryRouter>
      <TerminMatrix matrix={matrix()} columns={[0, 1, 2]} today="2099-01-01" />
    </MemoryRouter>,
  )
}

function cellBox(title: string) {
  const td = screen.getAllByTitle(title)[0]
  return td.querySelector('[data-lineup], span') as HTMLElement
}

describe('TerminMatrix — Aufstellung', () => {
  test('aufgestellt + zugesagt: grüne Fläche, Symbol weiß', () => {
    renderMatrix()
    const box = cellBox('zugesagt · aufgestellt')
    expect(box.dataset.lineup).toBe('in')
    expect(box.className).toContain('bg-brand-green')
    expect(box.querySelector('svg')!.getAttribute('class')).toContain('text-white')
  })

  test('aufgestellt ohne Zusage: nur grüner Rahmen, Symbol behält seine Farbe', () => {
    renderMatrix()
    for (const [title, tone] of [['abgesagt · aufgestellt', 'text-brand-danger'], ['vielleicht · aufgestellt', 'text-brand-warning']]) {
      const box = cellBox(title)
      expect(box.dataset.lineup).toBe('in')
      expect(box.className).toContain('border-brand-green')
      expect(box.className).not.toContain('bg-brand-green')
      expect(box.querySelector('svg')!.getAttribute('class')).toContain(tone)
    }
  })

  test('nicht aufgestellt: gestrichelt mit gestrichelter Diagonale hinter dem Symbol, keine graue Fläche', () => {
    renderMatrix()
    const box = cellBox('keine Rückmeldung · nicht aufgestellt')
    expect(box.className).toContain('border-[1.5px]')
    expect(box.className).toContain('border-dashed')
    expect(box.className).not.toContain('bg-brand-border')
    const diagonal = box.querySelector('[data-lineup-diagonal]')!
    expect(diagonal.querySelector('line')!.getAttribute('stroke-dasharray')).toBeTruthy()
    // Diagonale steht im DOM vor dem Symbol → liegt dahinter
    expect(box.firstElementChild).toBe(diagonal)
  })

  test('offen: nur gestrichelter Rahmen, ohne Diagonale', () => {
    renderMatrix()
    const box = cellBox('zugesagt · Aufstellung offen')
    expect(box.className).toContain('border-dashed')
    expect(box.className).toContain('bg-transparent')
    expect(box.querySelector('[data-lineup-diagonal]')).toBeNull()
  })

  test('Trainingszelle ohne Aufstellungsfläche', () => {
    renderMatrix()
    const td = screen.getAllByTitle('zugesagt')[0]
    const box = td.querySelector('span') as HTMLElement
    expect(box.dataset.lineup).toBeUndefined()
    expect(box.className).toContain('border-transparent')
  })

  test('Legende steht im Dialog hinter dem Info-Symbol und nennt alle drei Zustände', () => {
    renderMatrix()
    expect(screen.queryByRole('list', { name: 'Legende' })).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Legende anzeigen' }))
    expect(screen.getByRole('dialog', { name: 'Legende' })).toBeTruthy()
    const legend = screen.getByRole('list', { name: 'Legende' })
    for (const label of ['aufgestellt', 'nicht aufgestellt', 'Aufstellung offen']) {
      expect(legend.textContent).toContain(label)
    }
  })
})

// Change termin-matrix-kopfzeile-fixiert: die Titelzeile bleibt beim
// vertikalen Scrollen stehen. jsdom rechnet kein Sticky-Layout — geprüft werden
// die Invarianten, ohne die es im Browser nicht greift.
describe('TerminMatrix — fixierte Titelzeile', () => {
  test('Tabelle scrollt in einem eigenen Bereich, der auf den freien Platz schrumpft', () => {
    renderMatrix()
    const wrapper = screen.getByRole('table').parentElement as HTMLElement
    // overflow-x-auto allein wäre Scroll-Container ohne senkrechten Scroll:
    // sticky top-0 hätte dann keinen Bezug.
    expect(wrapper.className).toMatch(/(^|\s)overflow-auto(\s|$)/)
    // Ohne min-h-0 wüchse jede Flex-Ebene auf die volle Tabellenhöhe, und die
    // Seite scrollte statt der Tabelle — der Kopf liefe mit weg.
    expect(wrapper.className).toMatch(/(^|\s)min-h-0(\s|$)/)
    const card = wrapper.parentElement as HTMLElement
    expect(card.className).toMatch(/(^|\s)min-h-0(\s|$)/)
    expect(card.className).toMatch(/(^|\s)flex-col(\s|$)/)
    // Untergrenze: im Querformat auf dem Handy schrumpfte die Tabelle sonst auf
    // null Zeilen; reicht der Platz nicht, scrollt dann <main>.
    expect(card.parentElement!.className).toMatch(/(^|\s)min-h-40(\s|$)/)
  })

  test('ohne Zählzeile über der Tabelle', () => {
    renderMatrix()
    expect(screen.queryByText(/Trainings/)).toBeNull()
    expect(screen.queryByText(/Sonstige/)).toBeNull()
  })

  test('alle Kopfzellen sind oben fixiert, die Ecke „Spieler" liegt zuoberst', () => {
    renderMatrix()
    const heads = screen.getByRole('table').querySelectorAll('thead th')
    expect(heads.length).toBeGreaterThan(0)
    for (const th of heads) {
      expect(th.className).toMatch(/(^|\s)sticky(\s|$)/)
      expect(th.className).toMatch(/(^|\s)top-0(\s|$)/)
    }
    const corner = screen.getByRole('columnheader', { name: 'Spieler' })
    expect(corner.className).toMatch(/(^|\s)left-0(\s|$)/)
    expect(corner.className).toMatch(/(^|\s)z-30(\s|$)/)
    for (const th of heads) {
      if (th !== corner) expect(th.className).toMatch(/(^|\s)z-20(\s|$)/)
    }
  })

  test('Zeilenköpfe bleiben links fixiert unter der Titelzeile', () => {
    renderMatrix()
    const rowHead = screen.getByRole('rowheader', { name: /Luca Musterbrenner/ })
    expect(rowHead.className).toMatch(/(^|\s)sticky(\s|$)/)
    expect(rowHead.className).toMatch(/(^|\s)left-0(\s|$)/)
    expect(rowHead.className).toMatch(/(^|\s)z-10(\s|$)/)
  })
})

// Change ui-matchday-regeln: in der Variante matchday zeigt jede Zelle das einheitliche
// Rückmelde-Kästchen statt Daumen und Kreis; Bezeichnungen bleiben gleich.
describe('TerminMatrix — Rückmeldung unter matchday', () => {
  afterEach(() => { delete document.documentElement.dataset.ui })

  test('Zellen zeigen RsvpMark je Zustand, kein Daumen', () => {
    document.documentElement.dataset.ui = 'matchday'
    renderMatrix()
    const mark = (title: string) => screen.getAllByTitle(title)[0].querySelector('.ui-rsvp-mark')
    expect(mark('zugesagt')).toHaveClass('ui-rsvp-mark-yes')
    expect(mark('abgesagt')).toHaveClass('ui-rsvp-mark-no')
    expect(mark('keine Rückmeldung')).toHaveClass('ui-rsvp-mark-none')
    expect(document.querySelector('table .lucide-thumbs-up, table .lucide-circle')).toBeNull()
  })

  test('klassisch bleiben Daumen und Kreis', () => {
    renderMatrix()
    expect(document.querySelector('.ui-rsvp-mark')).toBeNull()
    expect(document.querySelector('table .ui-mx-yes')).not.toBeNull()
  })
})
