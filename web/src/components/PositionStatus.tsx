import { usePositionCatalog } from '../lib/sportProfile'

interface Member {
  id: number
  name: string
  birth_year: number
  gender: string
  // Sportprofil (JSON-Liste, erste = Hauptposition) — spielerentwicklung-integriert.
  positions?: string[] | null
}

// Zählt Spieler je Katalog-Position (jede gewählte Position zählt, nicht nur
// die Hauptposition). Katalog aus GET /api/members/positions.
function countMembersForPosition(members: Member[], positionName: string): number {
  return members.filter(m => (m.positions ?? []).includes(positionName)).length
}

function getCircleClass(count: number): string {
  if (count === 0) return 'border-2 border-brand-danger bg-white'
  if (count === 1) return 'bg-brand-accent'
  if (count === 2) return 'bg-brand-green'
  return 'bg-brand-blue'
}

interface PositionStatusProps {
  members: Member[]
}

export default function PositionStatus({ members }: PositionStatusProps) {
  const catalog = usePositionCatalog()
  return (
    <div className="flex gap-3 items-end py-2 text-xs">
      {catalog.map(pos => {
        const count = countMembersForPosition(members, pos.name)
        const circleClass = getCircleClass(count)
        const circleCount = count === 0 ? 1 : count === 1 ? 1 : Math.min(count, 3)

        return (
          <div key={pos.short} className="flex items-end gap-1">
            <span className="font-medium text-brand-text-muted whitespace-nowrap">{pos.short}</span>
            <div className="flex flex-col-reverse gap-0.5">
              {Array.from({ length: circleCount }).map((_, i) => (
                <div
                  key={i}
                  className={`w-1.5 h-1.5 rounded-full ${circleClass}`}
                />
              ))}
            </div>
          </div>
        )
      })}
    </div>
  )
}
