import { useCallback, useEffect, useState } from 'react'
import { ChevronDown, ChevronUp, Plus, X } from 'lucide-react'
import { api } from '../lib/api'
import { errorMessage } from '../lib/errors'
import { useLiveUpdates } from '../hooks/useLiveUpdates'
import { Button, Field, Select, Stamp } from './ui'
import { SUBSECTION_TITLE } from '../lib/typography'
import { THROWING_HAND_LABEL, usePositionCatalog, type SportProfile, type ThrowingHand } from '../lib/sportProfile'

/**
 * Sportprofil eines Mitglieds: geordnete Positionen (erste = Hauptposition,
 * ohne Höchstzahl) und Wurfhand. Die einzige Auswahl dafür — in Mitglieder-
 * Stammdaten, Spielerakte und Entwicklungsansicht (Change
 * spielerentwicklung-integriert). Lädt und speichert selbst über
 * /api/members/{id}/sport-profile; ob bearbeitet werden darf, sagt der Server
 * (`can_edit`).
 */
export default function SportProfileEditor({ memberId, title = 'Positionen und Wurfhand' }: { memberId: number; title?: string | null }) {
  const catalog = usePositionCatalog()
  const [profile, setProfile] = useState<SportProfile | null>(null)
  const [draft, setDraft] = useState<{ positions: string[]; throwing_hand: ThrowingHand } | null>(null)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')

  const load = useCallback(() => {
    api.get<SportProfile>(`/members/${memberId}/sport-profile`)
      .then(r => setProfile(r.data))
      .catch(() => setProfile(null))
  }, [memberId])
  useEffect(() => { load() }, [load])
  useLiveUpdates(event => { if (event === 'members' || event === 'player-development') load() })

  if (!profile) return null
  const known = new Set(catalog.map(p => p.name))

  async function save() {
    if (!draft) return
    setSaving(true)
    setError('')
    try {
      const r = await api.put<SportProfile>(`/members/${memberId}/sport-profile`, draft)
      setProfile(r.data)
      setDraft(null)
    } catch (e) {
      setError(errorMessage(e, 'Das Sportprofil konnte nicht gespeichert werden.'))
    } finally {
      setSaving(false)
    }
  }

  const heading = title ? <h3 className={`${SUBSECTION_TITLE} mb-2`}>{title}</h3> : null

  if (!draft) {
    return (
      <div>
        {heading}
        <div className="flex flex-wrap items-center gap-1.5">
          {profile.positions.length === 0 && <Stamp tone="muted">Position offen</Stamp>}
          {profile.positions.map((p, i) => (
            <Stamp key={p} tone={i === 0 ? 'ink' : 'neutral'} title={i === 0 ? 'Hauptposition' : undefined}>{p}</Stamp>
          ))}
          <Stamp tone="neutral">Wurfhand: {THROWING_HAND_LABEL[profile.throwing_hand] ?? '–'}</Stamp>
          {profile.can_edit && (
            <Button variant="small" onClick={() => setDraft({ positions: profile.positions.filter(p => known.size === 0 || known.has(p)), throwing_hand: profile.throwing_hand })}>
              Bearbeiten
            </Button>
          )}
        </div>
        {profile.can_edit && profile.positions.some(p => known.size > 0 && !known.has(p)) && (
          <p className="text-xs text-brand-text-muted mt-1">
            Nicht im Katalog: {profile.positions.filter(p => !known.has(p)).join(', ')} – entfällt beim nächsten Speichern.
          </p>
        )}
      </div>
    )
  }

  const move = (i: number, d: -1 | 1) => {
    const next = [...draft.positions]
    ;[next[i], next[i + d]] = [next[i + d], next[i]]
    setDraft({ ...draft, positions: next })
  }
  const remove = (p: string) => setDraft({ ...draft, positions: draft.positions.filter(x => x !== p) })
  const add = (p: string) => setDraft({ ...draft, positions: [...draft.positions, p] })
  const available = catalog.filter(p => !draft.positions.includes(p.name))

  return (
    <div>
      {heading}
      {error && <div className="mb-3 p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{error}</div>}
      <ol aria-label="Gewählte Positionen" className="space-y-1 mb-3">
        {draft.positions.length === 0 && <li className="text-sm text-brand-text-muted">Noch keine Position gewählt.</li>}
        {draft.positions.map((p, i) => (
          <li key={p} className="flex items-center gap-2 text-sm">
            <span className="w-5 text-right text-brand-text-muted">{i + 1}.</span>
            <span className="flex-1">{p}{i === 0 && <span className="ml-2 text-xs text-brand-text-muted">Hauptposition</span>}</span>
            <button type="button" aria-label={`${p} nach oben`} disabled={i === 0} onClick={() => move(i, -1)} className="p-1 text-brand-text-muted hover:text-brand-text disabled:opacity-30">
              <ChevronUp className="w-4 h-4" />
            </button>
            <button type="button" aria-label={`${p} nach unten`} disabled={i === draft.positions.length - 1} onClick={() => move(i, 1)} className="p-1 text-brand-text-muted hover:text-brand-text disabled:opacity-30">
              <ChevronDown className="w-4 h-4" />
            </button>
            <button type="button" aria-label={`${p} entfernen`} onClick={() => remove(p)} className="p-1 text-brand-text-muted hover:text-brand-danger">
              <X className="w-4 h-4" />
            </button>
          </li>
        ))}
      </ol>
      {available.length > 0 && (
        <div className="flex flex-wrap gap-1.5 mb-3" role="group" aria-label="Position hinzufügen">
          {available.map(p => (
            <Button key={p.name} variant="small" onClick={() => add(p.name)}>
              <span className="inline-flex items-center gap-1"><Plus className="w-3.5 h-3.5" />{p.name}</span>
            </Button>
          ))}
        </div>
      )}
      <Field id={`hand-${memberId}`} label="Wurfhand">
        <Select id={`hand-${memberId}`} value={draft.throwing_hand} onChange={e => setDraft({ ...draft, throwing_hand: e.target.value as ThrowingHand })}>
          <option value="">Keine Angabe</option>
          {Object.entries(THROWING_HAND_LABEL).map(([v, l]) => <option key={v} value={v}>{l}</option>)}
        </Select>
      </Field>
      <div className="flex gap-2 mt-3">
        <Button onClick={save} disabled={saving}>{saving ? 'Speichert…' : 'Speichern'}</Button>
        <Button variant="secondary" onClick={() => { setDraft(null); setError('') }} disabled={saving}>Abbrechen</Button>
      </div>
    </div>
  )
}
