import { describe, expect, test, vi } from 'vitest'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import ScoreboardConfigSheet from '../ScoreboardConfigSheet'
import { scoreboardState } from '../../test/scoreboardFixture'

const setup = (over = {}) => {
  const onSave = vi.fn().mockResolvedValue(true)
  const onClose = vi.fn()
  render(<ScoreboardConfigSheet open state={scoreboardState(over)} busy={false} onClose={onClose} onSave={onSave} />)
  return { onSave, onClose }
}

describe('ScoreboardConfigSheet', () => {
  test('Vorlage ersetzt die Abschnitte, Speichern schickt sie samt Namen', async () => {
    const { onSave, onClose } = setup()
    fireEvent.click(screen.getByRole('button', { name: '2 Halbzeiten' }))
    expect(screen.getByLabelText('Name Abschnitt 1')).toHaveValue('Halbzeit 1')
    expect(screen.getByLabelText('Minuten Abschnitt 2')).toHaveValue('30')
    expect(screen.queryByLabelText('Name Abschnitt 3')).toBeNull()

    fireEvent.click(screen.getByRole('button', { name: 'Speichern' }))
    await waitFor(() => expect(onSave).toHaveBeenCalled())
    const body = onSave.mock.calls[0][0]
    expect(body.periods).toEqual([
      { id: 11, name: 'Halbzeit 1', minutes: 30 },
      { id: 12, name: 'Halbzeit 2', minutes: 30 },
    ])
    expect(body.home_name).toBe('Herren 1')
    await waitFor(() => expect(onClose).toHaveBeenCalled())
  })

  test('Abschnitte sind beliebig erweiterbar, Minuten dürfen leer sein', async () => {
    const { onSave } = setup()
    fireEvent.click(screen.getByRole('button', { name: /Abschnitt hinzufügen/ }))
    expect(screen.getByLabelText('Name Abschnitt 4')).toBeInTheDocument()
    fireEvent.change(screen.getByLabelText('Name Abschnitt 4'), { target: { value: 'Verlängerung' } })
    fireEvent.change(screen.getByLabelText('Minuten Abschnitt 4'), { target: { value: '' } })
    fireEvent.click(screen.getByRole('button', { name: 'Speichern' }))
    await waitFor(() => expect(onSave).toHaveBeenCalled())
    expect(onSave.mock.calls[0][0].periods[3]).toEqual({ id: undefined, name: 'Verlängerung', minutes: null })
  })

  test('ungültige Eingaben sperren Speichern', () => {
    setup()
    fireEvent.change(screen.getByLabelText('Minuten Abschnitt 1'), { target: { value: '0' } })
    expect(screen.getByRole('button', { name: 'Speichern' })).toBeDisabled()
    fireEvent.change(screen.getByLabelText('Minuten Abschnitt 1'), { target: { value: '20' } })
    expect(screen.getByRole('button', { name: 'Speichern' })).toBeEnabled()
    fireEvent.change(screen.getByLabelText('Name Abschnitt 2'), { target: { value: '  ' } })
    expect(screen.getByRole('button', { name: 'Speichern' })).toBeDisabled()
  })

  test('der letzte Abschnitt lässt sich nicht entfernen', () => {
    setup({ periods: [{ id: 11, position: 0, name: 'Drittel 1', minutes: 20, home: 0, away: 0 }] })
    expect(screen.getByRole('button', { name: 'Abschnitt 1 entfernen' })).toBeDisabled()
  })
})
