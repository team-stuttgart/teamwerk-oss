import { Check, Circle } from 'lucide-react'
import HowtoDetails from '../HowtoDetails'
import { PASSWORD_ROTATION_REASON } from '../../lib/passwordTexts'
import { passwordCriteria } from '../../lib/passwordCriteria'

// Begleittext zu jedem Formular, das ein neues Passwort setzt (Ändern, Reset,
// Registrierung): eine Live-Checkliste und eine kurze Erklärung. Pflicht ist
// nur die Länge; die übrigen Regeln (keine früheren und keine verbreiteten
// Passwörter, keine eigenen Daten) prüft der Server und meldet sie beim
// Speichern. Groß-/Kleinbuchstaben, Ziffern und Sonderzeichen sind Empfehlungen
// — Länge schützt mehr als Zeichenklassen.

// reason ersetzt die Standardbegründung (Kommentar einer Rotation).
export default function PasswordGuide({ password, reason }: { password: string; reason?: string }) {
  const criteria = passwordCriteria(password)
  return (
    <div className="space-y-3 text-xs text-brand-text-muted">
      <ul className="space-y-1" aria-label="Passwort-Kriterien">
        {criteria.map(c => (
          <li key={c.label} className="flex items-center gap-1.5">
            {c.met
              ? <Check className="w-4 h-4 shrink-0 text-brand-green" aria-hidden="true" />
              : <Circle className="w-4 h-4 shrink-0 text-brand-text-subtle" aria-hidden="true" />}
            <span className={c.met ? 'text-brand-text' : undefined}>
              {c.label}
              {c.required ? ' (Pflicht)' : ' (empfohlen)'}
              <span className="sr-only">{c.met ? ': erfüllt' : ': nicht erfüllt'}</span>
            </span>
          </li>
        ))}
        <li className="pl-5.5">Nicht dein Name, keines deiner letzten Passwörter, kein verbreitetes Passwort.</li>
      </ul>

      <HowtoDetails summary="Warum und wie?">
        <div className="space-y-2 text-xs">
          <p>
            <strong>Warum wechseln?</strong> {reason || PASSWORD_ROTATION_REASON}
          </p>
          <p>
            <strong>Nie doppelt verwenden.</strong>{' '}
            Nutze dieses Passwort nirgendwo sonst. Wird ein anderer Dienst gehackt, probieren Angreifer
            die erbeuteten Zugangsdaten automatisch auch hier aus.
          </p>
          <p>
            <strong>Merksatz-Methode.</strong>{' '}
            Denk dir einen Satz, den nur du kennst, und nimm von jedem Wort den ersten (oder letzten)
            Buchstaben. Groß- und Kleinschreibung, Zahlen und Satzzeichen bleiben stehen.
          </p>
          <p>
            „<u>A</u>m 3. <u>M</u>ai 2025 <u>h</u>aben <u>w</u>ir <u>d</u>as <u>D</u>erby <u>e</u>ndlich <u>g</u>ewonnen!“
            {' '}→ <code className="font-mono">A3.M2025hwdDeg!</code>
          </p>
          <p>
            Nimm nicht dieses Beispiel. Noch bequemer ist ein Passwort-Manager: Er erzeugt lange
            Zufallspasswörter und merkt sie sich für dich.
          </p>
        </div>
      </HowtoDetails>
    </div>
  )
}
