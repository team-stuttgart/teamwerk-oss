import { describe, test, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, waitFor, fireEvent } from '@testing-library/react'
import MockAdapter from 'axios-mock-adapter'
import { api } from '../../../lib/api'
import MemberAdminTab from '../MemberAdminTab'

let mock: MockAdapter
beforeEach(() => { mock = new MockAdapter(api, { onNoMatch: 'throwException' }) })
afterEach(() => { mock.restore() })

const eltern = [
  { user_id: 11, name: 'Erika Mustermann', email: 'erika@test.local', relation: 'parent' },
  { user_id: 12, name: 'Egon Mustermann', email: 'egon@test.local', relation: 'parent' },
]

function renderTab(sentAt: string | null = null, onSent = vi.fn()) {
  render(
    <MemberAdminTab
      isNew={false}
      memberId={5}
      memberName={{ first_name: 'Max', last_name: 'Mustermann' }}
      users={[]}
      invitations={[]}
      currentUserId={null}
      welcomeEmailSentAt={sentAt}
      onWelcomeEmailSent={onSent}
      onLinkUser={async () => {}}
      onLinkInvitation={async () => {}}
      saving={false}
      saved={false}
      error=""
    />,
  )
  return onSent
}

describe('MemberAdminTab Willkommensmail', () => {
  test('ein Kind ohne Konto kann an die Eltern senden, die Auswahl geht in den Aufruf', async () => {
    mock.onGet('/members/5/welcome-email/recipients').reply(200, { recipients: eltern, sent_at: '' })
    let body: unknown
    mock.onPost('/members/5/welcome-email').reply((cfg) => {
      body = JSON.parse(cfg.data)
      return [200, { sent_at: '2026-10-25T10:00:00Z', sent: 1, failed: 0 }]
    })
    const onSent = renderTab()
    expect(await screen.findByLabelText(/Erika Mustermann/)).toBeChecked()
    fireEvent.click(screen.getByLabelText(/Egon Mustermann/))
    fireEvent.click(screen.getByRole('button', { name: 'Willkommensmail senden' }))
    await waitFor(() => expect(onSent).toHaveBeenCalledWith('2026-10-25T10:00:00Z'))
    expect(body).toEqual({ recipient_user_ids: [11] })
  })

  test('ohne Empfänger steht der Grund da und der Knopf ist gesperrt', async () => {
    mock.onGet('/members/5/welcome-email/recipients').reply(200, { recipients: [], sent_at: '' })
    renderTab()
    expect(await screen.findByText(/Weder ein Nutzeraccount/)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Willkommensmail senden' })).toBeDisabled()
  })

  test('ohne gewählten Empfänger ist der Knopf gesperrt', async () => {
    mock.onGet('/members/5/welcome-email/recipients').reply(200, { recipients: [eltern[0]], sent_at: '' })
    renderTab()
    fireEvent.click(await screen.findByLabelText(/Erika Mustermann/))
    expect(screen.getByRole('button', { name: 'Willkommensmail senden' })).toBeDisabled()
  })

  test('nach dem Versand wird die Empfängerliste nicht mehr geladen', async () => {
    renderTab('2026-10-25T10:00:00Z')
    expect(await screen.findByText(/Mail wurde am/)).toBeInTheDocument()
    expect(mock.history.get).toHaveLength(0)
  })
})
