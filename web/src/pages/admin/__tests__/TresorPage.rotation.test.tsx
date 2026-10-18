import { describe, test, expect, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import TresorPage from '../TresorPage'

vi.mock('../../../lib/api', () => ({
  api: { get: vi.fn().mockResolvedValue({ data: { configured: true } }), put: vi.fn() },
}))
vi.mock('../../../hooks/useLiveUpdates', () => ({ useLiveUpdates: () => {} }))
vi.mock('../../../contexts/VaultContext', () => ({
  useVault: () => ({ isUnlocked: true, unlock: vi.fn(), rotate: vi.fn(), lock: vi.fn(), publicKeyMismatch: false }),
}))
let role = 'standard'
vi.mock('../../../contexts/AuthContext', () => ({ useAuth: () => ({ user: { id: 1, role } }) }))

// Die Passphrase rotiert nur ein Admin (Server antwortet sonst 403).
describe('TresorPage: Passphrase ändern', () => {
  test('Kassierer sieht den Button nicht', async () => {
    role = 'standard'
    render(<TresorPage />)
    expect(await screen.findByText('Tresor entsperrt')).toBeTruthy()
    expect(screen.queryByText('Passphrase ändern')).toBeNull()
  })

  test('Admin sieht den Button', async () => {
    role = 'admin'
    render(<TresorPage />)
    expect(await screen.findByText('Passphrase ändern')).toBeTruthy()
  })
})
