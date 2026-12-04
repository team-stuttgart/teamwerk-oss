# Proposal: Spielerentwicklung im Alltag verankern

## Why

Die Spielerentwicklung (v1.79.0) steht als eigene Insel im Menü. Trainer müssen sie
aktiv aufsuchen, bewerten ohne Kontext (Anwesenheit, Spiele, Eigentraining) und
erfahren nicht, dass eine Runde offen ist. Die Namen in *Mein Team*, *Anwesenheit*
und im Termin führen nirgendwohin. Der Verein hat sich für die Varianten **A**
(Spielerakte), **B** (Mein Team als Trainer-Cockpit) und **C** (im Trainingsalltag
verankert) entschieden. Variante **D** (Freigabe an Spieler und Eltern) entfällt
bewusst: Jugendliche sollen Einschätzungen über sich nicht sehen.

## What Changes

- **B – Mein Team:** neuer Reiter **Entwicklung** (nur mit `player_development_read`
  im Kader): offene Runde mit eigenem Fortschritt, Spielerliste mit Ø, Trend und
  aktuellem Ziel, Sprung in Matrix und Spielerakte.
- **B – Startseite:** Karte **Spielerentwicklung**, solange für den Nutzer eine Runde
  in einem seiner Kader offen ist (`GET /api/dashboard` liefert `development_rounds`).
- **B – Menü:** der Eintrag *Spielerentwicklung* wandert von *Spielbetrieb* nach
  *Verwaltung* und erscheint nur mit vereinsweitem Lesen (sportliche Leitung, Admin).
  Trainer erreichen Runden und Matrix über *Mein Team*; die Seite selbst bleibt.
- **A – Spielerakte** `/spieler/:memberId` mit Reitern *Überblick · Anwesenheit ·
  Statistik · Tagebuch · Entwicklung*. Sie bündelt vorhandene Endpunkte; jeder Reiter
  erscheint nur, wenn sein Endpunkt den Aufrufer zulässt. Die Akte öffnet nur, wer
  `player_development_read` am Spieler hat (Stab, sportliche Leitung, Admin), nie
  Spieler oder Eltern. Die bisherige Detailseite `/spielerentwicklung/spieler/:id`
  leitet auf den Reiter *Entwicklung* um.
- **A – Verlinkung:** Spielernamen in *Mein Team*, in der Anwesenheitsmatrix und in der
  Runde führen für Berechtigte zur Akte.
- **C – Kontext in der Bewertung:** neuer Endpunkt
  `GET /api/development-rounds/{id}/players/{memberId}/context` mit
  Trainingsbeteiligung, Spielen/Toren, Eigentraining und Notizen seit der letzten
  abgeschlossenen Runde des Kaders; die Matrix zeigt ihn als Block.
- **C – Schnellnotiz:** Trainer erfassen im Termin-Detail (Training, Spiel) je
  anwesendem Spieler eine kurze Beobachtung, optional mit Kompetenz. Neue Tabelle
  `development_notes` (Migration `100`), Löschfrist **12 Monate** (Scheduler-Job).
  Notizen erscheinen in der Akte und im Kontext der Matrix, nie für Spieler/Eltern.
- **C – Ziele der Anwesenden:** das Training-Detail zeigt Berechtigten die aktuellen
  Entwicklungsziele der zugesagten bzw. anwesenden Spieler.

## Capabilities

### New Capabilities
- `spielerakte`: Spielerakte als Bündelung vorhandener Spielerdaten für den Stab.

### Modified Capabilities
- `spielerentwicklung`: Reiter in Mein Team, Startseiten-Karte, Menüplatz, Kontext,
  Schnellnotizen mit Löschfrist, Ziele im Training.

## Impact

- Backend: `internal/development` (Notizen, Kontext, Dashboard-Abfrage, Lösch-Job),
  `internal/dashboard` (Karte), `internal/policy` (Nav-Gruppe), Router, Migration `100`.
- Frontend: `MeinTeamPage`, `DashboardPage`, `TermineDetailPage`,
  `TeamAnwesenheitPage`, `SpielerentwicklungPage`, neue `SpielerAktePage`,
  `AppShell` (Gruppe), Komponenten unter `components/development/`.
- Keine neuen Rechte-Blöcke: alles hängt an `spielerentwicklung` (read/write im Kader).
- Datenschutz: Notizen über Minderjährige; gleiche ACL wie Bewertungen, Löschfrist.

## Test-Anforderungen

| Route | Test | Erwartet |
|---|---|---|
| `GET /api/development-rounds/{id}/players/{memberId}/context` | `TestContext_TrainerDesKaders` | 200, Quote/Spiele/Tore/Eigentraining/Notizen seit letzter abgeschlossener Runde |
| | `TestContext_FremderKader` | 404 |
| | `TestContext_SpielerNichtImKader` | 404 |
| `GET /api/members/{id}/development-notes` | `TestNotes_ListTrainer` | 200, neueste zuerst |
| | `TestNotes_SpielerSelbst` / `TestNotes_Eltern` | 404 |
| `POST /api/members/{id}/development-notes` | `TestNotes_CreateMitTermin` | 201, Broadcast `player-development` |
| | `TestNotes_NurLesend` | 403 |
| | `TestNotes_LeererText` / `TestNotes_KompetenzArchiviert` | 400 |
| | `TestNotes_TerminFremderKader` | 400 |
| `PUT/DELETE /api/development-notes/{id}` | `TestNotes_NurEigene` | fremde Notiz 403/404, eigene 200/204 |
| `GET /api/training-sessions/{id}/development-goals` | `TestGoals_TrainerSiehtZiele` | 200, nur Spieler mit Ziel |
| | `TestGoals_SpielerSiehtNichts` | 404 |
| `GET /api/dashboard` | `TestDashboard_OffeneRunde` | `development_rounds` mit eigenem Fortschritt |
| | `TestDashboard_SpielerOhneKarte` | Feld leer |
| Scheduler | `TestNotesRetention` | Notizen älter als 12 Monate gelöscht, jüngere bleiben |

**Invarianten:** Spieler und Eltern erhalten aus keinem neuen Endpunkt Einschätzungen,
Ziele oder Notizen (404). Die Akte zeigt nie mehr als die einzelnen Reiter-Endpunkte
dem Aufrufer liefern. Objektrechte-Matrix: Fixtures für `development-notes/{id}` und
`training-sessions/{id}/development-goals`.
