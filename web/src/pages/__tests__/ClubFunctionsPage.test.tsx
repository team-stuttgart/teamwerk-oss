import { describe, test, expect, vi } from 'vitest'
import { screen, within, fireEvent } from '@testing-library/react'
import ClubFunctionsPage from '../ClubFunctionsPage'
import { renderAsPersona, flushAsync } from '../../test/renderAsPersona'
import { getApiMock } from '../../test/apiMock'

vi.mock('../../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))

const TEXTS = (b: string) => ({
  description: `Was ${b} umfasst.`, read_items: [`${b} lesen.`], write_items: [`${b} schreiben.`], team_text: `${b} im Kader.`,
})
const BLOCKS = [
  { block: 'mitglieder', label: 'Mitglieder', has_read: true, team_capable: true, sensitive_from: 'write', ...TEXTS('mitglieder') },
  { block: 'finanzen', label: 'Finanzen', has_read: true, team_capable: false, sensitive_from: 'read', ...TEXTS('finanzen'), team_text: '' },
  { block: 'kader', label: 'Kader', has_read: true, team_capable: true, sensitive_from: '', ...TEXTS('kader') },
  { block: 'spielplan_import', label: 'Spielplan-Import', has_read: false, team_capable: false, sensitive_from: '', ...TEXTS('spielplan_import'), read_items: null, team_text: '' },
]

function fn(id: number, key: string, label: string, extra: Record<string, unknown> = {}) {
  return {
    id, key, label, description: '', scope: 'verein', extern_allowed: false, leadership_group: false,
    chat_visible_default: false, is_player: false, is_system: false, sort_order: id * 10, archived: false,
    permissions: {}, member_count: 1, own: false, ...extra,
  }
}

function list(isAdmin: boolean) {
  return {
    is_admin: isAdmin,
    blocks: BLOCKS,
    functions: [
      fn(2, 'trainer', 'Trainer', { scope: 'mannschaft', is_system: true, permissions: { kader: 'write' } }),
      fn(4, 'vorstand', 'Vorstand', { own: !isAdmin, permissions: { mitglieder: 'write', finanzen: 'write' } }),
      fn(7, 'medien', 'Medien'),
    ],
  }
}

const PREVIEW = [
  { user_id: 5, name: 'Max Mustermann', gained: [{ block: 'kader', level: 'read', scope: 'verein' }], lost: [] },
]

async function renderPage(personaId: string, isAdmin: boolean) {
  renderAsPersona(<ClubFunctionsPage />, personaId, {
    mocks: [
      { url: '/club-functions', data: list(isAdmin) },
      { method: 'any', url: '/club-functions/7/preview', data: PREVIEW },
    ],
  })
  await flushAsync()
}

// Zelle der Matrix: ein Knopf „<Funktion>: <Bereich>: <Stufe>“, Klick schaltet weiter.
const cell = (name: string) => screen.getAllByRole('button', { name: new RegExp(`^${name}: `) })[0]

describe('ClubFunctionsPage', () => {
  test('Klick auf den Spaltentitel erklärt den Block', async () => {
    await renderPage('vorstand', false)
    fireEvent.click(screen.getAllByRole('button', { name: 'Finanzen: Erklärung anzeigen' })[0])
    const dialog = screen.getByRole('dialog', { name: 'Finanzen' })
    expect(within(dialog).getByText('Was finanzen umfasst.')).toBeInTheDocument()
    expect(within(dialog).getByText('finanzen lesen.')).toBeInTheDocument()
    expect(within(dialog).getByText('finanzen schreiben.')).toBeInTheDocument()
    expect(within(dialog).getByText('S lesen + schreiben: zusätzlich')).toBeInTheDocument()
    expect(within(dialog).getByText(/Wirkt nicht; nur vereinsweite Funktionen/)).toBeInTheDocument()
    expect(within(dialog).getByText(/Diesen Bereich vergibt nur der Admin\. Du kannst ihn hier nicht ändern\./)).toBeInTheDocument()
    fireEvent.click(within(dialog).getByRole('button', { name: 'Schließen' }))
    expect(screen.queryByRole('dialog')).toBeNull()
  })

  test('Schalter-Block: Erklärung ohne Lesestufe', async () => {
    await renderPage('admin', true)
    fireEvent.click(screen.getAllByRole('button', { name: 'Spielplan-Import: Erklärung anzeigen' })[0])
    const dialog = screen.getByRole('dialog', { name: 'Spielplan-Import' })
    expect(within(dialog).getByText('Angehakt: das kannst du')).toBeInTheDocument()
    expect(within(dialog).getByText('spielplan_import schreiben.')).toBeInTheDocument()
    expect(within(dialog).queryByText(/^L lesen/)).toBeNull()
  })

  test('Mannschaftsfunktion: Blöcke ohne Mannschaftsbezug sind nicht anwendbar', async () => {
    await renderPage('admin', true)
    expect(screen.getAllByLabelText('Finanzen: nicht anwendbar').length).toBeGreaterThan(0)
    expect(screen.queryAllByRole('button', { name: /^Trainer: Finanzen: / })).toHaveLength(0)
  })

  test('Admin: sensible Blöcke und eigene Funktionen bearbeitbar', async () => {
    await renderPage('admin', true)
    expect(cell('Medien: Finanzen')).not.toBeDisabled()
    expect(cell('Vorstand: Kader')).not.toBeDisabled()
  })

  test('Vorstand: sensible Zellen, „Mitglieder schreiben“ und die eigene Zeile sind schreibgeschützt', async () => {
    await renderPage('vorstand', false)
    // finanzen ist ab lesen sensibel.
    expect(cell('Medien: Finanzen')).toBeDisabled()
    // mitglieder: lesen erlaubt, schreiben nicht — der Knopf schaltet nur – ↔ L.
    fireEvent.click(cell('Medien: Mitglieder'))
    expect(cell('Medien: Mitglieder')).toHaveAccessibleName('Medien: Mitglieder: lesen')
    fireEvent.click(cell('Medien: Mitglieder'))
    expect(cell('Medien: Mitglieder')).toHaveAccessibleName('Medien: Mitglieder: kein Zugriff')
    // nicht-sensibel an fremder Funktion.
    expect(cell('Medien: Kader')).not.toBeDisabled()
    // eigene Funktion: alles gesperrt.
    expect(cell('Vorstand: Kader')).toBeDisabled()
    expect(screen.getByText(/ändert nur der Admin/)).toBeInTheDocument()
  })

  test('Änderung geht erst nach der Vorschau an den Server', async () => {
    await renderPage('vorstand', false)
    const mock = getApiMock()
    fireEvent.click(cell('Medien: Kader'))
    fireEvent.click(screen.getAllByRole('button', { name: /Prüfen/ })[0])
    await flushAsync()
    expect(screen.getByText('Max Mustermann')).toBeInTheDocument()
    expect(screen.getByText(/gewinnt: Kader \(lesen\)/)).toBeInTheDocument()
    expect(mock.history.put).toHaveLength(0)
    fireEvent.click(screen.getByRole('button', { name: 'Übernehmen' }))
    await flushAsync()
    expect(mock.history.put).toHaveLength(1)
    expect(JSON.parse(mock.history.put[0].data)).toEqual({ permissions: { kader: 'read' } })
  })

  test('Admin schaltet – → L → S → –', async () => {
    await renderPage('admin', true)
    const names = ['Medien: Kader: lesen', 'Medien: Kader: lesen + schreiben', 'Medien: Kader: kein Zugriff']
    for (const n of names) {
      fireEvent.click(cell('Medien: Kader'))
      expect(cell('Medien: Kader')).toHaveAccessibleName(n)
    }
  })

  test('Schalter-Blöcke kennen nur aus/an', async () => {
    await renderPage('admin', true)
    expect(screen.getAllByRole('checkbox', { name: 'Medien: Spielplan-Import' }).length).toBeGreaterThan(0)
  })
})

describe('ClubFunctionsPage — Kinderschutz-Pflicht', () => {
  const box = () => screen.getByRole('checkbox', { name: /Kinderschutz-Nachweise nötig/ }) as HTMLInputElement

  test('Admin kann die Eigenschaft setzen', async () => {
    await renderPage('admin', true)
    fireEvent.click(screen.getAllByRole('button', { name: 'Medien' })[0])
    expect(box().disabled).toBe(false)
    await flushAsync()
  })

  test('Vorstand ohne Admin-Rolle sieht sie nur', async () => {
    await renderPage('vorstand', false)
    fireEvent.click(screen.getAllByRole('button', { name: 'Medien' })[0])
    expect(box().disabled).toBe(true)
    await flushAsync()
  })
})
