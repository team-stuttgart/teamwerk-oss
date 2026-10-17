import { describe, test, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import DutySlotList, { type BoardSlot } from './DutySlotList'
import { PersonContactProvider } from '../contexts/PersonContactContext'
import { api } from '../lib/api'
import type { ProxyChild } from '../pages/DutyPage'

// dienst-nachtragen: ein freier Slot in der Vergangenheit lässt sich nachträglich
// eintragen, aber nur nach der Rückfrage, ob er tatsächlich geleistet wurde.

vi.mock('../contexts/AuthContext', () => ({
  useAuth: () => ({ user: { id: 1, name: 'Alice', role: 'standard' } }),
}))
vi.mock('../lib/api', () => ({ api: { post: vi.fn().mockResolvedValue({}), delete: vi.fn(), get: vi.fn().mockResolvedValue({ data: {} }), put: vi.fn() } }))

function slot(overrides: Partial<BoardSlot> = {}): BoardSlot {
  return {
    id: 7, duty_type: 'Spielbericht', duty_type_id: 3, has_instruction: false, event_time: '15:00',
    hours_value: 1, slots_total: 1, vacancies: 1, claimed_by_me: false, assignees: [], comment_count: 0,
    ...overrides,
  }
}

function renderList(props: { isPast: boolean; slots?: BoardSlot[]; proxyChildren?: ProxyChild[] }) {
  const onReload = vi.fn()
  render(
    <MemoryRouter>
      <PersonContactProvider>
        <DutySlotList
          slots={props.slots ?? [slot()]}
          isPast={props.isPast}
          canEdit={false}
          onReload={onReload}
          proxyChildren={props.proxyChildren}
        />
      </PersonContactProvider>
    </MemoryRouter>,
  )
  return { onReload }
}

describe('DutySlotList — vergangene Dienste nachtragen', () => {
  beforeEach(() => vi.mocked(api.post).mockClear())

  test('freier vergangener Slot zeigt „Nachtragen“ statt „Eintragen“', () => {
    renderList({ isPast: true })
    expect(screen.getByRole('button', { name: 'Nachtragen' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Eintragen' })).not.toBeInTheDocument()
  })

  test('Nachtragen fragt erst nach und sendet dann performed: true', async () => {
    const { onReload } = renderList({ isPast: true })
    fireEvent.click(screen.getByRole('button', { name: 'Nachtragen' }))

    expect(api.post).not.toHaveBeenCalled()
    expect(screen.getByRole('dialog')).toHaveTextContent('Wurde er tatsächlich geleistet?')

    fireEvent.click(screen.getByRole('button', { name: 'Ja, geleistet' }))
    await waitFor(() => expect(api.post).toHaveBeenCalledWith('/duty-board/7/claim', { user_id: 1, performed: true }))
    await waitFor(() => expect(onReload).toHaveBeenCalled())
  })

  test('Abbrechen trägt nichts ein', () => {
    renderList({ isPast: true })
    fireEvent.click(screen.getByRole('button', { name: 'Nachtragen' }))
    fireEvent.click(screen.getByRole('button', { name: 'Abbrechen' }))
    expect(api.post).not.toHaveBeenCalled()
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  test('Elternteil wählt beim Nachtragen das Kind', async () => {
    renderList({ isPast: true, proxyChildren: [{ user_id: 42, member_id: 9, name: 'Max Mustermann' }] })
    fireEvent.click(screen.getByRole('button', { name: 'Nachtragen' }))
    fireEvent.click(screen.getByLabelText('Max Mustermann'))
    fireEvent.click(screen.getByRole('button', { name: 'Ja, geleistet' }))
    await waitFor(() => expect(api.post).toHaveBeenCalledWith('/duty-board/7/claim', { user_id: 42, performed: true }))
  })

  test('voller vergangener Slot bietet kein Nachtragen an', () => {
    renderList({ isPast: true, slots: [slot({ vacancies: 0 })] })
    expect(screen.queryByRole('button', { name: 'Nachtragen' })).not.toBeInTheDocument()
  })

  test('künftiger Slot trägt ohne Rückfrage und ohne performed ein', async () => {
    renderList({ isPast: false })
    fireEvent.click(screen.getByRole('button', { name: 'Eintragen' }))
    await waitFor(() => expect(api.post).toHaveBeenCalledWith('/duty-board/7/claim', { user_id: 1 }))
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })
})
