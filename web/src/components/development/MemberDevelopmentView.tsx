import { useCallback, useEffect, useState } from 'react'
import { Plus } from 'lucide-react'
import { api } from '../../lib/api'
import { useLiveUpdates } from '../../hooks/useLiveUpdates'
import { errorMessage } from '../../lib/errors'
import { SECTION_TITLE, SUBSECTION_TITLE } from '../../lib/typography'
import { INPUT } from '../../lib/buttonStyles'
import { Button, Card, Field, Select, Stamp, Textarea } from '../ui'
import DevelopmentChart from './DevelopmentChart'
import NotesList from './NotesList'
import NoteSheet from './NoteSheet'
import {
  THROWING_HAND_LABEL, formatAverage, formatDay,
  type DevNote, type DevProfile, type MemberDevelopment, type ThrowingHand,
} from '../../lib/playerDevelopment'

function ErrorBox({ text }: { text: string }) {
  if (!text) return null
  return <div className="mb-4 p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{text}</div>
}

/** Entwicklungsprofil: lesend oder als Formular (mit `can_write`). */
function ProfileCard({ memberId, profile, positions, canWrite }: {
  memberId: number
  profile: DevProfile
  positions: string[]
  canWrite: boolean
}) {
  const [editing, setEditing] = useState(false)
  const [draft, setDraft] = useState<DevProfile>(profile)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')


  const slots = [0, 1, 2].map(i => draft.positions[i] ?? '')
  function setSlot(i: number, v: string) {
    const next = [...slots]
    next[i] = v
    setDraft({ ...draft, positions: next.filter(Boolean) })
  }

  async function save() {
    setSaving(true)
    setError('')
    try {
      await api.put(`/members/${memberId}/development-profile`, {
        positions: draft.positions, throwing_hand: draft.throwing_hand,
        strengths: draft.strengths, development_areas: draft.development_areas, current_goal: draft.current_goal,
      })
      setEditing(false)
    } catch (e) {
      setError(errorMessage(e, 'Das Profil konnte nicht gespeichert werden.'))
    } finally {
      setSaving(false)
    }
  }

  const text = (label: string, value: string) => (
    <div>
      <div className="text-sm text-brand-text-muted">{label}</div>
      <p className="text-brand-text whitespace-pre-line">{value || '–'}</p>
    </div>
  )

  return (
    <Card className="p-6">
      <div className="flex items-center justify-between gap-2 mb-3">
        <h2 className={SECTION_TITLE}>Entwicklungsprofil</h2>
        {canWrite && !editing && <Button variant="small" onClick={() => { setDraft(profile); setEditing(true) }}>Bearbeiten</Button>}
      </div>
      <ErrorBox text={error} />
      {!editing ? (
        <div className="space-y-3">
          <div className="flex flex-wrap gap-1.5">
            {profile.positions.length === 0 && <Stamp tone="muted">Position offen</Stamp>}
            {profile.positions.map((p, i) => <Stamp key={p} tone={i === 0 ? 'ink' : 'neutral'}>{p}</Stamp>)}
            <Stamp tone="neutral">Wurfhand: {THROWING_HAND_LABEL[profile.throwing_hand] ?? '–'}</Stamp>
          </div>
          {text('Stärken', profile.strengths)}
          {text('Entwicklungsfelder', profile.development_areas)}
          {text('Aktuelles Entwicklungsziel', profile.current_goal)}
          {profile.updated_by_name && profile.updated_at && (
            <p className="text-xs text-brand-text-muted">Zuletzt geändert von {profile.updated_by_name} am {formatDay(profile.updated_at)}</p>
          )}
        </div>
      ) : (
        <div className="space-y-3">
          <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
            {slots.map((v, i) => (
              <Field key={i} id={`dev-pos-${i}`} label={i === 0 ? 'Hauptposition' : `Position ${i + 1} (optional)`}>
                <Select id={`dev-pos-${i}`} value={v} onChange={e => setSlot(i, e.target.value)} disabled={i > 0 && !slots[i - 1]}>
                  <option value="">Bitte wählen</option>
                  {positions.filter(p => p === v || !slots.includes(p)).map(p => <option key={p} value={p}>{p}</option>)}
                </Select>
              </Field>
            ))}
          </div>
          <Field id="dev-hand" label="Wurfhand">
            <Select id="dev-hand" value={draft.throwing_hand} onChange={e => setDraft({ ...draft, throwing_hand: e.target.value as ThrowingHand })}>
              {(Object.keys(THROWING_HAND_LABEL) as ThrowingHand[]).map(k => <option key={k} value={k}>{THROWING_HAND_LABEL[k]}</option>)}
            </Select>
          </Field>
          <Field id="dev-strengths" label="Stärken">
            <Textarea id="dev-strengths" rows={3} maxLength={2000} value={draft.strengths} onChange={e => setDraft({ ...draft, strengths: e.target.value })} />
          </Field>
          <Field id="dev-areas" label="Entwicklungsfelder">
            <Textarea id="dev-areas" rows={3} maxLength={2000} value={draft.development_areas} onChange={e => setDraft({ ...draft, development_areas: e.target.value })} />
          </Field>
          <Field id="dev-goal" label="Aktuelles Entwicklungsziel">
            <Textarea id="dev-goal" rows={2} maxLength={2000} value={draft.current_goal} onChange={e => setDraft({ ...draft, current_goal: e.target.value })} />
          </Field>
          <div className="flex justify-end gap-2">
            <Button variant="secondary" onClick={() => setEditing(false)} disabled={saving}>Abbrechen</Button>
            <Button onClick={save} disabled={saving}>{saving ? 'Speichert…' : 'Profil speichern'}</Button>
          </div>
        </div>
      )}
    </Card>
  )
}


/**
 * Entwicklung eines Spielers: Verlauf, Kompetenzprofil, Entwicklungsprofil,
 * Notizen und dokumentierte Beobachtungen. Reiter „Entwicklung“ der
 * Spielerakte (Change spielerentwicklung-integration). `data` kommt vom
 * Aufrufer, der damit auch den Zugriff prüft; der Filter auf einen
 * Bewertenden lädt über `onRater` neu.
 */
export default function MemberDevelopmentView({ data, rater, onRater }: {
  data: MemberDevelopment
  rater: string
  onRater: (r: string) => void
}) {
  const [notes, setNotes] = useState<DevNote[]>([])
  const [adding, setAdding] = useState(false)
  const memberId = data.member.id
  const loadNotes = useCallback(() => {
    api.get<{ items: DevNote[] }>(`/members/${memberId}/development-notes`)
      .then(res => setNotes(res.data.items ?? []))
      .catch(() => setNotes([]))
  }, [memberId])
  useEffect(() => { loadNotes() }, [loadNotes])
  useLiveUpdates(event => { if (event === 'player-development') loadNotes() })

  return (
    <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
      <Card className="p-6 lg:col-span-2">
        <div className="flex flex-wrap items-center justify-between gap-2 mb-3">
          <h2 className={SECTION_TITLE}>Durchschnitt im Verlauf</h2>
          {data.raters.length > 1 && (
            <select aria-label="Bewertungen anzeigen" className={`${INPUT} w-auto`} value={rater} onChange={e => onRater(e.target.value)}>
              <option value="">Alle Bewertenden</option>
              {data.raters.map(r => <option key={r.user_id} value={r.user_id}>{r.name}</option>)}
            </select>
          )}
        </div>
        <DevelopmentChart series={data.series} />
        {data.raters.length > 0 && (
          <div className="mt-4 flex flex-wrap gap-2">
            {data.raters.map(r => (
              <span key={r.user_id} className="text-sm text-brand-text-muted">
                <span className="font-medium text-brand-text">{r.name}</span> · {r.count} Bewertung{r.count === 1 ? '' : 'en'} · Ø {formatAverage(r.average)}
              </span>
            ))}
          </div>
        )}
      </Card>

      <Card className="p-6">
        <h2 className={`${SECTION_TITLE} mb-1`}>Kompetenzprofil</h2>
        {data.latest_profile ? (
          <>
            <p className="text-sm text-brand-text-muted mb-3">
              Letzte abgeschlossene Runde: {data.latest_profile.title} ({formatDay(data.latest_profile.held_on)})
            </p>
            <ul className="space-y-2">
              {data.latest_profile.items.map(it => (
                <li key={it.competency_id}>
                  <div className="flex justify-between text-sm">
                    <span className="text-brand-text">{it.label}</span>
                    <span className="tabular-nums text-brand-text-muted">{formatAverage(it.average)} / 10</span>
                  </div>
                  <div className="h-2 bg-brand-border-subtle rounded-full overflow-hidden" role="presentation">
                    <div className="h-full bg-brand-accent" style={{ width: `${((it.average ?? 0) / 10) * 100}%` }} />
                  </div>
                </li>
              ))}
            </ul>
          </>
        ) : (
          <p className="text-sm text-brand-text-muted">Noch keine abgeschlossene Runde mit Bewertung.</p>
        )}
      </Card>

      <ProfileCard memberId={data.member.id} profile={data.profile} positions={data.positions} canWrite={data.can_write} />

      <Card className="p-6 lg:col-span-2">
        <div className="flex items-center justify-between gap-2 mb-3">
          <h2 className={SECTION_TITLE}>Notizen</h2>
          {data.can_write && (
            <Button variant="small" onClick={() => setAdding(true)}><Plus className="w-4 h-4" /> Notiz</Button>
          )}
        </div>
        <NotesList notes={notes} memberId={memberId} memberName={data.member.name} />
        <NoteSheet
          target={adding ? { memberId, memberName: data.member.name } : null}
          onClose={() => setAdding(false)}
          onSaved={loadNotes}
        />
      </Card>

      <Card className="p-6 lg:col-span-2">
        <h2 className={`${SECTION_TITLE} mb-3`}>Dokumentierte Beobachtungen</h2>
        {data.observations.length === 0 && <p className="text-sm text-brand-text-muted">Noch keine Beobachtungen.</p>}
        <ul className="divide-y divide-brand-border-subtle">
          {data.observations.map((o, i) => (
            <li key={`${o.round_id}-${i}`} className="py-3">
              <h3 className={SUBSECTION_TITLE}>{formatDay(o.held_on)} · {o.title} · {o.rater_name}</h3>
              {o.observation && <p className="text-brand-text whitespace-pre-line">{o.observation}</p>}
              {o.next_goal && <p className="text-sm text-brand-text-muted">Ziel: {o.next_goal}</p>}
            </li>
          ))}
        </ul>
      </Card>
    </div>
  )
}
