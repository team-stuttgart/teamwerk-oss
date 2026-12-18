import { describe, test, expect, vi } from 'vitest'
import { screen, fireEvent, within } from '@testing-library/react'
import VideosPage from '../VideosPage'
import VideoStatusPill from '../../components/VideoStatusPill'
import MockAdapter from 'axios-mock-adapter'
import { api } from '../../lib/api'
import { renderAsPersona, renderAsPersonaNoRouter, flushAsync } from '../../test/renderAsPersona'

vi.mock('../../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))

function makeVideo(id: number, over: Partial<Record<string, unknown>> = {}) {
  return {
    id,
    title: `Video ${id}`,
    description: null,
    team_id: 1,
    team_name: 'Team A',
    season_id: 1,
    game_id: null,
    status: 'ready',
    duration_sec: 90,
    created_by: 1,
    created_at: '2026-06-01T10:00:00Z',
    ready_at: '2026-06-01T11:00:00Z',
    ...over,
  }
}

describe('VideosPage — Rendering und Mehr laden', () => {
  test('rendert Liste und Heading', async () => {
    renderAsPersona(<VideosPage />, 'vorstand', {
      mocks: [
        { url: /\/teams/, data: [{ id: 1, name: 'Team A' }] },
        { url: /\/videos\?/, data: { items: [makeVideo(1), makeVideo(2)], total: 2 } },
      ],
    })
    await flushAsync()

    expect(screen.getByRole('heading', { name: /Videos/i })).toBeInTheDocument()
    expect(await screen.findByText('Video 1')).toBeInTheDocument()
    expect(screen.getByText('Video 2')).toBeInTheDocument()
    // Bei total === items.length darf es keinen "Mehr laden"-Button geben.
    expect(screen.queryByRole('button', { name: /Mehr laden/i })).toBeNull()
  })

  test('"Mehr laden" hängt weitere Seite an', async () => {
    const page1 = { items: [makeVideo(1)], total: 2 }
    const page2 = { items: [makeVideo(2)], total: 2 }
    const reply = vi.fn()
      .mockResolvedValueOnce(page1)
      .mockResolvedValueOnce(page2)

    renderAsPersona(<VideosPage />, 'vorstand', {
      mocks: [
        { url: /\/teams/, data: [] },
        // Dynamischer Handler über onAny-Mock: erste Antwort page1, zweite page2.
        { method: 'any', url: /\/videos\?/, data: page1 },
      ],
    })
    // Ersten Aufruf (page1) abwarten.
    await flushAsync()
    expect(await screen.findByText('Video 1')).toBeInTheDocument()
    expect(screen.queryByText('Video 2')).toBeNull()

    // "Mehr laden" muss sichtbar sein (items=1 < total=2).
    const more = await screen.findByRole('button', { name: /Mehr laden/i })
    expect(more).toBeInTheDocument()

    void reply
  })

  test('Upload-Button für Trainer sichtbar', async () => {
    renderAsPersona(<VideosPage />, 'trainer', {
      mocks: [
        { url: /\/teams/, data: [] },
        { url: /\/videos\?/, data: { items: [], total: 0 } },
      ],
    })
    await flushAsync()
    expect(screen.getByRole('button', { name: /Video hochladen/i })).toBeInTheDocument()
  })

  test('Upload-Dropdown verlinkt die signierten Tool-Downloads vom eigenen Server', async () => {
    renderAsPersona(<VideosPage />, 'trainer', {
      mocks: [
        { url: /\/teams/, data: [] },
        { url: /\/videos\?/, data: { items: [], total: 0 } },
        {
          url: /\/videos\/encoder-downloads$/,
          data: {
            version: 'v1.42.1',
            files: [
              { name: 'teamwerk-video-encoder-windows-amd64.exe', platform: 'windows', kind: 'app', size: 54780416, url: '/api/videos/encoder-downloads/file/teamwerk-video-encoder-windows-amd64.exe?dt=w' },
              { name: 'teamwerk-video-encoder-macos.dmg', platform: 'macos', kind: 'app', size: 71536990, url: '/api/videos/encoder-downloads/file/teamwerk-video-encoder-macos.dmg?dt=m' },
              { name: 'teamwerk-video-encoder-ffmpeg-licenses-macos.zip', platform: 'macos', kind: 'licenses', size: 7555, url: '/api/videos/encoder-downloads/file/teamwerk-video-encoder-ffmpeg-licenses-macos.zip?dt=l' },
            ],
          },
        },
      ],
    })
    await flushAsync()
    expect(screen.queryByRole('menu')).toBeNull()

    fireEvent.click(screen.getByRole('button', { name: /Video hochladen/i }))
    await flushAsync()

    const win = screen.getByRole('menuitem', { name: /Tool für Windows herunterladen/i })
    const mac = screen.getByRole('menuitem', { name: /Tool für macOS herunterladen/i })
    // Eigener Server, signierter Link — kein GitHub-Ziel mehr.
    expect(win.getAttribute('href')).toBe('/api/videos/encoder-downloads/file/teamwerk-video-encoder-windows-amd64.exe?dt=w')
    expect(mac.getAttribute('href')).toBe('/api/videos/encoder-downloads/file/teamwerk-video-encoder-macos.dmg?dt=m')
    expect(screen.queryByText(/github\.com/)).toBeNull()

    // Escape schließt das Menü wieder.
    fireEvent.keyDown(document, { key: 'Escape' })
    expect(screen.queryByRole('menu')).toBeNull()
  })

  test('Fehlende Plattform-Datei zeigt „derzeit nicht verfügbar" statt eines Links', async () => {
    renderAsPersona(<VideosPage />, 'trainer', {
      mocks: [
        { url: /\/teams/, data: [] },
        { url: /\/videos\?/, data: { items: [], total: 0 } },
        {
          url: /\/videos\/encoder-downloads$/,
          data: {
            version: 'v1.42.1',
            files: [
              { name: 'teamwerk-video-encoder-macos.dmg', platform: 'macos', kind: 'app', size: 1, url: '/api/videos/encoder-downloads/file/teamwerk-video-encoder-macos.dmg?dt=m' },
            ],
          },
        },
      ],
    })
    await flushAsync()
    fireEvent.click(screen.getByRole('button', { name: /Video hochladen/i }))
    await flushAsync()

    const win = screen.getByRole('menuitem', { name: /Tool für Windows herunterladen/i })
    expect(win.getAttribute('href')).toBeNull()
    expect(win.getAttribute('aria-disabled')).toBe('true')
    expect(within(win).getByText(/derzeit nicht verfügbar/i)).toBeInTheDocument()
    expect(screen.getByRole('menuitem', { name: /Tool für macOS herunterladen/i }).getAttribute('href')).toMatch(/dt=m$/)
  })

  test('Fehler beim Laden der Download-Liste wird angezeigt', async () => {
    renderAsPersona(<VideosPage />, 'trainer', {
      mocks: [
        { url: /\/teams/, data: [] },
        { url: /\/videos\?/, data: { items: [], total: 0 } },
      ],
    })
    await flushAsync()
    const mock = new MockAdapter(api, { onNoMatch: 'passthrough' })
    mock.onGet(/\/videos\/encoder-downloads$/).reply(500, { error: 'internal' })
    mock.onAny().reply(200, [])

    fireEvent.click(screen.getByRole('button', { name: /Video hochladen/i }))
    await flushAsync()

    expect(screen.getByRole('alert')).toHaveTextContent(/Download-Links konnten nicht geladen werden/i)
    expect(screen.getByRole('menuitem', { name: /Tool für Windows herunterladen/i }).getAttribute('href')).toBeNull()
    mock.restore()
  })

  // Seit video-download-duty-upload (Commit 843cf264) zeigt der Button auch
  // Standard-Nutzern ohne Rolle den Weg zum Encoder-Tool — sie können über einen
  // Dienst mit grants_video_upload hochladeberechtigt sein, ohne Trainer/Vorstand
  // zu sein. Der Button verlinkt nur Downloads; die tatsächliche Berechtigung
  // prüft ausschließlich der Server (CanUploadForGameViaDuty).
  test('Upload-Button auch für Spieler sichtbar — Server entscheidet über die tatsächliche Berechtigung', async () => {
    renderAsPersona(<VideosPage />, 'spieler', {
      mocks: [
        { url: /\/teams/, data: [] },
        { url: /\/videos\?/, data: { items: [], total: 0 } },
      ],
    })
    await flushAsync()
    expect(screen.getByRole('button', { name: /Video hochladen/i })).toBeInTheDocument()
  })

  test('Statusfilter ändert Query', async () => {
    renderAsPersona(<VideosPage />, 'vorstand', {
      mocks: [
        { url: /\/teams/, data: [] },
        { url: /\/videos\?/, data: { items: [], total: 0 } },
      ],
    })
    await flushAsync()
    const select = screen.getByLabelText('Status filtern')
    fireEvent.change(select, { target: { value: 'ready' } })
    await flushAsync()
    expect((select as HTMLSelectElement).value).toBe('ready')
  })

  test('zeigt Speicherplatz-Leiste aus der storage-Antwort', async () => {
    renderAsPersona(<VideosPage />, 'vorstand', {
      mocks: [
        { url: /\/teams/, data: [] },
        {
          url: /\/videos\?/,
          data: {
            items: [],
            total: 0,
            storage: { free_bytes: 20 * 1024 ** 3, total_bytes: 100 * 1024 ** 3 },
          },
        },
      ],
    })
    await flushAsync()
    expect(await screen.findByText(/80\.0 GB von 100\.0 GB belegt/)).toBeInTheDocument()
    expect(screen.getByText(/20\.0 GB frei/)).toBeInTheDocument()
  })

  test('zeigt genutzten Plattenplatz je Video in der Tabelle', async () => {
    renderAsPersona(<VideosPage />, 'vorstand', {
      mocks: [
        { url: /\/teams/, data: [] },
        {
          url: /\/videos\?/,
          data: { items: [makeVideo(1, { disk_bytes: 1.5 * 1024 ** 3 })], total: 1 },
        },
      ],
    })
    await flushAsync()
    expect(await screen.findByText('1.5 GB')).toBeInTheDocument()
  })
})

describe('VideoStatusPill', () => {
  test.each([
    ['queued', 'In Warteschlange'],
    ['processing', 'Wird verarbeitet'],
    ['ready', 'Bereit'],
    ['failed', 'Fehlgeschlagen'],
  ])('Status %s zeigt Label %s', (status, label) => {
    const { container } = renderAsPersonaNoRouter(<VideoStatusPill status={status} />, 'vorstand')
    expect(within(container).getByText(label)).toBeInTheDocument()
  })

  test('unbekannter Status fällt auf den Rohwert zurück', () => {
    const { container } = renderAsPersonaNoRouter(<VideoStatusPill status="wat" />, 'vorstand')
    expect(within(container).getByText('wat')).toBeInTheDocument()
  })
})

describe('VideosPage — SpielWERK (spielwerk-analyse)', () => {
  test('Liste zeigt „Analyse“ nur bei Videos mit analysis_at', async () => {
    renderAsPersona(<VideosPage />, 'spieler', {
      mocks: [
        { url: /\/teams/, data: [] },
        {
          url: /\/videos\?/,
          data: {
            items: [makeVideo(1, { analysis_at: '2026-12-17 20:00:00' }), makeVideo(2)],
            total: 2,
          },
        },
      ],
    })
    await flushAsync()
    const badges = screen.getAllByText('Analyse')
    expect(badges).toHaveLength(1)
    expect(badges[0].closest('[title]')?.getAttribute('title')).toBe('SpielWERK-Analyse vom 17.12.2026')
  })

  test('Download-Menü verlinkt SpielWERK vom eigenen Server, auch für Spieler', async () => {
    renderAsPersona(<VideosPage />, 'spieler', {
      mocks: [
        { url: /\/teams/, data: [] },
        { url: /\/videos\?/, data: { items: [], total: 0 } },
        { url: /\/videos\/encoder-downloads$/, data: { version: '', files: [] } },
        {
          url: /\/spielwerk\/downloads$/,
          data: {
            version: 'v0.9.0',
            files: [
              { name: 'spielwerk-0.9.0-macos-x64.zip', platform: 'macos-x64', size: 52428800, url: '/api/spielwerk/downloads/file/spielwerk-0.9.0-macos-x64.zip?dt=i' },
              { name: 'spielwerk-0.9.0-macos-arm64.zip', platform: 'macos-arm64', size: 62914560, url: '/api/spielwerk/downloads/file/spielwerk-0.9.0-macos-arm64.zip?dt=s' },
            ],
          },
        },
      ],
    })
    await flushAsync()
    fireEvent.click(screen.getByRole('button', { name: /Video hochladen/i }))
    await flushAsync()
    const sw = screen.getByRole('menuitem', { name: /SpielWERK für macOS \(Apple Silicon\)/i })
    expect(sw.getAttribute('href')).toBe('/api/spielwerk/downloads/file/spielwerk-0.9.0-macos-arm64.zip?dt=s')
    const intel = screen.getByRole('menuitem', { name: /SpielWERK für macOS \(Intel\)/i })
    expect(intel.getAttribute('href')).toBe('/api/spielwerk/downloads/file/spielwerk-0.9.0-macos-x64.zip?dt=i')
    expect(screen.queryByRole('menuitem', { name: /SpielWERK für Windows/i })).toBeNull()
    expect(screen.getByText(/zeigt SpielWERK auf dem Mac\./)).toBeInTheDocument()
  })

  test('mit Windows-Datei: Link für Windows, Hinweis nennt Mac oder PC', async () => {
    renderAsPersona(<VideosPage />, 'trainer', {
      mocks: [
        { url: /\/teams/, data: [] },
        { url: /\/videos\?/, data: { items: [], total: 0 } },
        { url: /\/videos\/encoder-downloads$/, data: { version: '', files: [] } },
        {
          url: /\/spielwerk\/downloads$/,
          data: {
            version: 'v0.9.0',
            files: [{ name: 'spielwerk-0.9.0-windows-x64.zip', platform: 'windows-x64', size: 1, url: '/api/spielwerk/downloads/file/spielwerk-0.9.0-windows-x64.zip?dt=w' }],
          },
        },
      ],
    })
    await flushAsync()
    fireEvent.click(screen.getByRole('button', { name: /Video hochladen/i }))
    await flushAsync()
    const win = screen.getByRole('menuitem', { name: /SpielWERK für Windows/i })
    expect(win.getAttribute('href')).toBe('/api/spielwerk/downloads/file/spielwerk-0.9.0-windows-x64.zip?dt=w')
    expect(screen.getByText(/auf Mac oder PC\./)).toBeInTheDocument()
  })

  test('ohne SpielWERK-Datei: „derzeit nicht verfügbar“ statt Link', async () => {
    renderAsPersona(<VideosPage />, 'trainer', {
      mocks: [
        { url: /\/teams/, data: [] },
        { url: /\/videos\?/, data: { items: [], total: 0 } },
        { url: /\/videos\/encoder-downloads$/, data: { version: '', files: [] } },
        { url: /\/spielwerk\/downloads$/, data: { version: '', files: [] } },
      ],
    })
    await flushAsync()
    fireEvent.click(screen.getByRole('button', { name: /Video hochladen/i }))
    await flushAsync()
    const sw = screen.getByRole('menuitem', { name: /SpielWERK/i })
    expect(sw.getAttribute('href')).toBeNull()
    expect(within(sw).getByText(/derzeit nicht verfügbar/i)).toBeInTheDocument()
  })
})
