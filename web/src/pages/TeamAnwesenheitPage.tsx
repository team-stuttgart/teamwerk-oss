import { useEffect, useMemo, useState } from 'react'
import { Link, useParams, useNavigate } from 'react-router-dom'
import { AlertTriangle, Check, MinusCircle, X, ChevronRight, EyeOff, Eye, FileUser } from 'lucide-react'
import { useOptionalAuth } from '../contexts/AuthContext'
import { aktePath } from '../lib/playerDevelopment'
import { api } from '../lib/api'
import PersonChip from '../components/PersonChip'
import { useLiveUpdates } from '../hooks/useLiveUpdates'
import { buildTeamShortNames } from '../lib/teamName'
import { CARD, HEADER_FIELD, PAGE_HEADER } from '../lib/buttonStyles'
import { PAGE_TITLE, SECTION_TITLE } from '../lib/typography'
import { DataTable, TBODY, Td, Th, Tr } from '../components/ui'
import { formatDate } from '../lib/tableFormat'

/** Link auf die Spielerakte, nur mit Leserecht der Spielerentwicklung. */
function AkteLink({ memberId, name }: { memberId: number; name: string }) {
  // optional: die Matrix rendert in Tests auch ohne AuthProvider
  const auth = useOptionalAuth()
  if (!auth?.capabilities.includes('player_development_read')) return null
  return (
    <Link to={aktePath(memberId)} onClick={e => e.stopPropagation()} aria-label={`Spielerakte ${name}`} title="Spielerakte"
      className="inline-flex items-center ml-1.5 align-middle text-brand-text-muted hover:text-brand-text">
      <FileUser className="w-4 h-4" />
    </Link>
  )
}

interface MemberCounts {
  member_id: number
  member_name: string
  user_id?: number
  training_present: number
  training_missed: number
  training_excused: number
  game_present: number
  game_missed: number
  game_excused: number
}

interface Averages {
  training_present: number
  training_missed: number
  training_excused: number
  game_present: number
  game_missed: number
  game_excused: number
}

interface TeamStats {
  team_id: number
  team_name: string
  season_id: number
  start_date: string
  end_date: string
  regular_members: MemberCounts[]
  extended_members: MemberCounts[]
  regular_averages: Averages
  extended_averages: Averages
}

// Antwort von /practice-groups/{id}/attendance-stats: nur Trainings, kein
// erweiterter Kader.
interface GroupStats {
  group_id: number
  group_name: string
  members: MemberCounts[]
  averages: Averages
}

interface GroupRef {
  id: number
  name: string
}

interface OpenItem {
  event_type: 'training' | 'game'
  event_id: number
  date: string
  title: string
}

interface OpenResponse {
  open: OpenItem[]
  excluded: OpenItem[]
}

interface TeamRef {
  id: number
  name: string
  age_class: string
  gender: string
  team_number: number
  group_count: number
  is_active: boolean
}

function quote(present: number, missed: number): string {
  const denom = present + missed
  if (denom === 0) return '–'
  return `${Math.round((present / denom) * 100)}%`
}

// Drei Säulen-Zähler mit Quote, kompakt nebeneinander.
function PillarCell({ present, excused, missed }: { present: number; excused: number; missed: number }) {
  return (
    <div className="flex items-center gap-2 text-sm text-brand-text">
      <span className="inline-flex items-center gap-0.5"><Check className="w-4 h-4 text-brand-green" />{present}</span>
      <span className="inline-flex items-center gap-0.5"><MinusCircle className="w-4 h-4 text-brand-accent" />{excused}</span>
      <span className="inline-flex items-center gap-0.5"><X className="w-4 h-4 text-brand-danger" />{missed}</span>
      <span className="text-brand-text-muted">{quote(present, missed)}</span>
    </div>
  )
}

function StatTable({ title, members, averages, onMember, showGames = true, avgLabel = 'Team' }: {
  title: string
  members: MemberCounts[]
  averages: Averages
  onMember: (id: number) => void
  showGames?: boolean
  avgLabel?: string
}) {
  if (members.length === 0) return null
  return (
    <div className={`${CARD} overflow-hidden ui-att-events`}>
      <div className="px-6 py-4 border-b border-brand-border-subtle">
        <h2 className={SECTION_TITLE}>{title}</h2>
      </div>

      {/* Desktop-Tabelle */}
      <DataTable card={false} className="hidden sm:block">
        <thead>
          <tr>
            <Th>Spieler</Th>
            <Th>Trainings</Th>
            {showGames && <Th>Spiele</Th>}
          </tr>
        </thead>
        <tbody className={TBODY}>
          {members.map(m => (
            <Tr key={m.member_id} onClick={() => onMember(m.member_id)}>
              <Td strong>
                <PersonChip userId={m.user_id || undefined} name={m.member_name} />
                <AkteLink memberId={m.member_id} name={m.member_name} />
              </Td>
              <Td><PillarCell present={m.training_present} excused={m.training_excused} missed={m.training_missed} /></Td>
              {showGames && <Td><PillarCell present={m.game_present} excused={m.game_excused} missed={m.game_missed} /></Td>}
            </Tr>
          ))}
          <tr className="border-t-2 border-brand-border bg-brand-surface-card">
            <td className="px-4 py-3 text-sm font-semibold text-brand-text-muted uppercase tracking-wide">Ø {avgLabel}</td>
            <td className="px-4 py-3"><PillarCell present={Math.round(averages.training_present * 10) / 10} excused={Math.round(averages.training_excused * 10) / 10} missed={Math.round(averages.training_missed * 10) / 10} /></td>
            {showGames && <td className="px-4 py-3"><PillarCell present={Math.round(averages.game_present * 10) / 10} excused={Math.round(averages.game_excused * 10) / 10} missed={Math.round(averages.game_missed * 10) / 10} /></td>}
          </tr>
        </tbody>
      </DataTable>

      {/* Mobile-Cards */}
      <div className="sm:hidden divide-y divide-brand-border-subtle">
        {members.map(m => (
          <div
            key={m.member_id}
            role="button"
            tabIndex={0}
            onClick={() => onMember(m.member_id)}
            onKeyDown={e => { if (e.key === 'Enter' || e.key === ' ') onMember(m.member_id) }}
            className="w-full text-left px-4 py-3 flex items-start justify-between gap-2 hover:bg-brand-table-select transition-colors cursor-pointer ui-att-row"
          >
            <div className="min-w-0">
              <div className="font-medium text-brand-text mb-1">
                <PersonChip userId={m.user_id || undefined} name={m.member_name} />
                <AkteLink memberId={m.member_id} name={m.member_name} />
              </div>
              <div className="text-xs text-brand-text-muted mb-0.5">Trainings</div>
              <PillarCell present={m.training_present} excused={m.training_excused} missed={m.training_missed} />
              {showGames && (
                <>
                  <div className="text-xs text-brand-text-muted mt-1 mb-0.5">Spiele</div>
                  <PillarCell present={m.game_present} excused={m.game_excused} missed={m.game_missed} />
                </>
              )}
            </div>
            <ChevronRight className="w-5 h-5 text-brand-text-subtle shrink-0 mt-1" />
          </div>
        ))}
        <div className="px-4 py-3 bg-brand-surface-card">
          <div className="font-semibold text-brand-text-muted uppercase text-xs tracking-wide mb-1">Ø {avgLabel} — Trainings</div>
          <PillarCell present={Math.round(averages.training_present * 10) / 10} excused={Math.round(averages.training_excused * 10) / 10} missed={Math.round(averages.training_missed * 10) / 10} />
          {showGames && (
            <>
              <div className="font-semibold text-brand-text-muted uppercase text-xs tracking-wide mt-1 mb-1">Ø {avgLabel} — Spiele</div>
              <PillarCell present={Math.round(averages.game_present * 10) / 10} excused={Math.round(averages.game_excused * 10) / 10} missed={Math.round(averages.game_missed * 10) / 10} />
            </>
          )}
        </div>
      </div>
    </div>
  )
}

// Selektor-Wert und Pfad je Auswahl: Mannschaften unter /team/:id, Übungsgruppen
// unter /uebungsgruppe/:id (eigene Statistik-Routen, Anker kader_id).
const pathFor = (kind: 'team' | 'group', id: number) =>
  kind === 'team' ? `/team/${id}/anwesenheit` : `/uebungsgruppe/${id}/anwesenheit`

export default function TeamAnwesenheitPage({ kind = 'team' }: { kind?: 'team' | 'group' }) {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const teamId = id ? Number(id) : null
  const isGroup = kind === 'group'

  const [teams, setTeams] = useState<TeamRef[]>([])
  const [groups, setGroups] = useState<GroupRef[]>([])
  const [stats, setStats] = useState<TeamStats | null>(null)
  const [groupStats, setGroupStats] = useState<GroupStats | null>(null)
  const [open, setOpen] = useState<OpenItem[]>([])
  const [excluded, setExcluded] = useState<OpenItem[]>([])
  const [showOpen, setShowOpen] = useState(false)
  const [showExcluded, setShowExcluded] = useState(false)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    Promise.all([
      api.get('/teams?scope=attendance-stats').then(r => (r.data ?? []) as TeamRef[]).catch(() => [] as TeamRef[]),
      api.get('/practice-groups/my?scope=attendance-stats').then(r => (r.data ?? []) as GroupRef[]).catch(() => [] as GroupRef[]),
    ]).then(([teamList, groupList]) => {
      setTeams(teamList)
      setGroups(groupList)
      // Ohne explizite Auswahl direkt auf das erste verfügbare Team springen,
      // ersatzweise auf die erste Übungsgruppe.
      if (teamId != null) return
      if (teamList.length > 0) navigate(pathFor('team', teamList[0].id), { replace: true })
      else if (groupList.length > 0) navigate(pathFor('group', groupList[0].id), { replace: true })
    })
    // Nur beim ersten Mount Teams laden.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const load = (silent = false) => {
    if (teamId == null) return
    if (!silent) setLoading(true)
    const base = isGroup ? `/practice-groups/${teamId}` : `/teams/${teamId}`
    Promise.all([
      api.get(`${base}/attendance-stats`),
      api.get(`${base}/attendance-open`),
    ])
      .then(([statsRes, openRes]) => {
        if (isGroup) {
          setGroupStats(statsRes.data)
          setStats(null)
        } else {
          setStats(statsRes.data)
          setGroupStats(null)
        }
        const openData: OpenResponse = openRes.data ?? { open: [], excluded: [] }
        setOpen(openData.open ?? [])
        setExcluded(openData.excluded ?? [])
        setError(null)
      })
      .catch(() => setError('Statistik konnte nicht geladen werden.'))
      .finally(() => { if (!silent) setLoading(false) })
  }

  useEffect(() => {
    // eslint-disable-next-line react-hooks/set-state-in-effect -- bewusster Zustand-Sync im Effekt (Prop-/Abhängigkeits-getrieben), kein Ableitungs-Bug
    load()
    // load kapselt teamId und kind, soll nur bei deren Änderung neu laufen
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [teamId, kind])

  useLiveUpdates((event) => { if (event === 'attendance-changed') load(true) })

  const openMember = (memberId: number) => navigate(`/profil/anwesenheit?member=${memberId}`)

  // Stats-Response liefert team_name autoritativ — fängt Teams ohne aktiven Kader ab,
  // die nicht in der /teams-Dropdown-Liste auftauchen.
  const teamName = isGroup
    ? groupStats?.group_name ?? groups.find(g => g.id === teamId)?.name
    : stats?.team_name ?? teams.find(t => t.id === teamId)?.name
  const shortNames = useMemo(() => buildTeamShortNames(teams), [teams])
  const activeTeams = teams.filter(t => t.is_active)
  const selected = teamId == null ? '' : `${kind}:${teamId}`

  return (
    <div>
      <div className={`${PAGE_HEADER} mb-4`}>
      <div className="max-w-3xl flex flex-wrap items-center justify-between gap-3">
        <h1 className={PAGE_TITLE}>Anwesenheit{teamName ? ` — ${teamName}` : ''}</h1>
        {activeTeams.length + groups.length > 1 && (
          <select
            aria-label="Team oder Übungsgruppe"
            value={selected}
            onChange={e => {
              const [k, v] = e.target.value.split(':')
              navigate(pathFor(k === 'group' ? 'group' : 'team', Number(v)))
            }}
            className={`${HEADER_FIELD} ${groups.length > 0 ? 'w-40' : 'w-24'} shrink-0`}
          >
            <option value="" disabled>Teams</option>
            {groups.length > 0 ? (
              <>
                {activeTeams.length > 0 && (
                  <optgroup label="Mannschaften">
                    {activeTeams.map(t => (
                      <option key={`team:${t.id}`} value={`team:${t.id}`}>{shortNames.get(t.id) ?? t.name}</option>
                    ))}
                  </optgroup>
                )}
                <optgroup label="Übungsgruppen">
                  {groups.map(g => (
                    <option key={`group:${g.id}`} value={`group:${g.id}`}>{g.name}</option>
                  ))}
                </optgroup>
              </>
            ) : (
              activeTeams.map(t => (
                <option key={`team:${t.id}`} value={`team:${t.id}`}>{shortNames.get(t.id) ?? t.name}</option>
              ))
            )}
          </select>
        )}
      </div>
      </div>

      <div className="max-w-3xl space-y-4">
      {teamId == null && (
        <p className="text-sm text-brand-text-muted">Kein Team ausgewählt.</p>
      )}

      {error && (
        <div className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{error}</div>
      )}

      {loading && teamId != null && <p className="text-brand-text-muted text-sm p-4">Laden…</p>}

      {!loading && (stats || groupStats) && (
        <>
          {open.length > 0 && (
            <div className={`${CARD} overflow-hidden`}>
              <button
                onClick={() => setShowOpen(s => !s)}
                className="w-full flex items-center gap-2 px-6 py-4 text-left hover:bg-brand-table-select transition-colors"
              >
                <AlertTriangle className="w-5 h-5 text-brand-danger shrink-0" />
                <span className="flex-1 text-sm font-medium text-brand-text">
                  {open.length} offene {open.length === 1 ? 'Erfassung' : 'Erfassungen'}
                </span>
                <ChevronRight className={`w-5 h-5 text-brand-text-subtle transition-transform ${showOpen ? 'rotate-90' : ''}`} />
              </button>
              {showOpen && (
                <ul className="border-t border-brand-border-subtle divide-y divide-brand-border-subtle">
                  {open.map(it => (
                    <li key={`${it.event_type}-${it.event_id}`} className="flex items-center gap-2 px-4 py-2.5 hover:bg-brand-table-select transition-colors">
                      <button
                        onClick={() => navigate(`/termine/${it.event_type === 'training' ? 'training' : 'spiel'}/${it.event_id}`)}
                        className="flex-1 text-left flex items-center justify-between gap-2"
                      >
                        <span className="text-sm text-brand-text">
                          {formatDate(it.date)} · {it.title}
                          <span className="text-brand-text-muted"> ({it.event_type === 'training' ? 'Training' : 'Spiel'})</span>
                        </span>
                        <ChevronRight className="w-4 h-4 text-brand-text-subtle shrink-0" />
                      </button>
                      <button
                        onClick={() => {
                          const url = it.event_type === 'training'
                            ? `/training-sessions/${it.event_id}/attendance-excluded`
                            : `/games/${it.event_id}/attendance-excluded`
                          api.post(url).catch(() => {})
                        }}
                        title="Aus Statistik ausschließen"
                        className="text-brand-text-muted hover:text-brand-danger transition-colors shrink-0"
                        aria-label="Aus Statistik ausschließen"
                      >
                        <EyeOff className="w-4 h-4" />
                      </button>
                    </li>
                  ))}
                </ul>
              )}
            </div>
          )}

          {excluded.length > 0 && (
            <div className="bg-brand-surface-card rounded-xl shadow-sm overflow-hidden border border-brand-border-subtle">
              <button
                onClick={() => setShowExcluded(s => !s)}
                className="w-full flex items-center gap-2 px-6 py-4 text-left hover:bg-brand-table-select transition-colors"
              >
                <EyeOff className="w-5 h-5 text-brand-text-muted shrink-0" />
                <span className="flex-1 text-sm text-brand-text-muted">
                  {excluded.length} ausgeschlossene {excluded.length === 1 ? 'Erfassung' : 'Erfassungen'}
                </span>
                <ChevronRight className={`w-5 h-5 text-brand-text-subtle transition-transform ${showExcluded ? 'rotate-90' : ''}`} />
              </button>
              {showExcluded && (
                <ul className="border-t border-brand-border-subtle divide-y divide-brand-border-subtle">
                  {excluded.map(it => (
                    <li key={`${it.event_type}-${it.event_id}`} className="flex items-center gap-2 px-4 py-2.5 hover:bg-brand-table-select transition-colors">
                      <span className="flex-1 text-sm text-brand-text-muted">
                        {formatDate(it.date)} · {it.title}
                        <span className="text-brand-text-subtle"> ({it.event_type === 'training' ? 'Training' : 'Spiel'})</span>
                      </span>
                      <button
                        onClick={() => {
                          const url = it.event_type === 'training'
                            ? `/training-sessions/${it.event_id}/attendance-excluded`
                            : `/games/${it.event_id}/attendance-excluded`
                          api.delete(url).catch(() => {})
                        }}
                        title="Wieder einschließen"
                        className="text-brand-text-muted hover:text-brand-text transition-colors shrink-0"
                        aria-label="Wieder einschließen"
                      >
                        <Eye className="w-4 h-4" />
                      </button>
                    </li>
                  ))}
                </ul>
              )}
            </div>
          )}

          {groupStats && (
            <StatTable title="Mitglieder" members={groupStats.members} averages={groupStats.averages} onMember={openMember} showGames={false} avgLabel="Gruppe" />
          )}
          {stats && <StatTable title="Stammkader" members={stats.regular_members} averages={stats.regular_averages} onMember={openMember} />}
          {stats && stats.extended_members.length > 0 && (
            <StatTable title={`Erweiterter Kader (${stats.extended_members.length})`} members={stats.extended_members} averages={stats.extended_averages} onMember={openMember} />
          )}
        </>
      )}
      </div>
    </div>
  )
}
