import 'fake-indexeddb/auto'
import { IDBFactory } from 'fake-indexeddb'
import { describe, test, expect, vi, beforeAll, beforeEach } from 'vitest'
import { render, screen, waitFor, act } from '@testing-library/react'
import { VaultProvider, useVault } from '../VaultContext'
import { generateVaultSetup, type VaultSetup } from '../../lib/crypto'
import * as vaultKeyStore from '../../lib/vaultKeyStore'

const mockGet = vi.fn()
vi.mock('../../lib/api', () => ({ api: { get: (...args: unknown[]) => mockGet(...args) } }))

// Steuerbarer Auth-Zustand statt des echten AuthProvider (der spricht mit dem Server).
let authState: { loading: boolean; user: { id: number } | null } = { loading: false, user: { id: 1 } }
vi.mock('../AuthContext', () => ({ useOptionalAuth: () => authState }))

const PASSPHRASE = 'eine starke passphrase'
const KDF_WAIT = { timeout: 30_000 }
let setup: VaultSetup

function Probe() {
  const { isUnlocked, unlock } = useVault()
  return (
    <div>
      <span data-testid="state">{isUnlocked ? 'unlocked' : 'locked'}</span>
      <button onClick={() => void unlock(PASSPHRASE)}>entsperren</button>
    </div>
  )
}

describe('VaultContext: Abmelden und Identitätswechsel sperren den Tresor', () => {
  beforeAll(async () => {
    setup = await generateVaultSetup(PASSPHRASE)
  }, 60_000)

  beforeEach(() => {
    vi.stubGlobal('indexedDB', new IDBFactory())
    mockGet.mockReset()
    mockGet.mockResolvedValue({
      data: {
        configured: true,
        group_public_key: setup.groupPublicKey,
        group_private_key_enc: setup.groupPrivateKeyEnc,
        vorstand_kdf_salt: setup.vorstandKdfSalt,
        vorstand_key_check: setup.vorstandKeyCheck,
      },
    })
    authState = { loading: false, user: { id: 1 } }
  })

  for (const [name, next] of [
    ['Logout', null],
    ['anderer Nutzer', { id: 2 }],
  ] as const) {
    test(name, async () => {
      const view = render(<VaultProvider><Probe /></VaultProvider>)
      await act(async () => { screen.getByText('entsperren').click() })
      await waitFor(() => expect(screen.getByTestId('state').textContent).toBe('unlocked'), KDF_WAIT)

      authState = { loading: false, user: next }
      view.rerender(<VaultProvider><Probe /></VaultProvider>)

      await waitFor(() => expect(screen.getByTestId('state').textContent).toBe('locked'))
      expect(await vaultKeyStore.get()).toBeNull()
      view.unmount()
    }, 60_000)
  }
})
