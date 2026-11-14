# Tasks

## 1. Schema, Rechte-Block, Funktionseigenschaft

- [x] 1.1 Migration `096_kinderschutz.up.sql`/`.down.sql` (vorher `ls internal/db/migrations/` prüfen, höchste ist `095`): Spalte `club_functions.child_protection_required` samt `trainer`-Seed, Tabellen `child_protection_records` (mit CHECK für das Führungszeugnis) und `child_protection_presence`, Settings-Schlüssel, Seed `kinderschutz: write` für vereinsweite Funktionen mit `mitglieder: write` (D1). Verifikation: `internal/db/migration_096_test.go` prüft Up/Down/Up, den `trainer`-Seed, den Block-Seed (`mitglieder: write` ja, `read` nein, Mannschaftsfunktion nein) und dass der CHECK ein Führungszeugnis ohne `issued_on` ablehnt.
- [x] 1.2 Block `Kinderschutz` im Katalog (`HasRead=true`, `TeamCapable=false`, `SensitiveFrom=Read`), `rights.SeedGrant`, Personas und `web/src/test/personaRights.generated.json` nachziehen. Verifikation: `go test ./internal/rights/... ./internal/clubfunctions/...` (Pflegefunktion vergibt `read` → 403, Mannschaftsfunktion verleiht nichts).
- [x] 1.3 Funktionseigenschaft `child_protection_required` in `internal/clubfunctions` (lesen, anlegen, ändern) und in `checkEdit` als Eigenschaft (`errProperties` für Nicht-Admins). Verifikation: Tests „admin setzt Eigenschaft → 200“, „Pflegefunktion ohne admin → 403“.
- [x] 1.4 Capabilities `child_protection_read`/`_write` und Nav-Eintrag „Kinderschutz“ in `internal/policy/rules.go`. Verifikation: Policy-Test: Vorstand (Seed) hat beide und den Nav-Eintrag, Trainer keins von beidem.

## 2. Domäne `internal/childprotection`

- [x] 2.1 Package anlegen, im Arch-Test als Domain klassifizieren; `requiredMembersSQL` (D2) und `Compute` (D3) mit fester Uhr. Verifikation: Tabellen-Tests für `Compute` (fehlt, gültig, bald fällig an der 56-Tage-Grenze, abgelaufen, unbefristet, jüngster Eintrag gewinnt, Bezugsdatum Ausstellung beim Führungszeugnis) und ein DB-Test für die Pflicht (Trainer ja, ausgetreten nein, archivierte Funktion nein, Funktion ohne Eigenschaft nein).
- [x] 2.2 Einstellungen `GET`/`PUT /api/settings/child-protection`. Verifikation: Tests 200 mit Vorgaben, PUT 204 + Broadcast, 400 bei -1/121, 403 ohne Recht.
- [x] 2.3 `POST /api/members/{id}/child-protection` und `DELETE /api/child-protection/records/{id}`. Verifikation: Tests 201 (Schulung, Führungszeugnis), 400 (ohne `issued_on`, ohne `no_relevant_entry`, Ausstellung nach Einsicht, Zukunftsdatum, unbekannte Art), 403 ohne Schreibrecht, 404 unbekanntes Mitglied bzw. unbekannter Eintrag, 204 beim Löschen und neuer Status aus dem verbleibenden Eintrag.
- [x] 2.4 `GET /api/child-protection` (`?open=1`) und `GET /api/members/{id}/child-protection`. Verifikation: Tests mit Leserecht (alle Pflichtigen, vier Arten), `open=1` filtert vollständig gültige heraus, 403 ohne Recht für die Übersicht, 404 für den fremden Verlauf ohne Recht.
- [x] 2.5 `GET /api/me/child-protection`. Verifikation: Tests „pflichtiger Trainer sieht vier Arten ohne `recorded_by`“, „Spieler ohne Einträge → `required: false`, leere Liste“, „Nutzer ohne Mitglied → `required: false`“.
- [x] 2.6 Routen im Router (D4). Tier-Matrix und Objektrechte-Matrix ergänzen (Fixture: Mitglied von B, Aufruf als A ohne Recht → 404; Eintrag von B löschen als A ohne Recht → 403). Verifikation: `go test ./internal/permissions/... ./internal/arch/...` grün inkl. Broadcast-Gate und `TestEveryBlockHasCheck`.

## 3. Löschfrist

- [x] 3.1 `childprotection.SchedulerJob` (D5) mit Tagesmarker, eingehängt in `cmd/teamwerk/main.go`. Verifikation: Test mit fester Uhr: Funktion abgegeben + 6 Monate + 1 Tag → Führungszeugnis weg, andere Arten da; durchgehend pflichtig → bleibt; nach 4 Monaten wieder pflichtig → bleibt; Mitglied mit Führungszeugnis ohne Presence → Frist beginnt mit dem Lauf; zweiter Lauf am selben Tag tut nichts.

## 4. Frontend

- [x] 4.1 Typen, API-Helfer, Fehlertexte (das Backend nutzt nur die generischen Codes `validation`/`not_found`, die `errors.ts` schon übersetzt; keine neuen Domänen-Codes), Capabilities als Strings über `hasCapability`. Verifikation: `pnpm -C web test` (errors-Test).
- [x] 4.2 `KinderschutzPage.tsx` (lazy-Route `/kinderschutz`, Nav-Eintrag): Übersicht mit Tabelle bzw. `MobileCard`, Filter „nur offene“, Status-Icons, `useLiveUpdates('child-protection')`. Verifikation: Vitest (Darstellung der vier Status, Filter sendet `open=1`, ohne `child_protection_write` keine Erfassen-Aktion).
- [x] 4.3 Modal „Nachweise“ mit Verlauf, Formular (Führungszeugnis-Felder, Hinweis bei Ausstellung > 3 Monate vor Einsicht), Löschen; Einstellungskarte Gültigkeiten. Verifikation: Vitest für gesendeten Body je Art, Hinweis, Fehleranzeige 400. Gates `buttonStyles`/`typography`/`designTokens`/`matchday` grün.
- [x] 4.4 Karte „Kinderschutz“ in `ProfilePage.tsx` (nur lesend) und Checkbox in `ClubFunctionsPage.tsx`. Verifikation: Vitest „Karte nur bei `required` oder Einträgen“, „Checkbox nur für admin bedienbar“.

## 5. Doku und Abschluss

- [ ] 5.1 Doku: Domänen-Gotcha `docs/agent/domains/kinderschutz.md` (Pflicht über Eigenschaft, kein Upload des Führungszeugnisses, Löschfrist, Statusberechnung) mit Index-Zeile in `06-gotchas.md`, Katalogzahl in `03-go.md` (19 Blöcke), Backup-Hinweis in `10-deployment.md`, Benutzerhandbuch-Abschnitt. Verifikation: Diff-Review, PII-Hook grün (nur Pseudonyme).
- [ ] 5.2 Gesamtprüfung `/verify-change` (Build, `make test`, Lint, `pnpm -C web build/test/lint`, `openspec validate kinderschutz-nachweise`). Verifikation: alle Schritte grün.
