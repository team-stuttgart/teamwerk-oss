import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { AlertTriangle, Trash2, X } from 'lucide-react'
import { api } from '../lib/api'
import { errorMessage } from '../lib/errors'
import { useEscapeKey } from '../lib/useEscapeKey'
import { useLiveUpdates } from '../hooks/useLiveUpdates'
import { MODAL } from '../lib/buttonStyles'
import { MODAL_TITLE, SUBSECTION_TITLE } from '../lib/typography'
import { Button, Field, Input, Select } from './ui'
import ChildProtectionStatus from './ChildProtectionStatus'
import {
  KINDS, KIND_LABEL, formatDay, issuedTooEarly,
  type ChildProtectionKind, type MemberChildProtection,
} from '../lib/childProtection'

interface Props {
  memberId: number
  canWrite: boolean
  onClose: () => void
}

function todayISO(): string {
  const d = new Date()
  const p = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`
}

/** Verlauf und Erfassung der Kinderschutz-Nachweise einer Person. */
export default function ChildProtectionModal({ memberId, canWrite, onClose }: Props) {
  const [data, setData] = useState<MemberChildProtection | null>(null)
  const [loadError, setLoadError] = useState('')
  const [kind, setKind] = useState<ChildProtectionKind>('ehrenkodex')
  const [doneOn, setDoneOn] = useState(todayISO())
  const [issuedOn, setIssuedOn] = useState('')
  const [noEntry, setNoEntry] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  useEscapeKey(onClose)

  const load = useCallback(() => api.get<MemberChildProtection>(`/members/${memberId}/child-protection`)
    .then(res => { setData(res.data); setLoadError('') })
    .catch(e => setLoadError(errorMessage(e, 'Die Nachweise konnten nicht geladen werden.'))), [memberId])

  useEffect(() => { load() }, [load])
  useLiveUpdates(event => { if (event === 'child-protection') load() })

  const isFZ = kind === 'fuehrungszeugnis'

  async function submit(e: FormEvent) {
    e.preventDefault()
    if (busy) return
    setBusy(true)
    setError('')
    try {
      await api.post(`/members/${memberId}/child-protection`, isFZ
        ? { kind, done_on: doneOn, issued_on: issuedOn, no_relevant_entry: noEntry }
        : { kind, done_on: doneOn })
      setIssuedOn('')
      setNoEntry(false)
      await load()
    } catch (err) {
      setError(errorMessage(err, 'Der Nachweis konnte nicht gespeichert werden.'))
    } finally {
      setBusy(false)
    }
  }

  async function remove(id: number) {
    setError('')
    try {
      await api.delete(`/child-protection/records/${id}`)
      await load()
    } catch (err) {
      setError(errorMessage(err, 'Der Eintrag konnte nicht gelöscht werden.'))
    }
  }

  const title = data ? `Kinderschutz: ${data.name}` : 'Kinderschutz'

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-brand-ink/40 p-4">
      <div role="dialog" aria-modal="true" aria-label={title} className={`${MODAL} w-full max-w-lg max-h-full overflow-y-auto`}>
        <div className="flex items-center justify-between px-6 py-4 border-b border-brand-border-subtle">
          <h2 className={MODAL_TITLE}>{title}</h2>
          <button onClick={onClose} aria-label="Schließen" className="text-brand-text-muted hover:text-brand-text transition-colors">
            <X className="w-5 h-5" />
          </button>
        </div>
        <div className="px-6 py-5 space-y-5">
          {loadError && (
            <div className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{loadError}</div>
          )}
          {data && (
            <>
              <ul className="space-y-1.5">
                {KINDS.map(k => (
                  <li key={k} className="flex items-center justify-between gap-3">
                    <span className="text-sm text-brand-text">{KIND_LABEL[k]}</span>
                    <ChildProtectionStatus item={data.items.find(i => i.kind === k) ?? { kind: k, status: 'missing' }} />
                  </li>
                ))}
              </ul>

              <div>
                <h3 className={`${SUBSECTION_TITLE} mb-2`}>Verlauf</h3>
                {(data.records ?? []).length === 0 ? (
                  <p className="text-sm text-brand-text-muted">Noch keine Nachweise erfasst.</p>
                ) : (
                  <ul className="divide-y divide-brand-border-subtle">
                    {(data.records ?? []).map(r => (
                      <li key={r.id} className="py-2 flex items-start justify-between gap-3">
                        <div className="text-sm text-brand-text">
                          <div>
                            {KIND_LABEL[r.kind]} · {r.kind === 'fuehrungszeugnis' ? 'eingesehen' : 'vom'} {formatDay(r.done_on)}
                          </div>
                          {r.kind === 'fuehrungszeugnis' && r.issued_on && (
                            <div className="text-xs text-brand-text-muted">
                              ausgestellt {formatDay(r.issued_on)}, kein einschlägiger Eintrag
                            </div>
                          )}
                          {r.recorded_by_name && (
                            <div className="text-xs text-brand-text-muted">erfasst von {r.recorded_by_name}</div>
                          )}
                        </div>
                        {canWrite && (
                          <Button variant="smallDanger" onClick={() => remove(r.id)} aria-label={`${KIND_LABEL[r.kind]} vom ${formatDay(r.done_on)} löschen`}>
                            <Trash2 className="w-4 h-4" />
                          </Button>
                        )}
                      </li>
                    ))}
                  </ul>
                )}
              </div>

              {canWrite && (
                <form onSubmit={submit} className="space-y-3 border-t border-brand-border-subtle pt-4">
                  <h3 className={SUBSECTION_TITLE}>Nachweis erfassen</h3>
                  <Field id="cp-kind" label="Art">
                    <Select id="cp-kind" value={kind} onChange={e => setKind(e.target.value as ChildProtectionKind)}>
                      {KINDS.map(k => <option key={k} value={k}>{KIND_LABEL[k]}</option>)}
                    </Select>
                  </Field>
                  <Field id="cp-done" label={isFZ ? 'Eingesehen am' : 'Datum'}>
                    <Input id="cp-done" type="date" required max={todayISO()} value={doneOn} onChange={e => setDoneOn(e.target.value)} />
                  </Field>
                  {isFZ && (
                    <>
                      <Field id="cp-issued" label="Ausgestellt am">
                        <Input id="cp-issued" type="date" required max={doneOn} value={issuedOn} onChange={e => setIssuedOn(e.target.value)} />
                      </Field>
                      {issuedTooEarly(issuedOn, doneOn) && (
                        <div className="p-3 bg-brand-info/10 border border-brand-info/30 rounded-lg text-sm text-brand-text flex gap-2">
                          <AlertTriangle className="w-4 h-4 shrink-0 mt-0.5" aria-hidden="true" />
                          <span>Das Zeugnis war bei der Einsichtnahme älter als drei Monate.</span>
                        </div>
                      )}
                      <label className="flex items-start gap-2 text-sm text-brand-text">
                        <input type="checkbox" checked={noEntry} onChange={e => setNoEntry(e.target.checked)} className="mt-0.5" />
                        <span>Kein einschlägiger Eintrag (§ 72a SGB VIII). Eine Kopie wird nicht gespeichert.</span>
                      </label>
                    </>
                  )}
                  {error && (
                    <div className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{error}</div>
                  )}
                  <div className="flex justify-end gap-2">
                    <Button variant="secondary" onClick={onClose}>Schließen</Button>
                    <Button type="submit" disabled={busy || (isFZ && (!issuedOn || !noEntry))}>Speichern</Button>
                  </div>
                </form>
              )}
              {!canWrite && error && (
                <div className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{error}</div>
              )}
            </>
          )}
        </div>
      </div>
    </div>
  )
}
