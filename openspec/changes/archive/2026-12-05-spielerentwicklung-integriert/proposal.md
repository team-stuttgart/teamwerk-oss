# Proposal: Spielerentwicklung ohne eigene Seite, Positionen am Mitglied

## Why

Seit v1.80.0 findet der Trainer die Entwicklung in Mein Team, auf der Startseite, im
Termin und in der Spielerakte. Die eigene Seite `/spielerentwicklung` bleibt trotzdem
der einzige Ort, um Runden anzulegen und abzuschließen und Kompetenzen zu pflegen;
sie ist eine Insel, die der Verein loswerden will.

Zudem gibt es Positionen doppelt: `members.position` (Kommaliste ohne Reihenfolge,
gepflegt vom Vorstand, genutzt in Mitgliederliste und Kaderplanung) und
`player_development_profiles.positions` (geordnet, Hauptposition, höchstens drei,
gepflegt vom Trainer). Beide haben unterschiedliche Bezeichnungen (Torwart/Tor,
Kreisläufer/Kreis) und laufen auseinander. Die Wurfhand steht nur im
Entwicklungsprofil, obwohl sie eine sportliche Stammangabe ist.

Entscheidungen des Vereins (05.12.2026):
- Die Seite Spielerentwicklung entfällt.
- Die sportliche Leitung sieht in Mein Team nach den eigenen Mannschaften, abgegrenzt,
  alle weiteren Mannschaften.
- Positionen: ein Katalog inklusive „Universal“, **ohne Höchstzahl**, Reihenfolge
  zählt (erste = Hauptposition); Trainer dürfen sie pflegen.
- Die Wurfhand zieht ans Mitglied.

## What Changes

- **Runden in Mein Team:** der Reiter „Entwicklung“ führt die Rundenliste, „Neue
  Runde“, Bearbeiten, Abschließen, Wiederöffnen und Löschen sowie die
  Bewertungsmatrix (Sheet aus der Spielerzeile). Startseiten-Karte und Links führen
  dorthin (`/mein-team?team=<id>&tab=entwicklung&runde=<id>`).
- **Weitere Mannschaften für die sportliche Leitung:** wer `spielerentwicklung: read`
  vereinsweit trägt, sieht in Mein Team unter den eigenen Mannschaften einen
  abgegrenzten Abschnitt „Weitere Mannschaften“ mit allen übrigen Mannschaften der
  aktiven Saison; diese Karten zeigen nur den Reiter „Entwicklung“. Signal:
  Capability `player_development_overview`; Quelle der Mannschaften:
  `GET /api/player-development/kader` (liefert `team_id` schon).
- **Kompetenzen unter Einstellungen → Spielerentwicklung** (Change
  `menue-einstellungen-system`); die Bearbeitung (`CompetencyManager`) zieht um.
- **Seite und Menüeintrag entfallen:** `/spielerentwicklung` leitet auf Mein Team um,
  der `navRoutes`-Eintrag entfällt. Die Capability `player_development_overview`
  (vereinsweites Lesen) bleibt und steuert jetzt „Weitere Mannschaften“.
  Die Spielerakte prüft im Frontend die Capability `player_development_read` statt
  der Nav-Route.
- **Sportprofil am Mitglied:** neue Spalten `members.positions` (JSON, geordnet) und
  `members.throwing_hand`; Migration `101` überführt beide Quellen und entfernt
  `members.position` sowie `positions`/`throwing_hand` aus dem Entwicklungsprofil.
  Ein Katalog mit Kürzeln im Code (Go und TS aus einer Quelle).
- **Pflege:** `PUT /api/members/{id}/sport-profile` für vereinsweites
  `mitglieder: write` oder `kader: write` in einem Kader der aktiven Saison, dem der
  Spieler angehört. Mitglieder-Stammdaten, Spielerakte und Entwicklungsprofil
  bearbeiten dieses eine Feld. Kaderplanung (`PositionStatus`) und Mitgliederliste
  lesen es.

## Impact

- Migration `101_sportprofil` (Daten werden überführt, nicht verworfen).
- Backend: `internal/development` (Profil ohne Positionen, Kompetenzen unverändert),
  `internal/members` (Sportprofil-Route, Lesefelder), `internal/kader`
  (Positionsfeld), `internal/policy` (Nav-Eintrag entfernen).
- Frontend: `TeamDevelopmentTab`, `MeinTeamPage`, `SpielerAktePage`,
  `MemberDevelopmentView`, `MemberStammdatenTab`, `PositionStatus`, `MembersPage`,
  Einstellungen-Bereich Spielerentwicklung; `SpielerentwicklungPage` entfällt.
- Hängt an `menue-einstellungen-system` (Bereich Spielerentwicklung).

## Test-Anforderungen

| Route / Fläche | Test | Erwartung |
|---|---|---|
| `PUT /api/members/{id}/sport-profile` | `TestSportProfile_TrainerDesKaders` | 200, Reihenfolge bleibt |
| dito | `TestSportProfile_FremderKader` | 404 |
| dito | `TestSportProfile_SpielerSelbst` | 403 |
| dito | `TestSportProfile_UnbekanntOderDoppelt` | 400 |
| dito | `TestSportProfile_VorstandOhneKader` | 200 (`mitglieder: write`) |
| Migration `101` | `TestMigration101_UeberfuehrtPositionen` | Profil-Reihenfolge zuerst, Kommaliste ergänzt, Bezeichnungen vereinheitlicht, Wurfhand übernommen |
| `GET /api/members/{id}/development` | `TestMemberDevelopment_ProfilOhnePositionen` | Profil ohne Positionen; Sportprofil getrennt |
| Objektrechte-Matrix | Fixture für `sport-profile` | fremdes Mitglied → 404 |
| Vitest Mein Team | `MeinTeamPage.entwicklung.test.tsx` | Runde anlegen/abschließen; sportliche Leitung sieht „Weitere Mannschaften“, Trainer nicht |
| Vitest Umleitung | `/spielerentwicklung` → `/mein-team` | |

Invariante: Es gibt genau eine Quelle für Positionen und Wurfhand; jede Anzeige liest sie.
