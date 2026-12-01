/**
 * DutyNudgeModal — Einladungs-Sheet der Dienst-Motivation (Change dienst-motivation).
 */
import { describe, test, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, cleanup, fireEvent, waitFor } from '@testing-library/react'
import DutyNudgeModal from './DutyNudgeModal'
import type { DutyNudge, NudgeSlot } from '../lib/dutyNudges'
import { getApiMock, setupApiMock } from '../test/apiMock'

const slot = (over: Partial<NudgeSlot> = {}): NudgeSlot => ({
  id: 11, date: '2026-12-05', time: '14:00', type: 'Kuchenverkauf', hours: 2, has_instruction: true,
  event_name: 'mD1 – TV Musterstadt', event_type: 'heim', free: 1, ...over,
})

const nudge = (over: Partial<DutyNudge> = {}): DutyNudge => ({
  id: 3, kind: 'einladung', team_id: 1, team: 'D-Jugend männlich 1', helpers: 19,
  game: { id: 5, date: '2026-12-05', time: '15:00', opponent: 'TV Musterstadt', venue: 'Sporthalle Nord' },
  slots: [slot()], ...over,
})

beforeEach(() => { setupApiMock() })
afterEach(() => cleanup())

function claims() {
  return getApiMock().history.post.filter(r => r.url?.startsWith('/duty-board/'))
}

describe('DutyNudgeModal', () => {
  test('ohne Einladung nichts', () => {
    const { container } = render(<DutyNudgeModal items={[]} thanksEnabled onRespond={vi.fn()} />)
    expect(container).toBeEmptyDOMElement()
  })

  test('Einladung zeigt den Dienst, „Ich bin dabei“ trägt ein und dankt', async () => {
    const onRespond = vi.fn().mockResolvedValue(undefined)
    render(<DutyNudgeModal items={[nudge()]} thanksEnabled onRespond={onRespond} />)
    expect(screen.getByRole('dialog', { name: 'Einladung' })).toBeInTheDocument()
    const card = screen.getByLabelText('Einladung: Kuchenverkauf')
    expect(card).toHaveTextContent('Wir brauchen dich')
    expect(card).toHaveTextContent('Heimspiel D-Jugend männlich 1')
    expect(card).toHaveTextContent('14:00 Uhr · 2 Std. · Sporthalle Nord')
    expect(card).toHaveTextContent('Anleitung liegt bereit')
    // keine persönliche Bilanz
    expect(card).not.toHaveTextContent(/Soll|von \d+ Diensten/)

    fireEvent.click(screen.getByRole('button', { name: 'Ich bin dabei' }))
    await waitFor(() => expect(onRespond).toHaveBeenCalledWith(3, 'accepted'))
    expect(claims().map(r => r.url)).toEqual(['/duty-board/11/claim'])
    const thanks = await screen.findByLabelText('Danke')
    expect(thanks).toHaveTextContent('Du bist dabei: Kuchenverkauf am Samstag, 14:00 Uhr.')
    expect(thanks).toHaveTextContent('Mit dir haben schon 19 Familien der D-Jugend männlich 1 mitgeholfen.')
    expect(thanks.querySelector('.ui-confetti')).not.toBeNull()
  })

  test('„Diesmal nicht“ antwortet declined ohne Eintrag', () => {
    const onRespond = vi.fn()
    render(<DutyNudgeModal items={[nudge()]} thanksEnabled onRespond={onRespond} />)
    fireEvent.click(screen.getByRole('button', { name: 'Diesmal nicht' }))
    expect(onRespond).toHaveBeenCalledWith(3, 'declined')
    expect(claims()).toHaveLength(0)
  })

  test('Schließen gilt als gesehen', () => {
    const onRespond = vi.fn()
    render(<DutyNudgeModal items={[nudge()]} thanksEnabled onRespond={onRespond} />)
    fireEvent.click(screen.getByRole('button', { name: 'Schließen' }))
    expect(onRespond).toHaveBeenCalledWith(3, 'seen')
  })

  test('ohne Danke-Karte schließt das Eintragen das Sheet', async () => {
    const onRespond = vi.fn().mockResolvedValue(undefined)
    render(<DutyNudgeModal items={[nudge()]} thanksEnabled={false} onRespond={onRespond} />)
    fireEvent.click(screen.getByRole('button', { name: 'Ich bin dabei' }))
    await waitFor(() => expect(onRespond).toHaveBeenCalledWith(3, 'accepted'))
    expect(screen.queryByLabelText('Danke')).toBeNull()
  })

  test('vergebener Platz: freundlicher Hinweis, keine Antwort', async () => {
    const mock = getApiMock()
    mock.reset()
    mock.onPost('/duty-board/11/claim').reply(409, { error: 'conflict' })
    mock.onAny().reply(200, [])
    const onRespond = vi.fn()
    render(<DutyNudgeModal items={[nudge()]} thanksEnabled onRespond={onRespond} />)
    fireEvent.click(screen.getByRole('button', { name: 'Ich bin dabei' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('inzwischen vergeben')
    expect(onRespond).not.toHaveBeenCalled()
  })

  test('Teamziel zeigt den Fortschritt der Mannschaft und freie Dienste', async () => {
    const onRespond = vi.fn().mockResolvedValue(undefined)
    render(<DutyNudgeModal
      items={[nudge({ kind: 'teamziel', game: undefined, progress: { filled: 41, total: 48 }, slots: [slot(), slot({ id: 12, type: 'Zeitnehmer', has_instruction: false })] })]}
      thanksEnabled
      onRespond={onRespond}
    />)
    const card = screen.getByLabelText('Teamziel D-Jugend männlich 1')
    expect(card).toHaveTextContent('Fast geschafft!')
    expect(card).toHaveTextContent('41 / 48')
    expect(card).toHaveTextContent('Noch 7 – mit dir sind es nur noch 6.')
    expect(screen.getByText('Passt vielleicht zu dir')).toBeInTheDocument()
    const rows = screen.getAllByRole('button', { name: 'Übernehmen' })
    expect(rows).toHaveLength(2)
    fireEvent.click(rows[1])
    await waitFor(() => expect(onRespond).toHaveBeenCalledWith(3, 'accepted'))
    expect(claims().map(r => r.url)).toEqual(['/duty-board/12/claim'])
    expect(await screen.findByLabelText('Danke')).toHaveTextContent('Zeitnehmer')
  })

  test('Countdown zeigt je Helfer-Platz einen Punkt, offene markiert', () => {
    render(<DutyNudgeModal
      items={[nudge({ kind: 'countdown', game: undefined, day: '2026-12-05', progress: { filled: 12, total: 15 } })]}
      thanksEnabled
      onRespond={vi.fn()}
    />)
    const card = screen.getByLabelText(/^Heimspieltag (heute|morgen|in)/)
    expect(card).toHaveTextContent('12 von 15 Helfer-Plätzen besetzt')
    expect(card).toHaveTextContent('Die letzten 3 Plätze machen den Tag komplett.')
    expect(card.querySelectorAll('.ui-nudge-dot')).toHaveLength(15)
    expect(card.querySelectorAll('.ui-nudge-dot[data-open]')).toHaveLength(3)
    expect(screen.getByText('Freie Plätze')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Später' })).toBeInTheDocument()
  })
})
