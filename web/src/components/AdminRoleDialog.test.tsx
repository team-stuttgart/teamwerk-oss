import { describe, test, expect, vi } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import { AxiosError, AxiosHeaders } from 'axios'
import AdminRoleDialog, { durationLabel } from './AdminRoleDialog'

function axiosError(status: number, code: string) {
  return new AxiosError('fail', String(status), undefined, undefined, {
    status, statusText: '', data: { error: code }, headers: {}, config: { headers: new AxiosHeaders() },
  })
}

describe('AdminRoleDialog', () => {
  test('nennt die Dauer und sendet das Passwort', async () => {
    const onSubmit = vi.fn().mockResolvedValue(undefined)
    render(<AdminRoleDialog isOpen minutes={720} onClose={() => {}} onSubmit={onSubmit} />)
    expect(screen.getByText('12 Stunden')).toBeTruthy()
    const submit = screen.getByRole('button', { name: 'Admin-Rolle annehmen' }) as HTMLButtonElement
    expect(submit.disabled).toBe(true)
    fireEvent.change(screen.getByLabelText('Passwort'), { target: { value: 'geheim' } })
    fireEvent.click(submit)
    await waitFor(() => expect(onSubmit).toHaveBeenCalledWith('geheim'))
  })

  test('zeigt „Passwort falsch“ bei 401 invalid_credentials', async () => {
    const onSubmit = vi.fn().mockRejectedValue(axiosError(401, 'invalid_credentials'))
    render(<AdminRoleDialog isOpen minutes={720} onClose={() => {}} onSubmit={onSubmit} />)
    fireEvent.change(screen.getByLabelText('Passwort'), { target: { value: 'falsch' } })
    fireEvent.click(screen.getByRole('button', { name: 'Admin-Rolle annehmen' }))
    expect((await screen.findByRole('alert')).textContent).toContain('Passwort falsch')
  })

  test('zeigt die Sperre bei 429', async () => {
    const onSubmit = vi.fn().mockRejectedValue(axiosError(429, 'too_many_attempts'))
    render(<AdminRoleDialog isOpen minutes={720} onClose={() => {}} onSubmit={onSubmit} />)
    fireEvent.change(screen.getByLabelText('Passwort'), { target: { value: 'x' } })
    fireEvent.click(screen.getByRole('button', { name: 'Admin-Rolle annehmen' }))
    expect((await screen.findByRole('alert')).textContent).toContain('Zu viele Fehlversuche')
  })

  test('geschlossen rendert nichts', () => {
    const { container } = render(<AdminRoleDialog isOpen={false} minutes={720} onClose={() => {}} onSubmit={vi.fn()} />)
    expect(container.innerHTML).toBe('')
  })

  test('durationLabel', () => {
    expect(durationLabel(720)).toBe('12 Stunden')
    expect(durationLabel(60)).toBe('1 Stunde')
    expect(durationLabel(90)).toBe('90 Minuten')
  })
})
