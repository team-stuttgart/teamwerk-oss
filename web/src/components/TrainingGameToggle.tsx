interface Props {
  checked: boolean
  onChange: (value: boolean) => void
}

// Schalter „Trainingsspiel“ für Heim-/Auswärtsspiele (Change trainingsspiel-scoreboard):
// das Spiel bleibt ein normales Spiel, zählt aber in keiner Auswertung und
// bekommt statt des Verbands-Spielberichts die optionale Anzeigetafel.
export default function TrainingGameToggle({ checked, onChange }: Props) {
  return (
    <div>
      <label className="flex items-center gap-2 cursor-pointer">
        <input
          type="checkbox"
          checked={checked}
          onChange={e => onChange(e.target.checked)}
          className="w-4 h-4 accent-brand-accent"
        />
        <span className="text-sm text-brand-text">Trainingsspiel</span>
      </label>
      {checked && (
        <p className="text-xs text-brand-text-muted mt-1">
          Zählt nicht in Auswertungen. Statt des Spielberichts steht die Anzeigetafel bereit.
        </p>
      )}
    </div>
  )
}
