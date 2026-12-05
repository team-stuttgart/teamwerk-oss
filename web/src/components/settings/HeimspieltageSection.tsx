import { useEffect, useState, FormEvent } from 'react'
import { createPortal } from 'react-dom'
import { Trash2, X, Star, Check } from 'lucide-react'
import { api } from '../../lib/api'
import { useLiveUpdates } from '../../hooks/useLiveUpdates'
import MobileCard from '../MobileCard'
import { useEscapeKey } from '../../lib/useEscapeKey'
import { errorStatus } from '../../lib/errors'
import { BTN_DANGER, BTN_PRIMARY, BTN_SECONDARY, BTN_SMALL, BTN_SMALL_DANGER, CARD, INPUT, LABEL, MODAL, TABLE_FRAME } from '../../lib/buttonStyles'
import { DataTable, EmptyRow, Th, TBODY, Td, Tr } from '../ui'
import { MODAL_TITLE, SUBSECTION_TITLE } from '../../lib/typography'

// Heimspieltage: Bewirtung und Ausrichter. Bereich Dienste
// (dienste_verwaltung: write). (Change menue-einstellungen-system)

/** Akzeptiert deutsches Komma und Punkt als Dezimaltrennzeichen. */
function parseDecimalInput(raw: string): number {
  return parseFloat(raw.trim().replace(',', '.'))
}

/** Kachel „Bewirtung": die beiden vereinsweiten Bewirtungswerte (unverändert gegenüber dem alten Tab). */
function BewirtungKachel() {
  const [verhaeltnis, setVerhaeltnis] = useState('')
  const [maxPerTeam, setMaxPerTeam] = useState('')
  const [loaded, setLoaded] = useState(false)
  const [saving, setSaving] = useState(false)
  const [saved, setSaved] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const load = () => {
    api.get('/settings/bewirtung').then(r => {
      setVerhaeltnis(String(r.data?.verhaeltnis ?? ''))
      setMaxPerTeam(String(r.data?.max_per_team ?? ''))
      setLoaded(true)
    })
  }
  useEffect(() => { if (!loaded) load() }, [loaded])
  // "settings-changed" ist dasselbe SSE-Event wie beim Wartungsmodus-Toggle —
  // hier noch nicht generisch abonniert, also direkt in diesem Tab anschließen.
  useLiveUpdates(event => { if (event === 'settings-changed') load() })

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setError(null)
    setSaved(false)
    const value = parseDecimalInput(verhaeltnis)
    if (isNaN(value) || value <= 0) {
      setError('Kuchen je Spiel: bitte eine Zahl größer 0 angeben (Komma oder Punkt als Dezimaltrennzeichen).')
      return
    }
    const max = parseInt(maxPerTeam.trim(), 10)
    if (isNaN(max) || max <= 0) {
      setError('Max. Kuchen pro Mannschaft: bitte eine ganze Zahl größer 0 angeben.')
      return
    }
    setSaving(true)
    try {
      await api.put('/settings/bewirtung', { verhaeltnis: value, max_per_team: max })
      setSaved(true)
      setTimeout(() => setSaved(false), 2000)
    } catch (e) {
      setError(
        errorStatus(e) === 403
          ? 'Keine Berechtigung, die Bewirtungs-Einstellungen zu ändern.'
          : 'Speichern fehlgeschlagen – bitte Eingabe prüfen.',
      )
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className={`${CARD} px-5 py-5 max-w-lg`}>
      <h2 className={`${SUBSECTION_TITLE} mb-4`}>Bewirtung</h2>
      <form onSubmit={handleSubmit} className="space-y-4">
        <div>
          <label htmlFor="bewirtung-verhaeltnis" className={LABEL}>Kuchen je Spiel</label>
          <input
            id="bewirtung-verhaeltnis"
            type="text"
            inputMode="decimal"
            value={verhaeltnis}
            onChange={e => setVerhaeltnis(e.target.value)}
            className={`${INPUT} w-32`}
          />
          <p className="text-sm text-brand-text-muted mt-1">
            Anzahl benötigter Kuchen = aufgerundet(Anzahl Heimspiele × Verhältnis), gedeckelt auf die Anzahl der Heimspiele.
          </p>
        </div>
        <div>
          <label htmlFor="bewirtung-max-per-team" className={LABEL}>Max. Kuchen pro Mannschaft</label>
          <input
            id="bewirtung-max-per-team"
            type="number"
            min={1}
            step={1}
            value={maxPerTeam}
            onChange={e => setMaxPerTeam(e.target.value)}
            className={`${INPUT} w-32`}
          />
          <p className="text-sm text-brand-text-muted mt-1">
            Obergrenze je Mannschaft und Spieltag. Reicht die Zahl der Mannschaften bei dieser Grenze nicht
            für den Bedarf, entstehen die übrigen Dienste ohne feste Mannschaft — statt eine Mannschaft
            über die Grenze hinaus einzuteilen.
          </p>
        </div>
        {error && (
          <div className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{error}</div>
        )}
        <button type="submit" disabled={saving} className={BTN_PRIMARY}>
          {saving ? 'Speichern…' : saved ? <span className="inline-flex items-center gap-1">Gespeichert <Check className="w-4 h-4" /></span> : 'Speichern'}
        </button>
      </form>
    </div>
  )
}

// ─── Kachel „Ausrichter" ────────────────────────────────────────────────────

type Ausrichter = { id: number; name: string; aktiv: boolean; is_default: boolean; sort_order: number }
type AusrichterGameDay = { date: string; season_id: number; season_name: string }
type AusrichterTemplateItem = { id: number; template_id: number; template_name: string; duty_type_name: string }
type AusrichterUsageReport = { game_days: AusrichterGameDay[]; template_items: AusrichterTemplateItem[] }

// Default-Wechsel (is_default) und Deaktivieren (aktiv) teilen sich denselben
// Fehlerpfad: der Default-Eintrag ist server-seitig weder abwählbar noch
// deaktivierbar (HTTP 409 „default_required") — der Weg führt immer über
// "einen anderen Eintrag zum Default machen".
const DEFAULT_REQUIRED_MESSAGE = 'Erst einen anderen Eintrag zum Default machen.'

function AusrichterKachel() {
  const [ausrichter, setAusrichter] = useState<Ausrichter[]>([])
  const [loaded, setLoaded] = useState(false)
  const [neu, setNeu] = useState('')
  const [editId, setEditId] = useState<number | null>(null)
  const [editName, setEditName] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [deleteTarget, setDeleteTarget] = useState<Ausrichter | null>(null)
  const [usage, setUsage] = useState<AusrichterUsageReport | null>(null)
  const [usageLoading, setUsageLoading] = useState(false)
  const [deleting, setDeleting] = useState(false)

  const load = () => {
    api.get('/ausrichter?include_inactive=1').then(r => {
      setAusrichter(r.data.items ?? [])
      setLoaded(true)
    })
  }
  useEffect(() => { if (!loaded) load() }, [loaded])
  useLiveUpdates(event => { if (event === 'settings-changed') load() })

  const add = async () => {
    setError(null)
    const name = neu.trim()
    if (!name) return
    try {
      await api.post('/ausrichter', { name })
      setNeu('')
      load()
    } catch (e) {
      setError(errorStatus(e) === 409 ? 'Ein Ausrichter mit diesem Namen existiert bereits.' : 'Anlegen fehlgeschlagen.')
    }
  }

  const rename = async (id: number) => {
    const name = editName.trim()
    if (!name) return
    setError(null)
    try {
      await api.put(`/ausrichter/${id}`, { name })
      setEditId(null)
      load()
    } catch (e) {
      setError(errorStatus(e) === 409 ? 'Ein Ausrichter mit diesem Namen existiert bereits.' : 'Umbenennen fehlgeschlagen.')
    }
  }

  // Klick auf den Stern eines noch-nicht-Default-Eintrags macht ihn zum Default;
  // Klick auf den Stern des aktuellen Defaults versucht, ihn abzuwählen — das
  // lehnt der Server mit 409 ab (siehe DEFAULT_REQUIRED_MESSAGE).
  const toggleDefault = async (a: Ausrichter) => {
    setError(null)
    try {
      await api.put(`/ausrichter/${a.id}`, { is_default: !a.is_default })
      load()
    } catch (e) {
      setError(errorStatus(e) === 409 ? DEFAULT_REQUIRED_MESSAGE : 'Aktion fehlgeschlagen.')
    }
  }

  const toggleAktiv = async (a: Ausrichter) => {
    setError(null)
    try {
      await api.put(`/ausrichter/${a.id}`, { aktiv: !a.aktiv })
      load()
    } catch (e) {
      setError(errorStatus(e) === 409 ? DEFAULT_REQUIRED_MESSAGE : 'Aktion fehlgeschlagen.')
    }
  }

  // Vor dem eigentlichen Löschen die Verwendungsübersicht holen — das Löschen
  // eines Ausrichters ist die einzige Stelle im Feature, an der mehr als der
  // Listeneintrag verschwindet (gebundene Vorlagen-Zeilen werden mitgelöscht).
  const openDeleteConfirm = async (a: Ausrichter) => {
    setError(null)
    setDeleteTarget(a)
    setUsage(null)
    setUsageLoading(true)
    try {
      const r = await api.get(`/ausrichter/${a.id}/usage`)
      setUsage(r.data)
    } catch {
      setUsage({ game_days: [], template_items: [] })
    } finally {
      setUsageLoading(false)
    }
  }

  const closeDeleteConfirm = () => {
    setDeleteTarget(null)
    setUsage(null)
  }

  const confirmDelete = async () => {
    if (!deleteTarget) return
    setDeleting(true)
    setError(null)
    try {
      await api.delete(`/ausrichter/${deleteTarget.id}`)
      closeDeleteConfirm()
      load()
    } catch (e) {
      setError(errorStatus(e) === 409 ? 'Der Default-Ausrichter kann nicht gelöscht werden.' : 'Löschen fehlgeschlagen.')
      closeDeleteConfirm()
    } finally {
      setDeleting(false)
    }
  }

  useEscapeKey(deleteTarget ? closeDeleteConfirm : null)

  return (
    <div className={`${CARD} px-5 py-5`}>
      <h2 className={`${SUBSECTION_TITLE} mb-4`}>Ausrichter</h2>
      {error && (
        <div className="mb-3 p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{error}</div>
      )}
      <p className="text-sm text-brand-text-muted mb-3">
        Vorlagen-Zeilen können an einen Ausrichter gebunden werden und erzeugen dann nur an
        Spieltagen dieses Ausrichters Dienste. Genau ein Eintrag ist der Default — er gilt für
        alle Spieltage ohne explizit gesetzten Ausrichter.
      </p>

      <div className="flex flex-wrap gap-2 items-end mb-4">
        <input
          type="text"
          placeholder="Name des Ausrichters"
          value={neu}
          onChange={e => setNeu(e.target.value)}
          onKeyDown={e => { if (e.key === 'Enter') add() }}
          className={`${INPUT} w-auto flex-1 min-w-64`}
        />
        <button type="button" onClick={add} className={BTN_SMALL}>Hinzufügen</button>
      </div>

      {/* Mobile: Cards */}
      <div className="sm:hidden space-y-0">
        {ausrichter.length === 0 ? (
          <p className="text-sm text-brand-text-muted py-4">Noch keine Ausrichter angelegt.</p>
        ) : (
          ausrichter.map(a => (
            editId === a.id ? (
              <div key={a.id} className={`${CARD} p-4 mb-3 space-y-3`}>
                <input
                  type="text"
                  value={editName}
                  onChange={e => setEditName(e.target.value)}
                  onKeyDown={e => { if (e.key === 'Enter') rename(a.id) }}
                  className={INPUT}
                  autoFocus
                />
                <div className="flex gap-2 justify-end">
                  <button type="button" onClick={() => setEditId(null)} className="text-xs text-brand-text-muted hover:text-brand-text">Abbrechen</button>
                  <button type="button" onClick={() => rename(a.id)} className={BTN_SMALL}>Speichern</button>
                </div>
              </div>
            ) : (
              <MobileCard
                key={a.id}
                title={a.name}
                subtitle={a.aktiv ? 'Aktiv' : 'Deaktiviert'}
                badge={a.is_default ? { label: 'Default', variant: 'yellow' } : undefined}
                actions={[
                  { label: 'Umbenennen', onClick: () => { setEditId(a.id); setEditName(a.name) } },
                  a.is_default
                    ? { label: 'Default abwählen', onClick: () => toggleDefault(a) }
                    : { label: 'Als Default festlegen', onClick: () => toggleDefault(a) },
                  a.aktiv
                    ? { label: 'Deaktivieren', onClick: () => toggleAktiv(a), variant: 'danger' as const }
                    : { label: 'Aktivieren', onClick: () => toggleAktiv(a) },
                  ...(!a.is_default ? [{ label: 'Löschen', onClick: () => openDeleteConfirm(a), variant: 'danger' as const }] : []),
                ]}
              />
            )
          ))
        )}
      </div>

      {/* Desktop: Table */}
      <div className={`hidden sm:block ${TABLE_FRAME}`}>
        <DataTable card={false}>
          <thead>
            <tr>
              <Th>Name</Th>
              <Th>Status</Th>
              <Th align="right">Aktionen</Th>
            </tr>
          </thead>
          <tbody className={TBODY}>
            {ausrichter.length === 0 && (
              <EmptyRow cols={3}>Noch keine Ausrichter angelegt.</EmptyRow>
            )}
            {ausrichter.map(a => (
              <Tr key={a.id}>
                <Td>
                  {editId === a.id ? (
                    <input
                      type="text"
                      value={editName}
                      onChange={e => setEditName(e.target.value)}
                      onKeyDown={e => { if (e.key === 'Enter') rename(a.id) }}
                      className={`${INPUT} w-auto`}
                      autoFocus
                    />
                  ) : (
                    <span className="inline-flex items-center gap-2">
                      <button
                        type="button"
                        onClick={() => toggleDefault(a)}
                        aria-label={a.is_default ? 'Ist Default-Ausrichter, klicken zum Abwählen' : 'Als Default festlegen'}
                        className={a.is_default ? 'text-brand-accent' : 'text-brand-text-subtle hover:text-brand-accent transition-colors'}
                      >
                        <Star className="w-4 h-4" fill={a.is_default ? 'currentColor' : 'none'} />
                      </button>
                      <span className={a.aktiv ? '' : 'text-brand-text-muted line-through'}>{a.name}</span>
                    </span>
                  )}
                </Td>
                <Td muted>{a.aktiv ? 'Aktiv' : 'Deaktiviert'}</Td>
                <Td align="right" nowrap>
                  {editId === a.id ? (
                    <>
                      <button type="button" onClick={() => rename(a.id)} className={`${BTN_SMALL} mr-2`}>Speichern</button>
                      <button type="button" onClick={() => setEditId(null)} className="text-xs text-brand-text-muted hover:text-brand-text">Abbrechen</button>
                    </>
                  ) : (
                    <>
                      <button type="button" onClick={() => { setEditId(a.id); setEditName(a.name) }} className={`${BTN_SMALL} mr-2`}>Umbenennen</button>
                      <button type="button" onClick={() => toggleAktiv(a)} className={`${a.aktiv ? BTN_SMALL_DANGER : BTN_SMALL} mr-2`}>{a.aktiv ? 'Deaktivieren' : 'Aktivieren'}</button>
                      <button
                        type="button"
                        onClick={() => openDeleteConfirm(a)}
                        disabled={a.is_default}
                        aria-label={`${a.name} löschen`}
                        title={a.is_default ? 'Der Default-Ausrichter kann nicht gelöscht werden.' : undefined}
                        className={a.is_default ? 'text-brand-text-subtle cursor-not-allowed' : 'text-brand-text-muted hover:text-brand-danger transition-colors'}
                      >
                        <Trash2 className="w-4 h-4" />
                      </button>
                    </>
                  )}
                </Td>
              </Tr>
            ))}
          </tbody>
        </DataTable>
      </div>

      {/* Löschen-Bestätigung mit Vorab-Bilanz (Spieltage + gebundene Vorlagen-Zeilen) */}
      {deleteTarget && createPortal(
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-brand-ink/40">
          <div className={`${MODAL} w-full max-w-md mx-4 flex flex-col max-h-[90vh]`}>
            <div className="flex items-center justify-between px-6 pt-6 pb-4 shrink-0 border-b border-brand-border-subtle">
              <h2 className={MODAL_TITLE}>Ausrichter löschen?</h2>
              <button onClick={closeDeleteConfirm} aria-label="Schließen" className="text-brand-text-muted hover:text-brand-text transition-colors">
                <X className="w-5 h-5" />
              </button>
            </div>
            <div className="overflow-y-auto px-6 py-4 space-y-4 flex-1">
              <p className="text-sm text-brand-text">
                <strong className="font-semibold">{deleteTarget.name}</strong> wird gelöscht.
              </p>
              {usageLoading ? (
                <p className="text-sm text-brand-text-muted">Lade Verwendungsübersicht…</p>
              ) : (
                <>
                  {/* Defensiv gegen ein unerwartetes Response-Shape (z.B. Netzwerkfehler-Fallback) —
                      ?? [] statt eines Crashs beim Rendern der Bilanz. */}
                  {(() => {
                    const gameDays = usage?.game_days ?? []
                    const templateItems = usage?.template_items ?? []
                    return (
                      <>
                        <div className="p-3 bg-brand-info/10 border border-brand-info/30 rounded-lg text-sm text-brand-text">
                          {gameDays.length > 0 ? (
                            <>
                              <p className="font-medium mb-1">
                                {gameDays.length} Spieltag{gameDays.length !== 1 ? 'e' : ''} fallen auf den Default-Ausrichter zurück:
                              </p>
                              <ul className="list-disc list-inside">
                                {gameDays.map(gd => (
                                  <li key={`${gd.date}-${gd.season_id}`}>{gd.date.slice(0, 10)} ({gd.season_name})</li>
                                ))}
                              </ul>
                            </>
                          ) : (
                            <p>Keine Spieltage sind explizit an diesen Ausrichter gebunden.</p>
                          )}
                        </div>
                        <div className="p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">
                          {templateItems.length > 0 ? (
                            <>
                              <p className="font-medium mb-1">
                                {templateItems.length} Vorlagen-Zeile{templateItems.length !== 1 ? 'n' : ''} werden mitgelöscht:
                              </p>
                              <ul className="list-disc list-inside">
                                {templateItems.map(ti => (
                                  <li key={ti.id}>{ti.template_name} – {ti.duty_type_name}</li>
                                ))}
                              </ul>
                            </>
                          ) : (
                            <p>Keine Vorlagen-Zeilen sind an diesen Ausrichter gebunden.</p>
                          )}
                        </div>
                      </>
                    )
                  })()}
                </>
              )}
            </div>
            <div className="flex gap-2 px-6 py-4 border-t border-brand-border-subtle shrink-0">
              <button
                type="button"
                onClick={confirmDelete}
                disabled={deleting || usageLoading}
                className={`${BTN_DANGER} flex-1`}
              >
                {deleting ? 'Löschen…' : 'Endgültig löschen'}
              </button>
              <button
                type="button"
                onClick={closeDeleteConfirm}
                className={BTN_SECONDARY}
              >
                Abbrechen
              </button>
            </div>
          </div>
        </div>,
        document.body,
      )}
    </div>
  )
}

// ─── Heimspieltage Tab (Wrapper) ────────────────────────────────────────────

export default function HeimspieltageSection() {
  return (
    <div className="space-y-6">
      <p className="p-3 bg-brand-info/10 border border-brand-info/30 rounded-lg text-sm text-brand-text">
        Diese Einstellungen steuern die automatische Dienst-Generierung bei <strong className="font-semibold">Heimspielen</strong>:
        wie viele Bewirtungs-/Kuchendienste ein Spieltag braucht, wie sie auf die Mannschaften verteilt werden,
        und welcher Ausrichter für vorlagen-gebundene Dienste an einem Spieltag gilt.
      </p>
      <BewirtungKachel />
      <AusrichterKachel />
    </div>
  )
}
