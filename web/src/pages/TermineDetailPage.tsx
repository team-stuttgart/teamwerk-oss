import { Fragment, useEffect, useRef, useState } from 'react'
import { useParams } from 'react-router-dom'
import { isAxiosError } from 'axios'
import { AlertTriangle, Ban, Calendar, Check, Clock, Dumbbell, FilePen, HelpCircle, Home, Plane, MessageCircle, X } from 'lucide-react'
import { api } from '../lib/api'
import ActionMenu from '../components/ActionMenu'
import PersonChip from '../components/PersonChip'
import MapsLink from '../components/MapsLink'
import SpielberichtPanel from '../components/SpielberichtPanel'
import LiveTickerLink, { LiveTickerAllLink } from '../components/LiveTickerLink'
import ScoreboardPanel from '../components/ScoreboardPanel'
import EventNoteIndicator from '../components/EventNoteIndicator'
import MeetingPointLine from '../components/MeetingPointLine'
import { type RsvpDefault } from '../components/RsvpDefaultsEditor'
import { useAuth } from '../contexts/AuthContext'
import { useLiveUpdates } from '../hooks/useLiveUpdates'
import LineupBadge from '../components/LineupBadge'
import LineupCheckbox from '../components/LineupCheckbox'
import { RsvpMark, Sheet, type RsvpState } from '../components/ui'
import type { LineupState } from '../lib/lineup'
import { BTN_DANGER, BTN_PRIMARY, BTN_SECONDARY, CARD, CARD_FRAME, INPUT, MODAL } from '../lib/buttonStyles'
import { errorMessage } from '../lib/errors'
import { EventNotes, TrainingGoals } from '../components/development/EventDevelopment'
import { MODAL_TITLE, PAGE_TITLE, SECTION_TITLE } from '../lib/typography'
import { useUiVariant } from '../lib/uiVariant'
import { Button, Card } from '../components/ui'
import { dayKindOf } from '../lib/terminDay'

const WEEKDAYS = ['Sonntag', 'Montag', 'Dienstag', 'Mittwoch', 'Donnerstag', 'Freitag', 'Samstag']

function EventNoteSection({ note }: { note?: string }) {
  const text = note ?? ''
  if (text.trim() === '') return null
  return (
    <div className={`${CARD} p-6`}>
      <EventNoteIndicator variant="inline" note={text} />
    </div>
  )
}

function fmtDate(iso: string) {
  const d = new Date(iso.slice(0, 10) + 'T12:00:00')
  return `${WEEKDAYS[d.getDay()]}, ${String(d.getDate()).padStart(2, '0')}.${String(d.getMonth() + 1).padStart(2, '0')}.${d.getFullYear()}`
}

/** Kopf des Termins in der Variante matchday (Change ui-matchday 1.2): Hallenboden mit Tag, Uhrzeit, Gegner. */
function DetailHero({ tag, kind, time, title, cancelled }: { tag: string; kind: 'heim' | 'auswaerts' | 'training' | 'generisch'; time: string; title: string; cancelled?: boolean }) {
  return (
    <section aria-label="Termin" className="ui-hero ui-termin-hero -mx-4 -mt-4 sm:-mx-8 sm:-mt-8 mb-4 px-4 sm:px-8 pt-4 pb-10">
      <p className={`ui-hero-tag ui-hero-tag-${kind}`}>{tag}</p>
      <p className={`ui-hero-time${cancelled ? ' line-through opacity-60' : ''}`}>{time}</p>
      <h1 className={`${PAGE_TITLE} ui-hero-title`}>{title}</h1>
    </section>
  )
}

const DEFAULT_LABEL: Record<string, string> = { confirmed: 'standardmäßig zugesagt', declined: 'standardmäßig abgesagt' }

/** Voreinstellung als blasses Kästchen, wie „Voreinstellung“ in der Legende der Terminübersicht. */
function DefaultMark({ d, label }: { d: RsvpDefault; label?: string }) {
  return <RsvpMark state={d === 'confirmed' ? 'yes' : 'no'} className="opacity-40" label={label} classic={null} />
}

/**
 * Rückmeldungen in der Variante matchday: Balken (zugesagt / abgesagt / vielleicht / keine
 * Rückmeldung) und daneben die Regeln des Termins als Symbole. Beides öffnet die Legende mit
 * den Zahlen und den Regeln im Wortlaut (Aufbau wie die Legende der Terminübersicht).
 * `none` ist null, wenn die Zahl ohne Rückmeldung nicht bekannt ist.
 */
function RsvpOverview({ yes, no, maybe, none, defaultPlayers, defaultExtended, requireReason }: {
  yes: number; no: number; maybe: number; none: number | null
  defaultPlayers?: RsvpDefault; defaultExtended?: RsvpDefault; requireReason?: number
}) {
  const [open, setOpen] = useState(false)
  const rest = none ?? 0
  const total = yes + no + maybe + rest
  const w = (n: number) => `${(n / total) * 100}%`
  const rules: { key: string; icon: React.ReactNode; text: string }[] = []
  if (defaultPlayers && DEFAULT_LABEL[defaultPlayers]) rules.push({ key: 'p', icon: <DefaultMark d={defaultPlayers} />, text: `Kader-Spieler: ${DEFAULT_LABEL[defaultPlayers]}` })
  if (defaultExtended && DEFAULT_LABEL[defaultExtended]) rules.push({ key: 'e', icon: <DefaultMark d={defaultExtended} />, text: `Erweiterter Kader: ${DEFAULT_LABEL[defaultExtended]}` })
  if (requireReason === 1) rules.push({ key: 'r', icon: <FilePen className="ui-termin-rule-ic w-4 h-4" />, text: 'Absage nur mit Begründung' })
  if (total === 0 && rules.length === 0) return null
  // Gleiche Voreinstellung für beide Gruppen erscheint neben dem Balken nur einmal.
  const defaults = [...new Set([defaultPlayers, defaultExtended])].filter((d): d is RsvpDefault => !!d && d in DEFAULT_LABEL)
  const rows: { state: RsvpState; label: string; n: number | null; bar: string }[] = [
    { state: 'yes', label: 'zugesagt', n: yes, bar: 'yes' },
    { state: 'no', label: 'abgesagt', n: no, bar: 'no' },
    { state: 'maybe', label: 'vielleicht', n: maybe, bar: 'maybe' },
    { state: 'none', label: 'keine Rückmeldung', n: none, bar: 'open' },
  ]
  const summary = rows.filter(r => r.n !== null).map(r => `${r.n} ${r.label}`).join(', ')
  return (
    <>
      <div className="ui-termin-overview mt-4 flex items-center gap-3">
        {total > 0 && (
          <button type="button" className="ui-termin-bar flex-1" aria-label={`Rückmeldungen: ${summary}`} onClick={() => setOpen(true)}>
            {rows.map(r => <i key={r.bar} style={{ width: w(r.n ?? 0) }} className={`ui-termin-bar-${r.bar}`} />)}
          </button>
        )}
        {rules.length > 0 && (
          <button type="button" className="ui-termin-rules flex items-center gap-1.5 shrink-0" aria-label={`Regeln: ${rules.map(r => r.text).join(', ')}`} onClick={() => setOpen(true)}>
            {defaults.map(d => <DefaultMark key={d} d={d} />)}
            {requireReason === 1 && <FilePen className="ui-termin-rule-ic w-4 h-4" />}
          </button>
        )}
      </div>
      <Sheet open={open} title="Rückmeldungen" onClose={() => setOpen(false)}>
        {total > 0 && (
          <ul className="ui-mx-legend grid gap-2 text-sm text-brand-text" aria-label="Stand">
            {rows.filter(r => r.n !== null).map(r => (
              <li key={r.bar} className="flex items-center gap-2">
                <span className={`ui-termin-sw ui-termin-bar-${r.bar}`} />
                <RsvpMark state={r.state} classic={null} />
                <span className="flex-1">{r.label}</span>
                <span className="ui-termin-n">{r.n}</span>
              </li>
            ))}
          </ul>
        )}
        {rules.length > 0 && (
          <ul className={`ui-mx-legend grid gap-2 text-sm text-brand-text${total > 0 ? ' mt-4' : ''}`} aria-label="Regeln">
            {rules.map(r => <li key={r.key} className="flex items-center gap-2">{r.icon}<span>{r.text}</span></li>)}
          </ul>
        )}
      </Sheet>
    </>
  )
}

/** Feste Aktionsleiste unten (nur Variante matchday): Zusagen groß, Vielleicht und Absagen daneben. */
function RsvpActionBar({ row, onSetRsvp, onMaybe, onDecline, error }: {
  row: TableRow
  onSetRsvp: (memberId: number, status: 'confirmed') => void
  onMaybe: (memberId: number, name: string) => void
  onDecline: (memberId: number, name: string) => void
  error: React.ReactNode
}) {
  const st = row.rsvp_status
  return (
    <div className="ui-termin-abar" role="group" aria-label="Rückmeldung">
      {error}
      <div className="ui-termin-abar-acts">
        <Button variant="primary" className="ui-termin-abar-main" aria-pressed={st === 'confirmed'} onClick={() => onSetRsvp(row.member_id, 'confirmed')}>
          <Check className="w-5 h-5" />{st === 'confirmed' ? 'Dabei' : 'Ich bin dabei'}
        </Button>
        <Button variant="secondary" className="ui-termin-abar-icon" aria-label="Vielleicht" aria-pressed={st === 'maybe'} onClick={() => onMaybe(row.member_id, row.member_name)}>
          <HelpCircle className="w-5 h-5" />
        </Button>
        <Button variant="secondary" className="ui-termin-abar-no" aria-pressed={st === 'declined'} onClick={() => onDecline(row.member_id, row.member_name)}>
          Absage
        </Button>
      </div>
    </div>
  )
}

// Klassisch: farbiges Symbol bzw. „–“; unter matchday das einheitliche Kästchen (RsvpMark), auch für „keine Rückmeldung“.
function RsvpIcon({ status }: { status: string | null }) {
  if (status === 'confirmed') return <RsvpMark state="yes" label="zugesagt" classic={<Check className="ui-rsvp-ic ui-rsvp-ic-yes w-4 h-4 text-brand-green" />} />
  if (status === 'declined') return <RsvpMark state="no" label="abgesagt" classic={<X className="ui-rsvp-ic ui-rsvp-ic-no w-4 h-4 text-brand-danger" />} />
  if (status === 'maybe') return <RsvpMark state="maybe" label="vielleicht" classic={<HelpCircle className="ui-rsvp-ic ui-rsvp-ic-maybe w-4 h-4 text-brand-text-subtle" />} />
  return <RsvpMark state="none" label="keine Rückmeldung" classic={<span className="text-brand-text-muted text-sm">–</span>} />
}

interface RSVPEntry {
  member_id: number
  member_name: string
  status: 'confirmed' | 'declined' | 'maybe'
  reason: string | null
  responded_by: number
  responded_at: string
}

interface ParticipantItem {
  member_id: number
  member_name: string
  user_id?: number
  is_extended: boolean
  is_trainer?: boolean
  rsvp_status: string | null
  rsvp_is_default?: boolean
  reason?: string | null
  in_lineup: boolean
  /** Aufstellungsstatus, serverseitig über die ganze Aufstellung abgeleitet. */
  lineup?: LineupState
  team_id: number
}

interface ParticipantsResponse {
  items: ParticipantItem[]
  hidden_team_ids: number[]
  /** Größe der gespeicherten Aufstellung, auch über nicht ausgelieferte Zeilen. */
  lineup_count?: number
}

interface VenueRef {
  id: number
  name: string
  street: string
  city: string
  postal_code: string
  note: string
}

interface SessionDetail {
  id: number
  series_id?: number | null
  date: string
  start_time: string
  end_time: string
  team_id: number
  team_name: string
  venue?: VenueRef | null
  note: string
  status: 'active' | 'cancelled'
  cancel_reason: string
  confirmed_count: number
  declined_count: number
  maybe_count: number
  my_rsvp: string | null
  responses: RSVPEntry[]
  rsvp_default_players?: RsvpDefault
  rsvp_default_extended?: RsvpDefault
  rsvp_require_reason?: number
  attendance_tracked?: boolean
}

interface TeamRef {
  id: number
  name: string
  display_short: string
  display_long: string
}

interface GameDetail {
  id: number
  date: string
  time: string
  opponent: string
  event_type: string
  is_training?: boolean
  is_home: boolean
  season_id: number
  venue?: VenueRef | null
  rsvp_default_players?: RsvpDefault
  rsvp_default_extended?: RsvpDefault
  rsvp_require_reason?: number
  teams?: TeamRef[]
  note?: string
  meet_time?: string | null
  meet_date?: string | null
  meet_place?: string
  can?: { edit: boolean; delete: boolean; manage_lineup: boolean }
  attendance_tracked?: boolean
  live_ticker_url?: string
}

function RsvpConfigBadges({ defaultPlayers, defaultExtended, requireReason }: { defaultPlayers?: RsvpDefault; defaultExtended?: RsvpDefault; requireReason?: number }) {
  const defaultLabel = (d?: RsvpDefault) =>
    d === 'confirmed' ? 'standardmäßig zugesagt' : d === 'declined' ? 'standardmäßig abgesagt' : null
  const playersLabel = defaultLabel(defaultPlayers)
  const extendedLabel = defaultLabel(defaultExtended)
  if (!playersLabel && !extendedLabel && requireReason !== 1) return null
  const badge = 'inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-brand-info/10 text-brand-info border border-brand-info/30'
  return (
    <div className="mt-2 flex flex-wrap gap-1.5">
      {playersLabel && <span className={badge}>Kader-Spieler: {playersLabel}</span>}
      {extendedLabel && <span className={badge}>Erweiterter Kader: {extendedLabel}</span>}
      {requireReason === 1 && (
        <span className="inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium bg-brand-accent/20 text-brand-text border border-brand-accent/40">
          Begründung bei Absage Pflicht
        </span>
      )}
    </div>
  )
}

interface UnavailableInfo {
  id: number
  reason: string
  permanent: boolean
}

interface AttendanceItem {
  member_id: number
  member_name: string
  user_id?: number
  is_extended?: boolean
  is_trainer?: boolean
  rsvp_status: string | null
  rsvp_is_default?: boolean
  reason: string | null
  present: boolean | null
  unavailable?: UnavailableInfo | null
}

interface TableRow {
  member_id: number
  member_name: string
  user_id?: number
  rsvp_status: string | null
  rsvp_is_default?: boolean
  reason: string | null
  present: boolean | null
  is_extended?: boolean
  is_trainer?: boolean
  in_lineup?: boolean
  lineup?: LineupState
  team_id?: number
  unavailable?: UnavailableInfo | null
}

// Eine gruppierte Sektion der Teilnahme-Tabelle (Team- oder Kader-Überschrift + Zeilen).
interface TableSection {
  title: string | null
  rows: TableRow[]
  // Wenn true, hat das Backend gefilterte Member aus diesem Team weggelassen
  // (cross_team_visible=0). Footer „Weitere Mitglieder nicht sichtbar" wird gerendert.
  hasHidden?: boolean
}

export default function TermineDetailPage() {
  const { type, id } = useParams<{ type: string; id: string }>()
  const { hasCapability, user } = useAuth()
  const matchday = useUiVariant() === 'matchday'

  const [session, setSession] = useState<SessionDetail | null>(null)
  const [game, setGame] = useState<GameDetail | null>(null)
  const [participants, setParticipants] = useState<ParticipantItem[]>([])
  const [hiddenTeamIds, setHiddenTeamIds] = useState<number[]>([])
  const [lineupCount, setLineupCount] = useState(0)
  const [attendances, setAttendances] = useState<AttendanceItem[]>([])
  const [loading, setLoading] = useState(true)
  const [attendanceMap, setAttendanceMap] = useState<Record<number, boolean>>({})
  const [attendanceError, setAttendanceError] = useState<string | null>(null)
  const [lineupMap, setLineupMap] = useState<Record<number, boolean>>({})
  const [showReasonId, setShowReasonId] = useState<number | null>(null)
  const [reasonTarget, setReasonTarget] = useState<{ memberId: number; name: string; status: 'declined' | 'maybe' } | null>(null)
  const [declineReason, setDeclineReason] = useState('')
  const [rsvpError, setRsvpError] = useState<string | null>(null)
  const declineInputRef = useRef<HTMLInputElement>(null)

  const isTraining = type === 'training'
  // Games carry an authoritative per-item can.manage_lineup; trainings have no per-item
  // flag, so fall back to the manage_trainings capability (admin/trainer/sportliche_leitung).
  const isTrainer = Boolean(game?.can?.manage_lineup ?? hasCapability('manage_trainings'))
  const date = isTraining ? session?.date : game?.date
  const today = new Date().toISOString().slice(0, 10)
  const isPast = date ? date.slice(0, 10) <= today : false
  // Spieler dürfen nur bis zum Termintag selbst antworten; die genaue Frist
  // (Training 2 h vor Beginn, Spiel-Cutoff) prüft der Server und meldet sie.
  const isOver = date ? date.slice(0, 10) < today : false
  // Pflichtgrund gilt nur für Spieler/Eltern — Trainer übergehen ihn serverseitig.
  const reasonRequired = !isTrainer && Boolean(isTraining ? session?.rsvp_require_reason : game?.rsvp_require_reason)

  // Trainer pflegen jede Spieler-Zeile, ein Spieler nur seine eigene.
  const canRsvpFor = (row: TableRow) =>
    !row.is_trainer && (isTrainer || (!isOver && !row.unavailable && user != null && row.user_id === user.id))

  const setRsvpForMember = async (memberId: number, status: 'confirmed' | 'declined' | 'maybe', reason = '') => {
    const url = isTraining ? `/training-sessions/${id}/respond` : `/games/${id}/respond`
    try {
      await api.post(url, { member_id: memberId, status, reason })
      setRsvpError(null)
      load(true)
    } catch (e) {
      // rsvp_locked trägt die konkrete Frist im Klartext.
      const msg = isAxiosError(e) && e.response?.data?.error === 'rsvp_locked' ? e.response.data.message : undefined
      setRsvpError(msg || errorMessage(e, 'Rückmeldung konnte nicht gespeichert werden.'))
    }
  }

  const openReason = (memberId: number, name: string, status: 'declined' | 'maybe') => {
    setReasonTarget({ memberId, name, status })
    setDeclineReason('')
    setTimeout(() => declineInputRef.current?.focus(), 50)
  }

  const openDecline = (memberId: number, name: string) => openReason(memberId, name, 'declined')

  // Vielleicht braucht nur dann das Grund-Modal, wenn der Termin einen Grund verlangt.
  const setMaybe = (memberId: number, name: string) => {
    if (reasonRequired) openReason(memberId, name, 'maybe')
    else setRsvpForMember(memberId, 'maybe')
  }

  const confirmReason = async () => {
    if (!reasonTarget) return
    if (reasonRequired && !declineReason.trim()) return
    await setRsvpForMember(reasonTarget.memberId, reasonTarget.status, declineReason)
    setReasonTarget(null)
  }

  const applyAttendances = (data: AttendanceItem[]) => {
    setAttendances(data)
    const map: Record<number, boolean> = {}
    for (const a of data) {
      if (a.present !== null) map[a.member_id] = a.present
    }
    setAttendanceMap(map)
  }

  const load = (silent = false) => {
    if (!silent) setLoading(true)
    if (isTraining) {
      Promise.all([
        api.get(`/training-sessions/${id}`),
        api.get(`/training-sessions/${id}/attendances`),
      ])
        .then(([sessionRes, attendancesRes]) => {
          setSession(sessionRes.data)
          applyAttendances(attendancesRes.data ?? [])
        })
        .finally(() => { if (!silent) setLoading(false) })
    } else {
      Promise.all([
        api.get(`/games/${id}`),
        api.get(`/games/${id}/participants`),
      ])
        .then(([gameRes, participantsRes]) => {
          const gameData: GameDetail = gameRes.data.game ?? gameRes.data
          setGame(gameData)
          const data: ParticipantsResponse | ParticipantItem[] = participantsRes.data ?? { items: [], hidden_team_ids: [] }
          // Backwards-Kompat: alte Array-Form fallweise erkennen (Tests/Mocks).
          const items: ParticipantItem[] = Array.isArray(data) ? data : (data.items ?? [])
          const hidden: number[] = Array.isArray(data) ? [] : (data.hidden_team_ids ?? [])
          setParticipants(items)
          setHiddenTeamIds(hidden)
          setLineupCount(Array.isArray(data) ? 0 : (data.lineup_count ?? 0))
          const map: Record<number, boolean> = {}
          for (const p of items) map[p.member_id] = p.in_lineup
          setLineupMap(map)
          // Anwesenheitsliste nur laden, wenn der Trainer sie erfassen darf und
          // das Spiel in der Vergangenheit liegt.
          const canManage = Boolean(gameData.can?.manage_lineup)
          const past = gameData.date ? gameData.date.slice(0, 10) <= today : false
          if (canManage && past) {
            api.get(`/games/${id}/attendances`)
              .then(r => applyAttendances(r.data ?? []))
              .catch(() => {})
          }
        })
        .finally(() => { if (!silent) setLoading(false) })
    }
  }

  const loadAttendances = () => {
    if (!isTraining) return
    api.get(`/training-sessions/${id}/attendances`)
      .then(r => applyAttendances(r.data ?? []))
      .catch(() => {})
  }

  // Trainer-Aktion aus dem Termin-Detail heraus: einen Spieler für die Serie
  // dieses Termins dauerhaft abmelden (Prefill start=heute) bzw. wieder anmelden.
  const setUnavailable = async (memberId: number) => {
    if (!session?.series_id) return
    try {
      await api.post(`/training-series/${session.series_id}/unavailabilities`, { member_id: memberId, start_date: today, reason: '' })
      setAttendanceError(null)
      loadAttendances()
    } catch {
      setAttendanceError('Fehler beim Abmelden. Bitte nochmal versuchen.')
    }
  }

  const clearUnavailable = async (uid: number) => {
    if (!session?.series_id) return
    try {
      await api.delete(`/training-series/${session.series_id}/unavailabilities/${uid}`)
      setAttendanceError(null)
      loadAttendances()
    } catch {
      setAttendanceError('Fehler beim Wieder-Anmelden. Bitte nochmal versuchen.')
    }
  }

  useEffect(() => {
    load()
    // load kapselt id/type, soll nur bei deren Änderung neu laufen
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [id, type])

  useLiveUpdates((event) => {
    if (isTraining && (event === 'trainings' || event === 'event-note' || event === 'attendance-changed' || event === 'training-unavailability-changed')) { load(true); loadAttendances() }
    else if (!isTraining && (event === 'games' || event === 'event-note' || event === 'attendance-changed')) load(true)
  })

  const toggleAttendance = async (memberId: number, newValue: boolean) => {
    setAttendanceMap(prev => ({ ...prev, [memberId]: newValue }))
    // Member-Universum: Trainings über die Anwesenheitsliste, Spiele über die
    // (deduplizierten) Teilnehmer. Trainer-Zeilen (is_trainer) haben bewusst keine
    // Checkbox und dürfen NICHT ins Speicher-Paket — der Server lehnt Trainer-Einträge
    // ab, und ein einzelner Trainer im Paket ließe sonst das ganze Speichern scheitern.
    const ids = isTraining
      ? attendances.filter(a => !a.is_trainer).map(a => a.member_id)
      : Array.from(new Set(participants.filter(p => !p.is_trainer).map(p => p.member_id)))
    const entries = ids.map(mid => ({
      member_id: mid,
      present: mid === memberId ? newValue : (attendanceMap[mid] ?? false),
    }))
    const url = isTraining ? `/training-sessions/${id}/attendances` : `/games/${id}/attendances`
    try {
      await api.post(url, entries)
      setAttendanceError(null)
    } catch {
      setAttendanceMap(prev => ({ ...prev, [memberId]: !newValue }))
      setAttendanceError('Fehler beim Speichern. Bitte nochmal versuchen.')
    }
  }

  const resetAttendanceTracking = async () => {
    if (!window.confirm('Anwesenheits-Erfassung dieses Termins zurücksetzen? Die Statistik zeigt bis zur nächsten Erfassung wieder „—" für alle Mitglieder. Vorhandene Häkchen bleiben gespeichert und werden beim nächsten Klick wieder wirksam.')) {
      return
    }
    const url = isTraining
      ? `/training-sessions/${id}/attendance-tracking`
      : `/games/${id}/attendance-tracking`
    try {
      await api.delete(url)
      setAttendanceError(null)
      load(true)
      loadAttendances()
    } catch {
      setAttendanceError('Fehler beim Zurücksetzen. Bitte nochmal versuchen.')
    }
  }

  const saveLineup = async (memberId: number, newValue: boolean) => {
    const updatedMap = { ...lineupMap, [memberId]: newValue }
    setLineupMap(updatedMap)
    const memberIds = Object.entries(updatedMap)
      .filter(([, v]) => v)
      .map(([k]) => parseInt(k))
    try {
      await api.post(`/games/${id}/lineup`, { member_ids: memberIds })
    } catch {
      setLineupMap(prev => ({ ...prev, [memberId]: !newValue }))
    }
  }

  if (loading) return <p className="text-brand-text-muted text-sm p-4">Laden…</p>
  if (isTraining && !session) return <p className="text-brand-danger text-sm p-4">Termin nicht gefunden.</p>
  if (!isTraining && !game) return <p className="text-brand-danger text-sm p-4">Spiel nicht gefunden.</p>

  const reasonLabel = reasonTarget?.status === 'maybe' ? 'Vielleicht' : 'Absagen'
  const declineModal = reasonTarget ? (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-brand-ink/40 ui-sheet ui-termin-sheet" onClick={() => setReasonTarget(null)}>
      <div className={`${MODAL} p-6 w-full max-w-sm mx-4 ui-sheet-panel`} onClick={e => e.stopPropagation()}>
        <h2 className={`${MODAL_TITLE} mb-1`}>{reasonLabel} für {reasonTarget.name}</h2>
        <p className="text-sm text-brand-text-muted mb-4">{reasonRequired ? 'Grund angeben' : 'Grund angeben (optional)'}</p>
        <input
          ref={declineInputRef}
          value={declineReason}
          onChange={e => setDeclineReason(e.target.value)}
          onKeyDown={e => { if (e.key === 'Enter') confirmReason(); if (e.key === 'Escape') setReasonTarget(null) }}
          placeholder="z.B. Krank, Urlaub…"
          className={`${INPUT} mb-4`}
        />
        <div className="flex justify-end gap-2">
          <button onClick={() => setReasonTarget(null)} className={BTN_SECONDARY}>Abbrechen</button>
          <button
            onClick={confirmReason}
            disabled={reasonRequired && !declineReason.trim()}
            className={reasonTarget.status === 'maybe' ? BTN_PRIMARY : BTN_DANGER}
          >
            {reasonLabel}
          </button>
        </div>
      </div>
    </div>
  ) : null

  const rsvpErrorAlert = rsvpError ? (
    <div role="alert" className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger flex items-start justify-between gap-2">
      <span>{rsvpError}</span>
      <button onClick={() => setRsvpError(null)} aria-label="Schließen">
        <X className="w-4 h-4" />
      </button>
    </div>
  ) : null

  const renderActionBar = (rows: TableRow[], cancelled: boolean) => {
    if (!matchday || cancelled || user == null) return null
    const own = rows.find(r => r.user_id === user.id && canRsvpFor(r))
    if (!own) return null
    return <RsvpActionBar row={own} onSetRsvp={setRsvpForMember} onMaybe={setMaybe} onDecline={openDecline} error={null} />
  }

  // --- Training detail ---
  if (isTraining && session) {
    const noRsvpCount = attendances.length - session.confirmed_count - session.declined_count - session.maybe_count
    const showAttendanceCol = isPast

    const tableRows: TableRow[] = attendances.map(a => ({
      member_id: a.member_id,
      member_name: a.member_name,
      user_id: a.user_id,
      is_extended: a.is_extended,
      is_trainer: a.is_trainer,
      rsvp_status: a.rsvp_status,
      rsvp_is_default: a.rsvp_is_default,
      reason: a.reason,
      present: a.present,
      unavailable: a.unavailable,
    }))

    return (
      <>
        {declineModal}
      {matchday && <DetailHero kind="training" tag={`Training · ${fmtDate(session.date)}`} time={session.start_time} title={session.team_name || 'Training'} cancelled={session.status === 'cancelled'} />}
      <div className="max-w-2xl space-y-4">
        <div className={`bg-brand-surface-card ${CARD_FRAME} shadow-sm p-6 ${session.status === 'cancelled' ? 'border-brand-border fahne-brand-border' : 'border-brand-accent'}`}>
          <div className="flex items-start gap-3">
            <Dumbbell className="w-6 h-6 mt-0.5 text-brand-text-muted shrink-0" />
            <div className="flex-1 min-w-0">
              {!matchday && (
                <h1 className={`${PAGE_TITLE} ${session.status === 'cancelled' ? 'line-through opacity-60' : ''}`}>
                  {fmtDate(session.date)}
                </h1>
              )}
              {session.status === 'cancelled' && (
                <div className="mt-2 p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger flex items-start gap-2">
                  <AlertTriangle className="w-4 h-4 shrink-0 mt-0.5" />
                  <span>Training abgesagt{session.cancel_reason ? `: ${session.cancel_reason}` : '.'}</span>
                </div>
              )}
              <div className="mt-3 space-y-1.5">
                {session.team_name && !matchday && (
                  <div className="flex items-center gap-2 text-sm text-brand-text-muted">
                    <Dumbbell className="w-4 h-4" />
                    {session.team_name}
                  </div>
                )}
                <div className="flex items-center gap-2 text-sm text-brand-text-muted">
                  <Clock className="w-4 h-4" />
                  {session.start_time} – {session.end_time} Uhr
                </div>
                <MapsLink venue={session.venue} />
              </div>
              {!matchday && <RsvpConfigBadges defaultPlayers={session.rsvp_default_players} defaultExtended={session.rsvp_default_extended} requireReason={session.rsvp_require_reason} />}
              {!matchday && <div className="mt-4 flex flex-wrap gap-2">
                <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-medium bg-brand-green text-white">
                  <Check className="w-3 h-3" /> {session.confirmed_count}
                </span>
                <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-medium bg-brand-danger-light text-brand-danger">
                  <X className="w-3 h-3" /> {session.declined_count}
                </span>
                <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-medium bg-brand-border-subtle text-brand-text-muted">
                  <HelpCircle className="w-3 h-3" /> {session.maybe_count}
                </span>
                {isTrainer && attendances.length > 0 && noRsvpCount > 0 && (
                  <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-medium bg-brand-border-subtle text-brand-text-muted">
                    – {noRsvpCount}
                  </span>
                )}
              </div>}
              {matchday && (
                <RsvpOverview
                  yes={session.confirmed_count} no={session.declined_count} maybe={session.maybe_count}
                  none={attendances.length > 0 ? Math.max(noRsvpCount, 0) : null}
                  defaultPlayers={session.rsvp_default_players} defaultExtended={session.rsvp_default_extended} requireReason={session.rsvp_require_reason}
                />
              )}
            </div>
          </div>
        </div>

        <EventNoteSection note={session.note} />

        {isTrainer && isPast && session.attendance_tracked && (
          <div className="flex justify-end">
            <button
              type="button"
              onClick={resetAttendanceTracking}
              className="text-xs text-brand-text-muted hover:text-brand-danger underline"
            >
              Anwesenheits-Erfassung zurücksetzen
            </button>
          </div>
        )}

        {rsvpErrorAlert}

        {session.status !== 'cancelled' && <TrainingGoals sessionId={session.id} />}

        <ResponseTable
          rows={tableRows}
          showAttendanceCol={showAttendanceCol}
          attendanceMap={attendanceMap}
          attendanceError={attendanceError}
          isTrainer={isTrainer}
          showReasonId={showReasonId}
          setShowReasonId={setShowReasonId}
          onToggleAttendance={toggleAttendance}
          onDismissError={() => setAttendanceError(null)}
          seriesId={session.series_id}
          onSetUnavailable={setUnavailable}
          onClearUnavailable={clearUnavailable}
          onSetRsvp={setRsvpForMember}
          onDeclineRsvp={openDecline}
          onMaybeRsvp={setMaybe}
          canRsvpFor={canRsvpFor}
        />
        {session.status !== 'cancelled' && (
          <EventNotes
            trainingSessionId={session.id}
            players={tableRows.filter(r => !r.is_trainer).map(r => ({
              member_id: r.member_id, member_name: r.member_name,
              coming: session.attendance_tracked ? attendanceMap[r.member_id] === true : r.rsvp_status === 'confirmed',
            }))}
          />
        )}
        {renderActionBar(tableRows, session.status === 'cancelled')}
      </div>
      </>
    )
  }

  // --- Game detail ---
  const g = game!
  const Icon = g.event_type === 'heim' ? Home : g.event_type === 'auswärts' ? Plane : Calendar
  const gameLabel = g.event_type === 'generisch'
    ? g.opponent
    : g.is_training ? `Trainingsspiel vs. ${g.opponent}`
    : (g.event_type === 'heim' ? `Heimspiel vs. ${g.opponent}` : `Auswärtsspiel vs. ${g.opponent}`)

  const toRow = (p: ParticipantItem): TableRow => ({
    member_id: p.member_id,
    member_name: p.member_name,
    user_id: p.user_id,
    rsvp_status: p.rsvp_status,
    rsvp_is_default: p.rsvp_is_default,
    reason: p.reason ?? null,
    present: null,
    is_extended: p.is_extended,
    is_trainer: p.is_trainer,
    in_lineup: p.in_lineup,
    lineup: p.lineup,
    team_id: p.team_id,
  })

  // Bei generischen Ereignissen mit mehreren Teams werden die Teilnehmer nach
  // Team gruppiert; innerhalb jedes Team-Blocks stehen Trainer oben, dann
  // Spieler+erweiterter Kader gemeinsam nach Vorname sortiert.
  const groupByTeam = g.event_type === 'generisch' && (g.teams?.length ?? 0) > 1
  let sections: TableSection[] | undefined
  if (groupByTeam) {
    const hiddenSet = new Set(hiddenTeamIds)
    sections = (g.teams ?? []).map(team => ({
      title: team.display_long || team.display_short || team.name,
      rows: participants
        .filter(p => p.team_id === team.id)
        .map(toRow)
        .sort((a, b) => {
          if (Boolean(a.is_trainer) !== Boolean(b.is_trainer)) {
            return a.is_trainer ? -1 : 1
          }
          return a.member_name.localeCompare(b.member_name, 'de')
        }),
      hasHidden: hiddenSet.has(team.id),
    }))
      // Sektionen ohne sichtbare Mitglieder weglassen (auch wenn `hasHidden`
      // technisch true wäre): kein leerer Header.
      .filter(s => s.rows.length > 0)
  }

  // Ohne Team-Gruppierung pro Mitglied nur eine Zeile (ein Mitglied kann in
  // mehreren Team-Kadern stehen).
  const tableRows: TableRow[] = groupByTeam
    ? []
    : Array.from(new Map(participants.map(p => [p.member_id, toRow(p)])).values())

  // Trainer sind NICHT in die Zusagen-Zähler einbezogen.
  const confirmedCount = participants.filter(p => !p.is_trainer && p.rsvp_status === 'confirmed').length
  const declinedCount = participants.filter(p => !p.is_trainer && p.rsvp_status === 'declined').length
  const maybeCount = participants.filter(p => !p.is_trainer && p.rsvp_status === 'maybe').length

  return (
    <>
      {declineModal}
      {matchday && <DetailHero kind={dayKindOf(g.event_type)} tag={`${g.is_training ? 'Trainingsspiel' : g.event_type === 'heim' ? 'Heimspiel' : g.event_type === 'auswärts' ? 'Auswärtsspiel' : 'Termin'} · ${fmtDate(g.date)}`} time={g.time} title={g.event_type === 'generisch' ? g.opponent : `gegen ${g.opponent}`} />}
    <div className="max-w-2xl space-y-4">
      <div className={`${CARD} p-6`}>
        <div className="flex items-start gap-3">
          <Icon className="w-6 h-6 mt-0.5 text-brand-text-muted shrink-0" />
          <div className="flex-1 min-w-0">
            {!matchday && <h1 className={PAGE_TITLE}>{fmtDate(g.date)}</h1>}
            {!matchday && <p className="text-brand-text-muted mt-1">{gameLabel}</p>}
            {!matchday && (
              <div className="mt-3 flex items-center gap-2 text-sm text-brand-text-muted">
                <Clock className="w-4 h-4" />
                {g.time} Uhr
              </div>
            )}
            <MeetingPointLine
              gameDate={g.date}
              meetTime={g.meet_time}
              meetDate={g.meet_date}
              meetPlace={g.meet_place}
              withUhr
              className="mt-1.5"
            />
            <MapsLink venue={g.venue} className="mt-1.5" />
            {g.live_ticker_url && <div className="mt-1.5 flex flex-wrap gap-x-4 gap-y-1"><LiveTickerLink url={g.live_ticker_url} /><LiveTickerAllLink /></div>}
            {!matchday && <RsvpConfigBadges defaultPlayers={g.rsvp_default_players} defaultExtended={g.rsvp_default_extended} requireReason={g.rsvp_require_reason} />}
            {!matchday && <div className="mt-4 flex flex-wrap gap-2">
              <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-medium bg-brand-green text-white">
                <Check className="w-3 h-3" /> {confirmedCount}
              </span>
              <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-medium bg-brand-danger-light text-brand-danger">
                <X className="w-3 h-3" /> {declinedCount}
              </span>
              <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-medium bg-brand-border-subtle text-brand-text-muted">
                <HelpCircle className="w-3 h-3" /> {maybeCount}
              </span>
            </div>}
            {matchday && (
              <RsvpOverview
                yes={confirmedCount} no={declinedCount} maybe={maybeCount}
                none={Math.max(participants.filter(p => !p.is_trainer).length - confirmedCount - declinedCount - maybeCount, 0)}
                defaultPlayers={g.rsvp_default_players} defaultExtended={g.rsvp_default_extended} requireReason={g.rsvp_require_reason}
              />
            )}
          </div>
        </div>
      </div>

      <EventNoteSection note={g.note} />

      {/* Offizieller BWHV-Spielbericht. Das Panel meldet sich selbst ab, wenn
          es keinen gibt — der Abruf läuft erst nach Freigabe durch den Verband.
          Ein Trainingsspiel hat keinen Verbandsbericht: dort steht die Anzeigetafel. */}
      {g.is_training ? (
        <ScoreboardPanel gameId={g.id} />
      ) : isPast && g.event_type !== 'generisch' && (
        <SpielberichtPanel gameId={g.id} />
      )}

      {isTrainer && !isPast && (
        <div className="p-3 bg-brand-info/10 border border-brand-info/30 rounded-lg text-sm text-brand-text">
          Anwesenheit kann erst nach dem Spiel erfasst werden.
        </div>
      )}

      {isTrainer && isPast && g.attendance_tracked && (
        <div className="flex justify-end">
          <button
            type="button"
            onClick={resetAttendanceTracking}
            className="text-xs text-brand-text-muted hover:text-brand-danger underline"
          >
            Anwesenheits-Erfassung zurücksetzen
          </button>
        </div>
      )}

      {rsvpErrorAlert}

      <ResponseTable
        rows={tableRows}
        sections={sections}
        showAttendanceCol={isPast && isTrainer}
        attendanceMap={attendanceMap}
        attendanceError={attendanceError}
        isTrainer={isTrainer}
        showReasonId={showReasonId}
        setShowReasonId={setShowReasonId}
        onToggleAttendance={toggleAttendance}
        onDismissError={() => setAttendanceError(null)}
        lineupMap={lineupMap}
        onToggleLineup={isTrainer ? saveLineup : undefined}
        lineupCount={isTrainer ? Object.values(lineupMap).filter(Boolean).length : lineupCount}
        onSetRsvp={setRsvpForMember}
        onDeclineRsvp={openDecline}
        onMaybeRsvp={setMaybe}
        canRsvpFor={canRsvpFor}
      />
      <EventNotes
        gameId={g.id}
        players={Array.from(new Map(participants.filter(p => !p.is_trainer).map(p => [p.member_id, {
          member_id: p.member_id, member_name: p.member_name,
          coming: g.attendance_tracked ? attendanceMap[p.member_id] === true : p.rsvp_status === 'confirmed',
        }])).values())}
      />
      {renderActionBar(sections ? sections.flatMap(sec => sec.rows) : tableRows, false)}
    </div>
    </>
  )
}

interface RowActions {
  showAttendanceCol: boolean
  attendanceMap: Record<number, boolean>
  isTrainer: boolean
  showReasonId: number | null
  setShowReasonId: (id: number | null) => void
  onToggleAttendance: (memberId: number, value: boolean) => Promise<void>
  lineupMap?: Record<number, boolean>
  onToggleLineup?: (memberId: number, value: boolean) => void
  // Trainer-Sicht: mindestens ein Häkchen gesetzt (sonst ist die Aufstellung offen).
  lineupAnySet?: boolean
  // Nur für Trainings mit Serie gesetzt: Trainer-Aktion Ab-/Wieder-Anmelden.
  seriesId?: number | null
  onSetUnavailable?: (memberId: number) => void
  onClearUnavailable?: (uid: number) => void
  // RSVP aus dem Zeilenmenü: Trainer für jeden Spieler (Nachholung bei
  // verspäteter Meldung), ein Spieler für sich selbst. Welche Zeile ein Menü
  // bekommt, entscheidet canRsvpFor.
  onSetRsvp?: (memberId: number, status: 'confirmed' | 'declined' | 'maybe') => void
  // Absagen: öffnet Grund-Modal statt direktem API-Call.
  onDeclineRsvp?: (memberId: number, memberName: string) => void
  // Vielleicht: Grund-Modal nur bei Pflichtgrund.
  onMaybeRsvp?: (memberId: number, memberName: string) => void
  canRsvpFor?: (row: TableRow) => boolean
  // Mindestens eine Zeile ist per Menü beantwortbar → Aktionsspalte zeigen.
  anyRsvpRow?: boolean
}

// Rechte Aktionsspalte: Serien-Ab-/Wieder-Anmelden oder RSVP aus dem Zeilenmenü.
function hasActionsCol(a: RowActions) {
  return (a.isTrainer && a.seriesId != null) || Boolean(a.anyRsvpRow)
}

function colSpan(a: RowActions) {
  return 2 + (a.lineupMap !== undefined ? 1 : 0) + (a.showAttendanceCol ? 1 : 0) + (hasActionsCol(a) ? 1 : 0)
}

function ParticipantRow({ row, a }: { row: TableRow; a: RowActions }) {
  return (
    <Fragment>
      <tr className="border-b border-brand-border-subtle last:border-0 hover:bg-brand-table-select transition-colors">
        <td className="px-2 sm:px-4 py-3 text-sm text-brand-text font-medium">
          <PersonChip userId={row.user_id || undefined} name={row.member_name} />
          {row.unavailable && (
            <span
              title={row.unavailable.reason || undefined}
              className="ui-rsvp-pill ml-2 inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-medium bg-brand-border-subtle text-brand-text-muted border border-brand-border align-middle"
            >
              <Ban className="w-3 h-3" /> dauerhaft abgemeldet
            </span>
          )}
        </td>
        <td className="px-2 sm:px-4 py-3">
          <div className={`relative group flex items-center gap-1 ${row.rsvp_is_default ? 'text-brand-text-subtle italic' : 'text-brand-text'}`}>
            <RsvpIcon status={row.rsvp_status} />
            {row.reason && (
              <>
                <button
                  onClick={() => a.setShowReasonId(row.member_id === a.showReasonId ? null : row.member_id)}
                  aria-label="Kommentar anzeigen"
                  className="ui-rsvp-note"
                >
                  <MessageCircle className="w-3 h-3 text-brand-text-muted" />
                </button>
                <div className="ui-rsvp-tip hidden group-hover:block absolute left-0 top-full z-10 mt-1 w-48 rounded-md bg-brand-text px-2 py-1 text-xs text-white shadow-lg pointer-events-none">
                  {row.reason}
                </div>
              </>
            )}
          </div>
        </td>
        {a.lineupMap !== undefined && (
          <td className="px-2 sm:px-4 py-3 text-center">
            {row.is_trainer ? null : a.onToggleLineup ? (
              // Trainer: Zustand aus dem optimistisch geführten lineupMap, damit
              // die Anzeige dem Klick sofort folgt (design.md §2). Er sieht alle
              // Zeilen seines Teams, „offen" ist hier also sicher ableitbar.
              <LineupCheckbox
                state={a.lineupMap[row.member_id] ? 'in' : a.lineupAnySet ? 'out' : 'open'}
                memberName={row.member_name}
                onToggle={checked => a.onToggleLineup!(row.member_id, checked)}
              />
            ) : row.lineup ? (
              <LineupCheckbox state={row.lineup} memberName={row.member_name} />
            ) : null}
          </td>
        )}
        {a.showAttendanceCol && (
          <td className="px-2 sm:px-4 py-3 text-center">
            {row.is_trainer ? null : row.unavailable ? (
              // Dauerhaft abgemeldete Spieler: keine Anwesenheitserfassung (Server
              // überspringt sie ebenfalls) — Toggle gesperrt.
              <span className="text-brand-text-muted text-sm">–</span>
            ) : (
              <input
                type="checkbox"
                checked={a.attendanceMap[row.member_id] ?? false}
                onChange={a.isTrainer ? e => a.onToggleAttendance(row.member_id, e.target.checked) : undefined}
                readOnly={!a.isTrainer}
                className={`w-4 h-4 rounded-sm border-brand-border ${a.isTrainer ? '' : 'cursor-default opacity-60'}`}
              />
            )}
          </td>
        )}
        {hasActionsCol(a) && (
          <td className="px-2 sm:px-4 py-3 text-right align-middle">
            {!row.is_trainer && (() => {
              const actions: { label: string; onClick: () => void; variant?: 'default' | 'danger' }[] = []
              if (a.onSetRsvp && a.canRsvpFor?.(row)) {
                actions.push(
                  { label: 'Zusagen', onClick: () => a.onSetRsvp!(row.member_id, 'confirmed') },
                  { label: 'Absagen', onClick: () => a.onDeclineRsvp ? a.onDeclineRsvp(row.member_id, row.member_name) : a.onSetRsvp!(row.member_id, 'declined') },
                  { label: 'Vielleicht', onClick: () => a.onMaybeRsvp ? a.onMaybeRsvp(row.member_id, row.member_name) : a.onSetRsvp!(row.member_id, 'maybe') },
                )
              }
              // Serien-Ab-/Wieder-Anmelden ist reine Trainer-Aktion; seit auch
              // Spieler die Aktionsspalte sehen, muss das hier explizit gegatet sein.
              const seriesActions = a.isTrainer && a.seriesId != null
              if (seriesActions && row.unavailable && a.onClearUnavailable) {
                actions.push({ label: 'Wieder anmelden', onClick: () => a.onClearUnavailable!(row.unavailable!.id) })
              } else if (seriesActions && !row.unavailable && a.onSetUnavailable) {
                actions.push({ label: 'Dauerhaft abmelden', onClick: () => a.onSetUnavailable!(row.member_id), variant: 'danger' })
              }
              return actions.length > 0 ? (
                <div className="flex justify-end">
                  <ActionMenu actions={actions} />
                </div>
              ) : null
            })()}
          </td>
        )}
      </tr>
      {a.showReasonId === row.member_id && row.reason && (
        <tr className="bg-brand-surface-card">
          <td colSpan={colSpan(a)} className="px-4 pb-2 text-xs text-brand-text-muted italic">
            {row.reason}
          </td>
        </tr>
      )}
    </Fragment>
  )
}

function ResponseTable({ rows, sections, showAttendanceCol, attendanceMap, attendanceError, isTrainer, showReasonId, setShowReasonId, onToggleAttendance, onDismissError, lineupMap, onToggleLineup, lineupCount, seriesId, onSetUnavailable, onClearUnavailable, onSetRsvp, onDeclineRsvp, onMaybeRsvp, canRsvpFor }: {
  rows: TableRow[]
  sections?: TableSection[]
  showAttendanceCol: boolean
  attendanceMap: Record<number, boolean>
  attendanceError: string | null
  isTrainer: boolean
  showReasonId: number | null
  setShowReasonId: (id: number | null) => void
  onToggleAttendance: (memberId: number, value: boolean) => Promise<void>
  onDismissError: () => void
  lineupMap?: Record<number, boolean>
  onToggleLineup?: (memberId: number, value: boolean) => void
  /** Größe der Aufstellung für den Kartenkopf; nur zusammen mit lineupMap. */
  lineupCount?: number
  seriesId?: number | null
  onSetUnavailable?: (memberId: number) => void
  onClearUnavailable?: (uid: number) => void
  onSetRsvp?: (memberId: number, status: 'confirmed' | 'declined' | 'maybe') => void
  onDeclineRsvp?: (memberId: number, memberName: string) => void
  onMaybeRsvp?: (memberId: number, memberName: string) => void
  canRsvpFor?: (row: TableRow) => boolean
}) {
  const lineupAnySet = (lineupCount ?? 0) > 0
  const allRows = sections ? sections.flatMap(s => s.rows) : rows
  const anyRsvpRow = onSetRsvp != null && canRsvpFor != null && allRows.some(canRsvpFor)
  const a: RowActions = { showAttendanceCol, attendanceMap, isTrainer, showReasonId, setShowReasonId, onToggleAttendance, lineupMap, onToggleLineup, lineupAnySet, seriesId, onSetUnavailable, onClearUnavailable, onSetRsvp, onDeclineRsvp, onMaybeRsvp, canRsvpFor, anyRsvpRow }

  // Ohne explizite Sektionen: drei benannte Sektionen Trainer / Spieler / Erweiterter Kader
  // in dieser Reihenfolge; leere Sektionen werden weggelassen.
  const effectiveSections: TableSection[] = sections ?? [
    { title: 'Trainer', rows: rows.filter(r => r.is_trainer) },
    { title: 'Spieler', rows: rows.filter(r => !r.is_trainer && !r.is_extended) },
    { title: 'Erweiterter Kader', rows: rows.filter(r => !r.is_trainer && r.is_extended) },
  ].filter(s => s.rows.length > 0)

  const isEmpty = effectiveSections.every(s => s.rows.length === 0)

  return (
    <Card className="overflow-hidden">
      <div className="px-6 py-4 border-b border-brand-border-subtle flex items-center justify-between gap-3 flex-wrap">
        <h2 className={SECTION_TITLE}>Teilnahme</h2>
        {lineupMap !== undefined && (
          <LineupBadge
            state={lineupAnySet ? 'in' : 'open'}
            text={lineupAnySet ? `${lineupCount} aufgestellt` : undefined}
          />
        )}
      </div>
      {isEmpty ? (
        <p className="px-6 py-4 text-sm text-brand-text-muted">
          {isTrainer ? 'Keine Mitglieder gefunden.' : 'Noch keine Rückmeldungen.'}
        </p>
      ) : (
        <>
          <table className="w-full">
            <thead>
              <tr className="border-b border-brand-border-subtle">
                <th className="text-brand-text-muted text-xs uppercase px-2 sm:px-4 py-3 text-left">Mitglied</th>
                <th className="text-brand-text-muted text-xs uppercase px-2 sm:px-4 py-3 text-left">
                  <span className="sm:hidden">RSVP</span>
                  <span className="hidden sm:inline">Rückmeldung</span>
                </th>
                {lineupMap !== undefined && (
                  <th className="text-brand-text-muted text-xs uppercase px-2 sm:px-4 py-3 text-center">
                    <span className="sm:hidden">Aufst.</span>
                    <span className="hidden sm:inline">Aufstellung</span>
                  </th>
                )}
                {showAttendanceCol && (
                  <th className="text-brand-text-muted text-xs uppercase px-2 sm:px-4 py-3 text-center">
                    <span className="sm:hidden">Anw.</span>
                    <span className="hidden sm:inline">Anwesend</span>
                  </th>
                )}
                {hasActionsCol(a) && (
                  <th className="px-2 sm:px-4 py-3 w-px"><span className="sr-only">Aktionen</span></th>
                )}
              </tr>
            </thead>
            <tbody>
              {effectiveSections.map((section, si) => (
                <Fragment key={section.title ?? `section-${si}`}>
                  {section.title && (
                    <tr className="border-t-2 border-brand-border bg-brand-surface-card">
                      <td colSpan={colSpan(a)}
                          className="px-2 sm:px-4 py-2 text-xs font-semibold text-brand-text-muted uppercase tracking-wide">
                        {section.title}
                      </td>
                    </tr>
                  )}
                  {section.rows.map(row => (
                    <ParticipantRow key={row.member_id} row={row} a={a} />
                  ))}
                  {section.hasHidden && (
                    <tr>
                      <td colSpan={colSpan(a)} className="px-2 sm:px-4 py-2 text-xs italic text-brand-text-muted">
                        Weitere Mitglieder nicht sichtbar
                      </td>
                    </tr>
                  )}
                </Fragment>
              ))}
            </tbody>
          </table>
          {attendanceError && (
            <div className="px-4 py-2 text-xs text-brand-danger bg-brand-danger-light border-t border-brand-danger/20 flex items-center justify-between">
              {attendanceError}
              <button onClick={onDismissError} aria-label="Schließen">
                <X className="w-3 h-3" />
              </button>
            </div>
          )}
        </>
      )}
    </Card>
  )
}
