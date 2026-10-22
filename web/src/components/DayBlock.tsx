import { useUiVariant } from '../lib/uiVariant'
import TerminDayBlock from './TerminDayBlock'
import type { TerminDayKind } from '../lib/terminDay'

// Datumsblock der Variante matchday für Karten außerhalb der Terminliste (Spielberichte, Staffel-Spielplan);
// rein dekorativ, die Klartext-Angabe steht weiter in der Karte. Dieselbe Form wie in der Terminliste.
export default function DayBlock({ date, kind }: { date?: string | null; kind?: TerminDayKind }) {
  const matchday = useUiVariant() === 'matchday'
  if (!matchday || !date || date.length < 10) return null
  if (Number.isNaN(new Date(`${date.slice(0, 10)}T12:00:00`).getTime())) return null
  return <TerminDayBlock iso={date} kind={kind} />
}
