# Proposal: Menü neu gliedern – Verwaltung, Einstellungen, System

## Why

Unter „Verwaltung“ stehen 15 Einträge, die vier verschiedene Dinge sind: laufende
Arbeit an Daten (Mitglieder, Kader), selten angefasste Konfiguration (Diensttypen,
Veranstaltungsorte, Vereinsfunktionen), Finanzen und Systemfunktionen (Wartung,
Protokoll). Die Seite „Einstellungen“ hängt im Menü am Recht *Finanzen lesen*,
enthält aber auch Saisons, Begrüßungsmail, Bewirtung und Ausrichter. Wer nur
`dienste_verwaltung` trägt, findet Bewirtung und Ausrichter nicht; wer nur Finanzen
liest, sieht Abschnitte, die er nicht speichern darf.

## What Changes

- **Drei Hauptpunkte statt einem:**
  - **Verwaltung** (laufende Arbeit): Mitglieder, Nutzerverwaltung, Kader,
    Übungsgruppen, Kinderschutz, Beitragslauf.
  - **Einstellungen** (Konfiguration): eine Übersichtsseite `/einstellungen` mit
    Kacheln, jede an ihrem eigenen Recht, und je Bereich eine Unterseite
    `/einstellungen/<bereich>`.
  - **System** (nur System-Rolle admin): Wartungsmodus (mit Passwort-Rotation),
    Aktivitätsprotokoll.
- **Bereiche der Einstellungen** (Recht in Klammern):
  - *Verein:* Saisons, Altersklassen-Regeln, Stammvereine, Name im
    Verbandsspielbetrieb, Veranstaltungsorte (`vereinsdaten: write`)
  - *Mitglieder:* Begrüßungsmail (`mitglieder: write`)
  - *Funktionen und Rechte:* Vereinsfunktionen (Pflegefunktion wie heute)
  - *Dienste:* Diensttypen, Dienstplan-Vorlagen, Bewirtung, Ausrichter
    (`dienste_verwaltung: write`)
  - *Finanzen:* Beitragssätze, SEPA-Stammdaten, Tresor (`finanzen: read` bzw.
    `write` wie heute)
  - *Spielerentwicklung:* Kompetenzen (vereinsweit `spielerentwicklung: write`),
    gefüllt vom Change `spielerentwicklung-integriert`
- **`AdminSettingsPage` wird nach Bereichen aufgeteilt**; jeder Abschnitt erscheint
  nur mit dem Recht, das seine Schreib-Routen verlangen. Die Routen der API ändern
  sich nicht.
- **Alte Pfade leiten um:** `/diensttypen`, `/dienstplan-vorlagen`,
  `/veranstaltungsorte`, `/vereinsfunktionen`, `/tresor`, `/wartung`, `/protokoll`
  auf ihre neuen Unterseiten.
- `navRoutes` (Backend `policy.NavFor`) liefert die neuen Pfade; die
  Frontend-Gruppen folgen daraus.

## Impact

- Frontend: `AppShell.tsx` (Gruppen), `App.tsx` (Routen, Umleitungen), neue
  `EinstellungenPage.tsx` (Übersicht), Aufteilung von `AdminSettingsPage.tsx`.
- Backend: `internal/policy/rules.go` (`NavFor`), Persona-Fixture neu erzeugen.
- Benutzerhandbuch: alle Pfadangaben „Verwaltung → …“ der verschobenen Seiten.
- Keine Migration, keine neuen API-Routen.

## Test-Anforderungen

| Fläche | Test | Erwartung |
|---|---|---|
| `policy.NavFor` | `TestNav_Einstellungen_JeRecht` | dienste_verwaltung → `/einstellungen/dienste`, nicht `/einstellungen/finanzen`; vorstand → alle Bereiche außer System |
| `policy.NavFor` | `TestNav_System_NurAdmin` | admin sieht `/system/*`, vorstand nicht |
| Persona-Fixture | `TestPersonaFixture_Frontend` | neu erzeugt, deckungsgleich |
| Vitest Menü | `AppShell.gruppen.test.tsx` | Gruppen Verwaltung/Einstellungen/System je Persona |
| Vitest Übersicht | `EinstellungenPage.test.tsx` | Kacheln nur mit Recht; kassierer sieht nur Finanzen |
| Vitest Umleitung | `App.redirects.test.tsx` | `/diensttypen` → `/einstellungen/dienste` |

Invariante: Kein Abschnitt erscheint, dessen Schreib-Route dem Nutzer 403 gäbe.
