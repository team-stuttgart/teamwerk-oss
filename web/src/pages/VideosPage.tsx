import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Upload, Video, ArrowUp, ChevronDown, Download, Play, Activity } from 'lucide-react'
import { api } from '../lib/api'
import { useAuth } from '../contexts/AuthContext'
import { useLiveUpdates } from '../hooks/useLiveUpdates'
import { useMediaQuery } from '../lib/useMediaQuery'
import { useEscapeKey } from '../lib/useEscapeKey'
import { VIDEO_ENCODER_PLATFORMS, appDownloadFor, type EncoderDownloadList } from '../lib/videoEncoderDownloads'
import { SPIELWERK_LABEL, spielwerkDownloads, type SpielwerkDownloadList } from '../lib/spielwerkDownloads'
import AnalysisBadge from '../components/AnalysisBadge'
import MobileCard from '../components/MobileCard'
import VideoStatusPill from '../components/VideoStatusPill'
import { fmtBytes, fmtDuration, fmtVideoDate } from '../lib/videoFormat'
import { buildTeamShortNames } from '../lib/teamName'
import { BTN_PRIMARY, CARD, HEADER_CTRL, HEADER_FIELD, HEADER_PRIMARY, PAGE_HEADER, TABLE_FRAME } from '../lib/buttonStyles'
import { DataTable, Th, TBODY, Td, Tr } from '../components/ui'
import { MENU_ITEM, PAGE_TITLE } from '../lib/typography'
import { useUiVariant } from '../lib/uiVariant'

interface VideoItem {
  id: number
  title: string
  description?: string | null
  team_id: number
  team_name: string
  season_id: number
  game_id?: number | null
  status: string
  duration_sec?: number | null
  created_by: number
  created_at: string
  ready_at?: string | null
  disk_bytes?: number | null
  analysis_at?: string | null
}

interface StorageInfo {
  free_bytes: number
  total_bytes: number
}

interface VideoListResponse {
  items: VideoItem[]
  total: number
  storage?: StorageInfo
}

interface Team {
  id: number
  name: string
  age_class: string
  gender: string
  team_number: number
  group_count: number
  is_active: boolean
}

const PAGE_SIZE = 50

const STATUS_OPTIONS: { value: string; label: string }[] = [
  { value: '', label: 'Alle Status' },
  { value: 'queued', label: 'In Warteschlange' },
  { value: 'processing', label: 'Wird verarbeitet' },
  { value: 'ready', label: 'Bereit' },
  { value: 'failed', label: 'Fehlgeschlagen' },
]

export default function VideosPage() {
  const navigate = useNavigate()
  const { user } = useAuth()
  const isMobile = useMediaQuery('(max-width: 639px)')
  const matchday = useUiVariant() === 'matchday'

  // Der Button zeigt nur Download-Links fürs Encoder-Tool, kein Browser-Upload —
  // die eigentliche Upload-Berechtigung (Rolle ODER Dienst mit grants_video_upload)
  // prüft ausschließlich der Server (CanUploadForGameViaDuty). Für alle sichtbar,
  // sonst sehen Standard-Nutzer mit Video-Dienst den Weg zum Tool gar nicht erst.
  const canUpload = !!user

  const [teams, setTeams] = useState<Team[]>([])
  const [teamFilter, setTeamFilter] = useState('')
  const [statusFilter, setStatusFilter] = useState('')

  const [items, setItems] = useState<VideoItem[]>([])
  const [total, setTotal] = useState(0)
  const [offset, setOffset] = useState(0)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [storage, setStorage] = useState<StorageInfo | null>(null)
  // Anzahl neuer, noch nicht geladener Videos (via video-queued) → „N neue"-Chip.
  const [newCount, setNewCount] = useState(0)

  // „Video hochladen"-Dropdown mit den Tool-Downloads (kein Browser-Upload mehr).
  const [showUploadMenu, setShowUploadMenu] = useState(false)
  const uploadMenuRef = useRef<HTMLDivElement>(null)
  useEscapeKey(showUploadMenu && (() => setShowUploadMenu(false)))
  // Download-Links kommen signiert vom Server und laufen nach 2 h ab — deshalb
  // bei jedem Öffnen neu holen statt einmal beim Seitenaufruf.
  const [encoderDownloads, setEncoderDownloads] = useState<EncoderDownloadList | null>(null)
  const [encoderDownloadsError, setEncoderDownloadsError] = useState(false)
  const [spielwerk, setSpielwerk] = useState<SpielwerkDownloadList | null>(null)
  const [spielwerkError, setSpielwerkError] = useState(false)
  useEffect(() => {
    if (!showUploadMenu) return
    let cancelled = false
    api.get<EncoderDownloadList>('/videos/encoder-downloads')
      .then(res => {
        if (cancelled) return
        setEncoderDownloads(res.data)
        setEncoderDownloadsError(false)
      })
      .catch(() => { if (!cancelled) setEncoderDownloadsError(true) })
    api.get<SpielwerkDownloadList>('/spielwerk/downloads')
      .then(res => {
        if (cancelled) return
        setSpielwerk(res.data)
        setSpielwerkError(false)
      })
      .catch(() => { if (!cancelled) setSpielwerkError(true) })
    return () => { cancelled = true }
  }, [showUploadMenu])
  const spielwerkOffers = spielwerkDownloads(spielwerk)
  const spielwerkOnPC = spielwerkOffers.some(o => o.file.platform === 'windows-x64')
  useEffect(() => {
    if (!showUploadMenu) return
    const handler = (e: MouseEvent) => {
      if (uploadMenuRef.current && !uploadMenuRef.current.contains(e.target as Node))
        setShowUploadMenu(false)
    }
    document.addEventListener('mousedown', handler)
    return () => document.removeEventListener('mousedown', handler)
  }, [showUploadMenu])

  // Spiegel des aktuell geladenen Bestands für den (String-only) SSE-Handler,
  // damit er ohne Stale-Closure die geladene Spanne kennt.
  const itemsRef = useRef<VideoItem[]>(items)
  useEffect(() => { itemsRef.current = items }, [items])

  useEffect(() => {
    api.get<Team[]>('/teams')
      .then(r => setTeams(Array.isArray(r.data) ? r.data : []))
      .catch(() => setTeams([]))
  }, [])

  const fetchPage = useCallback(async (nextOffset: number, replace: boolean) => {
    setLoading(true)
    setError('')
    try {
      const params = new URLSearchParams()
      if (teamFilter) params.append('team_id', teamFilter)
      if (statusFilter) params.append('status', statusFilter)
      params.append('limit', String(PAGE_SIZE))
      params.append('offset', String(nextOffset))
      const res = await api.get<VideoListResponse>(`/videos?${params}`)
      setTotal(res.data.total)
      setOffset(nextOffset + res.data.items.length)
      setItems(prev => replace ? res.data.items : [...prev, ...res.data.items])
      if (res.data.storage) setStorage(res.data.storage)
    } catch {
      setError('Videos konnten nicht geladen werden.')
    } finally {
      setLoading(false)
    }
  }, [teamFilter, statusFilter])

  // Filterwechsel → Liste von vorne laden.
  useEffect(() => {
    // eslint-disable-next-line react-hooks/set-state-in-effect -- bewusster Zustand-Sync im Effekt (Prop-/Abhängigkeits-getrieben), kein Ableitungs-Bug
    setNewCount(0)
    fetchPage(0, true)
  }, [fetchPage])

  // Reconciliation der bereits geladenen Spanne, OHNE auf Seite 0 zurückzusetzen:
  // die geladene Anzahl Videos wird neu geholt und per ID mit dem Bestand
  // abgeglichen — aktualisierte Elemente werden ersetzt, gelöschte entfernt.
  // Reihenfolge und Scroll-Position bleiben erhalten (kein State-Reset, keine
  // Rückkehr an den Listenanfang). Da SSE-Events keine ID tragen (String-only,
  // kein API-Change), gleichen wir die ganze geladene Spanne ab statt eines
  // einzelnen Elements.
  const reconcileLoaded = useCallback(async () => {
    const loaded = itemsRef.current
    if (loaded.length === 0) {
      fetchPage(0, true)
      return
    }
    try {
      const params = new URLSearchParams()
      if (teamFilter) params.append('team_id', teamFilter)
      if (statusFilter) params.append('status', statusFilter)
      params.append('limit', String(loaded.length))
      params.append('offset', '0')
      const res = await api.get<VideoListResponse>(`/videos?${params}`)
      const fresh = new Map(res.data.items.map(v => [v.id, v]))
      // Bestehende IDs in vorhandener Reihenfolge patchen; nicht mehr vorhandene
      // (gelöschte) fallen raus.
      const reconciled = loaded
        .filter(v => fresh.has(v.id))
        .map(v => fresh.get(v.id)!)
      // Etwaige neu an den Anfang gerückte Videos innerhalb der Spanne ergänzen.
      for (const v of res.data.items) {
        if (!reconciled.some(r => r.id === v.id)) reconciled.unshift(v)
      }
      setTotal(res.data.total)
      setItems(reconciled)
      setOffset(reconciled.length)
      if (res.data.storage) setStorage(res.data.storage)
    } catch {
      // Bei Fehler bleibt der bisherige Bestand konsistent-genug stehen.
    }
  }, [teamFilter, statusFilter, fetchPage])

  // Live-Updates ohne Voll-Refetch/Reset:
  // - ready/updated/deleted → geladene Spanne per ID abgleichen (Scroll bleibt).
  // - queued → nur „N neue"-Chip hochzählen; Nachladen erst auf Klick.
  useLiveUpdates((event) => {
    if (event === 'video-ready' || event === 'video-updated' || event === 'video-deleted') {
      reconcileLoaded()
    } else if (event === 'video-queued') {
      setNewCount(c => c + 1)
    }
  })

  const loadNew = () => {
    setNewCount(0)
    fetchPage(0, true)
  }

  const hasMore = items.length < total
  const activeTeams = useMemo(() => teams.filter(t => t.is_active), [teams])
  const shortNames = useMemo(() => buildTeamShortNames(activeTeams), [activeTeams])

  return (
    <div>
      <div className={`${PAGE_HEADER} mb-4`}>
        <div className="flex flex-col sm:flex-row sm:flex-wrap sm:items-center sm:justify-between gap-3">
          <h1 className={PAGE_TITLE}>Videos</h1>
          <div className="flex flex-col sm:flex-row sm:flex-wrap sm:items-center sm:justify-end gap-2">
            <select
              value={teamFilter}
              onChange={e => setTeamFilter(e.target.value)}
              aria-label="Team filtern"
              className={`${HEADER_FIELD} w-full sm:w-24 sm:shrink-0`}
            >
              <option value="">Teams</option>
              {activeTeams.map(t => (
                <option key={t.id} value={t.id}>{shortNames.get(t.id) ?? t.name}</option>
              ))}
            </select>
            <select
              value={statusFilter}
              onChange={e => setStatusFilter(e.target.value)}
              aria-label="Status filtern"
              className={`${HEADER_FIELD} w-full sm:w-auto sm:shrink-0`}
            >
              {STATUS_OPTIONS.map(o => (
                <option key={o.value} value={o.value}>{o.label}</option>
              ))}
            </select>
            {canUpload && (
              <div ref={uploadMenuRef} className="relative w-full sm:w-auto">
                <button
                  onClick={() => setShowUploadMenu(v => !v)}
                  aria-haspopup="menu"
                  aria-expanded={showUploadMenu}
                  className={`${HEADER_CTRL} ${HEADER_PRIMARY} w-full sm:w-auto`}
                >
                  <Upload className="w-3.5 h-3.5" />
                  Video hochladen
                  <ChevronDown className="w-3.5 h-3.5" />
                </button>
                {showUploadMenu && (
                  <div role="menu" className="absolute right-0 mt-1 w-64 bg-white border border-brand-border rounded-md shadow-lg z-20">
                    <p className="px-4 pt-2.5 pb-1.5 text-xs text-brand-text-muted">
                      Videos werden mit dem TeamWERK-Video-Encoder auf deinem Rechner umgewandelt und hochgeladen. Ältere Versionen encodieren nur H.264/720p — für H.265/1080p die aktuelle Version laden.
                    </p>
                    {encoderDownloadsError && (
                      <p role="alert" className="px-4 pb-1.5 text-xs text-brand-danger">
                        Download-Links konnten nicht geladen werden.
                      </p>
                    )}
                    {VIDEO_ENCODER_PLATFORMS.map(({ platform, label }) => {
                      const file = appDownloadFor(encoderDownloads, platform)
                      if (file) {
                        return (
                          <a
                            key={platform}
                            role="menuitem"
                            href={file.url}
                            onClick={() => setShowUploadMenu(false)}
                            className={MENU_ITEM}
                          >
                            <Download className="w-4 h-4 shrink-0 text-brand-text-muted" />
                            <span className="flex-1">{label}</span>
                            <span className="text-xs text-brand-text-muted">{fmtBytes(file.size)}</span>
                          </a>
                        )
                      }
                      return (
                        <span
                          key={platform}
                          role="menuitem"
                          aria-disabled="true"
                          className={`${MENU_ITEM} opacity-50 cursor-not-allowed`}
                        >
                          <Download className="w-4 h-4 shrink-0 text-brand-text-muted" />
                          <span className="flex-1">
                            {label}
                            {encoderDownloads && !encoderDownloadsError && (
                              <span className="block text-xs text-brand-text-muted">derzeit nicht verfügbar</span>
                            )}
                          </span>
                        </span>
                      )
                    })}
                    <div className="border-t border-brand-border mt-1">
                      <p className="px-4 pt-2.5 pb-1.5 text-xs text-brand-text-muted">
                        Spielanalysen (Szenen, Statistik, Laufwege) rechnet und zeigt SpielWERK {spielwerkOnPC ? 'auf Mac oder PC' : 'auf dem Mac'}.
                      </p>
                      {spielwerkOffers.length > 0 ? (
                        spielwerkOffers.map(({ file, label }) => (
                          <a
                            key={file.name}
                            role="menuitem"
                            href={file.url}
                            onClick={() => setShowUploadMenu(false)}
                            className={MENU_ITEM}
                          >
                            <Activity className="w-4 h-4 shrink-0 text-brand-text-muted" />
                            <span className="flex-1">{label}</span>
                            <span className="text-xs text-brand-text-muted">{fmtBytes(file.size)}</span>
                          </a>
                        ))
                      ) : (
                        <span
                          role="menuitem"
                          aria-disabled="true"
                          className={`${MENU_ITEM} opacity-50 cursor-not-allowed`}
                        >
                          <Activity className="w-4 h-4 shrink-0 text-brand-text-muted" />
                          <span className="flex-1">
                            {SPIELWERK_LABEL}
                            {spielwerk && !spielwerkError && (
                              <span className="block text-xs text-brand-text-muted">derzeit nicht verfügbar</span>
                            )}
                          </span>
                        </span>
                      )}
                    </div>
                  </div>
                )}
              </div>
            )}
          </div>
        </div>
      </div>

      {storage && (
        <div className={`${CARD} p-4 mb-4`}>
          <div className="flex items-center justify-between text-xs text-brand-text-muted mb-1.5">
            <span>Speicherplatz</span>
            <span>
              {fmtBytes(storage.total_bytes - storage.free_bytes)} von {fmtBytes(storage.total_bytes)} belegt ·{' '}
              {fmtBytes(storage.free_bytes)} frei
            </span>
          </div>
          <div className="w-full bg-brand-border-subtle rounded-full h-2">
            <div
              className="bg-brand-accent h-2 rounded-full transition-all"
              style={{
                width: `${Math.min(100, storage.total_bytes > 0
                  ? ((storage.total_bytes - storage.free_bytes) / storage.total_bytes) * 100
                  : 0)}%`,
              }}
            />
          </div>
        </div>
      )}

      {newCount > 0 && (
        <div className="flex justify-center mb-4">
          <button
            onClick={loadNew}
            className="inline-flex items-center gap-1.5 rounded-full px-4 py-2 sm:py-1.5 text-xs font-medium bg-brand-accent text-brand-ink border border-brand-accent hover:bg-brand-ink hover:text-brand-accent transition-colors"
          >
            <ArrowUp className="w-3.5 h-3.5" />
            {newCount === 1 ? '1 neues Video' : `${newCount} neue Videos`}
          </button>
        </div>
      )}

      {error && (
        <div className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger mb-4">
          {error}
        </div>
      )}

      {items.length === 0 && !loading && !error && (
        <div className={`${CARD} p-6 text-sm text-brand-text-muted flex items-center gap-2`}>
          <Video className="w-5 h-5 text-brand-text-subtle" />
          Keine Videos vorhanden.
        </div>
      )}

      {/* Mobile: Card-Layout */}
      {matchday ? (
        <div className="ui-vlist">
          {items.map(v => (
            <button
              key={v.id}
              type="button"
              className="ui-vrow"
              onClick={() => navigate(`/videos/${v.id}`)}
            >
              <span className="ui-vthumb" aria-hidden="true">
                <span className="ui-vplay"><Play className="w-4 h-4" /></span>
                <span className="ui-vdur">{fmtDuration(v.duration_sec)}</span>
              </span>
              <span className="ui-vbody">
                <span className="ui-vtitle">{v.title}</span>
                <span className="ui-vmeta">{v.team_name} · {fmtVideoDate(v.created_at)} · {fmtBytes(v.disk_bytes)}</span>
                <span className="inline-flex items-center gap-1.5">
                  <VideoStatusPill status={v.status} />
                  {v.analysis_at && <AnalysisBadge at={v.analysis_at} />}
                </span>
              </span>
            </button>
          ))}
        </div>
      ) : isMobile ? (
        <div>
          {items.map(v => (
            <MobileCard
              key={v.id}
              title={v.title}
              subtitle={`${v.team_name} · ${fmtVideoDate(v.created_at)}`}
              onClick={() => navigate(`/videos/${v.id}`)}
            >
              <div className="flex items-center justify-between">
                <span className="inline-flex items-center gap-1.5">
                  <VideoStatusPill status={v.status} />
                  {v.analysis_at && <AnalysisBadge at={v.analysis_at} />}
                </span>
                <span className="text-brand-text-muted">{fmtDuration(v.duration_sec)}</span>
              </div>
              <div className="text-brand-text-muted mt-1">{fmtBytes(v.disk_bytes)}</div>
            </MobileCard>
          ))}
        </div>
      ) : (
        items.length > 0 && (
          <div className={`${TABLE_FRAME}`}>
            <DataTable card={false}>
              <thead>
                <tr>
                  <Th>Titel</Th>
                  <Th>Team</Th>
                  <Th>Datum</Th>
                  <Th>Dauer</Th>
                  <Th>Speicher</Th>
                  <Th>Status</Th>
                </tr>
              </thead>
              <tbody className={TBODY}>
                {items.map(v => (
                  <Tr key={v.id} onClick={() => navigate(`/videos/${v.id}`)}>
                    <Td strong>{v.title}</Td>
                    <Td muted>{v.team_name}</Td>
                    <Td muted nowrap>{fmtVideoDate(v.created_at)}</Td>
                    <Td muted num>{fmtDuration(v.duration_sec)}</Td>
                    <Td muted num>{fmtBytes(v.disk_bytes)}</Td>
                    <Td>
                      <span className="inline-flex items-center gap-1.5">
                        <VideoStatusPill status={v.status} />
                        {v.analysis_at && <AnalysisBadge at={v.analysis_at} />}
                      </span>
                    </Td>
                  </Tr>
                ))}
              </tbody>
            </DataTable>
          </div>
        )
      )}

      {hasMore && (
        <div className="flex justify-center mt-6">
          <button
            onClick={() => fetchPage(offset, false)}
            disabled={loading}
            className={BTN_PRIMARY}
          >
            {loading ? 'Lädt…' : 'Mehr laden'}
          </button>
        </div>
      )}
    </div>
  )
}
