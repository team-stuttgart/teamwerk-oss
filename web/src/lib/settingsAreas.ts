// Bereiche der Einstellungen (Change menue-einstellungen-system). Ob ein
// Bereich sichtbar ist, entscheidet der Server über navRoutes
// (policy.SettingsAreas, je am Recht der Schreib-Routen). Reiter mit `cap`
// erscheinen zusätzlich nur mit dieser Capability, weil ihre Routen an einem
// anderen Block hängen als der Bereich.

export type SettingsAreaKey = 'verein' | 'mitglieder' | 'funktionen' | 'dienste' | 'finanzen' | 'spielerentwicklung'

export interface SettingsTab {
  key: string
  label: string
  cap?: string
}

export interface SettingsArea {
  key: SettingsAreaKey
  route: string
  label: string
  description: string
  tabs: SettingsTab[]
}

export const SETTINGS_AREAS: SettingsArea[] = [
  {
    key: 'verein',
    route: '/einstellungen/verein',
    label: 'Verein',
    description: 'Saisons, Altersklassen, Stammvereine, Veranstaltungsorte, Name im Verbandsspielbetrieb, Datenschutzerklärung',
    tabs: [
      { key: 'saisons', label: 'Saisons' },
      { key: 'altersklassen', label: 'Altersklassen' },
      { key: 'stammvereine', label: 'Stammvereine' },
      { key: 'orte', label: 'Veranstaltungsorte' },
      // /api/settings/club-aliases liegt an spielplan_import: write.
      { key: 'verbandsname', label: 'Verbandsname', cap: 'import_games' },
      { key: 'datenschutz', label: 'Datenschutz' },
    ],
  },
  {
    key: 'mitglieder',
    route: '/einstellungen/mitglieder',
    label: 'Mitglieder',
    description: 'Begrüßungsmail an neue Mitglieder',
    tabs: [{ key: 'begruessungsmail', label: 'Begrüßungsmail' }],
  },
  {
    key: 'funktionen',
    route: '/einstellungen/funktionen',
    label: 'Funktionen und Rechte',
    description: 'Vereinsfunktionen und ihre Rechte',
    tabs: [],
  },
  {
    key: 'dienste',
    route: '/einstellungen/dienste',
    label: 'Dienste',
    description: 'Diensttypen, Dienstplan-Vorlagen, Bewirtung, Ausrichter, Dienst-Motivation',
    tabs: [
      { key: 'diensttypen', label: 'Diensttypen' },
      { key: 'vorlagen', label: 'Vorlagen' },
      { key: 'heimspieltage', label: 'Heimspieltage' },
      { key: 'motivation', label: 'Dienst-Motivation' },
    ],
  },
  {
    key: 'finanzen',
    route: '/einstellungen/finanzen',
    label: 'Finanzen',
    description: 'Vereins- und SEPA-Stammdaten, Beitragssätze, Bankdaten-Tresor',
    tabs: [
      // GET/PUT /api/club, /api/fee-rates und die Tresor-Routen liegen an
      // finanzen: write; der Bereich selbst erscheint ab finanzen: read.
      { key: 'stammdaten', label: 'Stammdaten', cap: 'manage_club' },
      { key: 'beitraege', label: 'Beiträge', cap: 'manage_fees' },
      { key: 'tresor', label: 'Tresor', cap: 'manage_club' },
    ],
  },
  {
    key: 'spielerentwicklung',
    route: '/einstellungen/spielerentwicklung',
    label: 'Spielerentwicklung',
    description: 'Kompetenzprofil der Bewertungsrunden',
    tabs: [{ key: 'kompetenzen', label: 'Kompetenzen' }],
  },
]

export function settingsArea(key: SettingsAreaKey): SettingsArea {
  return SETTINGS_AREAS.find(a => a.key === key)!
}

// Alte Reiter von /einstellungen?tab=… → neuer Bereich und Reiter (Lesezeichen,
// Handbuch, Links in Mails).
export const LEGACY_SETTINGS_TABS: Record<string, string> = {
  verein: '/einstellungen/finanzen?tab=stammdaten',
  beitraege: '/einstellungen/finanzen?tab=beitraege',
  saisons: '/einstellungen/verein?tab=saisons',
  altersklassen: '/einstellungen/verein?tab=altersklassen',
  stammvereine: '/einstellungen/verein?tab=stammvereine',
  datenschutz: '/einstellungen/verein?tab=datenschutz',
  heimspieltage: '/einstellungen/dienste?tab=heimspieltage',
  bewirtung: '/einstellungen/dienste?tab=heimspieltage',
  'dienst-motivation': '/einstellungen/dienste?tab=motivation',
}

// Alte Seitenpfade → neue Unterseiten (App.tsx legt daraus die Umleitungen an;
// Lesezeichen, Handbuch, Links in Mails und Push-Nachrichten).
export const LEGACY_ROUTES: Record<string, string> = {
  '/diensttypen': '/einstellungen/dienste?tab=diensttypen',
  '/dienstplan-vorlagen': '/einstellungen/dienste?tab=vorlagen',
  '/veranstaltungsorte': '/einstellungen/verein?tab=orte',
  '/vereinsfunktionen': '/einstellungen/funktionen',
  '/tresor': '/einstellungen/finanzen?tab=tresor',
  '/wartung': '/system/wartung',
  '/protokoll': '/system/protokoll',
  // Eigene Seite entfallen (spielerentwicklung-integriert): Runden in Mein Team.
  '/spielerentwicklung': '/mein-team',
}

// Ziel einer Umleitung samt dem Query-String des alten Aufrufs (ohne die
// Parameter, die das Ziel selbst setzt).
export function redirectTarget(to: string, search: string): string {
  const [path, query] = to.split('?')
  const merged = new URLSearchParams(query ?? '')
  new URLSearchParams(search).forEach((v, k) => { if (!merged.has(k)) merged.set(k, v) })
  const qs = merged.toString()
  return qs ? `${path}?${qs}` : path
}
