import { describe, test, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import DutySlotList, { type BoardSlot } from './DutySlotList'
import { PersonContactProvider } from '../contexts/PersonContactContext'
import { api } from '../lib/api'

// Vorstand/Admin entfernen fremde Einträge über das ⋮-Menü („Eintrag entfernen…“),
// damit sich andere eintragen können. Das Board liefert dafür can.remove_assignment
// und je Eingetragenem die assignment_id.

vi.mock('../contexts/AuthContext', () => ({
  useAuth: () => ({ user: { id: 1, name: 'Alice', role: 'standard' } }),
}))
vi.mock('../lib/api', () => ({ api: { post: vi.fn(), delete: vi.fn().mockResolvedValue({}), get: vi.fn().mockResolvedValue({ data: {} }), put: vi.fn() } }))

function slot(overrides: Partial<BoardSlot> = {}): BoardSlot {
  return {
    id: 7, duty_type: 'Spielbericht', duty_type_id: 3, has_instruction: false, event_time: '15:00',
    hours_value: 1, slots_total: 2, vacancies: 0, claimed_by_me: false, comment_count: 0,
    assignees: [
      { user_id: 10, name: 'Max Mustermann', assignment_id: 100 },
      { user_id: 11, name: 'Erika Musterfrau', assignment_id: 101 },
    ],
    can: { remove_assignment: true },
    ...overrides,
  }
}

function renderList(s: BoardSlot) {
  const onReload = vi.fn()
  render(
    <MemoryRouter>
      <PersonContactProvider>
        <DutySlotList slots={[s]} isPast={true} canEdit={false} onReload={onReload} />
      </PersonContactProvider>
    </MemoryRouter>,
  )
  return { onReload }
}

function openRemoveDialog() {
  fireEvent.click(screen.getAllByRole('button', { name: 'Aktionen' })[0])
  fireEvent.click(screen.getByRole('menuitem', { name: 'Eintrag entfernen…' }))
}

describe('DutySlotList — Eintrag entfernen (Vorstand/Admin)', () => {
  beforeEach(() => vi.mocked(api.delete).mockClear())

  test('mehrere Eingetragene: Person wählen, dann DELETE auf deren Eintrag', async () => {
    const { onReload } = renderList(slot())
    openRemoveDialog()

    const remove = screen.getByRole('button', { name: 'Entfernen' })
    expect(remove).toBeDisabled()
    fireEvent.click(screen.getByLabelText('Erika Musterfrau'))
    fireEvent.click(remove)

    await waitFor(() => expect(api.delete).toHaveBeenCalledWith('/duty-assignments/101'))
    await waitFor(() => expect(onReload).toHaveBeenCalled())
  })

  test('ein Eingetragener: direkte Rückfrage mit Namen', async () => {
    renderList(slot({ assignees: [{ user_id: 10, name: 'Max Mustermann', assignment_id: 100 }] }))
    openRemoveDialog()

    expect(screen.getByRole('dialog')).toHaveTextContent('Max Mustermann aus diesem Dienst austragen?')
    fireEvent.click(screen.getByRole('button', { name: 'Entfernen' }))
    await waitFor(() => expect(api.delete).toHaveBeenCalledWith('/duty-assignments/100'))
  })

  test('Abbrechen entfernt nichts', () => {
    renderList(slot())
    openRemoveDialog()
    fireEvent.click(screen.getByRole('button', { name: 'Abbrechen' }))
    expect(api.delete).not.toHaveBeenCalled()
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  test('ohne Recht kein Menüeintrag', () => {
    renderList(slot({
      can: { remove_assignment: false },
      assignees: [{ user_id: 10, name: 'Max Mustermann' }],
    }))
    expect(screen.queryByRole('menuitem', { name: 'Eintrag entfernen…' })).not.toBeInTheDocument()
    // Ohne weitere Aktionen gibt es gar kein Menü.
    expect(screen.queryByRole('button', { name: 'Aktionen' })).not.toBeInTheDocument()
  })

  test('ohne Eingetragene kein Menüeintrag', () => {
    renderList(slot({ assignees: [], vacancies: 2 }))
    const triggers = screen.queryAllByRole('button', { name: 'Aktionen' })
    triggers.forEach(t => fireEvent.click(t))
    expect(screen.queryByRole('menuitem', { name: 'Eintrag entfernen…' })).not.toBeInTheDocument()
  })
})
