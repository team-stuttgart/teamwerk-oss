import { useCallback, useEffect, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { Check, ChevronLeft, FileUser, Plus } from 'lucide-react'
import { api } from '../lib/api'
import { useAuth } from '../contexts/AuthContext'
import { useLiveUpdates } from '../hooks/useLiveUpdates'
import { errorMessage } from '../lib/errors'
import { SECTION_TITLE } from '../lib/typography'
import { HEADER_FIELD } from '../lib/buttonStyles'
import {
  Button, Card, CellLink, DataTable, EmptyRow, Field, HeaderButton, Input, ListRow,
  PageHeader, Sheet, Stamp, TBODY, Tabs, Td, Th, Tr,
} from '../components/ui'
import ActionMenu from '../components/ActionMenu'
import AssessmentSheet from '../components/development/AssessmentSheet'
import CompetencyManager from '../components/development/CompetencyManager'
import {
  aktePath, formatAverage, formatDay,
  type DevKader, type DevRound, type RoundDetail, type RoundPlayer,
} from '../lib/playerDevelopment'

type TabKey = 'runden' | 'spieler' | 'kompetenzen'

interface RoundList {
  kader: { id: number; name: string }
  rounds: DevRound[]
  players: RoundPlayer[]
  can_write: boolean
}

function ErrorBox({ text }: { text: string }) {
  if (!text) return null
  return <div className="mb-4 p-3 bg-brand-danger-light border border-brand-danger/30 rounded-lg text-sm text-brand-danger">{text}</div>
}

function StatusStamp({ status }: { status: DevRound['status'] }) {
  return status === 'open' ? <Stamp tone="ok">Offen</Stamp> : <Stamp tone="muted">Abgeschlossen</Stamp>
}

function today() {
  return new Date().toLocaleDateString('sv-SE')
}

/** Dialog für Titel und Datum einer Runde (anlegen oder ändern). */
function RoundForm({ initial, onSubmit, onClose }: {
  initial: { title: string; held_on: string } | null
  onSubmit: (v: { title: string; held_on: string }) => Promise<void>
  onClose: () => void
}) {
  const [title, setTitle] = useState(initial?.title ?? '')
  const [heldOn, setHeldOn] = useState(initial?.held_on ?? today())
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')
  async function save() {
    setSaving(true)
    setError('')
    try {
      await onSubmit({ title: title.trim(), held_on: heldOn })
    } catch (e) {
      setError(errorMessage(e, 'Die Runde konnte nicht gespeichert werden.'))
      setSaving(false)
    }
  }
  return (
    <Sheet
      open
      title={initial ? 'Runde bearbeiten' : 'Neue Bewertungsrunde'}
      onClose={onClose}
      footer={(
        <>
          <Button variant="secondary" onClick={onClose} disabled={saving}>Abbrechen</Button>
          <Button onClick={save} disabled={saving || !title.trim() || !heldOn}>{saving ? 'Speichert…' : 'Speichern'}</Button>
        </>
      )}
    >
      <ErrorBox text={error} />
      <Field id="round-title" label="Bezeichnung" hint="z. B. „Herbst 2026“ oder „Nach dem Turnier“">
        <Input id="round-title" maxLength={100} value={title} onChange={e => setTitle(e.target.value)} />
      </Field>
      <Field id="round-date" label="Datum">
        <Input id="round-date" type="date" value={heldOn} onChange={e => setHeldOn(e.target.value)} />
      </Field>
      {!initial && (
        <p className="text-sm text-brand-text-muted">Die Runde übernimmt die aktuell aktiven Kompetenzen des Vereins.</p>
      )}
    </Sheet>
  )
}

/** Eine geöffnete Runde: Spieler mit Bewertungsstand, Matrix je Spieler. */
function RoundView({ roundId, onBack }: { roundId: number; onBack: () => void }) {
  const [data, setData] = useState<RoundDetail | null>(null)
  const [error, setError] = useState('')
  const [player, setPlayer] = useState<number | null>(null)
  const [editing, setEditing] = useState(false)

  const load = useCallback(() => {
    api.get<RoundDetail>(`/development-rounds/${roundId}`)
      .then(res => { setData(res.data); setError('') })
      .catch(e => setError(errorMessage(e, 'Die Runde konnte nicht geladen werden.')))
  }, [roundId])
  useEffect(() => { load() }, [load])
  useLiveUpdates(event => { if (event === 'player-development') load() })

  async function update(body: Record<string, string>) {
    setError('')
    try {
      await api.put(`/development-rounds/${roundId}`, body)
      load()
    } catch (e) {
      setError(errorMessage(e, 'Die Runde konnte nicht geändert werden.'))
    }
  }

  async function remove() {
    if (!data) return
    const n = data.round.assessments
    if (!window.confirm(`Runde „${data.round.title}“ mit ${n} Bewertung${n === 1 ? '' : 'en'} löschen? Das lässt sich nicht rückgängig machen.`)) return
    try {
      await api.delete(`/development-rounds/${roundId}`)
      onBack()
    } catch (e) {
      setError(errorMessage(e, 'Die Runde konnte nicht gelöscht werden.'))
    }
  }

  const round = data?.round
  const actions = data?.can_write && round ? [
    round.status === 'open'
      ? { label: 'Runde abschließen', onClick: () => void update({ status: 'closed' }) }
      : { label: 'Runde wieder öffnen', onClick: () => void update({ status: 'open' }) },
    { label: 'Bearbeiten', onClick: () => setEditing(true) },
    { label: 'Löschen', onClick: () => void remove(), variant: 'danger' as const },
  ] : []

  return (
    <div>
      <button type="button" onClick={onBack} className="mb-3 inline-flex items-center gap-1 text-sm text-brand-text-muted hover:text-brand-text">
        <ChevronLeft className="w-4 h-4" /> Alle Runden
      </button>
      <ErrorBox text={error} />
      {round && data && (
        <>
          <div className="flex items-start justify-between gap-2 mb-3">
            <div>
              <h2 className={SECTION_TITLE}>{round.title}</h2>
              <div className="flex flex-wrap items-center gap-2 text-sm text-brand-text-muted">
                <span>{formatDay(round.held_on)}</span>
                <StatusStamp status={round.status} />
                <span>{data.competencies.length} Kompetenzen</span>
              </div>
            </div>
            {actions.length > 0 && <ActionMenu actions={actions} />}
          </div>

          <div className="sm:hidden">
            {data.players.map(p => (
              <ListRow
                key={p.member_id}
                title={p.name}
                subtitle={`${p.assessments} Bewertung${p.assessments === 1 ? '' : 'en'} · Ø ${formatAverage(p.average)}${p.extended ? ' · erweiterter Kader' : ''}`}
                trailing={p.own_assessed ? <Check className="w-4 h-4 text-brand-text-muted" aria-label="Von mir bewertet" /> : undefined}
                onClick={() => setPlayer(p.member_id)}
              />
            ))}
          </div>
          <DataTable className="hidden sm:block">
            <thead>
              <tr>
                <Th>Spieler</Th>
                <Th>Position</Th>
                <Th align="right">Bewertungen</Th>
                <Th align="right">Ø</Th>
                <Th align="center">Von mir</Th>
              </tr>
            </thead>
            <tbody className={TBODY}>
              {data.players.length === 0 && <EmptyRow cols={5}>Keine Spieler im Kader.</EmptyRow>}
              {data.players.map(p => (
                <Tr key={p.member_id} onClick={() => setPlayer(p.member_id)}>
                  <Td>
                    <CellLink onClick={() => setPlayer(p.member_id)}>{p.name}</CellLink>
                    <Link to={aktePath(p.member_id)} onClick={e => e.stopPropagation()} aria-label={`Spielerakte ${p.name}`} title="Spielerakte"
                      className="inline-flex items-center ml-1.5 align-middle text-brand-text-muted hover:text-brand-text">
                      <FileUser className="w-4 h-4" />
                    </Link>
                    {p.jersey_number !== null && <span className="ml-2 text-brand-text-muted">#{p.jersey_number}</span>}
                    {p.extended && <Stamp tone="muted" className="ml-2">erweitert</Stamp>}
                  </Td>
                  <Td muted>{p.position || '–'}</Td>
                  <Td num>{p.assessments}</Td>
                  <Td num>{formatAverage(p.average)}</Td>
                  <Td align="center">{p.own_assessed ? <Check className="inline w-4 h-4" aria-label="Von mir bewertet" /> : ''}</Td>
                </Tr>
              ))}
            </tbody>
          </DataTable>
        </>
      )}
      {player !== null && <AssessmentSheet roundId={roundId} memberId={player} onClose={() => setPlayer(null)} />}
      {editing && round && (
        <RoundForm
          initial={{ title: round.title, held_on: round.held_on }}
          onClose={() => setEditing(false)}
          onSubmit={async v => { await api.put(`/development-rounds/${roundId}`, v); setEditing(false); load() }}
        />
      )}
    </div>
  )
}

export default function SpielerentwicklungPage() {
  const { hasCapability } = useAuth()
  const canManage = hasCapability('competencies_manage')
  const [params, setParams] = useSearchParams()
  const [kader, setKader] = useState<DevKader[] | null>(null)
  const [list, setList] = useState<RoundList | null>(null)
  const [error, setError] = useState('')
  const [creating, setCreating] = useState(false)

  const kaderId = Number(params.get('kader')) || kader?.[0]?.id || 0
  const roundId = Number(params.get('runde')) || 0
  const tab = (params.get('tab') as TabKey) || 'runden'

  function patch(next: Record<string, string | null>) {
    const p = new URLSearchParams(params)
    for (const [k, v] of Object.entries(next)) {
      if (v === null) p.delete(k)
      else p.set(k, v)
    }
    setParams(p, { replace: true })
  }

  const loadKader = useCallback(() => {
    api.get<{ items: DevKader[] }>('/player-development/kader')
      .then(res => setKader(res.data.items))
      .catch(e => setError(errorMessage(e, 'Die Mannschaften konnten nicht geladen werden.')))
  }, [])
  const loadRounds = useCallback(() => {
    if (!kaderId) return
    api.get<RoundList>(`/kader/${kaderId}/development-rounds`)
      .then(res => { setList(res.data); setError('') })
      .catch(e => setError(errorMessage(e, 'Die Runden konnten nicht geladen werden.')))
  }, [kaderId])
  useEffect(() => { loadKader() }, [loadKader])
  useEffect(() => { loadRounds() }, [loadRounds])
  useLiveUpdates(event => { if (event === 'player-development') { loadKader(); loadRounds() } })

  const tabs = [
    { key: 'runden' as const, label: 'Runden' },
    { key: 'spieler' as const, label: 'Spieler' },
    ...(canManage ? [{ key: 'kompetenzen' as const, label: 'Kompetenzen' }] : []),
  ]
  const canWrite = list?.can_write ?? false

  return (
    <div>
      <PageHeader
        title="Spielerentwicklung"
        subtitle="Bewertungsrunden, Kompetenzprofil und Entwicklungsverlauf"
        actions={tab === 'runden' && !roundId && canWrite ? (
          <HeaderButton tone="primary" icon={<Plus className="w-4 h-4" />} onClick={() => setCreating(true)}>Neue Runde</HeaderButton>
        ) : undefined}
        filters={kader && kader.length > 1 && tab !== 'kompetenzen' ? (
          <select
            aria-label="Mannschaft"
            className={`${HEADER_FIELD} w-full sm:w-auto`}
            value={kaderId}
            onChange={e => patch({ kader: e.target.value, runde: null })}
          >
            {kader.map(k => <option key={k.id} value={k.id}>{k.name}</option>)}
          </select>
        ) : undefined}
        tabs={<Tabs label="Bereich" items={tabs} value={tab} onChange={k => patch({ tab: k, runde: null })} />}
      />
      <ErrorBox text={error} />

      {tab !== 'kompetenzen' && kader && kader.length === 0 && (
        <p className="text-sm text-brand-text-muted">Für keine Mannschaft der aktiven Saison freigeschaltet.</p>
      )}

      {tab === 'runden' && !!kaderId && (roundId ? (
        <RoundView key={roundId} roundId={roundId} onBack={() => patch({ runde: null })} />
      ) : (
        <Card className="overflow-hidden">
          {list && list.rounds.length === 0 && (
            <p className="p-6 text-sm text-brand-text-muted">
              Noch keine Bewertungsrunde{canWrite ? ' – über „Neue Runde“ anlegen.' : '.'}
            </p>
          )}
          {list?.rounds.map(r => (
            <ListRow
              key={r.id}
              title={r.title}
              subtitle={`${formatDay(r.held_on)} · ${r.assessed_players} von ${list.players.length} Spielern bewertet · ${r.assessments} Bewertungen`}
              trailing={<StatusStamp status={r.status} />}
              onClick={() => patch({ runde: String(r.id) })}
            />
          ))}
        </Card>
      ))}

      {tab === 'spieler' && list && (
        <Card className="overflow-hidden">
          {list.players.length === 0 && <p className="p-6 text-sm text-brand-text-muted">Keine Spieler im Kader.</p>}
          {list.players.map(p => (
            <Link key={p.member_id} to={aktePath(p.member_id, 'entwicklung')} className="block">
              <ListRow
                title={p.name}
                subtitle={[p.jersey_number !== null ? `#${p.jersey_number}` : '', p.position, p.extended ? 'erweiterter Kader' : ''].filter(Boolean).join(' · ') || undefined}
              />
            </Link>
          ))}
        </Card>
      )}

      {tab === 'kompetenzen' && canManage && <CompetencyManager />}

      {creating && (
        <RoundForm
          initial={null}
          onClose={() => setCreating(false)}
          onSubmit={async v => {
            const res = await api.post<{ id: number }>(`/kader/${kaderId}/development-rounds`, v)
            setCreating(false)
            patch({ runde: String(res.data.id) })
          }}
        />
      )}
    </div>
  )
}
