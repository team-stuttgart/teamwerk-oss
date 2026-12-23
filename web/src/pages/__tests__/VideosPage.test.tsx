import { afterEach, describe, test, expect, vi } from 'vitest'
import { screen, fireEvent, within } from '@testing-library/react'
import VideosPage from '../VideosPage'
import VideoStatusPill from '../../components/VideoStatusPill'
import MockAdapter from 'axios-mock-adapter'
import { api } from '../../lib/api'
import { renderAsPersona, renderAsPersonaNoRouter, flushAsync } from '../../test/renderAsPersona'

vi.mock('../../hooks/useLiveUpdates', () => ({ useLiveUpdates: vi.fn() }))

// Das Menü „Apps“ richtet sich nach dem System des Rechners (Variante C).
const UA = {
  mac: 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Safari/605.1.15',
  windows: 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0 Safari/537.36',
  linux: 'Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/140.0 Safari/537.36',
}
function onSystem(os: keyof typeof UA) {
  vi.spyOn(window.navigator, 'userAgent', 'get').mockReturnValue(UA[os])
  vi.spyOn(window.navigator, 'platform', 'get').mockReturnValue(os === 'mac' ? 'MacIntel' : os === 'windows' ? 'Win32' : 'Linux x86_64')
}
afterEach(() => { vi.restoreAllMocks() })

const ENCODER_FILES = {
  version: 'v1.91.0',
  files: [
    { name: 'teamwerk-videoencoder-1.91.0-windows-x64.exe', platform: 'windows', kind: 'app', size: 54780416, url: '/api/videos/encoder-downloads/file/teamwerk-videoencoder-1.91.0-windows-x64.exe?dt=w' },
    { name: 'teamwerk-videoencoder-1.91.0-macos.dmg', platform: 'macos', kind: 'app', size: 72201778, url: '/api/videos/encoder-downloads/file/teamwerk-videoencoder-1.91.0-macos.dmg?dt=m' },
    { name: 'teamwerk-videoencoder-1.91.0-ffmpeg-licenses-macos.zip', platform: 'macos', kind: 'licenses', size: 7555, url: '/api/videos/encoder-downloads/file/teamwerk-videoencoder-1.91.0-ffmpeg-licenses-macos.zip?dt=l' },
  ],
}
const VA_FILES = {
  version: 'v0.3.0',
  files: [
    { name: 'teamwerk-videoanalyse-0.3.0-macos-x64.zip', platform: 'macos-x64', size: 52428800, url: '/api/spielwerk/downloads/file/teamwerk-videoanalyse-0.3.0-macos-x64.zip?dt=i' },
    { name: 'teamwerk-videoanalyse-0.3.0-macos-arm64.zip', platform: 'macos-arm64', size: 62914560, url: '/api/spielwerk/downloads/file/teamwerk-videoanalyse-0.3.0-macos-arm64.zip?dt=s' },
    { name: 'teamwerk-videoanalyse-0.3.0-windows-x64.zip', platform: 'windows-x64', size: 1, url: '/api/spielwerk/downloads/file/teamwerk-videoanalyse-0.3.0-windows-x64.zip?dt=w' },
  ],
}
function appMocks(encoder: unknown = ENCODER_FILES, va: unknown = VA_FILES) {
  return [
    { url: /\/teams/, data: [] },
    { url: /\/videos\?/, data: { items: [], total: 0 } },
    { url: /\/videos\/encoder-downloads$/, data: encoder },
    { url: /\/spielwerk\/downloads$/, data: va },
  ]
}
async function openApps() {
  await flushAsync()
  fireEvent.click(screen.getByRole('button', { name: /^Apps/ }))
  await flushAsync()
}
const section = (name: string) => within(screen.getByRole('region', { name }))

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

  test('Knopf „Apps“ für Trainer sichtbar', async () => {
    renderAsPersona(<VideosPage />, 'trainer', {
      mocks: [
        { url: /\/teams/, data: [] },
        { url: /\/videos\?/, data: { items: [], total: 0 } },
      ],
    })
    await flushAsync()
    expect(screen.getByRole('button', { name: /^Apps/ })).toBeInTheDocument()
  })

  test('Mac: je App ein Hauptknopf mit der Version, die übrigen Systeme darunter', async () => {
    onSystem('mac')
    renderAsPersona(<VideosPage />, 'trainer', { mocks: appMocks() })
    await flushAsync()
    expect(screen.queryByRole('dialog', { name: 'Apps' })).toBeNull()
    await openApps()

    const enc = section('TeamWERK-VideoEncoder')
    const main = enc.getByRole('link', { name: /1\.91\.0 für macOS laden/ })
    // Eigener Server, signierter Link: kein GitHub-Ziel.
    expect(main.getAttribute('href')).toBe('/api/videos/encoder-downloads/file/teamwerk-videoencoder-1.91.0-macos.dmg?dt=m')
    expect(enc.getByRole('link', { name: 'Windows' }).getAttribute('href')).toMatch(/windows-x64\.exe\?dt=w$/)
    // die Version steht genau einmal da, die Lizenztexte nicht im Menü
    expect(enc.getAllByText(/1\.91\.0/)).toHaveLength(1)
    expect(enc.queryByRole('link', { name: /licenses/i })).toBeNull()

    const va = section('TeamWERK-VideoAnalyse')
    // Safari verrät den Prozessor nicht: Apple Silicon vorn, Intel darunter
    expect(va.getByRole('link', { name: /0\.3\.0 für Mac mit Apple Silicon laden/ }).getAttribute('href')).toMatch(/macos-arm64\.zip\?dt=s$/)
    expect(va.getByRole('link', { name: 'Mac mit Intel' }).getAttribute('href')).toMatch(/macos-x64\.zip\?dt=i$/)
    expect(va.getByRole('link', { name: 'Windows' })).toBeInTheDocument()
    expect(va.getAllByText(/0\.3\.0/)).toHaveLength(1)
    expect(screen.queryByText(/github\.com/)).toBeNull()

    // Escape schließt das Menü wieder.
    fireEvent.keyDown(document, { key: 'Escape' })
    expect(screen.queryByRole('dialog', { name: 'Apps' })).toBeNull()
  })

  test('Windows: Hauptknöpfe für Windows', async () => {
    onSystem('windows')
    renderAsPersona(<VideosPage />, 'trainer', { mocks: appMocks() })
    await openApps()
    expect(section('TeamWERK-VideoEncoder').getByRole('link', { name: /1\.91\.0 für Windows laden/ }).getAttribute('href')).toMatch(/dt=w$/)
    expect(section('TeamWERK-VideoAnalyse').getByRole('link', { name: /0\.3\.0 für Windows laden/ }).getAttribute('href')).toMatch(/windows-x64\.zip\?dt=w$/)
    expect(section('TeamWERK-VideoAnalyse').getByRole('link', { name: 'Mac mit Apple Silicon' })).toBeInTheDocument()
  })

  test('anderes System (Linux, Tablet): kein Hauptknopf, alle Systeme mit der Version davor', async () => {
    onSystem('linux')
    renderAsPersona(<VideosPage />, 'trainer', { mocks: appMocks() })
    await openApps()
    const enc = section('TeamWERK-VideoEncoder')
    expect(enc.getByText(/Version 1\.91\.0 für:/)).toBeInTheDocument()
    expect(enc.getByRole('link', { name: 'macOS' })).toBeInTheDocument()
    expect(enc.getByRole('link', { name: 'Windows' })).toBeInTheDocument()
    expect(enc.queryByRole('link', { name: /laden/ })).toBeNull()
  })

  test('fehlt die Datei für dieses System, stehen die anderen als Links da', async () => {
    onSystem('windows')
    renderAsPersona(<VideosPage />, 'trainer', {
      mocks: appMocks({ version: 'v1.91.0', files: [ENCODER_FILES.files[1]] }),
    })
    await openApps()
    const enc = section('TeamWERK-VideoEncoder')
    expect(enc.queryByRole('link', { name: /laden/ })).toBeNull()
    expect(enc.getByRole('link', { name: 'macOS' }).getAttribute('href')).toMatch(/dt=m$/)
  })

  test('ohne Dateien: „derzeit nicht verfügbar“ statt Link', async () => {
    onSystem('mac')
    renderAsPersona(<VideosPage />, 'trainer', {
      mocks: appMocks({ version: '', files: [] }, { version: '', files: [] }),
    })
    await openApps()
    for (const name of ['TeamWERK-VideoEncoder', 'TeamWERK-VideoAnalyse']) {
      expect(section(name).queryByRole('link')).toBeNull()
      expect(section(name).getByText(/derzeit nicht verfügbar/i)).toBeInTheDocument()
    }
  })

  test('Fehler beim Laden der Download-Liste wird angezeigt', async () => {
    onSystem('mac')
    renderAsPersona(<VideosPage />, 'trainer', {
      mocks: [
        { url: /\/teams/, data: [] },
        { url: /\/videos\?/, data: { items: [], total: 0 } },
      ],
    })
    await flushAsync()
    const mock = new MockAdapter(api, { onNoMatch: 'passthrough' })
    mock.onGet(/\/videos\/encoder-downloads$/).reply(500, { error: 'internal' })
    mock.onGet(/\/spielwerk\/downloads$/).reply(200, VA_FILES)
    mock.onAny().reply(200, [])

    await openApps()

    expect(section('TeamWERK-VideoEncoder').getByRole('alert')).toHaveTextContent(/Download-Links konnten nicht geladen werden/i)
    expect(section('TeamWERK-VideoEncoder').queryByRole('link')).toBeNull()
    expect(section('TeamWERK-VideoAnalyse').getByRole('link', { name: /0\.3\.0 für Mac/ })).toBeInTheDocument()
    mock.restore()
  })

  // Seit video-download-duty-upload (Commit 843cf264) zeigt der Button auch
  // Standard-Nutzern ohne Rolle den Weg zum Encoder-Tool — sie können über einen
  // Dienst mit grants_video_upload hochladeberechtigt sein, ohne Trainer/Vorstand
  // zu sein. Der Button verlinkt nur Downloads; die tatsächliche Berechtigung
  // prüft ausschließlich der Server (CanUploadForGameViaDuty).
  test('Knopf „Apps“ auch für Spieler sichtbar — Server entscheidet über die tatsächliche Berechtigung', async () => {
    renderAsPersona(<VideosPage />, 'spieler', {
      mocks: [
        { url: /\/teams/, data: [] },
        { url: /\/videos\?/, data: { items: [], total: 0 } },
      ],
    })
    await flushAsync()
    expect(screen.getByRole('button', { name: /^Apps/ })).toBeInTheDocument()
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

describe('VideosPage — TeamWERK-VideoAnalyse (spielwerk-analyse)', () => {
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
    expect(badges[0].closest('[title]')?.getAttribute('title')).toBe('Analyse der TeamWERK-VideoAnalyse vom 17.12.2026')
  })

  test('Menü „Apps“ verlinkt die VideoAnalyse auch für Spieler', async () => {
    onSystem('mac')
    renderAsPersona(<VideosPage />, 'spieler', { mocks: appMocks({ version: '', files: [] }) })
    await openApps()
    expect(section('TeamWERK-VideoAnalyse').getByRole('link', { name: /0\.3\.0 für Mac mit Apple Silicon laden/ }).getAttribute('href'))
      .toBe('/api/spielwerk/downloads/file/teamwerk-videoanalyse-0.3.0-macos-arm64.zip?dt=s')
  })
})
