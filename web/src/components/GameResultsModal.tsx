import { useNavigate } from 'react-router-dom'
import { Button, ListRow, Sheet, Stamp } from './ui'
import PlacementGraphic from './PlacementGraphic'
import { OVERLINE } from '../lib/typography'
import { OUTCOME_LABEL, PLACE_LABEL, resultsTitle, type GameResultItem } from '../lib/gameResults'

const STAMP_TONE = { win: 'ok', draw: 'neutral', loss: 'danger' } as const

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
      aria-label={`${PLACE_LABEL[place]}: ${item.team}`}
    >
      <Confetti />
      <PlacementGraphic place={place} className="relative mx-auto w-28 h-28" />
      <p className="ui-placement-label relative mt-2 text-3xl font-extrabold uppercase tracking-wide">{PLACE_LABEL[place]}</p>
      <p className="ui-placement-team relative text-lg font-semibold">{item.team}</p>
      <p className="ui-placement-meta relative text-sm opacity-80">
        {item.staffel}
        {item.pointsPlus !== undefined && item.pointsMinus !== undefined && ` · ${item.pointsPlus}:${item.pointsMinus} Punkte`}
      </p>
      <Button variant="primary" className="relative mt-4" onClick={() => onOpen(item.url)}>Zur Tabelle</Button>
    </section>
  )
}

function ResultRow({ item, onOpen }: { item: GameResultItem; onOpen: (url: string) => void }) {
  const score = `${item.goalsFor ?? '–'}:${item.goalsAgainst ?? '–'}`
  const outcome = item.outcome ?? 'draw'
  const where = item.isHome ? 'Heim' : 'Auswärts'
  const half = item.htFor !== undefined && item.htAgainst !== undefined ? `HZ ${item.htFor}:${item.htAgainst}` : ''
  // Gegner als Titel: er unterscheidet die Zeilen; die eigene Mannschaft steht
  // darunter (auf dem Handy schnitt „Mannschaft – Gegner" sonst den Gegner ab).
  return (
    <ListRow
      title={`gegen ${item.opponent ?? ''}`}
      subtitle={`${item.team} · ${where} · ${formatDay(item.date)}`}
      trailing={
        <span className="flex flex-col items-end gap-0.5">
          <Stamp tone={STAMP_TONE[outcome]} className="ui-result-score text-sm tabular-nums">
            <span className="sr-only">{OUTCOME_LABEL[outcome]} </span>{score}
          </Stamp>
          {half && <span className="text-xs text-brand-text-muted tabular-nums">{half}</span>}
        </span>
      }
      onClick={() => onOpen(item.url)}
    />
  )
}

function ResultGroup({ label, items, onOpen }: { label: string; items: GameResultItem[]; onOpen: (url: string) => void }) {
  if (items.length === 0) return null
  return (
    <div className="ui-results-group">
      <p className={`${OVERLINE} mb-2`}>{label}</p>
      <div className="border border-brand-border-subtle rounded-lg overflow-hidden">
        {items.map(i => <ResultRow key={i.id} item={i} onOpen={onOpen} />)}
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
