/**
 * DutyNudgeSettings — Einstellungs-Tab der Dienst-Motivation.
 */
import { describe, test, expect, beforeEach, afterEach, vi } from 'vitest'
import { render, screen, fireEvent, waitFor, cleanup } from '@testing-library/react'
import DutyNudgeSettings from './DutyNudgeSettings'
import { getApiMock, setupApiMock } from '../test/apiMock'

vi.mock('../hooks/useLiveUpdates', () => ({ useLiveUpdates: () => {} }))

const settings = {
  enabled: false, variants: ['einladung', 'countdown', 'teamziel'], mode: 'gezielt', threshold_pct: 60,
  interval_days: 14, thanks: true, exempt_functions: ['trainer', 'spieler'],
  functions: [{ key: 'trainer', label: 'Trainer' }, { key: 'spieler', label: 'Spieler' }, { key: 'kassierer', label: 'Kassierer' }],
  candidates: 23,
}

beforeEach(() => { setupApiMock([{ url: '/settings/duty-nudges', data: settings }]) })
afterEach(() => cleanup())

describe('DutyNudgeSettings', () => {
  test('zeigt Vorschau, Varianten und Ausnahmen', async () => {
    render(<DutyNudgeSettings />)
    expect(await screen.findByText(/Heute kämen 23 Familien in Frage/)).toBeInTheDocument()
    expect(screen.getByLabelText('Dienst-Motivation aktiv')).not.toHaveClass('bg-brand-accent')
    expect(screen.getByRole('checkbox', { name: /Persönliche Einladung/ })).toBeChecked()
    expect(screen.getByRole('checkbox', { name: 'Trainer' })).toBeChecked()
    expect(screen.getByRole('checkbox', { name: 'Kassierer' })).not.toBeChecked()
  })

  test('Speichern schickt die geänderten Werte', async () => {
    render(<DutyNudgeSettings />)
    fireEvent.click(await screen.findByLabelText('Dienst-Motivation aktiv'))
    fireEvent.click(screen.getByRole('checkbox', { name: /Spieltag-Countdown/ }))
    fireEvent.click(screen.getByRole('checkbox', { name: 'Kassierer' }))
    fireEvent.change(screen.getByLabelText('Auswahl'), { target: { value: 'zufall' } })
    fireEvent.click(screen.getByRole('button', { name: 'Speichern' }))
    await waitFor(() => expect(getApiMock().history.put).toHaveLength(1))
    expect(JSON.parse(getApiMock().history.put[0].data)).toEqual({
      enabled: true, variants: ['einladung', 'teamziel'], mode: 'zufall', threshold_pct: 60,
      interval_days: 14, thanks: true, exempt_functions: ['trainer', 'spieler', 'kassierer'],
    })
    expect(await screen.findByText('Gespeichert')).toBeInTheDocument()
  })
})
