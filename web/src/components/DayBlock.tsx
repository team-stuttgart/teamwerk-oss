import { useUiVariant } from '../lib/uiVariant'

// Tagesblock der Variante matchday (Wochentag und Tag); rein dekorativ, die
// Klartext-Angabe steht weiter in der Karte.
export default function DayBlock({ date }: { date?: string | null }) {
  const matchday = useUiVariant() === 'matchday'
  if (!matchday || !date || date.length < 10) return null
  const d = new Date(`${date.slice(0, 10)}T12:00:00`)
  if (Number.isNaN(d.getTime())) return null
  return (
    <div className="ui-rday" aria-hidden="true">
      <small>{d.toLocaleDateString('de-DE', { weekday: 'short' }).replace('.', '')}</small>
      {d.getDate()}
    </div>
  )
}
