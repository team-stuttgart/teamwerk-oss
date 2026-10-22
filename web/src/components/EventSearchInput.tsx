import { Search, X } from 'lucide-react'
import { HEADER_H } from '../lib/buttonStyles'

interface Props {
  value: string
  onChange: (value: string) => void
  /** Benennt die auf DIESER Seite durchsuchten Felder — die Feldmengen sind
   *  pro Seite verschieden (design.md §6), ein Einheitstext würde Felder
   *  versprechen, die es dort nicht gibt. */
  placeholder: string
  /** Im Compact-Modus (schmale Header-Leiste) wird das Feld schmaler. */
  compact?: boolean
  ariaLabel?: string
}

/**
 * Textfilter für die Termin-Ansichten. Reines Eingabefeld ohne eigene
 * Filterlogik — die steckt in lib/eventFilter.ts, die URL-Persistenz im Hook
 * useDebouncedQueryParam.
 *
 * Der iOS-Auto-Zoom ist bereits global in index.css entschärft (input/textarea/
 * select bekommen unter 640px font-size: 16px), hier also nichts zu tun.
 *
 * Höhe: `HEADER_H` aus `lib/buttonStyles.ts` — dieselbe fixe Höhe wie alle
 * anderen Bedienelemente der Leiste (30px ab 640px, 44px darunter). Fix statt
 * paddinggetrieben, weil index.css unter 640px nur `input`/`select`/`textarea`
 * auf 16px zwingt, `button` aber nicht: aus derselben Padding-Klasse entstünden
 * dort zwei verschiedene Höhen. Bei fixer Höhe zentriert der Browser den Text
 * unabhängig von der Schriftgröße.
 *
 * Der Compact-Modus ändert nur noch die Breite, nicht die Höhe — er weicht
 * horizontalem Platzmangel aus. (Früher war er 28px hoch, weil die Chips daneben
 * ohne Label paddinggetrieben schrumpften; das entfällt mit der fixen Höhe.)
 *
 * Die Lupe trägt `z-10`: in der Variante matchday ist das Feld geschert
 * (`transform`), liegt damit in einer eigenen Ebene über dem davorstehenden
 * Symbol und verdeckte es — links blieb dann nur leerer Einzug. Rechts wird nur
 * Platz reserviert, solange das Lösch-Kreuz steht.
 *
 * Unter 640 px steht das Feld als letzte Zeile der Kopfzeile über die volle
 * Breite (`order-last basis-full`); die umgebende `HEADER_GROUP` löst sich dafür
 * auf, siehe dort.
 *
 * `::-webkit-search-cancel-button` wird ausgeblendet: Chrome/Safari zeichnen bei
 * `type="search"` ein eigenes Lösch-Kreuz, das direkt neben unserem stand.
 */
export default function EventSearchInput({ value, onChange, placeholder, compact = false, ariaLabel = 'Termine filtern' }: Props) {
  return (
    <div className={`ui-search relative max-sm:order-last max-sm:basis-full ${compact ? 'w-full sm:w-48' : 'w-full sm:w-64'}`}>
      <Search className="z-10 w-4 h-4 text-brand-text-subtle absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
      <input
        type="search"
        value={value}
        onChange={e => onChange(e.target.value)}
        placeholder={placeholder}
        aria-label={ariaLabel}
        className={`w-full ${HEADER_H} border border-brand-border rounded-md pl-9 ${value !== '' ? 'pr-9' : 'pr-3'} py-0 text-sm [&::-webkit-search-cancel-button]:appearance-none text-brand-text placeholder:text-brand-text-subtle focus:outline-hidden focus:ring-2 focus:ring-brand-accent focus:border-brand-accent ui-hfield`}
      />
      {value !== '' && (
        <button
          type="button"
          onClick={() => onChange('')}
          aria-label="Filter leeren"
          className="absolute right-2 top-1/2 -translate-y-1/2 p-1 text-brand-text-subtle hover:text-brand-text transition-colors"
        >
          <X className="w-4 h-4" />
        </button>
      )}
    </div>
  )
}
