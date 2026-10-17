// Live-Checkliste neuer Passwörter (PasswordGuide). Pflicht ist nur die Länge
// (Server: PASSWORD_MIN_LENGTH, Default 12); die Zeichenklassen sind Empfehlungen.

const MIN_LENGTH = 12

export interface Criterion {
  label: string
  met: boolean
  required?: boolean
}

export function passwordCriteria(pw: string): Criterion[] {
  return [
    { label: `Mindestens ${MIN_LENGTH} Zeichen`, met: [...pw].length >= MIN_LENGTH, required: true },
    { label: 'Großbuchstaben', met: /\p{Lu}/u.test(pw) },
    { label: 'Kleinbuchstaben', met: /\p{Ll}/u.test(pw) },
    { label: 'Ziffern', met: /\p{N}/u.test(pw) },
    { label: 'Sonderzeichen', met: /[^\p{L}\p{N}\s]/u.test(pw) },
  ]
}
