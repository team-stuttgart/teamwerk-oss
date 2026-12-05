# Design: Spielerentwicklung ohne eigene Seite, Positionen am Mitglied

## D1 — Katalog
| Name | Kürzel |
|---|---|
| Torwart | TW |
| Linksaußen | LA |
| Rechtsaußen | RA |
| Rückraum links | RL |
| Rückraum Mitte | RM |
| Rückraum rechts | RR |
| Kreisläufer | KL |
| Universal | UN |

Eine Quelle in Go (`internal/members/positions.go`), dem Frontend über
`GET /api/members/positions` geliefert (Muster: `/api/club-functions/options`).
Keine Höchstzahl, keine Duplikate, unbekannt → 400. Die erste ist die Hauptposition.

## D2 — Migration `101_sportprofil`
```sql
ALTER TABLE members ADD COLUMN positions TEXT NOT NULL DEFAULT '[]';
ALTER TABLE members ADD COLUMN throwing_hand TEXT NOT NULL DEFAULT ''
  CHECK (throwing_hand IN ('','rechts','links','beidseitig'));
```
Überführung (in Go-freiem SQL mit `json_each`/`json_group_array`):
1. Bezeichnungen vereinheitlichen: Tor→Torwart, Kreis→Kreisläufer,
   Rückraum Links→Rückraum links, Rückraum Rechts→Rückraum rechts.
2. `positions` = geordnete Liste aus dem Entwicklungsprofil, danach die Einträge der
   Kommaliste `members.position`, die noch fehlen (Vereinigung, nichts geht verloren).
3. `throwing_hand` aus dem Entwicklungsprofil.
4. `members.position`, `player_development_profiles.positions` und
   `.throwing_hand` per `ALTER TABLE … DROP COLUMN` entfernen (keine Indizes oder
   Constraints darauf; vorher prüfen, ob eine View `members.position` liest).

Down-Migration legt die alten Spalten wieder an und füllt sie zurück (Kommaliste,
erste drei Positionen ins Profil).

## D3 — Pflege-Recht
`PUT /api/members/{id}/sport-profile` (Authenticated-Tier, Objektprüfung im Handler):
- vereinsweit `mitglieder: write`, oder
- `claims.CanInKader(kader, write, k)` für einen Kader der aktiven Saison, in dem das
  Mitglied im Stamm- oder erweiterten Kader steht.
Sonst 404, wenn der Aufrufer das Mitglied nicht sehen darf, 403 für eigene bzw.
Familien-Mitglieder. Mutation broadcastet `members` und `player-development`.
Lesen: überall dort, wo das Mitglied ohnehin gelesen wird (Mitglieder, Kader,
Akte, Mein-Team-Entwicklung). Es sind keine Einschätzungen, deshalb kein
Sonderschutz wie beim Entwicklungsprofil.

## D4 — Mein Team
- Rundenverwaltung als Teil von `TeamDevelopmentTab`; Sheet-Logik aus
  `SpielerentwicklungPage` (Runde anlegen/bearbeiten, ActionMenu) zieht als
  `RoundManager` dorthin.
- Deep-Link `?team=<id>&tab=entwicklung&runde=<id>` klappt das Team auf, wählt den
  Reiter und öffnet die Runde.
- „Weitere Mannschaften“: alle Kader aus `/api/player-development/kader` mit
  `team_id`, die nicht unter `/api/teams/my` stehen; nur mit der Capability
  `player_development_overview` (= vereinsweit `spielerentwicklung: read`, bleibt
  bestehen). Übungsgruppen (ohne `team_id`) erscheinen nicht, sie haben keine Runden.

## D5 — Entfernen
`SpielerentwicklungPage.tsx`, Nav-Eintrag
`/spielerentwicklung` in `policy.NavFor`; `NavRoute route="/spielerentwicklung"` an
der Akte wird zu einer Capability-Prüfung. Persona-Fixture neu.

## Risiken
- DROP COLUMN auf `members`: vorab alle Lesestellen von `position` umstellen
  (Kader-Handler, Mitgliederliste mit Sortierung/Filter, Export).
- Positionen werden für Leser der Mitgliedsdaten sichtbar, die sie heute nur im
  Profil sahen; bewusst so entschieden.
