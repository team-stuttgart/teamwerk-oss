import { describe, test, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import type MockAdapter from 'axios-mock-adapter'
import CloseAccountModal from './CloseAccountModal'
import { setupApiMock } from '../test/apiMock'

let mock: MockAdapter
const user = { id: 7, first_name: 'Max', last_name: 'Mustermann' }

beforeEach(() => {
  mock = setupApiMock()
  mock.reset()
})

function typeName(name: string) {
  fireEvent.change(screen.getByLabelText(/Zur Bestätigung/), { target: { value: name } })
}

describe('CloseAccountModal', () => {
  test('Schließen-Button erst frei, wenn der Name stimmt', () => {
    render(<CloseAccountModal user={user} mode="close" onClose={() => {}} onDone={() => {}} />)
    const submit = screen.getByRole('button', { name: 'Konto schließen' }) as HTMLButtonElement
    expect(submit.disabled).toBe(true)
    typeName('Max Muster')
    expect(submit.disabled).toBe(true)
    typeName('Max Mustermann')
    expect(submit.disabled).toBe(false)
  })

  test('sendet die gewählte Stufe an /users/{id}/close', async () => {
    let body: unknown
    mock.onPost('/users/7/close').reply(config => { body = JSON.parse(config.data); return [204] })
    const onDone = vi.fn()
    render(<CloseAccountModal user={user} mode="close" onClose={() => {}} onDone={onDone} />)
    fireEvent.click(screen.getByLabelText(/Schließen und pseudonymisieren/))
    typeName('Max Mustermann')
    fireEvent.click(screen.getByRole('button', { name: 'Konto schließen' }))
    await waitFor(() => expect(onDone).toHaveBeenCalled())
    expect(body).toEqual({ anonymization: 'pseudonym' })
  })

  test('zeigt den Fehler bei 409 und bleibt offen', async () => {
    mock.onPost('/users/7/close').reply(409, { error: 'account_closed' })
    const onDone = vi.fn()
    render(<CloseAccountModal user={user} mode="close" onClose={() => {}} onDone={onDone} />)
    typeName('Max Mustermann')
    fireEvent.click(screen.getByRole('button', { name: 'Konto schließen' }))
    expect(await screen.findByRole('alert')).toHaveProperty('textContent', 'Dieses Konto ist bereits geschlossen')
    expect(onDone).not.toHaveBeenCalled()
  })

  test('Daten reduzieren bietet nur höhere Stufen an und nutzt /anonymize', async () => {
    let body: unknown
    mock.onPost('/users/7/anonymize').reply(config => { body = JSON.parse(config.data); return [204] })
    const onDone = vi.fn()
    render(<CloseAccountModal user={{ ...user, anonymization: 'pseudonym' }} mode="reduce" onClose={() => {}} onDone={onDone} />)
    expect(screen.queryByLabelText(/Nur schließen/)).toBeNull()
    expect(screen.queryByLabelText(/Schließen und pseudonymisieren/)).toBeNull()
    expect(screen.getByLabelText(/Schließen und anonymisieren/)).toBeTruthy()
    typeName('Max Mustermann')
    fireEvent.click(screen.getByRole('button', { name: 'Daten reduzieren' }))
    await waitFor(() => expect(onDone).toHaveBeenCalled())
    expect(body).toEqual({ anonymization: 'anonym' })
  })
})
