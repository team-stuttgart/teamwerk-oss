# Tasks

## 1. Schema und Rechte-Block

- [ ] 1.1 Migration `099_spielerentwicklung.up.sql`/`.down.sql` (vorher `ls internal/db/migrations/` prüfen, höchste ist `098`): Tabellen aus D1, Startkompetenzen, Block-Seed aus `training: write`. Verifikation: `internal/db/migration_099_test.go` prüft Up/Down/Up, sieben Startkompetenzen, Seed (`training: write` → `spielerentwicklung: write`, `training: read` → nichts, vorhandener Eintrag bleibt), CHECK lehnt Wert 11 ab, Löschen einer Kompetenz mit Rundenbezug scheitert am FK.
- [ ] 1.2 Block `Spielerentwicklung` im Katalog (`HasRead=true`, `TeamCapable=true`, `SensitiveFrom=Read`), `rights.Seed` für `trainer` und `sportliche_leitung`, Personas und `web/src/test/personaRights.generated.json`. Verifikation: `go test ./internal/rights/... ./internal/clubfunctions/... ./internal/auth/...` (Seed deckungsgleich, Pflegefunktion vergibt `read` → 403, `TestToken_Groesse` grün oder Rückfrage an den Nutzer).
- [ ] 1.3 Capabilities `player_development_read`/`_write`, `competencies_manage` und Nav-Eintrag in `internal/policy/rules.go`. Verifikation: Policy-Test: Trainer (Seed) hat read/write und Nav, nicht `competencies_manage`; sportliche Leitung alle drei; Vorstand und Spieler keins.

## 2. Domäne `internal/development`

- [ ] 2.1 Package anlegen, im Arch-Test als Domain klassifizieren; `access.go` (D3) und `aggregate.go` (D5). Verifikation: Tabellen-Tests für Aggregation (Durchschnitt je Kompetenz, Gesamt als Mittel der Kompetenzmittel, leere Werte, Filter auf Bewertenden, jüngste abgeschlossene Runde) und DB-Tests für `memberAccess` (Kader der aktiven Saison ja, Vorsaison nein, erweiterter Kader ja, vereinsweit ja).
- [ ] 2.2 Kompetenzen: `GET/POST /api/competencies`, `PUT /api/competencies/order`, `PUT/DELETE /api/competencies/{id}`. Verifikation: Tests aus dem Proposal (`TestCompetencies_*`), Broadcast `player-development`.
- [ ] 2.3 Runden: `GET /api/player-development/kader`, `GET/POST /api/kader/{id}/development-rounds`, `GET/PUT/DELETE /api/development-rounds/{id}`. Verifikation: `TestDevKader_*`, `TestRounds_*` inkl. Einfrieren (archivierte Kompetenz nach Anlage bleibt in der Runde), 409 für Übungsgruppe nach Rechteprüfung, 409 ohne aktive Kompetenz.
- [ ] 2.4 Bewertung: `GET /api/development-rounds/{id}/players/{memberId}`, `PUT …/assessment`. Verifikation: `TestAssessment_*` inkl. „zweiter Bewertender ändert nicht die erste Spalte“, „leere Bewertung zieht zurück“, „Spieler im erweiterten Kader bewertbar“.
- [ ] 2.5 Spieler: `GET /api/members/{id}/development`, `PUT /api/members/{id}/development-profile`. Verifikation: `TestMemberDev_*`, `TestDevProfile_*` (drei Positionen, doppelte → 400, letzter Bearbeiter gesetzt).
- [ ] 2.6 Routen im Router (D4), Handler in `app.Handlers` und `cmd/teamwerk/main.go`. Tier-Matrix und Objektrechte-Matrix ergänzen (Runde/Kader/Mitglied von B, Aufruf als Trainer A → 404). Verifikation: `go test ./internal/permissions/... ./internal/arch/...` grün inkl. Broadcast-Gate, `TestEveryBlockHasCheck`, `TestNoClubFunctionNamesInCode`.

## 3. Frontend

- [ ] 3.1 Typen und API-Helfer (`web/src/lib/playerDevelopment.ts`), Fehlertexte für `round_closed`, `competency_in_use`, `competency_duplicate`, `no_competencies`, `practice_group` in `errors.ts`. Verifikation: `pnpm -C web test` (errors-Test).
- [ ] 3.2 `SpielerentwicklungPage.tsx` (lazy-Route, Nav über `navRoutes`): Kaderwahl, Tab Runden (anlegen, abschließen/öffnen, löschen mit Bestätigung), Tab Spieler. Verifikation: Vitest (ohne `player_development_write` keine Anlage, geschlossene Runde zeigt Stempel).
- [ ] 3.3 Bewertungsmatrix (Desktop-Tabelle, Mobile-Karten): eigene Spalte bearbeitbar, andere lesend, Durchschnitte live, Speichern sendet nur gesetzte Werte. Verifikation: Vitest für gesendeten Body, Sperre in geschlossener Runde, Anzeige der Durchschnitte mit Komma.
- [ ] 3.4 Tab Kompetenzen (nur `competencies_manage`): anlegen, bearbeiten, sortieren, archivieren, löschen mit 409-Hinweis. Verifikation: Vitest für Reihenfolge-Body und 409-Hinweis.
- [ ] 3.5 `SpielerEntwicklungDetailPage.tsx`: Entwicklungsprofil (Formular mit drei Positions-Selects, Wurfhand, Texten), SVG-Verlauf, Filter Bewertender, Kompetenzbalken, Vergleich, Beobachtungen, `useLiveUpdates('player-development')`. Verifikation: Vitest (Diagramm-Punkte je Runde, offene Runde markiert, Formular nur mit `can_write`); Gates `buttonStyles`/`typography`/`designTokens`/`matchday` grün.

## 4. Doku und Abschluss

- [ ] 4.1 Doku: Domänen-Gotcha `docs/agent/domains/spielerentwicklung.md` (Bewertender = Konto, eingefrorene Kompetenzen, Zugriff über aktive Saison, Gesamtdurchschnitt) mit Index-Zeile in `06-gotchas.md`, Katalogzahl in `03-go.md` (20 Blöcke), Abschnitt im Benutzerhandbuch. Verifikation: Diff-Review, PII-Hook grün (nur Pseudonyme).
- [ ] 4.2 Gesamtprüfung `/verify-change` (Build, `make test`, Lint, `pnpm -C web build/test/lint`, `openspec validate spielerentwicklung`). Verifikation: alle Schritte grün.
