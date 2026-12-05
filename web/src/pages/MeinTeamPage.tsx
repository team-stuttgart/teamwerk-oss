import { useState, useEffect, useCallback, useMemo } from 'react'
import { createPortal } from 'react-dom'
import { Link, useSearchParams } from 'react-router-dom'
import { ChevronDown, ChevronRight, FileUser, Plus, Trash2, X } from 'lucide-react'
import { api } from '../lib/api'
import PersonChip from '../components/PersonChip'
import { useLiveUpdates } from '../hooks/useLiveUpdates'
import { useAuth } from '../contexts/AuthContext'
import { BTN_PRIMARY, BTN_SECONDARY, BTN_SMALL, CARD, INPUT, MODAL } from '../lib/buttonStyles'
import { MODAL_TITLE, OVERLINE, SECTION_TITLE } from '../lib/typography'
import { PageHeader } from '../components/ui'
import { useUiVariant } from '../lib/uiVariant'
import TeamDevelopmentTab from '../components/development/TeamDevelopmentTab'
import { aktePath, type DevKader } from '../lib/playerDevelopment'

interface TrainerEntry { userId: number; memberId: number; name: string }
interface Responsibility { id: number; label: string }
interface PlayerEntry {
  userId: number
  name: string
  jerseyNumber: number | null
  memberId: number
  responsibilities?: Responsibility[]
  isStrafenwart?: boolean
}
interface ParentEntry { userId: number; name: string; children: string[] }

interface TeamRoster {
  team: { id: number; name: string; display_short?: string; display_long?: string }
  trainers: TrainerEntry[]
  players: PlayerEntry[]
  parents: ParentEntry[]
  extended_players: PlayerEntry[]
  extended_parents: ParentEntry[]
  canManage?: boolean
}

interface MyTeam { id: number; name: string; display_short?: string; display_long?: string }

// Strafen-Datenmodell (Beträge in Cent)
interface Penalty { id: number; memberId: number; memberName: string; userId?: number; amountCent: number; reason: string; createdAt: string }
interface PenaltyTotal { memberId: number; memberName: string; userId?: number; totalCent: number }
interface PenaltiesData { penalties: Penalty[]; totals: PenaltyTotal[]; canLevy: boolean; myMemberIds: number[] }

// Verwaltungs-Kataloge
interface RespType { id: number; label: string }
interface PenaltyType { id: number; reason: string; defaultAmountCent: number }
interface Strafenwart { memberId: number; name: string }
interface Kassenwart { memberId: number; name: string }

// Strafen-Einheit pro Kader (Euro oder Striche)
type PenaltyUnit = 'euro' | 'striche'
interface PenaltySettings { unit: PenaltyUnit }
interface PreviewEntry { id: number; label: string; oldAmount: number; newAmount: number }
interface PenaltyPreview { from: PenaltyUnit; to: PenaltyUnit; affected: number; roundedUp: number; penalties: PreviewEntry[]; catalog: PreviewEntry[] }

// Mannschaftskasse (Beträge in Cent, signiert: Einzahlung positiv, Ausgabe negativ)
interface CashbookEntry { id: number; amountCent: number; note: string; enteredBy: string; enteredByUserId: number; enteredAt: string }
interface CashbookData { entries: CashbookEntry[]; balanceCent: number; canManage: boolean }

const fmtEur = (cent: number) =>
  (cent / 100).toLocaleString('de-DE', { style: 'currency', currency: 'EUR' })

// fmtPenaltyAmount stellt einen Cent-Betrag je nach Einheit dar: „X,XX €" bei euro,
// „N Striche" bei striche (ein Strich = 100 Cent). Der Betrag ist bei striche immer
// ganzzahlig (Backend erzwingt Teilbarkeit durch 100).
const fmtPenaltyAmount = (cent: number, unit: PenaltyUnit): string => {
  if (unit === 'striche') {
    const n = Math.round(cent / 100)
    return `${n} ${n === 1 ? 'Strich' : 'Striche'}`
  }
  return fmtEur(cent)
}

const eurToCent = (s: string): number => {
  const n = parseFloat(s.replace(',', '.'))
  return Number.isFinite(n) ? Math.round(n * 100) : NaN
}

const fmtDate = (iso: string): string => {
  const d = iso.slice(0, 10)
  const parsed = new Date(d + 'T12:00:00')
  return Number.isNaN(parsed.getTime()) ? d : parsed.toLocaleDateString('de-DE')
}

type RosterTab = 'team' | 'trainer' | 'eltern' | 'entwicklung' | 'verwalten' | 'strafen' | 'kasse'

const BASE_TABS: { id: RosterTab; label: string }[] = [
  { id: 'team', label: 'Team' },
  { id: 'trainer', label: 'Trainer' },
  { id: 'eltern', label: 'Eltern' },
]

interface RosterSectionProps {
  roster: TeamRoster
  teamId: number
  penalties?: PenaltiesData
  penaltyHidden: boolean
  penaltyUnit: PenaltyUnit
  cashbook?: CashbookData
  cashbookHidden: boolean
  reloadRoster: () => void
  reloadPenalties: () => void
  reloadCashbook: () => void
  bump: number
  /** Kader der Spielerentwicklung, wenn der Nutzer dort lesen darf: Reiter
   *  „Entwicklung“ und Links auf die Spielerakte. */
  devKaderId?: number
  /** Deep-Link (`?tab=entwicklung&runde=<id>`): Start-Reiter und geöffnete Runde. */
  focusTab?: RosterTab
  roundId?: number
  onRound: (id: number | null) => void
}

/** Reiterleiste einer Mannschaftskarte (eigene und weitere Mannschaften). */
function TeamTabs<T extends string>({ tabs, active, onChange }: {
  tabs: { id: T; label: string }[]
  active: T
  onChange: (id: T) => void
}) {
  return (
    <div className="flex flex-wrap gap-1 mb-3 ui-team-tabs" role="tablist">
      {tabs.map(tab => (
        <button
          key={tab.id}
          onClick={() => onChange(tab.id)}
          role="tab"
          aria-selected={active === tab.id}
          className={`px-3 py-1 rounded-md text-sm font-medium transition-colors ui-team-tab ${
            active === tab.id
              ? 'bg-brand-accent text-brand-ink ui-team-tab-on'
              : 'text-brand-text-muted hover:text-brand-text'
          }`}
        >
          {tab.label}
        </button>
      ))}
    </div>
  )
}

/** Link auf die Spielerakte neben dem Namen (nur für den Stab). */
function AkteLink({ memberId, name }: { memberId: number; name: string }) {
  return (
    <Link to={aktePath(memberId)} aria-label={`Spielerakte ${name}`} title="Spielerakte"
      className="inline-flex items-center text-brand-text-muted hover:text-brand-text">
      <FileUser className="w-4 h-4" />
    </Link>
  )
}

function RosterSection({ roster, teamId, penalties, penaltyHidden, penaltyUnit, cashbook, cashbookHidden, reloadRoster, reloadPenalties, reloadCashbook, bump, devKaderId, focusTab, roundId, onRound }: RosterSectionProps) {
  const { user } = useAuth()
  // Ohne eigene Wahl gilt der Deep-Link-Reiter, sobald die Kaderliste da ist.
  const [chosenTab, setActiveTab] = useState<RosterTab | null>(null)
  const activeTab: RosterTab = chosenTab ?? (focusTab === 'entwicklung' && devKaderId ? 'entwicklung' : 'team')

  const allPlayers = [...roster.players, ...roster.extended_players]

  const isMeUser = (userId: number) => user != null && userId === user.id

  // --- Verwaltungs-Kataloge (lazy) ---
  const [respTypes, setRespTypes] = useState<RespType[] | null>(null)
  const [penaltyTypes, setPenaltyTypes] = useState<PenaltyType[] | null>(null)
  const [strafenwarte, setStrafenwarte] = useState<Strafenwart[] | null>(null)
  const [kassenwarte, setKassenwarte] = useState<Kassenwart[] | null>(null)

  const loadRespTypes = useCallback(async () => {
    try { const r = await api.get(`/teams/${teamId}/responsibility-types`); setRespTypes(r.data ?? []) } catch { /* still */ }
  }, [teamId])
  const loadPenaltyTypes = useCallback(async () => {
    try { const r = await api.get(`/teams/${teamId}/penalty-types`); setPenaltyTypes(r.data ?? []) } catch { /* still */ }
  }, [teamId])
  const loadStrafenwarte = useCallback(async () => {
    try { const r = await api.get(`/teams/${teamId}/penalty-wardens`); setStrafenwarte(r.data ?? []) } catch { /* still */ }
  }, [teamId])
  const loadKassenwarte = useCallback(async () => {
    try { const r = await api.get(`/teams/${teamId}/treasurers`); setKassenwarte(r.data ?? []) } catch { /* still */ }
  }, [teamId])

  // Kataloge on-demand laden (und bei Live-Event via bump neu ziehen).
  useEffect(() => {
    if (activeTab === 'verwalten' && roster.canManage) {
      // eslint-disable-next-line react-hooks/set-state-in-effect -- setState erst nach await in den Ladern
      loadRespTypes(); loadPenaltyTypes(); loadStrafenwarte(); loadKassenwarte()
    } else if (activeTab === 'strafen') {
      loadPenaltyTypes()
    }
  }, [activeTab, bump, roster.canManage, loadRespTypes, loadPenaltyTypes, loadStrafenwarte, loadKassenwarte])

  // --- Formularzustand ---
  const [newRespLabel, setNewRespLabel] = useState('')
  const [assignMember, setAssignMember] = useState('')
  const [assignLabel, setAssignLabel] = useState('')
  const [newPenaltyReason, setNewPenaltyReason] = useState('')
  const [newPenaltyEur, setNewPenaltyEur] = useState('')
  const [newStrafenwart, setNewStrafenwart] = useState('')
  const [newKassenwart, setNewKassenwart] = useState('')
  const [levyMember, setLevyMember] = useState('')
  const [levyTypeId, setLevyTypeId] = useState('')
  const [katalogOpen, setKatalogOpen] = useState(false)
  // Einheiten-Wechsel: Vorschau-Modal
  const [unitPreview, setUnitPreview] = useState<PenaltyPreview | null>(null)
  // Kassenbuchung
  const [cashSign, setCashSign] = useState<'ein' | 'aus'>('ein')
  const [cashEur, setCashEur] = useState('')
  const [cashNote, setCashNote] = useState('')

  // --- Aufgaben-Katalog ---
  async function addRespType() {
    const label = newRespLabel.trim()
    if (!label) return
    try { await api.post(`/teams/${teamId}/responsibility-types`, { label }); setNewRespLabel(''); loadRespTypes() } catch { /* still */ }
  }
  async function delRespType(id: number) {
    try { await api.delete(`/teams/${teamId}/responsibility-types/${id}`); loadRespTypes() } catch { /* still */ }
  }

  // --- Aufgabe zuweisen / entfernen ---
  async function assignResp() {
    const label = assignLabel.trim()
    if (!assignMember || !label) return
    try {
      await api.post(`/teams/${teamId}/responsibilities`, { memberId: Number(assignMember), label })
      setAssignLabel('')
      reloadRoster()
    } catch { /* still */ }
  }
  async function removeResp(respId: number) {
    try {
      await api.delete(`/teams/${teamId}/responsibilities/${respId}`)
      reloadRoster()
    } catch { /* still */ }
  }

  // inputToCent wandelt eine Betrags-Eingabe je nach Einheit in Cent: bei euro
  // ein Dezimalbetrag (× 100), bei striche eine Ganzzahl Striche (× 100).
  function inputToCent(s: string): number {
    if (penaltyUnit === 'striche') {
      const n = parseInt(s, 10)
      return Number.isFinite(n) ? n * 100 : NaN
    }
    return eurToCent(s)
  }

  // --- Strafen-Katalog ---
  async function addPenaltyType() {
    const reason = newPenaltyReason.trim()
    const cent = inputToCent(newPenaltyEur)
    if (!reason || !Number.isFinite(cent) || cent <= 0) return
    try { await api.post(`/teams/${teamId}/penalty-types`, { reason, defaultAmountCent: cent }); setNewPenaltyReason(''); setNewPenaltyEur(''); loadPenaltyTypes() } catch { /* still */ }
  }
  async function delPenaltyType(id: number) {
    try { await api.delete(`/teams/${teamId}/penalty-types/${id}`); loadPenaltyTypes() } catch { /* still */ }
  }

  // --- Strafenwart ---
  async function addStrafenwart() {
    if (!newStrafenwart) return
    try { await api.post(`/teams/${teamId}/penalty-wardens`, { memberId: Number(newStrafenwart) }); setNewStrafenwart(''); loadStrafenwarte() } catch { /* still */ }
  }
  async function delStrafenwart(memberId: number) {
    try { await api.delete(`/teams/${teamId}/penalty-wardens/${memberId}`); loadStrafenwarte() } catch { /* still */ }
  }

  // --- Kassenwart ---
  async function addKassenwart() {
    if (!newKassenwart) return
    try { await api.post(`/teams/${teamId}/treasurers`, { memberId: Number(newKassenwart) }); setNewKassenwart(''); loadKassenwarte() } catch { /* still */ }
  }
  async function delKassenwart(memberId: number) {
    try { await api.delete(`/teams/${teamId}/treasurers/${memberId}`); loadKassenwarte() } catch { /* still */ }
  }

  // --- Einheiten-Wechsel (Euro ↔ Striche) mit Vorschau ---
  async function openUnitPreview(to: PenaltyUnit) {
    if (to === penaltyUnit) return
    try {
      const r = await api.get(`/teams/${teamId}/penalty-settings/preview?to=${to}`)
      setUnitPreview(r.data as PenaltyPreview)
    } catch { /* still */ }
  }
  async function applyUnit() {
    if (!unitPreview) return
    try {
      await api.put(`/teams/${teamId}/penalty-settings`, { unit: unitPreview.to })
      setUnitPreview(null)
      loadPenaltyTypes()
      reloadPenalties()
    } catch { /* still */ }
  }

  // --- Kassenbuchung anlegen / löschen ---
  async function addCashEntry() {
    const abs = eurToCent(cashEur)
    const note = cashNote.trim()
    if (!note || !Number.isFinite(abs) || abs <= 0) return
    const amountCent = cashSign === 'aus' ? -abs : abs
    try {
      await api.post(`/teams/${teamId}/cashbook`, { amountCent, note })
      setCashEur(''); setCashNote(''); setCashSign('ein')
      reloadCashbook()
    } catch { /* still */ }
  }
  async function delCashEntry(id: number) {
    if (!window.confirm('Buchung löschen?')) return
    try { await api.delete(`/teams/${teamId}/cashbook/${id}`); reloadCashbook() } catch { /* still */ }
  }

  // --- Strafe verhängen / stornieren / zurücksetzen ---
  async function levy() {
    const t = (penaltyTypes ?? []).find(pt => String(pt.id) === levyTypeId)
    if (!levyMember || !t) return
    try {
      await api.post(`/teams/${teamId}/penalties`, { memberId: Number(levyMember), amountCent: t.defaultAmountCent, reason: t.reason })
      setLevyMember(''); setLevyTypeId('')
      reloadPenalties()
    } catch { /* still */ }
  }
  async function stornoPenalty(id: number) {
    try { await api.delete(`/teams/${teamId}/penalties/${id}`); reloadPenalties() } catch { /* still */ }
  }
  async function resetMember(memberId: number, name: string) {
    if (!window.confirm(`Alle Strafen von ${name} zurücksetzen?`)) return
    try { await api.delete(`/teams/${teamId}/penalties?member=${memberId}`); reloadPenalties() } catch { /* still */ }
  }

  const tabs = [...BASE_TABS]
  if (devKaderId) tabs.push({ id: 'entwicklung', label: 'Entwicklung' })
  if (roster.canManage) tabs.push({ id: 'verwalten', label: 'Verwalten' })
  if (!penaltyHidden) tabs.push({ id: 'strafen', label: 'Strafen' })
  if (!cashbookHidden) tabs.push({ id: 'kasse', label: 'Kasse' })

  return (
    <>
      <TeamTabs tabs={tabs} active={activeTab} onChange={setActiveTab} />

      {activeTab === 'team' && (
        <>
          {roster.players.length === 0 ? (
            <p className="text-sm text-brand-text-muted">— keine Einträge —</p>
          ) : (
            <div className="overflow-x-auto -mx-5 px-5">
              <table className="w-full text-sm">
                <thead>
                  <tr className="text-left">
                    <th className="pb-2 pr-4 text-xs text-brand-text-muted font-medium">#</th>
                    <th className="pb-2 text-xs text-brand-text-muted font-medium">Name</th>
                  </tr>
                </thead>
                <tbody>
                  {roster.players.map((p, i) => (
                    <tr key={i} className="border-t border-brand-border-subtle ui-team-row">
                      <td className="py-2 pr-4 text-brand-text-muted w-8">
                        {p.jerseyNumber != null ? p.jerseyNumber : '–'}
                      </td>
                      <td className="py-2">
                        <div className={`flex flex-wrap items-center gap-1.5 ${isMeUser(p.userId) ? 'font-semibold' : ''}`}>
                          <PersonChip userId={p.userId || undefined} name={p.name} />
                          {devKaderId && <AkteLink memberId={p.memberId} name={p.name} />}
                          {p.isStrafenwart && (
                            <span className="inline-flex items-center rounded-full border border-brand-accent px-2 py-0.5 text-xs text-brand-text-muted ui-team-stamp">
                              Strafenwart
                            </span>
                          )}
                          {(p.responsibilities ?? []).map(r => (
                            <span key={r.id} className="inline-flex items-center rounded-full border border-brand-accent px-2 py-0.5 text-xs text-brand-text-muted ui-team-stamp">
                              {r.label}
                            </span>
                          ))}
                        </div>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
          {roster.extended_players?.length > 0 && (
            <div className="mt-5">
              <p className="text-xs font-semibold text-brand-text-muted uppercase tracking-wide mb-2">
                Erweiterter Kader
              </p>
              <div className="overflow-x-auto -mx-5 px-5">
                <table className="w-full text-sm">
                  <tbody>
                    {roster.extended_players.map((p, i) => (
                      <tr key={i} className="border-t border-brand-border-subtle ui-team-row">
                        <td className="py-2 pr-4 text-brand-text-muted w-8">
                          {p.jerseyNumber != null ? p.jerseyNumber : '–'}
                        </td>
                        <td className="py-2">
                          <div className={`flex flex-wrap items-center gap-1.5 ${isMeUser(p.userId) ? 'font-semibold' : ''}`}>
                            <PersonChip userId={p.userId || undefined} name={p.name} />
                            {devKaderId && <AkteLink memberId={p.memberId} name={p.name} />}
                            {p.isStrafenwart && (
                              <span className="inline-flex items-center rounded-full border border-brand-accent px-2 py-0.5 text-xs text-brand-text-muted ui-team-stamp">
                                Strafenwart
                              </span>
                            )}
                            {(p.responsibilities ?? []).map(r => (
                              <span key={r.id} className="inline-flex items-center rounded-full border border-brand-accent px-2 py-0.5 text-xs text-brand-text-muted ui-team-stamp">
                                {r.label}
                              </span>
                            ))}
                          </div>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>
          )}
        </>
      )}

      {activeTab === 'entwicklung' && devKaderId && <TeamDevelopmentTab kaderId={devKaderId} roundId={roundId} onRound={onRound} />}

      {activeTab === 'trainer' && (
        roster.trainers.length === 0 ? (
          <p className="text-sm text-brand-text-muted">— keine Einträge —</p>
        ) : (
          <table className="w-full text-sm">
            <tbody>
              {roster.trainers.map((t, i) => (
                <tr key={i} className="border-b border-brand-border-subtle last:border-0 ui-team-row">
                  <td className={`py-2 ${isMeUser(t.userId) ? 'font-semibold' : ''}`}>
                    <PersonChip userId={t.userId || undefined} name={t.name} />
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )
      )}

      {activeTab === 'eltern' && (
        roster.parents.length === 0 && (roster.extended_parents?.length ?? 0) === 0 ? (
          <p className="text-sm text-brand-text-muted">— keine Einträge —</p>
        ) : (
          <>
            {roster.parents.length > 0 && (
              <table className="w-full text-sm">
                <tbody>
                  {roster.parents.map((p, i) => (
                    <tr key={i} className="border-b border-brand-border-subtle last:border-0 ui-team-row">
                      <td className={`py-2 ${isMeUser(p.userId) ? 'font-semibold' : ''}`}>
                        <PersonChip userId={p.userId || undefined} name={p.name} />
                        {p.children.length > 0 && (
                          <p className="text-xs text-brand-text-muted mt-0.5">{p.children.join(', ')}</p>
                        )}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
            {roster.extended_parents?.length > 0 && (
              <div className="mt-5">
                <p className="text-xs font-semibold text-brand-text-muted uppercase tracking-wide mb-2">
                  Erweiterter Kader
                </p>
                <table className="w-full text-sm">
                  <tbody>
                    {roster.extended_parents.map((p, i) => (
                      <tr key={i} className="border-b border-brand-border-subtle last:border-0 ui-team-row">
                        <td className="py-2">
                          <PersonChip userId={p.userId || undefined} name={p.name} />
                          {p.children.length > 0 && (
                            <p className="text-xs text-brand-text-muted mt-0.5">{p.children.join(', ')}</p>
                          )}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </>
        )
      )}

      {activeTab === 'verwalten' && roster.canManage && (
        <div className="space-y-6">
          {/* Aufgaben-Katalog */}
          <div>
            <p className="text-xs font-semibold text-brand-text-muted uppercase tracking-wide mb-2">Aufgaben-Katalog</p>
            <div className="flex flex-wrap gap-1.5 mb-2">
              {(respTypes ?? []).map(rt => (
                <span key={rt.id} className="inline-flex items-center gap-1 rounded-full border border-brand-border px-2 py-0.5 text-xs text-brand-text">
                  {rt.label}
                  <button onClick={() => delRespType(rt.id)} aria-label={`Aufgabe ${rt.label} löschen`} className="text-brand-text-muted hover:text-brand-danger transition-colors">
                    <X className="w-3 h-3" />
                  </button>
                </span>
              ))}
              {respTypes && respTypes.length === 0 && (
                <span className="text-xs text-brand-text-muted">— leer —</span>
              )}
            </div>
            <div className="flex gap-2">
              <input value={newRespLabel} onChange={e => setNewRespLabel(e.target.value)} placeholder="Neue Aufgabe…" className={INPUT} />
              <button onClick={addRespType} disabled={!newRespLabel.trim()} className={BTN_SMALL} aria-label="Aufgabe hinzufügen">
                <Plus className="w-4 h-4" />
              </button>
            </div>
          </div>

          {/* Aufgabe zuweisen */}
          <div>
            <p className="text-xs font-semibold text-brand-text-muted uppercase tracking-wide mb-2">Aufgabe zuweisen</p>
            <div className="flex flex-col gap-2 sm:flex-row">
              <select value={assignMember} onChange={e => setAssignMember(e.target.value)} className={INPUT}>
                <option value="">Spieler wählen…</option>
                {allPlayers.map(p => (
                  <option key={p.memberId} value={p.memberId}>{p.name}</option>
                ))}
              </select>
              <select
                value={assignLabel}
                onChange={e => setAssignLabel(e.target.value)}
                className={INPUT}
                disabled={!respTypes || respTypes.length === 0}
              >
                <option value="">
                  {respTypes && respTypes.length === 0 ? 'Katalog leer — zuerst Aufgabe anlegen' : 'Aufgabe wählen…'}
                </option>
                {(respTypes ?? []).map(rt => (
                  <option key={rt.id} value={rt.label}>{rt.label}</option>
                ))}
              </select>
              <button onClick={assignResp} disabled={!assignMember || !assignLabel.trim()} className={BTN_SMALL} aria-label="Aufgabe zuweisen">
                <Plus className="w-4 h-4" />
              </button>
            </div>
            <div className="mt-3 space-y-1.5">
              {allPlayers.filter(p => (p.responsibilities ?? []).length > 0).map(p => (
                <div key={p.memberId} className="flex flex-wrap items-center gap-1.5 text-sm">
                  <span className="text-brand-text-muted">{p.name}:</span>
                  {(p.responsibilities ?? []).map(r => (
                    <span key={r.id} className="inline-flex items-center gap-1 rounded-full border border-brand-accent px-2 py-0.5 text-xs text-brand-text">
                      {r.label}
                      <button onClick={() => removeResp(r.id)} aria-label={`Aufgabe ${r.label} entfernen`} className="text-brand-text-muted hover:text-brand-danger transition-colors">
                        <X className="w-3 h-3" />
                      </button>
                    </span>
                  ))}
                </div>
              ))}
            </div>
          </div>

          {/* Strafen-Einheit (Euro | Striche) */}
          <div>
            <p className="text-xs font-semibold text-brand-text-muted uppercase tracking-wide mb-2">Einheit</p>
            <div role="radiogroup" aria-label="Einheit" className="flex gap-4">
              {(['euro', 'striche'] as PenaltyUnit[]).map(u => (
                <label key={u} className="flex items-center gap-1.5 text-sm text-brand-text cursor-pointer select-none">
                  <input
                    type="radio"
                    name="penalty-unit"
                    checked={penaltyUnit === u}
                    onChange={() => openUnitPreview(u)}
                    className="accent-brand-accent"
                  />
                  {u === 'euro' ? 'Euro' : 'Striche'}
                </label>
              ))}
            </div>
          </div>

          {/* Strafen-Katalog */}
          <div>
            <p className="text-xs font-semibold text-brand-text-muted uppercase tracking-wide mb-2">Strafen-Katalog</p>
            <div className="space-y-1.5 mb-2">
              {(penaltyTypes ?? []).map(pt => (
                <div key={pt.id} className="flex items-center justify-between text-sm">
                  <span className="text-brand-text">{pt.reason} <span className="text-brand-text-muted">· {fmtPenaltyAmount(pt.defaultAmountCent, penaltyUnit)}</span></span>
                  <button onClick={() => delPenaltyType(pt.id)} aria-label={`Strafe ${pt.reason} löschen`} className="text-brand-text-muted hover:text-brand-danger transition-colors">
                    <Trash2 className="w-4 h-4" />
                  </button>
                </div>
              ))}
              {penaltyTypes && penaltyTypes.length === 0 && (
                <span className="text-xs text-brand-text-muted">— leer —</span>
              )}
            </div>
            <div className="flex flex-col gap-2 sm:flex-row">
              <input value={newPenaltyReason} onChange={e => setNewPenaltyReason(e.target.value)} placeholder="Grund…" className={INPUT} />
              {penaltyUnit === 'striche' ? (
                <input value={newPenaltyEur} onChange={e => setNewPenaltyEur(e.target.value)} type="number" step="1" min="1" placeholder="Anzahl Striche" className={INPUT} />
              ) : (
                <input value={newPenaltyEur} onChange={e => setNewPenaltyEur(e.target.value)} inputMode="decimal" placeholder="Betrag €" className={INPUT} />
              )}
              <button onClick={addPenaltyType} disabled={!newPenaltyReason.trim() || !(inputToCent(newPenaltyEur) > 0)} className={BTN_SMALL} aria-label="Strafe hinzufügen">
                <Plus className="w-4 h-4" />
              </button>
            </div>
          </div>

          {/* Strafenwart */}
          <div>
            <p className="text-xs font-semibold text-brand-text-muted uppercase tracking-wide mb-2">Strafenwart</p>
            <div className="flex flex-wrap gap-1.5 mb-2">
              {(strafenwarte ?? []).map(sw => (
                <span key={sw.memberId} className="inline-flex items-center gap-1 rounded-full border border-brand-border px-2 py-0.5 text-xs text-brand-text">
                  {sw.name}
                  <button onClick={() => delStrafenwart(sw.memberId)} aria-label={`Strafenwart ${sw.name} entfernen`} className="text-brand-text-muted hover:text-brand-danger transition-colors">
                    <X className="w-3 h-3" />
                  </button>
                </span>
              ))}
              {strafenwarte && strafenwarte.length === 0 && (
                <span className="text-xs text-brand-text-muted">— keiner —</span>
              )}
            </div>
            <div className="flex gap-2">
              <select value={newStrafenwart} onChange={e => setNewStrafenwart(e.target.value)} className={INPUT}>
                <option value="">Spieler wählen…</option>
                {allPlayers.map(p => (
                  <option key={p.memberId} value={p.memberId}>{p.name}</option>
                ))}
              </select>
              <button onClick={addStrafenwart} disabled={!newStrafenwart} className={BTN_SMALL} aria-label="Strafenwart ernennen">
                <Plus className="w-4 h-4" />
              </button>
            </div>
          </div>

          {/* Kassenwart */}
          <div>
            <p className="text-xs font-semibold text-brand-text-muted uppercase tracking-wide mb-2">Kassenwart</p>
            <div className="flex flex-wrap gap-1.5 mb-2">
              {(kassenwarte ?? []).map(kw => (
                <span key={kw.memberId} className="inline-flex items-center gap-1 rounded-full border border-brand-border px-2 py-0.5 text-xs text-brand-text">
                  {kw.name}
                  <button onClick={() => delKassenwart(kw.memberId)} aria-label={`Kassenwart ${kw.name} entfernen`} className="text-brand-text-muted hover:text-brand-danger transition-colors">
                    <X className="w-3 h-3" />
                  </button>
                </span>
              ))}
              {kassenwarte && kassenwarte.length === 0 && (
                <span className="text-xs text-brand-text-muted">— keiner —</span>
              )}
            </div>
            <div className="flex gap-2">
              <select value={newKassenwart} onChange={e => setNewKassenwart(e.target.value)} className={INPUT}>
                <option value="">Person wählen…</option>
                {roster.trainers.length > 0 && (
                  <optgroup label="Trainer">
                    {roster.trainers.map(t => (
                      <option key={t.memberId} value={t.memberId}>{t.name}</option>
                    ))}
                  </optgroup>
                )}
                {allPlayers.length > 0 && (
                  <optgroup label="Spieler">
                    {allPlayers.map(p => (
                      <option key={p.memberId} value={p.memberId}>{p.name}</option>
                    ))}
                  </optgroup>
                )}
              </select>
              <button onClick={addKassenwart} disabled={!newKassenwart} className={BTN_SMALL} aria-label="Kassenwart ernennen">
                <Plus className="w-4 h-4" />
              </button>
            </div>
          </div>
        </div>
      )}

      {activeTab === 'strafen' && !penaltyHidden && (
        !penalties ? (
          <div className="h-16 bg-brand-border-subtle rounded-lg animate-pulse" />
        ) : (
          <div className="space-y-4">
            {penalties.totals.length === 0 ? (
              <p className="text-sm text-brand-text-muted">— keine Strafen —</p>
            ) : (() => {
              const mySet = new Set(penalties.myMemberIds)
              const mine = penalties.totals.filter(t => mySet.has(t.memberId))
              const others = penalties.totals
                .filter(t => !mySet.has(t.memberId))
                .sort((a, b) => a.memberName.localeCompare(b.memberName, 'de'))
              const renderEntry = (t: PenaltyTotal, first = false) => (
                <div key={t.memberId} className={`${first ? '' : 'border-t border-brand-border-subtle pt-3'} ui-team-fine ${mySet.has(t.memberId) ? 'ui-team-fine-mine' : ''}`}>
                  <div className="flex items-center justify-between">
                    <span className={`text-sm ${mySet.has(t.memberId) ? 'font-semibold' : 'font-medium'}`}>
                      <PersonChip userId={t.userId || undefined} name={t.memberName} />
                    </span>
                    <div className="flex items-center gap-2">
                      <span className={`text-sm text-brand-text-muted ${mySet.has(t.memberId) ? 'font-semibold' : ''}`}>{fmtPenaltyAmount(t.totalCent, penaltyUnit)}</span>
                      {penalties.canLevy && (
                        <button onClick={() => resetMember(t.memberId, t.memberName)} className="text-xs text-brand-text-muted hover:text-brand-danger transition-colors">
                          Zurücksetzen
                        </button>
                      )}
                    </div>
                  </div>
                  <ul className="mt-1.5 space-y-1">
                    {penalties.penalties.filter(p => p.memberId === t.memberId).map(p => (
                      <li key={p.id} className="flex items-center justify-between text-sm">
                        <span className="text-brand-text">
                          {p.reason}
                          <span className="text-brand-text-muted"> · {fmtPenaltyAmount(p.amountCent, penaltyUnit)} · {fmtDate(p.createdAt)}</span>
                        </span>
                        {penalties.canLevy && (
                          <button onClick={() => stornoPenalty(p.id)} aria-label={`Strafe stornieren: ${p.reason}`} className="text-brand-text-muted hover:text-brand-danger transition-colors">
                            <Trash2 className="w-4 h-4" />
                          </button>
                        )}
                      </li>
                    ))}
                  </ul>
                </div>
              )
              return (
                <>
                  {mine.map((t, i) => renderEntry(t, i === 0))}
                  {mine.length > 0 && others.length > 0 && (
                    <div className="border-t border-brand-border my-1" />
                  )}
                  {others.map((t, i) => renderEntry(t, i === 0))}
                </>
              )
            })()}

            {penaltyTypes && penaltyTypes.length > 0 && (
              <div className="border-t border-brand-border-subtle pt-4">
                <button
                  onClick={() => setKatalogOpen(o => !o)}
                  className="flex items-center gap-1 text-xs font-semibold text-brand-text-muted uppercase tracking-wide mb-2 hover:text-brand-text transition-colors"
                >
                  {katalogOpen ? <ChevronDown className="w-3 h-3" /> : <ChevronRight className="w-3 h-3" />}
                  Strafenkatalog
                </button>
                {katalogOpen && (
                  <div className="space-y-1 mb-2">
                    {penaltyTypes.map(pt => (
                      <div key={pt.id} className="flex items-center justify-between text-sm">
                        <span className="text-brand-text">{pt.reason}</span>
                        <span className="text-brand-text-muted">{fmtPenaltyAmount(pt.defaultAmountCent, penaltyUnit)}</span>
                      </div>
                    ))}
                  </div>
                )}
              </div>
            )}

            {penalties.canLevy && (
              <div className="border-t border-brand-border-subtle pt-4">
                <p className="text-xs font-semibold text-brand-text-muted uppercase tracking-wide mb-2">Strafe verhängen</p>
                {penaltyTypes && penaltyTypes.length === 0 ? (
                  <p className="text-xs text-brand-text-muted">Kein Strafen-Katalog angelegt.</p>
                ) : (
                  <div className="flex flex-col gap-2 sm:flex-row">
                    <select value={levyMember} onChange={e => setLevyMember(e.target.value)} className={INPUT}>
                      <option value="">Spieler wählen…</option>
                      {allPlayers.map(p => (
                        <option key={p.memberId} value={p.memberId}>{p.name}</option>
                      ))}
                    </select>
                    <select value={levyTypeId} onChange={e => setLevyTypeId(e.target.value)} className={INPUT}>
                      <option value="">Grund wählen…</option>
                      {(penaltyTypes ?? []).map(pt => (
                        <option key={pt.id} value={pt.id}>{pt.reason} · {fmtPenaltyAmount(pt.defaultAmountCent, penaltyUnit)}</option>
                      ))}
                    </select>
                    <button onClick={levy} disabled={!levyMember || !levyTypeId} className={BTN_SMALL} aria-label="Strafe verhängen">
                      <Plus className="w-4 h-4" />
                    </button>
                  </div>
                )}
              </div>
            )}
          </div>
        )
      )}

      {activeTab === 'kasse' && !cashbookHidden && (
        !cashbook ? (
          <div className="h-16 bg-brand-border-subtle rounded-lg animate-pulse" />
        ) : (
          <div className="space-y-4">
            <div className="flex items-center justify-between ui-team-saldo">
              <span className="text-sm font-semibold text-brand-text ui-team-saldo-label">Saldo</span>
              <span className={`text-sm font-semibold ui-team-saldo-val ${cashbook.balanceCent < 0 ? 'text-brand-danger' : 'text-brand-text'}`}>
                {fmtEur(cashbook.balanceCent)}
              </span>
            </div>

            {cashbook.entries.length === 0 ? (
              <p className="text-sm text-brand-text-muted">— keine Buchungen —</p>
            ) : (
              <ul className="space-y-1 ui-team-bookings">
                {cashbook.entries.map(e => (
                  <li key={e.id} className={`flex items-center justify-between text-sm border-t border-brand-border-subtle pt-2 first:border-0 first:pt-0 ui-team-booking ${isMeUser(e.enteredByUserId) ? 'font-semibold' : ''}`}>
                    <span className="text-brand-text">
                      {e.note}
                      <span className="text-brand-text-muted"> · {fmtDate(e.enteredAt)}{e.enteredBy ? ` · ${e.enteredBy}` : ''}</span>
                    </span>
                    <div className="flex items-center gap-2">
                      <span className={`ui-team-amt ${e.amountCent > 0 ? 'ui-team-amt-pos' : ''} ${e.amountCent < 0 ? 'text-brand-danger' : 'text-brand-text'}`}>{fmtEur(e.amountCent)}</span>
                      {cashbook.canManage && (
                        <button onClick={() => delCashEntry(e.id)} aria-label={`Buchung löschen: ${e.note}`} className="text-brand-text-muted hover:text-brand-danger transition-colors">
                          <Trash2 className="w-4 h-4" />
                        </button>
                      )}
                    </div>
                  </li>
                ))}
              </ul>
            )}

            {cashbook.canManage && (
              <div className="border-t border-brand-border-subtle pt-4">
                <p className="text-xs font-semibold text-brand-text-muted uppercase tracking-wide mb-2">Buchung anlegen</p>
                <div className="flex flex-col gap-2 sm:flex-row">
                  <select value={cashSign} onChange={e => setCashSign(e.target.value as 'ein' | 'aus')} className={INPUT}>
                    <option value="ein">Einzahlung</option>
                    <option value="aus">Ausgabe</option>
                  </select>
                  <input value={cashEur} onChange={e => setCashEur(e.target.value)} inputMode="decimal" placeholder="Betrag €" className={INPUT} />
                  <input value={cashNote} onChange={e => setCashNote(e.target.value)} placeholder="Notiz…" className={INPUT} />
                  <button onClick={addCashEntry} disabled={!cashNote.trim() || !(eurToCent(cashEur) > 0)} className={BTN_SMALL} aria-label="Buchung anlegen">
                    <Plus className="w-4 h-4" />
                  </button>
                </div>
                <p className="mt-2 text-xs text-brand-text-muted">
                  Die Kasse ist bewusst von den Strafen entkoppelt — eine Buchung markiert keine Strafe als bezahlt.
                </p>
              </div>
            )}
          </div>
        )
      )}

      {/* Vorschau-Modal für den Einheiten-Wechsel */}
      {unitPreview && createPortal(
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-brand-ink/40 p-4" onClick={() => setUnitPreview(null)}>
          <div className={`${MODAL} p-6 max-w-md w-full max-h-[80vh] overflow-y-auto`} onClick={e => e.stopPropagation()}>
            <div className="flex items-center justify-between mb-3">
              <h3 className={MODAL_TITLE}>
                Einheit wechseln: {unitPreview.from === 'euro' ? 'Euro' : 'Striche'} → {unitPreview.to === 'euro' ? 'Euro' : 'Striche'}
              </h3>
              <button onClick={() => setUnitPreview(null)} aria-label="Schließen" className="text-brand-text-muted hover:text-brand-text transition-colors">
                <X className="w-5 h-5" />
              </button>
            </div>
            <p className="text-sm text-brand-text-muted mb-3">
              {unitPreview.affected === 0
                ? 'Keine Beträge müssen umgerechnet werden.'
                : `${unitPreview.affected} ${unitPreview.affected === 1 ? 'Betrag wird' : 'Beträge werden'} umgerechnet${unitPreview.roundedUp > 0 ? `, davon ${unitPreview.roundedUp} aufgerundet` : ''}.`}
            </p>
            {(unitPreview.catalog.length > 0 || unitPreview.penalties.length > 0) && (
              <div className="space-y-1.5 mb-4 text-sm">
                {[...unitPreview.catalog, ...unitPreview.penalties].filter(e => e.oldAmount !== e.newAmount).map((e, i) => (
                  <div key={i} className="flex items-center justify-between">
                    <span className="text-brand-text">{e.label}</span>
                    <span className="text-brand-text-muted">
                      {fmtPenaltyAmount(e.oldAmount, unitPreview.from)} → {fmtPenaltyAmount(e.newAmount, unitPreview.to)}
                    </span>
                  </div>
                ))}
              </div>
            )}
            <div className="flex justify-end gap-2">
              <button onClick={() => setUnitPreview(null)} className={BTN_SECONDARY}>
                Abbrechen
              </button>
              <button onClick={applyUnit} className={BTN_PRIMARY}>
                Umrechnen
              </button>
            </div>
          </div>
        </div>,
        document.body,
      )}
    </>
  )
}

export default function MeinTeamPage() {
  const [searchParams, setSearchParams] = useSearchParams()
  const focusTab = searchParams.get('tab') === 'entwicklung' || searchParams.get('kader') ? 'entwicklung' as const : undefined
  const roundParam = Number(searchParams.get('runde')) || 0

  const [myTeams, setMyTeams] = useState<MyTeam[]>([])
  const matchday = useUiVariant() === 'matchday'
  const { capabilities } = useAuth()
  const canDev = capabilities.includes('player_development_read')
  // Vereinsweites spielerentwicklung: read → „Weitere Mannschaften“ (nur Entwicklung).
  const canDevOverview = capabilities.includes('player_development_overview')
  // Kader der Spielerentwicklung (aktive Saison), nur mit Recht. Übungsgruppen
  // (ohne team_id) erscheinen nicht.
  const [devItems, setDevItems] = useState<DevKader[]>([])
  useEffect(() => {
    if (!canDev) return
    api.get<{ items: DevKader[] }>('/player-development/kader')
      .then(res => setDevItems(res.data.items.filter(k => k.team_id != null)))
      .catch(() => { /* ohne Kaderliste kein Reiter */ })
  }, [canDev])
  const devKader = useMemo(() => {
    const map: Record<number, number> = {}
    for (const k of devItems) map[k.team_id!] = k.id
    return map
  }, [devItems])
  // Alter Link /spielerentwicklung?kader=<id>&runde=<id> kommt als ?kader= an.
  const kaderParam = Number(searchParams.get('kader')) || 0
  const focusTeamId = searchParams.get('team')
    ? Number(searchParams.get('team'))
    : (devItems.find(k => k.id === kaderParam)?.team_id ?? null)
  const openRound = (teamId: number) => (id: number | null) => {
    const p = new URLSearchParams()
    p.set('team', String(teamId))
    p.set('tab', 'entwicklung')
    if (id) p.set('runde', String(id))
    setSearchParams(p, { replace: true })
  }
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  // On-Demand-Rosters: erst beim Aufklappen/Fokus geladen, dann in der Session
  // behalten (kein Re-Fetch beim erneuten Aufklappen).
  const [rosters, setRosters] = useState<Record<number, TeamRoster>>({})
  const [expanded, setExpanded] = useState<Set<number>>(new Set())
  const [rosterErrors, setRosterErrors] = useState<Record<number, string>>({})

  // Strafen: on-demand beim Aufklappen. 403 (Eltern/Externe) → Sektion verstecken.
  const [penalties, setPenalties] = useState<Record<number, PenaltiesData>>({})
  const [penaltyHidden, setPenaltyHidden] = useState<Set<number>>(new Set())

  // Strafen-Einheit je Team (Default euro); Kassenbuch analog zu Strafen (403 versteckt).
  const [penaltyUnits, setPenaltyUnits] = useState<Record<number, PenaltyUnit>>({})
  const [cashbooks, setCashbooks] = useState<Record<number, CashbookData>>({})
  const [cashbookHidden, setCashbookHidden] = useState<Set<number>>(new Set())

  // Zähler, der bei relevanten Live-Events hochzählt → RosterSection zieht seine
  // bereits geladenen Kataloge neu.
  const [liveBump, setLiveBump] = useState(0)

  const loadRoster = useCallback(async (teamId: number) => {
    try {
      const r = await api.get(`/teams/${teamId}/roster`)
      setRosters(prev => ({ ...prev, [teamId]: r.data as TeamRoster }))
    } catch (err) {
      setRosterErrors(prev => ({ ...prev, [teamId]: err instanceof Error ? err.message : 'Fehler beim Laden' }))
    }
  }, [])

  const loadPenalties = useCallback(async (teamId: number) => {
    try {
      const r = await api.get(`/teams/${teamId}/penalties`)
      setPenalties(prev => ({ ...prev, [teamId]: r.data as PenaltiesData }))
    } catch (err) {
      const status = (err as { response?: { status?: number } })?.response?.status
      if (status === 403) setPenaltyHidden(prev => new Set(prev).add(teamId))
      // andere Fehler: still, Sektion bleibt einfach ladend/leer
    }
  }, [])

  const loadPenaltyUnit = useCallback(async (teamId: number) => {
    // Immer einen definierten Wert setzen (Default euro) — sonst bliebe der
    // On-Demand-Guard `penaltyUnits[teamId] === undefined` wahr und der Effekt
    // würde bei fehlendem/kaputtem Response endlos neu laden.
    try {
      const r = await api.get(`/teams/${teamId}/penalty-settings`)
      setPenaltyUnits(prev => ({ ...prev, [teamId]: (r.data as PenaltySettings)?.unit ?? 'euro' }))
    } catch {
      setPenaltyUnits(prev => ({ ...prev, [teamId]: 'euro' }))
    }
  }, [])

  const loadCashbook = useCallback(async (teamId: number) => {
    try {
      const r = await api.get(`/teams/${teamId}/cashbook`)
      setCashbooks(prev => ({ ...prev, [teamId]: r.data as CashbookData }))
    } catch (err) {
      const status = (err as { response?: { status?: number } })?.response?.status
      if (status === 403) setCashbookHidden(prev => new Set(prev).add(teamId))
      // andere Fehler: still
    }
  }, [])

  const toggleTeam = useCallback((teamId: number) => {
    setExpanded(prev => {
      const next = new Set(prev)
      if (next.has(teamId)) next.delete(teamId)
      else next.add(teamId)
      return next
    })
  }, [])

  // On-Demand-Laden: sobald ein Team aufgeklappt ist und sein Roster weder im
  // Session-Cache noch als Fehler vorliegt, wird es geladen. Bereits geladene
  // Rosters bleiben erhalten (kein Re-Fetch beim erneuten Aufklappen).
  useEffect(() => {
    for (const teamId of expanded) {
      if (!rosters[teamId] && !rosterErrors[teamId]) loadRoster(teamId)
      if (!penalties[teamId] && !penaltyHidden.has(teamId)) loadPenalties(teamId)
      if (penaltyUnits[teamId] === undefined) loadPenaltyUnit(teamId)
      if (!cashbooks[teamId] && !cashbookHidden.has(teamId)) loadCashbook(teamId)
    }
  }, [expanded, rosters, rosterErrors, penalties, penaltyHidden, penaltyUnits, cashbooks, cashbookHidden, loadRoster, loadPenalties, loadPenaltyUnit, loadCashbook])

  const loadTeams = useCallback(() => {
    api.get('/teams/my')
      .then(res => {
        const teams: MyTeam[] = res.data ?? []
        setMyTeams(teams)
        setLoading(false)
        // Fokus-/Einzelteam wird automatisch aufgeklappt (→ Roster lädt on-demand
        // via Effekt); alle anderen bleiben eingeklappt und laden erst bei Fokus.
        const autoOpen = focusTeamId != null
          ? teams.filter(t => t.id === focusTeamId)
          : teams.length === 1 ? teams : []
        if (autoOpen.length > 0) setExpanded(new Set(autoOpen.map(t => t.id)))
      })
      .catch(err => {
        setError(err.message)
        setLoading(false)
      })
  }, [focusTeamId])

  // Nur die Team-Liste eager laden; Rosters folgen on-demand.
  // focusTeamId/loadTeams stabil; bewusst nur bei Fokuswechsel neu laufen.
  // eslint-disable-next-line react-hooks/exhaustive-deps
  useEffect(() => { loadTeams() }, [focusTeamId])

  // Bei Mitglieds-/Kader-/Aufgaben-/Strafen-Änderungen: geladene Daten auffrischen.
  useLiveUpdates(event => {
    if (event === 'members' || event === 'kader') {
      for (const idStr of Object.keys(rosters)) loadRoster(Number(idStr))
    }
    if (event === 'responsibilities') {
      for (const idStr of Object.keys(rosters)) loadRoster(Number(idStr))
      setLiveBump(b => b + 1)
    }
    if (event === 'penalties') {
      for (const idStr of Object.keys(penalties)) loadPenalties(Number(idStr))
      // Strafenwart-Ernennung broadcastet ebenfalls 'penalties' → Team-Tab-Chip
      // hängt am roster.players[].isStrafenwart, also auch die Rosters neu ziehen.
      for (const idStr of Object.keys(rosters)) loadRoster(Number(idStr))
      setLiveBump(b => b + 1)
    }
    if (event === 'penalty-settings') {
      // Einheiten-Wechsel: Einheit + (mit-umgerechnete) Strafen neu ziehen.
      for (const idStr of Object.keys(penaltyUnits)) loadPenaltyUnit(Number(idStr))
      for (const idStr of Object.keys(penalties)) loadPenalties(Number(idStr))
      setLiveBump(b => b + 1)
    }
    if (event === 'cashbook') {
      for (const idStr of Object.keys(cashbooks)) loadCashbook(Number(idStr))
    }
    if (event === 'treasurers') {
      // Kassenwart-Ernennung: Verwalten-Kataloge (bump) + canManage der Kasse neu ziehen.
      for (const idStr of Object.keys(cashbooks)) loadCashbook(Number(idStr))
      setLiveBump(b => b + 1)
    }
  })

  // Mannschaften außerhalb der eigenen, die vereinsweit lesbar sind.
  const otherDev = canDevOverview && !loading
    ? devItems.filter(k => !myTeams.some(t => t.id === k.team_id))
    : []
  const focusOther = focusTeamId != null && otherDev.some(k => k.team_id === focusTeamId)
  useEffect(() => {
    // Deep-Link auf eine weitere Mannschaft klappt deren Karte auf.
    if (focusOther && focusTeamId != null) setExpanded(prev => prev.has(focusTeamId) ? prev : new Set(prev).add(focusTeamId))
  }, [focusOther, focusTeamId])

  if (loading) {
    return (
      <div className="max-w-3xl mx-auto space-y-3">
        {[1, 2].map(i => <div key={i} className="h-32 bg-brand-border-subtle rounded-xl animate-pulse" />)}
      </div>
    )
  }

  if (error) {
    return (
      <div className="max-w-3xl mx-auto py-8 text-center">
        <p className="text-sm text-brand-text-muted">{error}</p>
      </div>
    )
  }

  return (
    <div>
      {/* matchday: Titel und Inhalt linksbündig wie auf allen Seiten; klassisch zentriert */}
      <PageHeader title="Mein Team" width={matchday ? undefined : 'max-w-3xl mx-auto'} />

      <div className={`max-w-3xl ${matchday ? '' : 'mx-auto'}`}>
      {myTeams.length === 0 ? (
        otherDev.length === 0 && <p className="text-sm text-brand-text-muted">Kein Team zugeordnet.</p>
      ) : (
        <div className="space-y-4">
          {myTeams.map(team => {
            const isOpen = expanded.has(team.id)
            const roster = rosters[team.id]
            const rosterError = rosterErrors[team.id]
            return (
              <div key={team.id} className={`${CARD} overflow-hidden ui-team-card`}>
                <button
                  onClick={() => toggleTeam(team.id)}
                  aria-expanded={isOpen}
                  className="w-full flex items-center justify-between px-5 py-4 hover:bg-brand-border-subtle transition-colors min-h-[44px] ui-team-toggle"
                >
                  <h2 className={`${SECTION_TITLE} text-left`}>{roster?.team.display_long || team.display_long || team.name}</h2>
                  {isOpen
                    ? <ChevronDown className="w-5 h-5 text-brand-text-muted shrink-0" />
                    : <ChevronRight className="w-5 h-5 text-brand-text-muted shrink-0" />
                  }
                </button>
                {isOpen && (
                  <div className="px-5 py-4 border-t border-brand-border-subtle">
                    {rosterError ? (
                      <p className="text-sm text-brand-danger">{rosterError}</p>
                    ) : roster ? (
                      <RosterSection
                        roster={roster}
                        teamId={team.id}
                        penalties={penalties[team.id]}
                        penaltyHidden={penaltyHidden.has(team.id)}
                        penaltyUnit={penaltyUnits[team.id] ?? 'euro'}
                        cashbook={cashbooks[team.id]}
                        cashbookHidden={cashbookHidden.has(team.id)}
                        reloadRoster={() => loadRoster(team.id)}
                        reloadPenalties={() => loadPenalties(team.id)}
                        reloadCashbook={() => loadCashbook(team.id)}
                        bump={liveBump}
                        devKaderId={devKader[team.id]}
                        focusTab={team.id === focusTeamId ? focusTab : undefined}
                        roundId={team.id === focusTeamId ? roundParam : 0}
                        onRound={openRound(team.id)}
                      />
                    ) : (
                      <div className="h-20 bg-brand-border-subtle rounded-lg animate-pulse" />
                    )}
                  </div>
                )}
              </div>
            )
          })}
        </div>
      )}
      {otherDev.length > 0 && (
        <section className="mt-4" aria-label="Weitere Mannschaften">
          <h2 className={`${OVERLINE} mb-2`}>Weitere Mannschaften</h2>
          <div className="space-y-4">
            {otherDev.map(k => {
              const teamId = k.team_id!
              const isOpen = expanded.has(teamId)
              return (
                <div key={k.id} className={`${CARD} overflow-hidden ui-team-card`}>
                  <button
                    onClick={() => toggleTeam(teamId)}
                    aria-expanded={isOpen}
                    className="w-full flex items-center justify-between px-5 py-4 hover:bg-brand-border-subtle transition-colors min-h-[44px] ui-team-toggle"
                  >
                    <h3 className={`${SECTION_TITLE} text-left`}>{k.name}</h3>
                    {isOpen
                      ? <ChevronDown className="w-5 h-5 text-brand-text-muted shrink-0" />
                      : <ChevronRight className="w-5 h-5 text-brand-text-muted shrink-0" />
                    }
                  </button>
                  {isOpen && (
                    <div className="px-5 py-4 border-t border-brand-border-subtle">
                      {/* Gleiche Karte wie eine eigene Mannschaft, nur mit dem Reiter Entwicklung. */}
                      <TeamTabs tabs={[{ id: 'entwicklung', label: 'Entwicklung' }]} active="entwicklung" onChange={() => {}} />
                      <TeamDevelopmentTab
                        kaderId={k.id}
                        roundId={teamId === focusTeamId ? roundParam : 0}
                        onRound={openRound(teamId)}
                      />
                    </div>
                  )}
                </div>
              )
            })}
          </div>
        </section>
      )}
      </div>
    </div>
  )
}
