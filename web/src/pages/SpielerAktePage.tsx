import { useCallback, useEffect, useState } from 'react'
import { useNavigate, useParams, useSearchParams } from 'react-router-dom'
import { ArrowDownRight, ArrowUpRight, ChevronLeft } from 'lucide-react'
import { api } from '../lib/api'
import { useLiveUpdates } from '../hooks/useLiveUpdates'
import { errorMessage } from '../lib/errors'
import { OVERLINE, SECTION_TITLE } from '../lib/typography'
import { Card, DataTable, PageHeader, Tabs, Td, Th, Tr, TBODY } from '../components/ui'
import AttendanceStatsView from '../components/AttendanceStatsView'
import SaisonbilanzPanel from '../components/SaisonbilanzPanel'
import MemberDevelopmentView from '../components/development/MemberDevelopmentView'
import SportProfileEditor from '../components/SportProfileEditor'
import type { SportProfile } from '../lib/sportProfile'
import { formatDate } from '../lib/tableFormat'
import { kindLabel, type DiaryEntry } from '../lib/trainingDiary'
import type { PlayerStat } from '../lib/staffeln'
import {
  formatAverage, formatHours, trendOf, type MemberDevelopment,
} from '../lib/playerDevelopment'

type AkteTab = 'ueberblick' | 'anwesenheit' | 'statistik' | 'tagebuch' | 'entwicklung'

interface AttendanceCounts {
  training_present: number
  training_missed: number
  training_excused: number
}
interface AttendanceStats { season_id: number; counts: AttendanceCounts }

/** Ergebnis eines Reiter-Endpunkts: undefined = lädt, null = kein Zugriff. */
type Probe<T> = T | null | undefined

function probe<T>(url: string, set: (v: T | null) => void) {
  api.get<T>(url).then(res => set(res.data)).catch(() => set(null))
}

function Kpi({ value, label }: { value: React.ReactNode; label: string }) {
  return (
    <div className="p-3 border border-brand-border-subtle">
      <div className={`${SECTION_TITLE} tabular-nums`}>{value}</div>
      <div className="text-xs text-brand-text-muted mt-1">{label}</div>
    </div>
  )
}

/**
 * Spielerakte (Change spielerentwicklung-integration, Variante A): bündelt
 * Anwesenheit, Saisonstatistik, Trainingstagebuch und Entwicklung eines
 * Spielers für den Stab. Öffnet nur, wenn der Entwicklungsverlauf lesbar ist
 * (Spieler und Eltern sehen „Kein Zugriff“). Jeder weitere Reiter erscheint
 * nur, wenn sein Endpunkt dem Aufrufer antwortet; der Überblick zeigt nur
 * Zahlen aus genau diesen Antworten.
 */
export default function SpielerAktePage() {
  const { memberId } = useParams()
  const id = Number(memberId)
  const navigate = useNavigate()
  const [params, setParams] = useSearchParams()
  const [rater, setRater] = useState('')
  const [dev, setDev] = useState<Probe<MemberDevelopment>>(undefined)
  const [devError, setDevError] = useState('')
  const [attendance, setAttendance] = useState<Probe<AttendanceStats>>(undefined)
  const [stats, setStats] = useState<Probe<PlayerStat[]>>(undefined)
  const [diary, setDiary] = useState<Probe<{ items: DiaryEntry[] }>>(undefined)
  const [sport, setSport] = useState<SportProfile | null>(null)

  const loadDev = useCallback(() => {
    api.get<MemberDevelopment>(`/members/${id}/development`, { params: rater ? { rater } : {} })
      .then(res => { setDev(res.data); setDevError('') })
      .catch(e => {
        const status = (e as { response?: { status?: number } })?.response?.status
        if (status === 404 || status === 403) setDev(null)
        else setDevError(errorMessage(e, 'Die Spielerakte konnte nicht geladen werden.'))
      })
  }, [id, rater])
  useEffect(() => { loadDev() }, [loadDev])
  useLiveUpdates(event => { if (event === 'player-development') loadDev() })

  // Hauptposition für die Kopfzeile: Sportprofil am Mitglied.
  const loadSport = useCallback(() => {
    api.get<SportProfile>(`/members/${id}/sport-profile`).then(r => setSport(r.data)).catch(() => setSport(null))
  }, [id])
  useEffect(() => { loadSport() }, [loadSport])
  useLiveUpdates(event => { if (event === 'members' || event === 'player-development') loadSport() })

  useEffect(() => {
    probe<AttendanceStats>(`/members/${id}/attendance-stats`, v => setAttendance(v?.counts ? v : null))
    probe<PlayerStat[]>(`/members/${id}/saisonstatistik`, v => setStats(Array.isArray(v) && v.length > 0 ? v : null))
    probe<{ items: DiaryEntry[] }>(`/members/${id}/training-diary`, v => setDiary(Array.isArray(v?.items) ? v : null))
  }, [id])

  if (dev === null) {
    return (
      <div>
        <PageHeader title="Spielerakte" />
        <Card className="p-6"><p className="text-brand-text-muted">Kein Zugriff auf diese Spielerakte.</p></Card>
      </div>
    )
  }

  const tabs: { id: AkteTab; label: string }[] = [{ id: 'ueberblick', label: 'Überblick' }]
  if (attendance) tabs.push({ id: 'anwesenheit', label: 'Anwesenheit' })
  if (stats) tabs.push({ id: 'statistik', label: 'Statistik' })
  if (diary) tabs.push({ id: 'tagebuch', label: 'Tagebuch' })
  tabs.push({ id: 'entwicklung', label: 'Entwicklung' })
  const wanted = params.get('tab') as AkteTab | null
  const tab: AkteTab = tabs.some(t => t.id === wanted) ? wanted! : 'ueberblick'
  const setTab = (t: AkteTab) => setParams(p => { p.set('tab', t); return p }, { replace: true })

  const position = sport?.positions[0]
  const series = dev?.series ?? []
  const last = series[series.length - 1]
  const prev = series[series.length - 2]
  const trend = trendOf(last?.average, prev?.average)

  const c = attendance?.counts
  const trainingTotal = c ? c.training_present + c.training_missed + c.training_excused : 0
  const games = stats?.reduce((s, x) => s + x.games, 0) ?? 0
  const goals = stats?.reduce((s, x) => s + x.goals, 0) ?? 0
  const diaryMinutes = (diary?.items ?? [])
    .filter(e => !attendance || e.season_id === attendance.season_id)
    .reduce((s, e) => s + e.duration_min, 0)

  return (
    <div>
      <PageHeader
        title={dev?.member.name ?? 'Spielerakte'}
        subtitle={(
          <button type="button" onClick={() => navigate(-1)}
            className="inline-flex items-center gap-1 hover:text-brand-text">
            <ChevronLeft className="w-4 h-4" /> {position ? `${position} · ` : ''}Spielerakte
          </button>
        )}
        tabs={<Tabs items={tabs.map(t => ({ key: t.id, label: t.label }))} value={tab} onChange={setTab} label="Bereiche der Spielerakte" />}
      />
      {devError && <div className="mb-4 p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{devError}</div>}
      {dev === undefined && <div className="h-32 bg-brand-border-subtle rounded-lg animate-pulse" />}

      {dev && tab === 'ueberblick' && (
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
          <Card className="p-6">
            <h2 className={`${SECTION_TITLE} mb-3`}>Kennzahlen</h2>
            <div className="grid grid-cols-2 gap-2">
              {c && trainingTotal > 0 && (
                <Kpi value={`${Math.round((c.training_present / trainingTotal) * 100)} %`} label={`Trainingsbeteiligung (${c.training_present} von ${trainingTotal})`} />
              )}
              {stats && <Kpi value={goals} label={`Tore in ${games} Spiel${games === 1 ? '' : 'en'}`} />}
              {diary && <Kpi value={formatHours(diaryMinutes)} label="Eigentraining in der Saison" />}
              <Kpi
                value={(
                  <span className="inline-flex items-center gap-1">
                    {formatAverage(last?.average)}
                    {trend === 'up' && <ArrowUpRight className="w-5 h-5" aria-label="besser als die Vorrunde" />}
                    {trend === 'down' && <ArrowDownRight className="w-5 h-5" aria-label="schwächer als die Vorrunde" />}
                  </span>
                )}
                label={prev ? `Ø Entwicklung (vorher ${formatAverage(prev.average)})` : 'Ø Entwicklung'}
              />
            </div>
          </Card>
          <Card className="p-6">
            <div className={`${OVERLINE} mb-1`}>Aktuelles Entwicklungsziel</div>
            <p className="text-brand-text text-lg">{dev.profile.current_goal || 'Noch kein Ziel gesetzt.'}</p>
            <div className="mt-3">
              <SportProfileEditor memberId={id} title={null} />
            </div>
          </Card>
        </div>
      )}

      {tab === 'anwesenheit' && <AttendanceStatsView memberId={id} />}
      {tab === 'statistik' && <SaisonbilanzPanel memberId={id} />}
      {tab === 'tagebuch' && diary && (
        diary.items.length === 0 ? (
          <Card className="p-6"><p className="text-sm text-brand-text-muted">Keine Einträge.</p></Card>
        ) : (
          <DataTable>
            <thead>
              <tr><Th>Datum</Th><Th>Art</Th><Th>Dauer</Th><Th>RPE</Th></tr>
            </thead>
            <tbody className={TBODY}>
              {diary.items.map(e => (
                <Tr key={e.id}>
                  <Td nowrap>{formatDate(e.trained_on)}</Td>
                  <Td>
                    {kindLabel(e)}
                    {e.note && <span className="block text-xs text-brand-text-muted italic">{e.note}</span>}
                  </Td>
                  <Td nowrap>{e.duration_min} min</Td>
                  <Td>{e.rpe}</Td>
                </Tr>
              ))}
            </tbody>
          </DataTable>
        )
      )}
      {dev && tab === 'entwicklung' && <MemberDevelopmentView data={dev} rater={rater} onRater={setRater} />}
    </div>
  )
}
