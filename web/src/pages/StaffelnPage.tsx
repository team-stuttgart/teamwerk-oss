import { useEffect, useMemo, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import {
  Trophy, CalendarDays, ListOrdered, FileText, Home, MapPin, RefreshCw,
  Grid3x3, TrendingUp, Swords, Scale, PieChart, UserRound, ChevronDown, ChevronUp,
} from 'lucide-react'
import { useLiveUpdates } from '../hooks/useLiveUpdates'
import { useAuth } from '../contexts/AuthContext'
import { api } from '../lib/api'
import { CARD, CARD_FRAME, HEADER_CTRL, HEADER_FIELD, HEADER_NEUTRAL, PAGE_HEADER, PAGE_HEADER_TABS, TAB, TAB_ACTIVE, TAB_BAR, TAB_INACTIVE } from '../lib/buttonStyles'
import {
  Staffel, TableRow, ScheduleGame, PlayerStat,
  CrossTable as CrossTableData, ProgressionDay, TeamStats, Affiliation, TeamMatrix,
  fetchStaffeln, fetchTable, fetchSchedule, fetchRanglisten, syncStaffeln,
  fetchCrossTable, fetchProgression, fetchTeamStats, fetchAffiliation,
  fetchPlayerGames, fetchPlayerOverview,
  type StaffelTeam,
  goalRatio, pointsLabel, sevenMeterRate, matchesSearch, gameSearchFields,
} from '../lib/staffeln'
import { sharedRanks } from '../lib/ranking'
import { isOwnTeam, isOwnPlayer } from '../lib/staffelHighlight'
import SpielberichtPanel from '../components/SpielberichtPanel'
import MapsLink from '../components/MapsLink'
import CrossTable from '../components/staffeln/CrossTable'
import StandingsChart from '../components/staffeln/StandingsChart'
import ShowMoreFooter, { PREVIEW_ROWS } from '../components/staffeln/ShowMoreFooter'
import DayBlock from '../components/DayBlock'
import Spielmatrix from '../components/staffeln/Spielmatrix'
import { GoalTablesView, FairPlayView, DistributionView } from '../components/staffeln/TeamStatsViews'
import { PAGE_TITLE, SUBSECTION_TITLE } from '../lib/typography'

type Tab =
  | 'tabelle' | 'spielplan' | 'kreuztabelle' | 'verlauf'
  | 'spieler' | 'tore' | 'fairplay' | 'verteilung' | 'ranglisten'

// Zehn Reiter sind viel fuer eine Seite, auf Mobile besonders - deshalb
// scrollt die Leiste waagerecht statt umzubrechen, und der gewaehlte Reiter
// steht in der Adresse (design.md, Risks).
//
// Die drei Tor-Tabellen (Torverhaeltnis, Angriff, Verteidigung) liegen
// gemeinsam unter "Tore": es sind drei Sortierungen derselben Zahlen aus
// derselben Antwort, und drei eigene Reiter dafuer haetten die Leiste auf
// zwoelf getrieben, ohne einen Wechsel zu ersparen.
const TABS: { id: Tab; label: string; icon: typeof Trophy }[] = [
  { id: 'tabelle', label: 'Tabelle', icon: Trophy },
  { id: 'spielplan', label: 'Spielplan', icon: CalendarDays },
  { id: 'kreuztabelle', label: 'Kreuztabelle', icon: Grid3x3 },
  { id: 'verlauf', label: 'Verlauf', icon: TrendingUp },
  { id: 'spieler', label: 'Spieler', icon: UserRound },
  { id: 'tore', label: 'Tore', icon: Swords },
  { id: 'fairplay', label: 'Fair-Play', icon: Scale },
  { id: 'verteilung', label: 'Verteilung', icon: PieChart },
  { id: 'ranglisten', label: 'Ranglisten', icon: ListOrdered },
]

// Hinweis fuer einen Reiter, dessen Daten noch gar nicht abgerufen wurden.
const NOCH_NICHTS = 'Noch nichts beim Verband abgerufen.'

const TH = 'bg-brand-surface-card text-brand-text-muted text-xs uppercase px-4 py-3 text-left'
const TD = 'px-4 py-3 text-sm text-brand-text'
const TILE = `${CARD} overflow-hidden`

export default function StaffelnPage() {
  const [params, setParams] = useSearchParams()
  const [staffeln, setStaffeln] = useState<Staffel[]>([])
  const [table, setTable] = useState<TableRow[]>([])
  const [games, setGames] = useState<ScheduleGame[]>([])
  const [stats, setStats] = useState<PlayerStat[]>([])
  const [cross, setCross] = useState<CrossTableData | null>(null)
  const [progression, setProgression] = useState<ProgressionDay[]>([])
  const [teamStats, setTeamStats] = useState<TeamStats | null>(null)
  const [matrices, setMatrices] = useState<TeamMatrix[]>([])
  const [teamList, setTeamList] = useState<StaffelTeam[]>([])
  const [affiliation, setAffiliation] = useState<Affiliation>({ teamNames: [], playerIds: [] })
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [polling, setPolling] = useState(false)
  const [pollHinweis, setPollHinweis] = useState('')
  const [search, setSearch] = useState('')
  const { hasCapability } = useAuth()

  const selectedId = Number(params.get('staffel')) || 0
  const tab = (params.get('tab') as Tab) || 'tabelle'
  const selected = useMemo(
    () => staffeln.find((s) => s.id === selectedId) ?? staffeln[0],
    [staffeln, selectedId],
  )

  // Die Zuordnungsliste selbst muss nachladbar sein, nicht nur die Daten
  // dahinter: nach dem ersten Abruf wechselt eine Staffel von "noch nichts
  // abgerufen" (id 0) auf eine echte ID. Ohne das bliebe die Seite auf dem
  // alten Zustand stehen und der Abruf sähe wirkungslos aus.
  const reloadStaffeln = () =>
    fetchStaffeln()
      .then(setStaffeln)
      .catch(() => setError('Staffeln konnten nicht geladen werden.'))

  useEffect(() => {
    reloadStaffeln().finally(() => setLoading(false))
  }, [])

  // Alle Reiter werden gemeinsam geladen: sie zeigen dieselbe Staffel, und ein
  // Reiterwechsel soll nicht auf einen Abruf warten. Die Zugehoerigkeit kommt
  // als eigene Route dazu - die vier Statistik-Routen bleiben dadurch
  // nutzerunabhaengig (design.md Paragraph 10).
  const reload = () => {
    if (!selected || selected.id === 0) {
      setTable([]); setGames([]); setStats([])
      setCross(null); setProgression([]); setTeamStats(null)
      setAffiliation({ teamNames: [], playerIds: [] }); setMatrices([]); setTeamList([])
      return
    }
    const id = selected.id
    Promise.all([
      fetchTable(id), fetchSchedule(id), fetchRanglisten(id),
      fetchCrossTable(id), fetchProgression(id), fetchTeamStats(id),
      fetchAffiliation(id), fetchPlayerOverview(id),
    ])
      .then(([t, g, s, ct, pr, ts, aff, mx]) => {
        setTable(t); setGames(g); setStats(s)
        setCross(ct); setProgression(pr); setTeamStats(ts); setAffiliation(aff)
        setMatrices(mx.teams); setTeamList(mx.staffelTeams)
      })
      .catch(() => setError('Staffeldaten konnten nicht geladen werden.'))
  }

  // reload liest selected; neu laden soll nur ein Wechsel der Staffel-ID, nicht jede neue Objektidentität.
  // eslint-disable-next-line react-hooks/exhaustive-deps, react-hooks/set-state-in-effect -- Abruf beim Wechsel der Abhängigkeiten; setState läuft im Ladepfad, kein Ableitungs-Bug
  useEffect(reload, [selected?.id])
  useLiveUpdates((event) => {
    if (event !== 'bwhv-updated') return
    // Erst die Liste (eine Staffel kann gerade erst eine ID bekommen haben),
    // dann die Daten der gewählten. Wechselt dabei die ID, zieht der Effekt
    // oben ohnehin nach.
    void reloadStaffeln()
    reload()
  })

  // Der Abruf läuft serverseitig im Hintergrund weiter; die Seite lädt über
  // das SSE-Ereignis bwhv-updated nach, sobald etwas ankommt.
  const pollJetzt = async () => {
    if (!selected) return
    setPolling(true)
    setPollHinweis('')
    try {
      // Ohne Snapshot gibt es noch keine Staffel-ID; dann muss erst die
      // Auflösung gegen den Katalog laufen (SyncNow legt die Zeilen an).
      if (selected.id === 0) await syncStaffeln()
      else await api.post(`/staffeln/${selected.id}/poll`)
      setPollHinweis('Abruf gestartet — neue Daten erscheinen hier, sobald sie da sind.')
    } catch {
      setPollHinweis('Der Abruf konnte nicht gestartet werden.')
    } finally {
      setPolling(false)
    }
  }

  const setParam = (key: string, value: string) => {
    const next = new URLSearchParams(params)
    next.set(key, value)
    // Der Sprung zu einem Bericht gilt nur für den Spielplan; ein Reiterwechsel
    // soll ihn nicht bei der nächsten Rückkehr erneut aufklappen.
    if (key === 'tab') next.delete('bericht')
    setParams(next, { replace: true })
  }

  // Sprung aus der Spielmatrix zur Begegnung im Spielplan. Als echter
  // Verlaufseintrag (kein replace), damit "Zurück" in die Matrix führt. Die
  // Suche wird geleert — sie könnte die Zielbegegnung sonst ausblenden.
  const openGame = (bwhvGameId: number) => {
    const next = new URLSearchParams(params)
    next.set('tab', 'spielplan')
    next.set('bericht', String(bwhvGameId))
    setSearch('')
    setParams(next)
  }
  // Sprung auf die Spielerübersicht mit gesetztem Mannschaftsfilter (?team=).
  // Echter Verlaufseintrag, damit „Zurück" zur Tabelle/Grafik führt.
  const openTeam = (team: string) => {
    const next = new URLSearchParams(params)
    next.set('tab', 'spieler')
    next.set('team', team)
    next.delete('bericht')
    setParams(next)
  }
  const focusGameId = Number(params.get('bericht')) || null
  // Alle Mannschaften der Staffel: der Verlauf kennt nur Teams mit gespieltem
  // Spiel, Tabelle und Spielplan auch die übrigen. Ein Klick auf eine Mannschaft
  // darf nicht an einer fehlenden Auswahl-Option scheitern.
  const staffelTeams = useMemo(
    () => Array.from(new Set([
      ...table.map((r) => r.TeamName),
      ...games.flatMap((g) => [g.HomeTeam, g.GuestTeam]),
      ...progression.flatMap((d) => d.entries.map((e) => e.team)),
    ].filter(Boolean))).sort(),
    [table, games, progression],
  )

  if (loading) return <p className="text-sm text-brand-text-muted">Lade…</p>

  if (staffeln.length === 0) {
    return (
      <div>
        <div className={`${PAGE_HEADER} mb-4`}>
          <h1 className={PAGE_TITLE}>Staffeln</h1>
        </div>
          <div className="p-3 bg-brand-info/10 border border-brand-info/30 rounded-lg text-sm text-brand-text">
            Für diese Saison ist noch keiner Mannschaft eine Staffel zugeordnet. Der Vorstand
            pflegt sie unter Verwaltung → Kader, direkt an der Mannschaft.
          </div>
      </div>
    )
  }

  return (
    <div>
      {/* Kopfzeile samt Auswahl, Suche und Tabs bleibt stehen, nur der Inhalt scrollt. */}
      <div className={`${PAGE_HEADER_TABS} mb-4`}>
      <div className="flex flex-wrap items-center justify-between gap-2 mb-3">
        <h1 className={PAGE_TITLE}>Staffeln</h1>
        <div className="flex flex-wrap items-center gap-2">
          <select
            className={HEADER_FIELD}
            value={selected?.id ?? ''}
            onChange={(e) => setParam('staffel', e.target.value)}
            aria-label="Mannschaft wählen"
          >
            {staffeln.map((s) => (
              <option key={s.id} value={s.id}>
                {s.teamShort || s.teamName || s.code}
              </option>
            ))}
          </select>
          {(tab === 'tabelle' || tab === 'spielplan') && (
            <input
              type="search"
              className={`${HEADER_FIELD} w-40 sm:w-48`}
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder="Suchen…"
              aria-label="Suche in Tabelle und Spielplan"
            />
          )}
          {hasCapability('poll_bwhv') && (
            <button
              onClick={pollJetzt}
              disabled={polling || !selected}
              className={`${HEADER_CTRL} ${HEADER_NEUTRAL}`}
              title="Spielplan, Tabelle und offene Spielberichte dieser Staffel jetzt beim Verband abrufen"
            >
              <RefreshCw className={`w-4 h-4${polling ? ' animate-spin' : ''}`} />
              Jetzt abrufen
            </button>
          )}
        </div>
      </div>

      {selected && (
        <p className="text-sm text-brand-text-muted mb-3">
          {selected.name || selected.code}{' '}
          <span className="text-brand-text-subtle">({selected.code})</span>
        </p>
      )}

      {/* Der Unterstrich der Tab-Leiste ist die Trennlinie der Kopfzeile. */}
      <div className={TAB_BAR}>
        {TABS.map(({ id, label, icon: Icon }) => (
          <button
            key={id}
            onClick={() => setParam('tab', id)}
            aria-current={tab === id || undefined}
            className={`${TAB} ${tab === id ? TAB_ACTIVE : TAB_INACTIVE}`}
          >
            <Icon className="w-4 h-4" />
            {label}
          </button>
        ))}
      </div>
      </div>

      {pollHinweis && (
        <div className="p-3 bg-brand-info/10 border border-brand-info/30 rounded-lg text-sm text-brand-text mb-4">
          {pollHinweis}
        </div>
      )}

      {error && (
        <div className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger mb-4">
          {error}
        </div>
      )}

      {selected && !selected.polled ? (
        <Empty
          text={
            'Diese Staffel ist der Mannschaft zugeordnet, aber es wurde noch nichts beim ' +
            'Verband abgerufen. Der Abruf läuft an Spieltagen automatisch — oder der ' +
            'Vorstand stößt ihn oben mit „Jetzt abrufen" an.'
          }
        />
      ) : (
        <>
          {tab === 'tabelle' && <TableView rows={table.filter((r) => matchesSearch([r.TeamName], search))} searching={search.trim() !== ''} ownTeams={affiliation.teamNames} onTeamClick={openTeam} />}
          {tab === 'spielplan' && (
            <ScheduleView
              games={games.filter((g) => matchesSearch(gameSearchFields(g), search))}
              searching={search.trim() !== ''}
              ownTeams={affiliation.teamNames}
              halfDurationMinutes={staffelHalfDuration(matrices)}
              focusGameId={focusGameId}
              onTeamClick={openTeam}
            />
          )}
          {tab === 'kreuztabelle' && (
            cross ? <CrossTable data={cross} ownTeams={affiliation.teamNames} onTeamClick={openTeam} /> : <Empty text={NOCH_NICHTS} />
          )}
          {tab === 'verlauf' && (
            <StandingsChart days={progression} ownTeams={affiliation.teamNames} onTeamClick={openTeam} />
          )}
          {tab === 'spieler' && (
            <SpielerView
              staffelId={selected?.id ?? 0}
              teamNames={staffelTeams}
              teamList={teamList}
              ownTeams={affiliation.teamNames}
              matrices={matrices}
              ownPlayers={affiliation.playerIds}
              onOpenGame={openGame}
              auswahl={params.get('team') ?? EIGENE}
              onAuswahl={(t) => setParam('team', t)}
            />
          )}
          {tab === 'tore' && (
            teamStats ? <GoalTablesView data={teamStats} ownTeams={affiliation.teamNames} /> : <Empty text={NOCH_NICHTS} />
          )}
          {tab === 'fairplay' && (
            teamStats ? <FairPlayView data={teamStats} ownTeams={affiliation.teamNames} /> : <Empty text={NOCH_NICHTS} />
          )}
          {tab === 'verteilung' && (
            teamStats ? <DistributionView data={teamStats} ownTeams={affiliation.teamNames} /> : <Empty text={NOCH_NICHTS} />
          )}
          {tab === 'ranglisten' && <RanglistenView stats={stats} ownPlayers={affiliation.playerIds} />}
        </>
      )}
    </div>
  )
}

// Auswahlwerte der Spielerübersicht neben den Mannschaftsnamen.
const EIGENE = ''
const ALLE = '*'

/**
 * Der Reiter „Spieler": Spieler je Begegnung, Vorgabe die eigene Mannschaft,
 * umschaltbar auf jede andere der Staffel. Der Filter steht in der Adresse
 * (?team=), damit ein Klick auf eine Mannschaft in Tabelle oder Verlauf direkt
 * hierher springen kann.
 */
function SpielerView({ staffelId, teamNames, teamList, ownTeams, matrices, ownPlayers, onOpenGame, auswahl, onAuswahl }: {
  staffelId: number
  teamNames: string[]
  teamList: StaffelTeam[]
  ownTeams: string[]
  matrices: TeamMatrix[]
  ownPlayers: number[]
  onOpenGame: (bwhvGameId: number) => void
  auswahl: string
  onAuswahl: (team: string) => void
}) {
  // Das Ergebnis trägt die Auswahl, zu der es gehört: nach einem Wechsel zeigt
  // die Ansicht "lädt", bis die passende Antwort da ist, statt kurz die alte.
  // `fehlend` nennt die Mannschaften, deren Abruf scheiterte (bei "Alle" zeigt
  // die Ansicht die übrigen trotzdem).
  const [geladen, setGeladen] = useState<{ auswahl: string; data: TeamMatrix[] | null; fehlend: string[] }>(
    { auswahl: EIGENE, data: null, fehlend: [] },
  )
  // Tabelle, Spielplan und Verlauf schreiben dieselbe Mannschaft verschieden
  // ("HRR Meißenheim/Nonnenweier/Ottenheim" / "HRR M/N/O"). Die Liste der Staffel
  // führt sie einmal; ein Adress-Parameter in anderer Schreibweise wird auf den
  // Anzeigenamen zurückgeführt, sonst zeigte das Auswahlfeld stillschweigend "Eigene".
  const gewaehlt = useMemo(
    () => teamList.find((t) => t.name === auswahl || t.aliases.includes(auswahl))?.name ?? auswahl,
    [teamList, auswahl],
  )
  const basis = useMemo(
    () => (teamList.length > 0 ? teamList.map((t) => t.name).sort() : teamNames),
    [teamList, teamNames],
  )
  // Die per Adresse gewählte Mannschaft bleibt wählbar, auch wenn die Liste sie
  // (noch) nicht enthält; sonst zeigte das Auswahlfeld stillschweigend "Eigene".
  const teams = useMemo(
    () => (gewaehlt !== EIGENE && gewaehlt !== ALLE && !basis.includes(gewaehlt)
      ? [...basis, gewaehlt].sort()
      : basis),
    [basis, gewaehlt],
  )

  // `matrices` steht mit in den Abhängigkeiten: ein Live-Update lädt die
  // eigenen neu, und die gewählte Ansicht soll dabei nicht veralten.
  useEffect(() => {
    if (gewaehlt === EIGENE || staffelId === 0) return
    let alive = true
    const namen = gewaehlt === ALLE ? teams : [gewaehlt]
    Promise.allSettled(namen.map((t) => fetchPlayerGames(staffelId, t)))
      .then((ergebnisse) => {
        if (!alive) return
        const fehlend = namen.filter((_, i) => ergebnisse[i].status === 'rejected')
        const data = ergebnisse.flatMap((e) => (e.status === 'fulfilled' ? e.value : []))
        // Scheitern alle, gilt die Ansicht als fehlgeschlagen; sonst zeigt sie die übrigen.
        setGeladen({ auswahl: gewaehlt, data: fehlend.length === namen.length ? null : data, fehlend })
      })
    return () => { alive = false }
  }, [gewaehlt, staffelId, teams, matrices])

  const passt = geladen.auswahl === gewaehlt
  const fehler = gewaehlt !== EIGENE && passt && geladen.data === null
  const gezeigt = gewaehlt === EIGENE ? matrices : passt ? geladen.data : null
  const fehlend = gewaehlt !== EIGENE && passt ? geladen.fehlend : []

  return (
    <div className="space-y-6">
      {teams.length > 0 && (
        <div className="flex flex-wrap items-center justify-between gap-2">
          <h2 className={SUBSECTION_TITLE}>Spielerübersicht</h2>
          <select
            className={HEADER_FIELD}
            value={gewaehlt}
            onChange={(e) => onAuswahl(e.target.value)}
            aria-label="Mannschaft der Spielerübersicht"
          >
            <option value={EIGENE}>Eigene Mannschaft</option>
            <option value={ALLE}>Alle Mannschaften</option>
            {teams.map((t) => (
              <option key={t} value={t}>{t}{isOwnTeam(ownTeams, t) ? ' (eigene)' : ''}</option>
            ))}
          </select>
        </div>
      )}
      {!fehler && fehlend.length > 0 && (
        <div className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">
          Nicht geladen werden konnte: {fehlend.join(', ')}.
        </div>
      )}
      {fehler ? (
        <div className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">
          {gewaehlt === ALLE
            ? 'Die Spielerübersicht konnte nicht geladen werden.'
            : `Die Spielerübersicht für ${gewaehlt} konnte nicht geladen werden.`}
        </div>
      ) : gezeigt === null ? (
        <p className="text-sm text-brand-text-muted">Lade Spielerübersicht…</p>
      ) : gezeigt.length === 0 ? (
        <Empty
          text={
            'Für die Spielmatrix fehlt noch die Verbindung zur eigenen Mannschaft: sie wird ' +
            'aus der Verknüpfung zwischen Verbands-Begegnung und eigenem Spieltermin ' +
            'abgeleitet, nicht über Namen geraten. Sobald ein eigenes Spiel dieser Staffel ' +
            'importiert ist, erscheint sie hier.' +
            (teams.length > 0 ? ' Andere Mannschaften sind oben wählbar.' : '')
          }
        />
      ) : (
        gezeigt.map((m) => (
          <Spielmatrix key={m.team} matrix={m} ownPlayers={ownPlayers} onOpenGame={onOpenGame} />
        ))
      )}
    </div>
  )
}

function TableView({ rows, ownTeams, searching, onTeamClick }: { rows: TableRow[]; ownTeams: string[]; searching: boolean; onTeamClick: (team: string) => void }) {
  if (rows.length === 0) return <Empty text={searching ? 'Keine Mannschaft passt zur Suche.' : 'Noch kein Tabellenstand abgerufen.'} />
  return (
    <div className={`${TILE} ui-stand`}>
      <div className="overflow-x-auto">
        <table className="w-full ui-stand-table">
          <thead>
            <tr>
              <th className={TH}>#</th>
              <th className={TH}>Mannschaft</th>
              <th className={TH}>Sp</th>
              <th className={`${TH} hidden sm:table-cell`}>S</th>
              <th className={`${TH} hidden sm:table-cell`}>U</th>
              <th className={`${TH} hidden sm:table-cell`}>N</th>
              <th className={TH}>Tore</th>
              <th className={TH}>Punkte</th>
            </tr>
          </thead>
          <tbody>
            {rows.map((r) => {
              const own = isOwnTeam(ownTeams, r.TeamName)
              return (
              <tr
                key={`${r.Position}-${r.TeamName}`}
                aria-current={own || undefined}
                className={own
                  ? 'bg-brand-table-select font-semibold ui-stand-own'
                  : 'hover:bg-brand-table-select transition-colors'}
              >
                <td className={TD}>{r.Position}</td>
                <td className={`${TD} font-medium ui-stand-name`}>
                  <button
                    type="button"
                    onClick={() => onTeamClick(r.TeamName)}
                    className="text-left hover:underline"
                    title="Spielerübersicht dieser Mannschaft"
                  >
                    {r.TeamName}
                  </button>
                </td>
                <td className={TD}>{r.Games}</td>
                <td className={`${TD} hidden sm:table-cell`}>{r.Won}</td>
                <td className={`${TD} hidden sm:table-cell`}>{r.Drawn}</td>
                <td className={`${TD} hidden sm:table-cell`}>{r.Lost}</td>
                <td className={TD}>{goalRatio(r)}</td>
                <td className={`${TD} font-medium ui-stand-pts`}>{pointsLabel(r)}</td>
              </tr>
              )
            })}
          </tbody>
        </table>
      </div>
    </div>
  )
}

function ScheduleView({ games, ownTeams, searching, halfDurationMinutes, focusGameId, onTeamClick }: {
  games: ScheduleGame[]
  ownTeams: string[]
  searching: boolean
  halfDurationMinutes: number | null
  /** Begegnung, zu der gesprungen wurde (?bericht=) — aufklappen und zeigen. */
  focusGameId: number | null
  onTeamClick: (team: string) => void
}) {
  // Genau ein Bericht ist aufgeklappt: der Bericht ist lang (zwei Mannschafts-
  // listen plus Spielverlauf), mehrere gleichzeitig machten die Liste unbenutzbar.
  // Der Sprung aus der Spielmatrix wechselt den Reiter, die Ansicht wird also
  // frisch gemountet — der Startwert genügt, um den Bericht aufzuklappen.
  const [openReportId, setOpenReportId] = useState<number | null>(focusGameId)
  const focusVorhanden = games.some((g) => g.ID === focusGameId)

  // Erst scrollen, wenn die Begegnung gerendert ist: der Spielplan kommt
  // asynchron, beim Sprung kann die Liste noch leer sein.
  useEffect(() => {
    if (focusGameId === null || !focusVorhanden) return
    document.getElementById(`spiel-${focusGameId}`)?.scrollIntoView?.({ block: 'start' })
  }, [focusGameId, focusVorhanden])
  if (games.length === 0) return <Empty text={searching ? 'Keine Begegnung passt zur Suche.' : 'Noch kein Spielplan abgerufen.'} />
  return (
    <div className="space-y-2">
      {games.map((g) => {
        const own = isOwnTeam(ownTeams, g.HomeTeam) || isOwnTeam(ownTeams, g.GuestTeam)
        return (
        <div
          key={g.ID}
          id={`spiel-${g.ID}`}
          aria-current={own || undefined}
          className={`${CARD_FRAME} shadow border-brand-accent p-4 scroll-mt-4 ui-spiel ${
            own ? 'bg-brand-table-select font-semibold ui-spiel-own' : 'bg-brand-surface-card'
          }`}
        >
          <DayBlock date={g.Date} />
          <div className="flex items-start justify-between gap-3 ui-spiel-main">
            <div className="min-w-0">
              <div className="text-xs text-brand-text-muted mb-1">
                {formatDate(g.Date)} {g.Time && `· ${g.Time}`}
                {g.GameID !== null && (
                  <span className="ml-2 inline-flex items-center gap-1 text-brand-text">
                    <Home className="w-3 h-3" /> eigenes Spiel
                  </span>
                )}
              </div>
              <div className="text-sm text-brand-text font-medium truncate">
                <button type="button" onClick={() => onTeamClick(g.HomeTeam)} className="hover:underline" title="Spielerübersicht dieser Mannschaft">{g.HomeTeam}</button>
                {' '}<span className="text-brand-text-subtle">–</span>{' '}
                <button type="button" onClick={() => onTeamClick(g.GuestTeam)} className="hover:underline" title="Spielerübersicht dieser Mannschaft">{g.GuestTeam}</button>
              </div>
              {g.Venue ? (
                <div className="mt-1">
                  <MapsLink venue={g.Venue} className="text-xs" />
                </div>
              ) : g.HallNumber && (
                <div className="text-xs text-brand-text-subtle mt-1 inline-flex items-center gap-1">
                  <MapPin className="w-3 h-3" /> Halle {g.HallNumber}
                </div>
              )}
            </div>
            <div className="text-right shrink-0">
              {g.HomeGoals !== null && g.GuestGoals !== null ? (
                <>
                  <div className="text-lg font-bold text-brand-text">
                    {g.HomeGoals}:{g.GuestGoals}
                  </div>
                  {g.HomeGoalsHT !== null && (
                    <div className="text-xs text-brand-text-muted">
                      ({g.HomeGoalsHT}:{g.GuestGoalsHT})
                    </div>
                  )}
                </>
              ) : (
                <span className="text-sm text-brand-text-subtle">—</span>
              )}
              {g.HasReport && (
                <button
                  type="button"
                  onClick={() => setOpenReportId(openReportId === g.ID ? null : g.ID)}
                  aria-expanded={openReportId === g.ID}
                  className="text-xs text-brand-text-muted hover:text-brand-text transition-colors mt-1 inline-flex items-center gap-1"
                >
                  <FileText className="w-3 h-3" /> Bericht
                  {openReportId === g.ID
                    ? <ChevronUp className="w-3 h-3" />
                    : <ChevronDown className="w-3 h-3" />}
                </button>
              )}
            </div>
          </div>
          {g.HasReport && openReportId === g.ID && (
            <div className="mt-3 pt-3 border-t border-brand-border-subtle font-normal ui-spiel-rep">
              <SpielberichtPanel bwhvGameId={g.ID} halfDurationMinutes={halfDurationMinutes} />
            </div>
          )}
        </div>
        )
      })}
    </div>
  )
}

function RanglistenView({ stats, ownPlayers }: { stats: PlayerStat[]; ownPlayers: number[] }) {
  if (stats.length === 0) return <Empty text="Noch keine ausgewerteten Spielberichte." />

  const scorer = [...stats].filter((s) => s.goals > 0)
  // Nur Spieler mit mindestens einem Versuch: "nie geworfen" soll sich nicht
  // wie "immer verworfen" lesen. Sortiert wird nach getroffenen Siebenmetern,
  // nicht nach der Quote - ein einzelner verwandelter Wurf ergaebe sonst 100 %
  // und die Spitze der Liste.
  const sevenM = [...stats]
    .filter((s) => s.sevenMAttempts > 0)
    .sort((a, b) => b.sevenMGoals - a.sevenMGoals || a.sevenMMissed - b.sevenMMissed)
  const fair = [...stats]
    .filter((s) => s.fairPlayScore > 0)
    .sort((a, b) => b.fairPlayScore - a.fairPlayScore)

  return (
    <div className="space-y-6">
      <Ranking
        title="Torschützen" rows={scorer} ownPlayers={ownPlayers}
        tieKey={(s) => s.goals}
        render={(s) => `${s.goals} Tore in ${s.games} ${s.games === 1 ? 'Spiel' : 'Spielen'}`}
      />
      <Ranking
        title="Siebenmeter"
        hint="Nur Spieler mit mindestens einem Versuch."
        rows={sevenM}
        ownPlayers={ownPlayers}
        tieKey={(s) => `${s.sevenMGoals}|${s.sevenMMissed}`}
        render={(s) =>
          `${s.sevenMGoals}/${s.sevenMAttempts} · ${s.sevenMMissed} daneben · ` +
          `${sevenMeterRate(s)} % · ${s.games} ${s.games === 1 ? 'Spiel' : 'Spiele'}`
        }
      />
      <Ranking
        title="Meiste Strafen"
        rows={fair}
        ownPlayers={ownPlayers}
        tieKey={(s) => s.fairPlayScore}
        render={(s) =>
          [s.twoMin && `${s.twoMin}× 2 min`, s.warnings && `${s.warnings}× Verwarnung`, s.disq && `${s.disq}× Disq.`]
            .filter(Boolean)
            .join(' · ')
        }
      />
    </div>
  )
}

function Ranking({
  title, hint, rows, ownPlayers, render, tieKey,
}: {
  title: string
  hint?: string
  rows: PlayerStat[]
  ownPlayers: number[]
  /** Wert, über den Gleichstand entschieden wird (lib/ranking.ts). */
  tieKey: (s: PlayerStat) => string | number
  render: (s: PlayerStat) => string
}) {
  const [expanded, setExpanded] = useState(false)
  if (rows.length === 0) return null
  const ranks = sharedRanks(rows, tieKey)
  const shown = expanded ? rows : rows.slice(0, PREVIEW_ROWS)
  return (
    <div className={`${TILE} ui-rank`}>
      <div className="px-4 py-3 border-b border-brand-border-subtle">
        <h2 className={SUBSECTION_TITLE}>{title}</h2>
        {hint && <p className="text-xs text-brand-text-muted mt-1">{hint}</p>}
      </div>
      <ul>
        {shown.map((s, i) => {
          const own = isOwnPlayer(ownPlayers, s.playerId)
          return (
          <li
            key={s.playerId}
            aria-current={own || undefined}
            className={`flex items-center justify-between gap-3 px-4 py-2 ${
              own
                ? 'bg-brand-table-select font-semibold ui-rank-own'
                : 'hover:bg-brand-table-select transition-colors'
            }`}
          >
            <span className="flex items-center gap-3 min-w-0">
              <span className="text-xs text-brand-text-subtle w-5 shrink-0">{ranks[i]}</span>
              <span className="min-w-0">
                <span className="text-sm text-brand-text block truncate">{s.name}</span>
                <span className="text-xs text-brand-text-muted block truncate">{s.teamName}</span>
              </span>
            </span>
            <span className="text-sm text-brand-text shrink-0">{render(s)}</span>
          </li>
          )
        })}
      </ul>
      <ShowMoreFooter total={rows.length} expanded={expanded} onToggle={() => setExpanded(!expanded)} />
    </div>
  )
}

// Alle Mannschaften einer Staffel spielen in derselben Altersklasse — die
// gepflegte Halbzeitdauer der eigenen Mannschaft gilt deshalb für jede
// Begegnung der Staffel. Ohne eigene Mannschaft bleibt sie offen, der Ablauf
// leitet die Achse dann aus dem Verlauf ab.
function staffelHalfDuration(matrices: TeamMatrix[]): number | null {
  return matrices.find((m) => m.halfDurationMinutes !== null)?.halfDurationMinutes ?? null
}

function Empty({ text }: { text: string }) {
  return (
    <div className="p-3 bg-brand-info/10 border border-brand-info/30 rounded-lg text-sm text-brand-text">
      {text}
    </div>
  )
}

// SQLite liefert DATE-Felder als ISO-Timestamp; für die Anzeige zählt nur der
// Datumsanteil (docs/agent/06-gotchas.md).
function formatDate(date: string): string {
  const d = new Date(`${date.slice(0, 10)}T12:00:00`)
  return d.toLocaleDateString('de-DE', { weekday: 'short', day: '2-digit', month: '2-digit', year: '2-digit' })
}
