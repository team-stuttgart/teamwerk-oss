import { describe, test, expect } from 'vitest'
import { render, screen, within } from '@testing-library/react'
import PasswordGuide from './PasswordGuide'
import { passwordCriteria } from '../../lib/passwordCriteria'

describe('PasswordGuide', () => {
  test('Kriterien folgen der Eingabe', () => {
    const met = (pw: string) => passwordCriteria(pw).filter(c => c.met).map(c => c.label)
    expect(met('')).toEqual([])
    expect(met('kurz')).toEqual(['Kleinbuchstaben'])
    expect(met('A3.M2025hwdDeg!')).toEqual([
      'Mindestens 12 Zeichen', 'Großbuchstaben', 'Kleinbuchstaben', 'Ziffern', 'Sonderzeichen',
    ])
    // Umlaute zählen als Buchstaben, nicht als Sonderzeichen.
    expect(met('Ärger über Öl')).toEqual(['Mindestens 12 Zeichen', 'Großbuchstaben', 'Kleinbuchstaben'])
  })

  test('zeigt Checkliste, Erklärung und Merksatz-Beispiel', () => {
    render(<PasswordGuide password="abc" />)
    const list = screen.getByRole('list', { name: 'Passwort-Kriterien' })
    expect(within(list).getByText(/Mindestens 12 Zeichen/).textContent).toMatch(/Pflicht.*nicht erfüllt/)
    expect(within(list).getByText(/Kleinbuchstaben/).textContent).toMatch(/empfohlen.*: erfüllt/)
    expect(screen.getByText(/Nie doppelt verwenden/)).toBeTruthy()
    expect(screen.getByText(/Warum wechseln/)).toBeTruthy()
    expect(screen.getByText('A3.M2025hwdDeg!')).toBeTruthy()
    // „Warum und wie?“ startet eingeklappt (wie die Hilfe).
    expect(screen.getByText('Warum und wie?').closest('details')!.open).toBe(false)
  })
})
