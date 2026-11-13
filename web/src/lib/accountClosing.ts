// Stufen der Datenreduktion eines geschlossenen Kontos (Backend: internal/auth/close.go).
export type Anonymization = 'none' | 'pseudonym' | 'anonym'

export const ANONYMIZATION_RANK: Record<Anonymization, number> = { none: 0, pseudonym: 1, anonym: 2 }

export const ANONYMIZATION_LABEL: Record<Anonymization, string> = {
  none: 'offen',
  pseudonym: 'pseudonymisiert',
  anonym: 'anonymisiert',
}
