import { useCallback, useEffect, useMemo, useState } from 'react'
import { api } from '../../lib/api'
import { errorMessage } from '../../lib/errors'
import { useLiveUpdates } from '../../hooks/useLiveUpdates'
import { SUBSECTION_TITLE } from '../../lib/typography'
import { Button, Field, Select, Sheet, Textarea } from '../ui'
import PlayerContextBlock from './PlayerContextBlock'
import CompetencySheet from './CompetencySheet'
import {
  SCORES, averagesOf, formatAverage, overallOf,
  type PlayerAssessments,
} from '../../lib/playerDevelopment'

interface Props {
  roundId: number
  memberId: number
  onClose: () => void
}

/**
 * Bewertungsmatrix eines Spielers in einer Runde: Zeilen = Kompetenzen,
 * Spalten = Bewertende. Bearbeitbar ist nur die eigene Spalte, solange die
 * Runde offen ist und der Aufrufer schreiben darf.
 */
export default function AssessmentSheet({ roundId, memberId, onClose }: Props) {
  const [data, setData] = useState<PlayerAssessments | null>(null)
  const [scores, setScores] = useState<Record<string, number>>({})
  const [observation, setObservation] = useState('')
  const [nextGoal, setNextGoal] = useState('')
  const [dirty, setDirty] = useState(false)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')
  // Kompetenz im Verlauf: ersetzt die Matrix, bis es geschlossen wird (eigene Eingaben bleiben erhalten).
  const [trend, setTrend] = useState<number | null>(null)

  const load = useCallback((keepOwn: boolean) => {
    api.get<PlayerAssessments>(`/development-rounds/${roundId}/players/${memberId}`)
      .then(res => {
        setData(res.data)
        if (!keepOwn) {
          const own = res.data.raters.find(r => r.own)
          setScores(own?.scores ?? {})
          setObservation(own?.observation ?? '')
          setNextGoal(own?.next_goal ?? '')
        }
        setError('')
      })
      .catch(e => setError(errorMessage(e, 'Die Bewertung konnte nicht geladen werden.')))
  }, [roundId, memberId])

  useEffect(() => { load(false) }, [load])
  // Fremde Änderungen nachladen, ohne die eigene, ungespeicherte Spalte zu überschreiben.
  useLiveUpdates(event => { if (event === 'player-development') load(dirty) })

  const others = useMemo(() => (data?.raters ?? []).filter(r => !r.own), [data])
  const canRate = data?.can_rate ?? false
  const ownColumn = canRate || (data?.raters.some(r => r.own) ?? false)

  // Durchschnitte live aus den fremden Spalten plus der eigenen Eingabe.
  const averages = useMemo(() => {
    if (!data) return {}
    if (!canRate) return data.averages
    return averagesOf([...others.map(o => o.scores), scores])
  }, [data, canRate, others, scores])
  const overall = canRate ? overallOf(averages) : data?.overall ?? null

  function setScore(competencyId: number, value: string) {
    setDirty(true)
    setScores(prev => {
      const next = { ...prev }
      if (value === '') delete next[String(competencyId)]
      else next[String(competencyId)] = Number(value)
      return next
    })
  }

  async function save() {
    setSaving(true)
    setError('')
    try {
      await api.put(`/development-rounds/${roundId}/players/${memberId}/assessment`, {
        scores, observation, next_goal: nextGoal,
      })
      setDirty(false)
      load(false)
    } catch (e) {
      setError(errorMessage(e, 'Die Bewertung konnte nicht gespeichert werden.'))
    } finally {
      setSaving(false)
    }
  }

  const ownRater = data?.raters.find(r => r.own)
  const title = data ? `${data.member.name} · ${data.round.title}` : 'Bewertung'

  if (trend != null) {
    return <CompetencySheet memberId={memberId} competencyId={trend} onClose={() => setTrend(null)} />
  }

  return (
    <Sheet
      open
      title={title}
      onClose={onClose}
      maxWidthClass="max-w-3xl"
      footer={canRate ? (
        <>
          <Button variant="secondary" onClick={onClose} disabled={saving}>Schließen</Button>
          <Button onClick={save} disabled={saving || !dirty}>{saving ? 'Speichert…' : 'Bewertung speichern'}</Button>
        </>
      ) : undefined}
    >
      {error && (
        <div className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{error}</div>
      )}
      {data && (
        <>
          <p className="text-sm text-brand-text-muted">
            1 = Entwicklungsbedarf, 10 = sehr stark. Der Durchschnitt rechnet nur mit ausgefüllten Feldern.
            {!canRate && data.round.status === 'closed' && ' Die Runde ist abgeschlossen.'}
          </p>
          <PlayerContextBlock roundId={roundId} memberId={memberId} memberName={data.member.name} />

          {/* Desktop: Matrix */}
          <div className="hidden sm:block overflow-x-auto">
            <table className="w-full text-sm">
              <thead>
                <tr>
                  <th className="text-left px-2 py-2 text-xs uppercase text-brand-text-muted">Kompetenz</th>
                  {ownColumn && <th className="px-2 py-2 text-xs uppercase text-brand-text-muted">Ich</th>}
                  {others.map(o => (
                    <th key={o.user_id} className="px-2 py-2 text-xs uppercase text-brand-text-muted">{o.name}</th>
                  ))}
                  <th className="px-2 py-2 text-xs uppercase text-brand-text-muted">Ø</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-brand-border-subtle">
                {data.competencies.map(c => (
                  <tr key={c.id}>
                    <td className="px-2 py-2 text-brand-text" title={c.description || undefined}>
                      <button type="button" className="text-left hover:underline" aria-label={`${c.label} im Verlauf`} onClick={() => setTrend(c.id)}>
                        {c.label}
                      </button>
                    </td>
                    {ownColumn && (
                      <td className="px-2 py-2 text-center">
                        {canRate ? (
                          <Select
                            aria-label={`${c.label} – eigene Bewertung`}
                            className="w-20"
                            value={scores[String(c.id)] ?? ''}
                            onChange={e => setScore(c.id, e.target.value)}
                          >
                            <option value="">–</option>
                            {SCORES.map(n => <option key={n} value={n}>{n}</option>)}
                          </Select>
                        ) : (
                          <span className="tabular-nums">{ownRater?.scores[String(c.id)] ?? '–'}</span>
                        )}
                      </td>
                    )}
                    {others.map(o => (
                      <td key={o.user_id} className="px-2 py-2 text-center tabular-nums">{o.scores[String(c.id)] ?? '–'}</td>
                    ))}
                    <td className="px-2 py-2 text-center font-semibold tabular-nums">{formatAverage(averages[String(c.id)])}</td>
                  </tr>
                ))}
                <tr>
                  <td className="px-2 py-2 font-semibold text-brand-text" colSpan={1 + (ownColumn ? 1 : 0) + others.length}>Gesamt</td>
                  <td className="px-2 py-2 text-center font-semibold tabular-nums">{formatAverage(overall)}</td>
                </tr>
              </tbody>
            </table>
          </div>

          {/* Mobile: eine Zeile je Kompetenz */}
          <ul className="sm:hidden divide-y divide-brand-border-subtle">
            {data.competencies.map(c => (
              <li key={c.id} className="py-2">
                <div className="flex items-center justify-between gap-2">
                  <button type="button" className="font-medium text-brand-text text-left hover:underline" aria-label={`${c.label} im Verlauf (mobil)`} onClick={() => setTrend(c.id)}>
                    {c.label}
                  </button>
                  <span className="text-sm text-brand-text-muted tabular-nums">Ø {formatAverage(averages[String(c.id)])}</span>
                </div>
                {canRate && (
                  <Select
                    aria-label={`${c.label} – eigene Bewertung (mobil)`}
                    className="mt-1"
                    value={scores[String(c.id)] ?? ''}
                    onChange={e => setScore(c.id, e.target.value)}
                  >
                    <option value="">–</option>
                    {SCORES.map(n => <option key={n} value={n}>{n}</option>)}
                  </Select>
                )}
                {others.length > 0 && (
                  <p className="mt-1 text-xs text-brand-text-muted">
                    {others.map(o => `${o.name}: ${o.scores[String(c.id)] ?? '–'}`).join(' · ')}
                  </p>
                )}
              </li>
            ))}
            <li className="py-2 flex justify-between font-semibold">
              <span>Gesamt</span>
              <span className="tabular-nums">{formatAverage(overall)}</span>
            </li>
          </ul>

          {canRate ? (
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <Field id="dev-observation" label="Beobachtungen / Stärken / Schwächen">
                <Textarea id="dev-observation" rows={3} maxLength={2000} value={observation}
                  onChange={e => { setDirty(true); setObservation(e.target.value) }} />
              </Field>
              <Field id="dev-next-goal" label="Nächstes Trainingsziel">
                <Textarea id="dev-next-goal" rows={3} maxLength={2000} value={nextGoal}
                  onChange={e => { setDirty(true); setNextGoal(e.target.value) }} />
              </Field>
            </div>
          ) : null}

          {data.raters.some(r => (!r.own || !canRate) && (r.observation || r.next_goal)) && (
            <div>
              <h3 className={`${SUBSECTION_TITLE} mb-2`}>Beobachtungen</h3>
              <ul className="space-y-2">
                {data.raters.filter(r => (!r.own || !canRate) && (r.observation || r.next_goal)).map(r => (
                  <li key={r.user_id} className="text-sm">
                    <span className="font-medium text-brand-text">{r.name}</span>
                    {r.observation && <p className="text-brand-text whitespace-pre-line">{r.observation}</p>}
                    {r.next_goal && <p className="text-brand-text-muted">Ziel: {r.next_goal}</p>}
                  </li>
                ))}
              </ul>
            </div>
          )}
        </>
      )}
    </Sheet>
  )
}
