import { useCallback, useEffect, useMemo, useState } from 'react'
import { Archive, Check, Info, Lock, Plus, Settings2, Users, X } from 'lucide-react'
import { api } from '../lib/api'
import { errorMessage } from '../lib/errors'
import { useLiveUpdates } from '../hooks/useLiveUpdates'
import { BTN_DANGER, BTN_PRIMARY, BTN_SECONDARY, BTN_SMALL, CARD, HEADER_CTRL, HEADER_PRIMARY, INPUT, LABEL, MODAL, PAGE_HEADER } from '../lib/buttonStyles'
import { MODAL_TITLE, PAGE_TITLE, SUBSECTION_TITLE } from '../lib/typography'

// Verwaltung → Vereinsfunktionen (vereinsfunktionen-rechte). Die Regeln, wer
// was ändern darf (E6), prüft der Server; die Oberfläche blendet nur aus, was
// er ablehnen würde: für Nicht-Admins sensible Blöcke, Eigenschaften und die
// eigenen Funktionen.

type Level = '' | 'read' | 'write'

interface BlockInfo {
  block: string
  label: string
  has_read: boolean
  team_capable: boolean
  sensitive_from: '' | 'read' | 'write'
  description: string
  read_items: string[] | null
  write_items: string[] | null
  team_text: string
}

interface ClubFunction {
  id: number
  key: string
  label: string
  description: string
  scope: 'verein' | 'mannschaft'
  extern_allowed: boolean
  leadership_group: boolean
  chat_visible_default: boolean
  is_player: boolean
  child_protection_required: boolean
  is_system: boolean
  sort_order: number
  archived: boolean
  permissions: Record<string, Level>
  member_count: number
  own: boolean
}

interface ListResponse {
  functions: ClubFunction[]
  blocks: BlockInfo[]
  is_admin: boolean
}

interface Change { block: string; level: string; scope: string }
interface Affected { user_id: number; name: string; gained: Change[]; lost: Change[] }

const LEVEL_SHORT: Record<Exclude<Level, ''>, string> = { read: 'L', write: 'S' }
const LEVEL_LONG: Record<Exclude<Level, ''>, string> = { read: 'lesen', write: 'lesen + schreiben' }

function rank(l: Level): number {
  return l === 'write' ? 2 : l === 'read' ? 1 : 0
}

// sensitive: die Stufe l am Block setzt oder entzieht nur der Admin.
function sensitive(b: BlockInfo, l: Level): boolean {
  return b.sensitive_from !== '' && rank(l) >= rank(b.sensitive_from)
}

function notApplicable(fn: ClubFunction, b: BlockInfo): boolean {
  return fn.scope === 'mannschaft' && !b.team_capable
}

function samePermissions(a: Record<string, Level>, b: Record<string, Level>): boolean {
  const keys = new Set([...Object.keys(a), ...Object.keys(b)])
  for (const k of keys) if ((a[k] ?? '') !== (b[k] ?? '')) return false
  return true
}

function cleanPermissions(p: Record<string, Level>): Record<string, string> {
  return Object.fromEntries(Object.entries(p).filter(([, l]) => l !== ''))
}

export default function ClubFunctionsPage() {
  const [data, setData] = useState<ListResponse | null>(null)
  const [error, setError] = useState('')
  const [drafts, setDrafts] = useState<Record<number, Record<string, Level>>>({})
  const [showArchived, setShowArchived] = useState(false)
  const [preview, setPreview] = useState<{ fn: ClubFunction; affected: Affected[] } | null>(null)
  const [editing, setEditing] = useState<ClubFunction | 'new' | null>(null)
  const [explained, setExplained] = useState<BlockInfo | null>(null)
  const [busy, setBusy] = useState(false)

  const load = useCallback(() => {
    api.get<ListResponse>('/club-functions')
      .then(r => { setData(r.data); setError('') })
      .catch(e => setError(errorMessage(e)))
  }, [])

  useEffect(() => { load() }, [load])
  useLiveUpdates(event => { if (event === 'club-functions') load() })

  const isAdmin = data?.is_admin ?? false
  const blocks = useMemo(() => data?.blocks ?? [], [data])
  const functions = useMemo(
    () => (data?.functions ?? []).filter(f => showArchived || !f.archived),
    [data, showArchived],
  )

  const rowLocked = (fn: ClubFunction) => !isAdmin && fn.own
  const levelsOf = (fn: ClubFunction) => drafts[fn.id] ?? fn.permissions

  // canSet: darf der Aufrufer am Block von der gespeicherten Stufe auf l wechseln?
  const canSet = (fn: ClubFunction, b: BlockInfo, l: Level) => {
    if (rowLocked(fn) || notApplicable(fn, b)) return false
    if (isAdmin) return true
    const saved = fn.permissions[b.block] ?? ''
    return saved === l || !sensitive(b, rank(saved) > rank(l) ? saved : l)
  }

  const setLevel = (fn: ClubFunction, block: string, l: Level) => {
    const next = { ...levelsOf(fn), [block]: l }
    setDrafts(d => {
      const copy = { ...d }
      if (samePermissions(next, fn.permissions)) delete copy[fn.id]
      else copy[fn.id] = next
      return copy
    })
  }

  const discard = (fn: ClubFunction) => setDrafts(d => { const c = { ...d }; delete c[fn.id]; return c })

  const openPreview = async (fn: ClubFunction) => {
    setBusy(true)
    try {
      const r = await api.post<Affected[]>(`/club-functions/${fn.id}/preview`, { permissions: cleanPermissions(levelsOf(fn)) })
      setPreview({ fn, affected: r.data })
    } catch (e) {
      setError(errorMessage(e))
    } finally {
      setBusy(false)
    }
  }

  const save = async (fn: ClubFunction) => {
    setBusy(true)
    try {
      await api.put(`/club-functions/${fn.id}`, { permissions: cleanPermissions(levelsOf(fn)) })
      discard(fn)
      setPreview(null)
      load()
    } catch (e) {
      setError(errorMessage(e))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div>
      <div className={`${PAGE_HEADER} flex flex-wrap items-center gap-2 mb-4`}>
        <h1 className={`${PAGE_TITLE} mr-auto`}>Vereinsfunktionen</h1>
        <label className="flex items-center gap-2 text-sm text-brand-text-muted">
          <input type="checkbox" checked={showArchived} onChange={e => setShowArchived(e.target.checked)} className="w-4 h-4 accent-brand-accent" />
          Archivierte zeigen
        </label>
        <button type="button" className={`${HEADER_CTRL} ${HEADER_PRIMARY}`} onClick={() => setEditing('new')}>
          <Plus className="w-4 h-4" /> Funktion
        </button>
      </div>

      <Legend isAdmin={isAdmin} />

      {error && (
        <div role="alert" className="mb-4 p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{error}</div>
      )}

      {!data ? null : (
        <>
          {/* Desktop: Matrix */}
          <div className={`${CARD} overflow-hidden hidden sm:block ui-fmatrix`}>
            <div className="overflow-x-auto">
              <table className="text-sm" lang="de">
                <thead>
                  <tr>
                    <th className="bg-brand-surface-card text-brand-text-muted text-xs uppercase px-3 py-2 text-left align-bottom sticky left-0">Funktion</th>
                    {blocks.map(b => (
                      <th key={b.block} className="bg-brand-surface-card text-brand-text-muted text-xs uppercase px-1 py-2 align-bottom w-9">
                        <BlockTitle block={b} onOpen={() => setExplained(b)} vertical />
                      </th>
                    ))}
                    <th className="bg-brand-surface-card px-2 py-3" />
                  </tr>
                </thead>
                <tbody>
                  {functions.map(fn => (
                    <tr key={fn.id} className="hover:bg-brand-table-select transition-colors border-t border-brand-border-subtle">
                      <td className="px-3 py-1.5 text-brand-text whitespace-nowrap sticky left-0 bg-brand-surface-card">
                        <FunctionName fn={fn} isAdmin={isAdmin} onOpen={() => setEditing(fn)} />
                      </td>
                      {blocks.map(b => (
                        <td key={b.block} className="px-1 py-1.5 text-center">
                          <LevelCell fn={fn} block={b} level={levelsOf(fn)[b.block] ?? ''} canSet={l => canSet(fn, b, l)} onSet={l => setLevel(fn, b.block, l)} />
                        </td>
                      ))}
                      <td className="px-2 py-1.5 whitespace-nowrap">
                        {drafts[fn.id] && <RowActions busy={busy} onSave={() => openPreview(fn)} onDiscard={() => discard(fn)} />}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>

          {/* Mobile: eine Karte je Funktion */}
          <div className="sm:hidden space-y-3">
            {functions.map(fn => (
              <div key={fn.id} className={`${CARD} p-4 ui-fmatrix`}>
                <div className="mb-3"><FunctionName fn={fn} isAdmin={isAdmin} onOpen={() => setEditing(fn)} /></div>
                <dl className="grid grid-cols-2 gap-x-4 gap-y-1.5">
                  {blocks.map(b => (
                    <div key={b.block} className="flex items-center justify-between gap-2 min-w-0">
                      <dt className="text-sm text-brand-text"><BlockTitle block={b} onOpen={() => setExplained(b)} /></dt>
                      <dd><LevelCell fn={fn} block={b} level={levelsOf(fn)[b.block] ?? ''} canSet={l => canSet(fn, b, l)} onSet={l => setLevel(fn, b.block, l)} /></dd>
                    </div>
                  ))}
                </dl>
                {drafts[fn.id] && <div className="mt-3"><RowActions busy={busy} onSave={() => openPreview(fn)} onDiscard={() => discard(fn)} /></div>}
              </div>
            ))}
          </div>
        </>
      )}

      {explained && <BlockModal block={explained} isAdmin={isAdmin} onClose={() => setExplained(null)} />}

      {preview && (
        <PreviewModal
          fn={preview.fn}
          affected={preview.affected}
          blocks={blocks}
          busy={busy}
          onConfirm={() => save(preview.fn)}
          onClose={() => setPreview(null)}
        />
      )}

      {editing && (
        <FunctionModal
          fn={editing === 'new' ? null : editing}
          isAdmin={isAdmin}
          onClose={() => setEditing(null)}
          onSaved={() => { setEditing(null); load() }}
        />
      )}
    </div>
  )
}

function levelTone(level: Level): string {
  return level === 'write'
    ? 'bg-brand-accent text-brand-text border-brand-accent'
    : level === 'read'
      ? 'bg-brand-accent/30 text-brand-text border-brand-accent/60'
      : 'bg-white text-brand-text-subtle border-brand-border'
}

function LevelChip({ level }: { level: Level }) {
  return (
    <span aria-hidden="true" className={`ui-level ui-level-${level || 'none'} inline-flex items-center justify-center w-6 h-6 rounded-md border text-xs font-semibold ${levelTone(level)}`}>
      {level ? LEVEL_SHORT[level] : '–'}
    </span>
  )
}

// Legend: Stufen, Bedienung und Mannschaftsfunktionen über der Matrix.
function Legend({ isAdmin }: { isAdmin: boolean }) {
  return (
    <div className="mb-4 grid gap-3 sm:grid-cols-3 text-sm text-brand-text">
      <div>
        <p className="font-semibold mb-1">Stufen</p>
        <ul className="space-y-1">
          <li className="flex items-center gap-2"><LevelChip level="" /> kein Zugriff</li>
          <li className="flex items-center gap-2"><LevelChip level="read" /> lesen</li>
          <li className="flex items-center gap-2"><LevelChip level="write" /> lesen + schreiben</li>
        </ul>
      </div>
      <div>
        <p className="font-semibold mb-1">Bedienung</p>
        <ul className="list-disc pl-5 space-y-1 text-brand-text-muted">
          <li>Klick auf eine Zelle schaltet zur nächsten Stufe.</li>
          <li>Klick auf einen Spaltentitel erklärt den Bereich.</li>
          <li>Änderungen erst nach „Prüfen“ übernehmen.</li>
        </ul>
      </div>
      <div>
        <p className="font-semibold mb-1 flex items-center gap-1.5">
          <Users className="w-4 h-4" aria-hidden="true" /> Mannschaftsgebunden
        </p>
        <ul className="list-disc pl-5 space-y-1 text-brand-text-muted">
          <li>Wirkt nur in den Kadern, denen die Person zugeordnet ist.</li>
          <li>· = Bereich lässt sich nicht auf eine Mannschaft eingrenzen.</li>
          <li>Für vereinsweite Bereiche eine zweite Funktion vergeben; Rechte addieren sich.</li>
        </ul>
      </div>
      {!isAdmin && (
        <p className="sm:col-span-3 p-3 bg-brand-info/10 border border-brand-info/30 rounded-lg text-sm text-brand-text">
          Finanzen, Nutzer, „Mitglieder bearbeiten“, Eigenschaften und deine eigenen Funktionen ändert nur der Admin.
        </p>
      )}
    </div>
  )
}

// BlockTitle: Spaltentitel bzw. Bereichsname, öffnet die Erklärung des Blocks.
// vertical: Spaltentitel der Matrix, von unten nach oben lesbar.
function BlockTitle({ block, onOpen, vertical = false }: { block: BlockInfo; onOpen: () => void; vertical?: boolean }) {
  return (
    <button
      type="button"
      onClick={onOpen}
      aria-label={`${block.label}: Erklärung anzeigen`}
      className={`inline-flex items-center gap-1 hover:text-brand-text hover:underline ${vertical ? '[writing-mode:vertical-rl] rotate-180 whitespace-nowrap mx-auto' : ''}`}
    >
      <Info className="w-3 h-3 shrink-0" aria-hidden="true" />
      {block.label}
    </button>
  )
}

function ItemList({ items }: { items: string[] | null }) {
  return (
    <ul className="list-disc pl-5 space-y-0.5">
      {(items ?? []).map(i => <li key={i}>{i}</li>)}
    </ul>
  )
}

function BlockModal({ block, isAdmin, onClose }: { block: BlockInfo; isAdmin: boolean; onClose: () => void }) {
  const adminOnly = block.sensitive_from === 'read'
    ? 'Diesen Bereich vergibt nur der Admin.'
    : block.sensitive_from === 'write'
      ? '„Schreiben“ in diesem Bereich vergibt nur der Admin.'
      : ''
  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-brand-ink/40 p-4" onClick={onClose}>
      <div
        className={`${MODAL} p-6 w-full max-w-md max-h-[90vh] overflow-y-auto`}
        role="dialog"
        aria-modal="true"
        aria-labelledby="cf-block-title"
        onClick={e => e.stopPropagation()}
      >
        <div className="flex items-start justify-between mb-2">
          <h2 id="cf-block-title" className={MODAL_TITLE}>{block.label}</h2>
          <button type="button" onClick={onClose} aria-label="Schließen"><X className="w-5 h-5" /></button>
        </div>
        <p className="text-sm text-brand-text-muted mb-4">{block.description}</p>
        <dl className="space-y-3 text-sm text-brand-text">
          {block.has_read ? (
            <>
              <div>
                <dt className="font-semibold">L lesen: das kannst du</dt>
                <dd><ItemList items={block.read_items} /></dd>
              </div>
              <div>
                <dt className="font-semibold">S lesen + schreiben: zusätzlich</dt>
                <dd><ItemList items={block.write_items} /></dd>
              </div>
            </>
          ) : (
            <div>
              <dt className="font-semibold">Angehakt: das kannst du</dt>
              <dd><ItemList items={block.write_items} /></dd>
            </div>
          )}
          <div>
            <dt className="font-semibold">Als Mannschaftsfunktion</dt>
            <dd>{block.team_capable ? block.team_text : 'Wirkt nicht; nur vereinsweite Funktionen tragen diesen Bereich.'}</dd>
          </div>
        </dl>
        {adminOnly && (
          <p className="mt-4 p-3 bg-brand-info/10 border border-brand-info/30 rounded-lg text-sm text-brand-text">
            {adminOnly}{!isAdmin && ' Du kannst ihn hier nicht ändern.'}
          </p>
        )}
      </div>
    </div>
  )
}

function FunctionName({ fn, isAdmin, onOpen }: { fn: ClubFunction; isAdmin: boolean; onOpen: () => void }) {
  return (
    <button type="button" onClick={onOpen} className="flex items-center gap-1.5 text-left font-medium text-brand-text hover:underline">
      {fn.label}
      {fn.scope === 'mannschaft' && (
        <span title="mannschaftsgebunden: wirkt nur in den zugeordneten Kadern"><Users className="w-4 h-4 text-brand-text-muted" aria-label="mannschaftsgebunden" /></span>
      )}
      {fn.own && !isAdmin && <Lock className="w-4 h-4 text-brand-text-muted" aria-label="eigene Funktion" />}
      {fn.archived && <span className="text-xs text-brand-text-muted">(archiviert)</span>}
      <Settings2 className="w-4 h-4 text-brand-text-subtle" aria-hidden="true" />
    </button>
  )
}

function LevelCell({ fn, block, level, canSet, onSet }: {
  fn: ClubFunction
  block: BlockInfo
  level: Level
  canSet: (l: Level) => boolean
  onSet: (l: Level) => void
}) {
  if (notApplicable(fn, block)) {
    return <span className="text-brand-text-subtle" title="nicht anwendbar: dieser Bereich lässt sich nicht auf eine Mannschaft eingrenzen" aria-label={`${block.label}: nicht anwendbar`}>·</span>
  }
  if (!block.has_read) {
    const on = level === 'write'
    const target: Level = on ? '' : 'write'
    return (
      <input
        type="checkbox"
        checked={on}
        disabled={!canSet(target)}
        onChange={() => onSet(target)}
        aria-label={`${fn.label}: ${block.label}`}
        className="w-4 h-4 accent-brand-accent disabled:opacity-40"
      />
    )
  }
  // Ein Knopf je Zelle: Klick schaltet zur nächsten erlaubten Stufe
  // (– → L → S → –); Stufen, die der Aufrufer nicht vergeben darf, entfallen.
  const cycle = (['', 'read', 'write'] as Level[]).filter(l => l === level || canSet(l))
  const next = cycle[(cycle.indexOf(level) + 1) % cycle.length]
  const locked = cycle.length <= 1
  const name = (l: Level) => (l ? LEVEL_LONG[l] : 'kein Zugriff')
  const tone = levelTone(level)
  return (
    <button
      type="button"
      disabled={locked}
      onClick={() => onSet(next)}
      aria-label={`${fn.label}: ${block.label}: ${name(level)}`}
      title={locked ? `${name(level)} (nicht änderbar)` : `${name(level)}, Klick: ${name(next)}`}
      className={`ui-level ui-level-${level || 'none'} w-7 h-7 rounded-md border text-xs font-semibold ${tone} ${locked ? 'cursor-not-allowed opacity-60' : ''}`}
    >
      {level ? LEVEL_SHORT[level] : '–'}
    </button>
  )
}

function RowActions({ busy, onSave, onDiscard }: { busy: boolean; onSave: () => void; onDiscard: () => void }) {
  return (
    <div className="flex gap-1">
      <button type="button" className={BTN_SMALL} disabled={busy} onClick={onSave}>
        <Check className="w-4 h-4" /> Prüfen
      </button>
      <button type="button" className={BTN_SMALL} disabled={busy} onClick={onDiscard} aria-label="Änderungen verwerfen">
        <X className="w-4 h-4" />
      </button>
    </div>
  )
}

function changeText(c: Change, blocks: BlockInfo[]): string {
  const label = blocks.find(b => b.block === c.block)?.label ?? c.block
  const level = LEVEL_LONG[c.level as Exclude<Level, ''>] ?? c.level
  return `${label} (${level}${c.scope === 'mannschaft' ? ', eigene Mannschaften' : ''})`
}

function PreviewModal({ fn, affected, blocks, busy, onConfirm, onClose }: {
  fn: ClubFunction
  affected: Affected[]
  blocks: BlockInfo[]
  busy: boolean
  onConfirm: () => void
  onClose: () => void
}) {
  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-brand-ink/40 p-4">
      <div className={`${MODAL} p-6 w-full max-w-md max-h-[90vh] overflow-y-auto`} role="dialog" aria-modal="true" aria-labelledby="cf-preview-title">
        <div className="flex items-start justify-between mb-4">
          <h2 id="cf-preview-title" className={MODAL_TITLE}>Änderung an „{fn.label}“</h2>
          <button type="button" onClick={onClose} aria-label="Schließen"><X className="w-5 h-5" /></button>
        </div>
        {affected.length === 0 ? (
          <p className="text-sm text-brand-text">Niemand gewinnt oder verliert dadurch ein Recht.</p>
        ) : (
          <ul className="space-y-3">
            {affected.map(a => (
              <li key={a.user_id} className="text-sm text-brand-text">
                <p className="font-medium">{a.name}</p>
                {a.gained.length > 0 && <p>gewinnt: {a.gained.map(c => changeText(c, blocks)).join(', ')}</p>}
                {a.lost.length > 0 && <p className="text-brand-danger">verliert: {a.lost.map(c => changeText(c, blocks)).join(', ')}</p>}
              </li>
            ))}
          </ul>
        )}
        <div className="flex justify-end gap-2 mt-6">
          <button type="button" className={BTN_SECONDARY} onClick={onClose}>Abbrechen</button>
          <button type="button" className={BTN_PRIMARY} disabled={busy} onClick={onConfirm}>Übernehmen</button>
        </div>
      </div>
    </div>
  )
}

function FunctionModal({ fn, isAdmin, onClose, onSaved }: {
  fn: ClubFunction | null
  isAdmin: boolean
  onClose: () => void
  onSaved: () => void
}) {
  const [label, setLabel] = useState(fn?.label ?? '')
  const [description, setDescription] = useState(fn?.description ?? '')
  const [scope, setScope] = useState<ClubFunction['scope']>(fn?.scope ?? 'verein')
  const [props, setProps] = useState({
    extern_allowed: fn?.extern_allowed ?? false,
    leadership_group: fn?.leadership_group ?? false,
    chat_visible_default: fn?.chat_visible_default ?? false,
    is_player: fn?.is_player ?? false,
    child_protection_required: fn?.child_protection_required ?? false,
  })
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const [confirmArchive, setConfirmArchive] = useState(false)

  const locked = !!fn && fn.own && !isAdmin
  const propsLocked = !isAdmin || locked
  const systemLocked = !!fn?.is_system

  const submit = async () => {
    setBusy(true)
    setError('')
    const body: Record<string, unknown> = { label, description }
    if (isAdmin) Object.assign(body, props, systemLocked ? {} : { scope })
    try {
      if (fn) await api.put(`/club-functions/${fn.id}`, body)
      else await api.post('/club-functions', body)
      onSaved()
    } catch (e) {
      setError(errorMessage(e))
    } finally {
      setBusy(false)
    }
  }

  const archive = async () => {
    if (!fn) return
    setBusy(true)
    try {
      await api.post(`/club-functions/${fn.id}/archive`)
      onSaved()
    } catch (e) {
      setError(errorMessage(e))
      setBusy(false)
    }
  }

  const PROP_LABELS: { key: keyof typeof props; label: string; system?: boolean }[] = [
    { key: 'extern_allowed', label: 'extern erlaubt (Mitglieder mit Status „extern“)' },
    { key: 'leadership_group', label: 'Leitungsgruppe (Chat und Zugriffskreis der Trainer)' },
    { key: 'chat_visible_default', label: 'im Chat sichtbar als Voreinstellung' },
    { key: 'is_player', label: 'zählt als Spieler', system: true },
    { key: 'child_protection_required', label: 'Kinderschutz-Nachweise nötig (Ehrenkodex, Führungszeugnis …)' },
  ]

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-brand-ink/40 p-4">
      <div className={`${MODAL} p-6 w-full max-w-md max-h-[90vh] overflow-y-auto`} role="dialog" aria-modal="true" aria-labelledby="cf-edit-title">
        <div className="flex items-start justify-between mb-4">
          <h2 id="cf-edit-title" className={MODAL_TITLE}>{fn ? fn.label : 'Neue Vereinsfunktion'}</h2>
          <button type="button" onClick={onClose} aria-label="Schließen"><X className="w-5 h-5" /></button>
        </div>
        {locked && (
          <div className="mb-4 p-3 bg-brand-info/10 border border-brand-info/30 rounded-lg text-sm text-brand-text">
            Du hast diese Funktion selbst inne. Ändern kann sie ein anderes Vorstandsmitglied oder der Admin.
          </div>
        )}
        {error && (
          <div role="alert" className="mb-4 p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{error}</div>
        )}
        <div className="space-y-3">
          <div>
            <label className={LABEL} htmlFor="cf-label">Bezeichnung</label>
            <input id="cf-label" className={INPUT} value={label} disabled={locked} onChange={e => setLabel(e.target.value)} />
            {fn && <p className="mt-1 text-xs text-brand-text-muted">Schlüssel: {fn.key} (bleibt beim Umbenennen gleich)</p>}
          </div>
          <div>
            <label className={LABEL} htmlFor="cf-description">Beschreibung</label>
            <textarea id="cf-description" className={INPUT} rows={2} value={description} disabled={locked} onChange={e => setDescription(e.target.value)} />
          </div>
          <div>
            <h3 className={`${SUBSECTION_TITLE} mb-2`}>Eigenschaften</h3>
            <label className={LABEL} htmlFor="cf-scope">Geltungsbereich</label>
            <select id="cf-scope" className={INPUT} value={scope} disabled={propsLocked || systemLocked} onChange={e => setScope(e.target.value as ClubFunction['scope'])}>
              <option value="verein">vereinsweit</option>
              <option value="mannschaft">mannschaftsgebunden</option>
            </select>
            <div className="mt-2 space-y-1">
              {PROP_LABELS.map(p => (
                <label key={p.key} className="flex items-center gap-2 text-sm text-brand-text">
                  <input
                    type="checkbox"
                    checked={props[p.key]}
                    disabled={propsLocked || (p.system && systemLocked)}
                    onChange={e => setProps(s => ({ ...s, [p.key]: e.target.checked }))}
                    className="w-4 h-4 accent-brand-accent disabled:opacity-40"
                  />
                  {p.label}
                </label>
              ))}
            </div>
            {!isAdmin && <p className="mt-1 text-xs text-brand-text-muted">Eigenschaften ändert nur der Admin.</p>}
            {systemLocked && <p className="mt-1 text-xs text-brand-text-muted">Systemfunktion: Geltungsbereich und „zählt als Spieler“ sind fest.</p>}
          </div>
        </div>

        {fn && !fn.is_system && !fn.archived && !locked && (
          confirmArchive ? (
            <div className="mt-4 p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">
              <p className="mb-2">„{fn.label}“ archivieren? Sie verleiht dann keine Rechte mehr ({fn.member_count} Zuweisungen bleiben gekennzeichnet stehen).</p>
              <div className="flex gap-2">
                <button type="button" className={BTN_SECONDARY} onClick={() => setConfirmArchive(false)}>Abbrechen</button>
                <button type="button" className={BTN_DANGER} disabled={busy} onClick={archive}>Archivieren</button>
              </div>
            </div>
          ) : (
            <button type="button" className={`${BTN_SECONDARY} mt-4`} onClick={() => setConfirmArchive(true)}>
              <Archive className="w-4 h-4" /> Archivieren
            </button>
          )
        )}

        <div className="flex justify-end gap-2 mt-6">
          <button type="button" className={BTN_SECONDARY} onClick={onClose}>Abbrechen</button>
          <button type="button" className={BTN_PRIMARY} disabled={busy || locked || label.trim() === ''} onClick={submit}>
            {fn ? 'Speichern' : 'Anlegen'}
          </button>
        </div>
      </div>
    </div>
  )
}
