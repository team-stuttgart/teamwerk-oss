import { describe, test, expect, vi } from 'vitest'
import { screen } from '@testing-library/react'
import MemberStammdatenTab from '../MemberStammdatenTab'
import { renderAsPersona, flushAsync } from '../../../test/renderAsPersona'

vi.mock('../../../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))

// renderAsPersona meldet jede Persona als Nutzer 1 an.
function renderTab(personaId: string, form: Record<string, unknown>) {
  renderAsPersona(
    <MemberStammdatenTab
      form={{
        first_name: 'Max', last_name: 'Mustermann', date_of_birth: '', member_number: '', pass_number: '',
        handball_360_id: '', position: '', gender: '', status: 'aktiv', ...form,
      }}
      memberId={5}
      isNew={false}
      drafts={[]}
      onFormChange={() => {}}
      onDraftAccept={async () => {}}
      onDraftReject={async () => {}}
      onSave={async () => {}}
      saving={false}
      saved={false}
      error=""
    />,
    personaId,
    { mocks: [{ url: /\/club-functions\/options$/, data: [
      { key: 'spieler', label: 'Spieler', scope: 'verein', is_player: true, extern_allowed: false, archived: false },
      { key: 'vorstand', label: 'Vorstand', scope: 'verein', is_player: false, extern_allowed: false, archived: false },
      { key: 'alt', label: 'Alte Funktion', scope: 'verein', is_player: false, extern_allowed: false, archived: true },
      { key: 'weg', label: 'Weg', scope: 'verein', is_player: false, extern_allowed: false, archived: true },
    ] }] },
  )
}

describe('MemberStammdatenTab — Vereinsfunktionen', () => {
  test('Liste aus der API, archivierte nur bei bestehender Zuweisung', async () => {
    renderTab('vorstand', { user_id: 2, club_functions: ['alt'] })
    await flushAsync()
    expect(screen.getByRole('checkbox', { name: /Vorstand/ })).toBeInTheDocument()
    expect(screen.getByRole('checkbox', { name: /Alte Funktion/ })).toBeChecked()
    expect(screen.getByText('(archiviert)')).toBeInTheDocument()
    expect(screen.queryByRole('checkbox', { name: /Weg/ })).not.toBeInTheDocument()
  })

  test('Vorstand: eigene Funktionen gesperrt mit Hinweis', async () => {
    renderTab('vorstand', { user_id: 1, club_functions: ['vorstand'] })
    await flushAsync()
    expect(screen.getByRole('checkbox', { name: /Vorstand/ })).toBeDisabled()
    expect(screen.getByText(/ein anderes Vorstandsmitglied oder der Admin/)).toBeInTheDocument()
  })

  test('Vorstand: Funktionen anderer Mitglieder bleiben bearbeitbar', async () => {
    renderTab('vorstand', { user_id: 2, club_functions: ['vorstand'] })
    await flushAsync()
    expect(screen.getByRole('checkbox', { name: /Vorstand/ })).not.toBeDisabled()
  })

  test('Admin: auch die eigenen Funktionen', async () => {
    renderTab('admin', { user_id: 1, club_functions: ['vorstand'] })
    await flushAsync()
    expect(screen.getByRole('checkbox', { name: /Vorstand/ })).not.toBeDisabled()
  })
})
