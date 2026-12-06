import { useEffect, useState } from 'react'
import { api } from '../../lib/api'
import { errorMessage } from '../../lib/errors'
import { SUBSECTION_TITLE } from '../../lib/typography'
import { Sheet, Stamp } from '../ui'
import TrendChart from './TrendChart'
import NotesList from './NotesList'
import { LineSwatch } from './RaterLegend'
import {
  alignedAverage, changeSinceFirst, competencyLines, deviationOf, formatAverage, formatDay, formatDelta, raterStyles,
  type DevNote, type MemberDevelopment,
} from '../../lib/playerDevelopment'

const EMPTY = new Set<number>()

/**
 * Detail einer Kompetenz im Verlauf: großes Diagramm, Tabelle Bewertende ×
 * Runde (nicht bewertet = „–“) und die Notizen, die dieser Kompetenz
 * zugeordnet sind. Aus der Spielerakte mit den schon geladenen Daten, aus der
 * Bewertungsmatrix ohne: dann lädt das Detail Verlauf und Notizen selbst (wer
 * den Verlauf nicht lesen darf, sieht einen Hinweis).
 */
export default function CompetencySheet({ memberId, competencyId, onClose, data: given, notes: givenNotes, hidden = EMPTY, showAverage = true }: {
  memberId: number
  competencyId: number
  onClose: () => void
  data?: MemberDevelopment
  notes?: DevNote[]
  hidden?: Set<number>
  showAverage?: boolean
}) {
  const [loaded, setLoaded] = useState<MemberDevelopment | null>(null)
  const [loadedNotes, setLoadedNotes] = useState<DevNote[]>([])
  const [error, setError] = useState('')

  useEffect(() => {
    if (given) return
    api.get<MemberDevelopment>(`/members/${memberId}/development`)
      .then(res => setLoaded(res.data))
      .catch(e => {
        const status = (e as { response?: { status?: number } })?.response?.status
        setError(status === 404 || status === 403
          ? 'Den Verlauf dieses Spielers kannst du nicht einsehen.'
          : errorMessage(e, 'Der Verlauf ist nicht verfügbar.'))
      })
    api.get<{ items: DevNote[] }>(`/members/${memberId}/development-notes`)
      .then(res => setLoadedNotes(res.data.items ?? []))
      .catch(() => setLoadedNotes([]))
  }, [given, memberId])

  const data = given ?? loaded
  const notes = (givenNotes ?? loadedNotes).filter(n => n.competency_id === competencyId)
  const series = data?.competency_series?.find(c => c.competency_id === competencyId)
  const rounds = data?.rounds ?? []
  const raters = data?.raters ?? []
  const styles = raterStyles(raters)
  const byRound = new Map((series?.points ?? []).map(p => [p.round_id, p]))
  const rated = raters.filter(r => series?.points.some(p => p.scores[String(r.user_id)] != null))
  const change = series ? changeSinceFirst(series.points) : null
  const deviation = series ? deviationOf(series.points) : null

  return (
    <Sheet open title={series?.label ?? 'Kompetenz im Verlauf'} onClose={onClose} maxWidthClass="max-w-3xl">
      {error && (
        <div className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{error}</div>
      )}
      {data && !series && <p className="text-sm text-brand-text-muted">Für diese Kompetenz gibt es noch keine Bewertung.</p>}
      {data && series && (
        <>
          <div className="flex flex-wrap items-center gap-2 text-sm text-brand-text-muted">
            <span>{data.member.name}</span>
            {change != null && <span className="tabular-nums">{formatDelta(change)} seit der ersten Runde</span>}
            {series.archived && <Stamp tone="neutral">archiviert</Stamp>}
            {deviation != null && <Stamp tone="warn">Abweichung {deviation} Pkt.</Stamp>}
          </div>
          <TrendChart
            label={`Verlauf ${series.label}`}
            rounds={rounds}
            average={alignedAverage(rounds, series.points)}
            lines={competencyLines(rounds, series, raters, hidden)}
            showAverage={showAverage}
          />
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead>
                <tr>
                  <th className="text-left px-2 py-2 text-xs uppercase text-brand-text-muted">Bewertet von</th>
                  {rounds.map(r => (
                    <th key={r.round_id} className="px-2 py-2 text-xs uppercase text-brand-text-muted whitespace-nowrap">
                      {r.title}
                      <span className="block normal-case font-normal">{formatDay(r.held_on)}{r.status === 'open' ? ' · vorläufig' : ''}</span>
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody className="divide-y divide-brand-border-subtle">
                {rated.map(r => (
                  <tr key={r.user_id} data-testid="trend-row">
                    <td className="px-2 py-2 text-brand-text">
                      <span className="inline-flex items-center gap-2"><LineSwatch style={styles.get(r.user_id)!} />{r.name}</span>
                    </td>
                    {rounds.map(rd => (
                      <td key={rd.round_id} className="px-2 py-2 text-center tabular-nums">
                        {byRound.get(rd.round_id)?.scores[String(r.user_id)] ?? '–'}
                      </td>
                    ))}
                  </tr>
                ))}
                <tr>
                  <td className="px-2 py-2 font-semibold text-brand-text">Ø</td>
                  {rounds.map(rd => (
                    <td key={rd.round_id} className="px-2 py-2 text-center font-semibold tabular-nums">
                      {formatAverage(byRound.get(rd.round_id)?.average)}
                    </td>
                  ))}
                </tr>
              </tbody>
            </table>
          </div>
          <div>
            <h3 className={`${SUBSECTION_TITLE} mb-1`}>Notizen zu dieser Kompetenz</h3>
            <NotesList notes={notes} memberId={memberId} memberName={data.member.name} empty="Keine Notizen zu dieser Kompetenz." />
          </div>
        </>
      )}
    </Sheet>
  )
}
