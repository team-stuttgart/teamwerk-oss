import { useNavigate } from 'react-router-dom'
import { Button, Sheet } from './ui'
import PlacementGraphic from './PlacementGraphic'
import OutcomeGraphic from './OutcomeGraphic'
import { OVERLINE } from '../lib/typography'
import { OUTCOME_LABEL, placeLabel, resultsTitle, type GameResultItem } from '../lib/gameResults'

function formatDay(date?: string): string {
  if (!date) return ''
  const d = new Date(date.slice(0, 10) + 'T12:00:00')
  return d.toLocaleDateString('de-DE', { weekday: 'short', day: '2-digit', month: '2-digit' })
}

/** Konfetti-Streifen hinter der Platzierung; reine Deko, bei reduzierter Bewegung aus. */
function Confetti() {
  return (
    <div className="ui-confetti" aria-hidden="true">
      {Array.from({ length: 16 }, (_, i) => <span key={i} style={{ ['--i' as string]: i }} />)}
    </div>
  )
}

function PlacementCard({ item, onOpen }: { item: GameResultItem; onOpen: (url: string) => void }) {
  const place = item.place ?? 3
  return (
    <section
      className="ui-placement relative overflow-hidden rounded-lg px-5 pt-5 pb-6 text-center bg-brand-ink text-brand-white"
      data-place={place}
      aria-label={`${placeLabel(place)}: ${item.team}`}
    >
      {place <= 3 && <Confetti />}
      <PlacementGraphic place={place} className="relative mx-auto w-28 h-28" />
      <p className="ui-placement-label relative mt-2 text-3xl font-extrabold uppercase tracking-wide">{placeLabel(place)}</p>
      <p className="ui-placement-team relative text-lg font-semibold">{item.team}</p>
      <p className="ui-placement-meta relative text-sm opacity-80">
        {item.staffel}
        {item.pointsPlus !== undefined && item.pointsMinus !== undefined && ` · ${item.pointsPlus}:${item.pointsMinus} Punkte`}
      </p>
      <Button variant="primary" className="relative mt-4" onClick={() => onOpen(item.url)}>Zur Tabelle</Button>
    </section>
  )
}

const OUTCOME_HEADLINE = { win: 'Sieg', draw: 'Unentschieden', loss: 'Kopf hoch' } as const

/**
 * Ergebnis als Anzeigetafel, gestaltet wie die Platzierung: Bild zum Ausgang,
 * Heim links, Gast rechts, Endstand groß; die eigene Mannschaft ist markiert.
 */
function ResultCard({ item, onOpen }: { item: GameResultItem; onOpen: (url: string) => void }) {
  const outcome = item.outcome ?? 'draw'
  const own = { name: item.team, goals: item.goalsFor, ht: item.htFor }
  const opp = { name: item.opponent ?? '', goals: item.goalsAgainst, ht: item.htAgainst }
  const [home, guest] = item.isHome ? [own, opp] : [opp, own]
  const score = `${item.goalsFor ?? '–'}:${item.goalsAgainst ?? '–'}`
  const half = home.ht !== undefined && guest.ht !== undefined ? `Halbzeit ${home.ht}:${guest.ht}` : ''
  const side = (s: typeof own) => (
    <span className={`ui-result-side min-w-0 break-words ${s === own ? 'ui-result-own font-bold' : 'opacity-80'}`}>{s.name}</span>
  )
  return (
    <button
      type="button"
      onClick={() => onOpen(item.url)}
      data-outcome={outcome}
      aria-label={`${OUTCOME_LABEL[outcome]} ${score}: ${item.team} gegen ${item.opponent ?? ''}`}
      className="ui-result-card relative block w-full overflow-hidden rounded-lg px-4 pt-4 pb-5 text-center bg-brand-ink text-brand-white"
    >
      <span className="relative flex items-center justify-center gap-3">
        <OutcomeGraphic outcome={outcome} className="w-16 h-16 shrink-0" />
        <span className="text-left">
          <span className="ui-result-headline block text-2xl font-extrabold uppercase tracking-wide">{OUTCOME_HEADLINE[outcome]}</span>
          <span className="ui-result-meta block text-sm opacity-80">{formatDay(item.date)} · {item.isHome ? 'Heimspiel' : 'Auswärtsspiel'}</span>
        </span>
      </span>
      <span className="relative mt-3 grid grid-cols-[1fr_auto_1fr] items-center gap-3 text-sm">
        <span className="text-right">{side(home)}</span>
        <span className="ui-result-board text-3xl font-extrabold tabular-nums whitespace-nowrap">
          {home.goals ?? '–'}<span className="opacity-60 px-1">:</span>{guest.goals ?? '–'}
        </span>
        <span className="text-left">{side(guest)}</span>
      </span>
      {half && <span className="ui-result-meta relative block mt-1 text-xs opacity-70 tabular-nums">{half}</span>}
    </button>
  )
}

function ResultGroup({ label, items, onOpen }: { label: string; items: GameResultItem[]; onOpen: (url: string) => void }) {
  if (items.length === 0) return null
  return (
    <div className="ui-results-group">
      <p className={`${OVERLINE} mb-2`}>{label}</p>
      <div className="space-y-3">
        {items.map(i => <ResultCard key={i.id} item={i} onOpen={onOpen} />)}
      </div>
    </div>
  )
}

/**
 * Ergebnis-Modal (Change ergebnis-meldung): Platzierungen mit Grafik zuerst,
 * dann Ergebnisse der eigenen und der übrigen Mannschaften. Schließen oder ein
 * Sprung zum Termin bestätigt alle angezeigten Meldungen.
 */
export default function GameResultsModal({ items, onClose }: { items: GameResultItem[]; onClose: () => void }) {
  const navigate = useNavigate()
  if (items.length === 0) return null
  const open = (url: string) => {
    onClose()
    navigate(url)
  }
  const placements = items.filter(i => i.kind === 'placement')
  const results = items.filter(i => i.kind === 'result')
  return (
    <Sheet
      open
      title={resultsTitle(items)}
      onClose={onClose}
      maxWidthClass="max-w-lg"
      footer={<Button onClick={onClose}>Weiter</Button>}
    >
      {placements.map(p => <PlacementCard key={p.id} item={p} onOpen={open} />)}
      <ResultGroup label="Meine Mannschaft" items={results.filter(r => r.scope === 'own')} onOpen={open} />
      <ResultGroup label="Weitere Mannschaften" items={results.filter(r => r.scope === 'club')} onOpen={open} />
    </Sheet>
  )
}
