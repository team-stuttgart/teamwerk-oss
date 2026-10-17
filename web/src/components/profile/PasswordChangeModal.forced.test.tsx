import { describe, test, expect, vi } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import PasswordChangeModal from './PasswordChangeModal'

// Pflicht-Passwortwechsel (Rotation, Modus „force“): der Dialog lässt sich
// nicht schließen, bietet nur „Abmelden“ und nennt die Begründung ausklappbar.

vi.mock('../../lib/api', () => ({ api: { post: vi.fn() } }))

describe('PasswordChangeModal — Pflichtwechsel', () => {
  test('nicht schließbar, Abmelden statt Abbrechen, Kommentar als Begründung', () => {
    const onClose = vi.fn()
    const logout = vi.fn()
    render(<PasswordChangeModal forced={{ comment: 'Vorfall beim Mailanbieter' }} onClose={onClose} logout={logout} />)

    expect(screen.getByRole('heading', { name: 'Neues Passwort erforderlich' })).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Schließen' })).toBeNull()
    expect(screen.queryByRole('button', { name: 'Abbrechen' })).toBeNull()

    fireEvent.keyDown(document, { key: 'Escape' })
    expect(onClose).not.toHaveBeenCalled()

    // Eine Begründung, unten unter „Warum und wie?“ — kein zweites „Warum?“ oben.
    expect(screen.queryByText('Warum?')).toBeNull()
    const details = screen.getByText('Warum und wie?').closest('details')!
    expect(details.textContent).toMatch(/Vorfall beim Mailanbieter/)
    expect(details.textContent).not.toMatch(/falsche Hände/)

    fireEvent.click(screen.getByRole('button', { name: 'Abmelden' }))
    expect(logout).toHaveBeenCalled()
  })

  test('ohne Kommentar steht die Standardbegründung', () => {
    render(<PasswordChangeModal forced={{}} onClose={() => {}} logout={() => {}} />)
    expect(screen.getByText('Warum und wie?').closest('details')!.textContent).toMatch(/falsche Hände/)
  })

  test('normaler Modus bleibt schließbar', () => {
    render(<PasswordChangeModal onClose={() => {}} logout={() => {}} />)
    expect(screen.getByRole('button', { name: 'Schließen' })).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Abbrechen' })).toBeTruthy()
    expect(screen.getByText('Warum und wie?').closest('details')!.textContent).toMatch(/falsche Hände/)
  })
})
