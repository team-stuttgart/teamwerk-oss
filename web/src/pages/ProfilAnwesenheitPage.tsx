import { useEffect, useMemo, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { api } from '../lib/api'
import AttendanceStatsView from '../components/AttendanceStatsView'
import SaisonbilanzPanel from '../components/SaisonbilanzPanel'
import { PageHeader } from '../components/ui'
import { useClubFunctions } from '../hooks/useClubFunctions'

interface MemberRef { id: number; first_name: string; last_name: string; club_functions?: string[] }


// Auswahl- und Lade-Logik für die Spieler-/Eltern-Anwesenheit. Wird sowohl von
// der eigenständigen Seite (/profil/anwesenheit) als auch als Profil-Tab genutzt.
// forcedMemberId überschreibt die Auswahl (Trainer-Drilldown aus der Team-Sicht).
export function ProfilAnwesenheitContent({ forcedMemberId }: { forcedMemberId?: number }) {
  const clubFunctions = useClubFunctions()
  const isPlayer = (m: MemberRef | null | undefined) => clubFunctions.isPlayer(m?.club_functions)
  const [own, setOwn] = useState<MemberRef | null>(null)
  const [children, setChildren] = useState<MemberRef[]>([])
  const [selectedId, setSelectedId] = useState<number | null>(forcedMemberId ?? null)
  const [loaded, setLoaded] = useState(false)

  useEffect(() => {
    api.get('/profile/me').then(r => {
      const ownMember: MemberRef | null = r.data?.own_member ?? null
      const kids: MemberRef[] = r.data?.children ?? []
      setOwn(ownMember)
      setChildren(kids)
      setLoaded(true)
    }).catch(() => setLoaded(true))
  }, [forcedMemberId])

  // Auswählbare Mitglieder: eigenes Mitglied und Kinder — jeweils nur mit einer
  // Funktion „zählt als Spieler“.
  // Trainer/Vorstand ohne Spieler-Funktion tauchen hier nicht auf; der forcedMemberId-Pfad
  // (Trainer-Drilldown aus der Team-Sicht) umgeht diese Filterung bewusst.
  const options = useMemo(() => {
    const list: { id: number; label: string }[] = []
    if (isPlayer(own)) list.push({ id: own!.id, label: `${own!.first_name} ${own!.last_name}` })
    for (const k of children) {
      if (isPlayer(k)) list.push({ id: k.id, label: `${k.first_name} ${k.last_name}` })
    }
    return list
  }, [own, children, clubFunctions]) // eslint-disable-line react-hooks/exhaustive-deps

  // Ohne eigene Wahl: das eigene Spieler-Mitglied, sonst das erste Spieler-Kind.
  // Abgeleitet statt im Lade-Effekt gesetzt — der Funktionskatalog kann später
  // ankommen als /profile/me.
  const effectiveId = forcedMemberId ?? selectedId ?? options[0]?.id ?? null

  if (!loaded) return <p className="text-brand-text-muted text-sm p-4">Laden…</p>
  if (effectiveId == null) {
    return <p className="text-brand-text-muted text-sm p-4">Keine Anwesenheitsdaten verfügbar.</p>
  }

  return (
    <div className="space-y-4">
      {forcedMemberId == null && options.length > 1 && (
        <div className="flex flex-wrap gap-2">
          {options.map(o => (
            <button
              key={o.id}
              onClick={() => setSelectedId(o.id)}
              className={`rounded-md px-3 py-1.5 text-sm font-medium transition-colors ${
                effectiveId === o.id
                  ? 'bg-brand-accent text-brand-ink'
                  : 'bg-brand-surface-card text-brand-text-muted hover:text-brand-text'
              }`}
            >
              {o.label}
            </button>
          ))}
        </div>
      )}
      <AttendanceStatsView memberId={effectiveId} />
      <div className="mt-4">
        <SaisonbilanzPanel memberId={effectiveId} />
      </div>
    </div>
  )
}

export default function ProfilAnwesenheitPage() {
  const [params] = useSearchParams()
  const memberParam = params.get('member')
  const forced = memberParam ? Number(memberParam) : undefined

  return (
    <div>
      <PageHeader title="Anwesenheit" width="max-w-4xl" plainInClassic className="mb-6" />
      <div className="max-w-4xl">
        <ProfilAnwesenheitContent forcedMemberId={forced} />
      </div>
    </div>
  )
}
