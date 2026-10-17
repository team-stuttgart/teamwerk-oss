import { describe, test, expect, afterEach, vi } from 'vitest'
import { render, screen, cleanup, waitFor, fireEvent } from '@testing-library/react'
import AuditLogPage from './AuditLogPage'
import { buildAuditQuery, type AuditEntry } from '../../lib/auditLog'

const mockGet = vi.fn()
vi.mock('../../lib/api', () => ({
  api: { get: (...args: unknown[]) => mockGet(...args) },
}))

const ENTRY: AuditEntry = {
  id: 1,
  ts: '2026-10-16T09:15:00.000Z',
  user_id: 7,
  user_name: 'Max Mustermann',
  impersonated_by: null,
  impersonator_name: '',
  method: 'PUT',
  route: '/api/profile/me',
  params: '',
  status: 204,
  duration_ms: 12,
  request_id: '0123456789abcdef0123456789abcdef',
}

afterEach(() => {
  cleanup()
  mockGet.mockReset()
})

describe('buildAuditQuery', () => {
  const empty = { search: '', method: '', status: '', from: '', to: '' }

  test('Request-ID wird exakt gesucht, sonst die Route', () => {
    expect(buildAuditQuery({ ...empty, search: ENTRY.request_id }, 0).get('request_id')).toBe(ENTRY.request_id)
    const q = buildAuditQuery({ ...empty, search: 'profile' }, 0)
    expect(q.get('route')).toBe('profile')
    expect(q.get('request_id')).toBeNull()
  })

  test('leere Filter fehlen, Paginierung ist gesetzt', () => {
    const q = buildAuditQuery({ ...empty, status: '5xx', from: '2026-10-01' }, 50)
    expect(q.get('status')).toBe('5xx')
    expect(q.get('from')).toBe('2026-10-01')
    expect(q.get('method')).toBeNull()
    expect(q.get('offset')).toBe('50')
    expect(q.get('limit')).toBe('50')
  })
})

describe('AuditLogPage', () => {
  test('zeigt Einträge mit Nutzer, Route und Status', async () => {
    mockGet.mockResolvedValue({ data: { items: [ENTRY], total: 1 } })
    render(<AuditLogPage />)
    await waitFor(() => expect(screen.getAllByText('Max Mustermann').length).toBeGreaterThan(0))
    expect(screen.getAllByText('/api/profile/me').length).toBeGreaterThan(0)
    expect(screen.getAllByText('204').length).toBeGreaterThan(0)
    expect(mockGet.mock.calls[0][0]).toMatch(/^\/admin\/audit-log\?/)
  })

  test('Statusfilter landet in der Abfrage', async () => {
    mockGet.mockResolvedValue({ data: { items: [], total: 0 } })
    render(<AuditLogPage />)
    await waitFor(() => expect(mockGet).toHaveBeenCalled())
    fireEvent.change(screen.getByLabelText('Status'), { target: { value: '5xx' } })
    await waitFor(() => expect(mockGet.mock.calls.some(c => String(c[0]).includes('status=5xx'))).toBe(true))
  })

  test('Mehr laden hängt die nächste Seite an', async () => {
    mockGet
      .mockResolvedValueOnce({ data: { items: [ENTRY], total: 2 } })
      .mockResolvedValueOnce({ data: { items: [{ ...ENTRY, id: 2, route: '/api/members/{id}' }], total: 2 } })
    render(<AuditLogPage />)
    const more = await screen.findByText('Mehr laden')
    fireEvent.click(more)
    await waitFor(() => expect(screen.getAllByText('/api/members/{id}').length).toBeGreaterThan(0))
    expect(String(mockGet.mock.calls[1][0])).toContain('offset=1')
    expect(screen.getAllByText('/api/profile/me').length).toBeGreaterThan(0)
  })

  test('Impersonation wird kenntlich gemacht', async () => {
    mockGet.mockResolvedValue({ data: { items: [{ ...ENTRY, impersonated_by: 1, impersonator_name: 'Erika Admin' }], total: 1 } })
    render(<AuditLogPage />)
    await waitFor(() => expect(screen.getAllByText('Max Mustermann (als Erika Admin)').length).toBeGreaterThan(0))
  })
})
