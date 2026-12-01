# Tasks

## 1. Datenmodell

- [x] 1.1 Migration `098_dienst_motivation`: `duty_nudges`, Einstellungs-Seeds in `system_settings`, Rebuild `notification_preferences` und `user_events` (CHECK + `dienst_einladungen`), Bestand 1:1; Down rückwärts. Test `TestMigration098_Bestand`.
- [x] 1.2 `push.ValidCategories` und `DisplayCategories` um `dienst_einladungen`. Test in `prefs_test.go`.

## 2. Lauf (`internal/dutynudge`)

- [x] 2.1 `dutyfairness.Snapshot.AccountsOf(memberID)` (eigenes Konto + Eltern). Test.
- [x] 2.2 Einstellungen laden/speichern (`settings.go`) mit Validierung. Tests.
- [x] 2.3 Empfänger (`recipients.go`): Schwelle, Ausnahmen, Login-Fähigkeit, Abstand. Tests `TestRun_*`.
- [x] 2.4 Varianten (`variants.go`): Einladung, Countdown, Teamziel; Modus gezielt/zufällig. Tests.
- [x] 2.5 Lauf (`job.go`): Zeitfenster, Tagesmarker, `INSERT OR IGNORE`, `notify.Send` mit `NoEmail`; Texte ohne persönliche Zahl. `syncNotifyAllowlist`, Package in `arch_test.go` klassifizieren, `main.go` `AddJob`. Tests.

## 3. API

- [x] 3.1 `GET /api/duty-nudges/pending` (Authenticated). Tests Happy-Path, 401, Anzeige aus, ohne freien Dienst.
- [x] 3.2 `POST /api/duty-nudges/{id}/respond`. Tests 204, 404 fremd, 400 ungültig; Broadcast. Objektrechte-Matrix-Fixture.
- [x] 3.3 `GET`/`PUT /api/settings/duty-nudges` (`dienste_verwaltung: write`). Tests 200, 204, 400, 403. Tier-Matrix.

## 4. Frontend

- [x] 4.1 `lib/dutyNudges.ts`, Hook `useDutyNudges` (Start, Fokus, SW-Push, SSE `duty-nudges`). Vitest.
- [x] 4.2 `DutyNudgeModal` mit Karten Teamziel, Einladung, Countdown und Danke; in `AppShell` nach Ergebnis-Modal. Vitest: Varianten, Eintragen → Danke, Diesmal nicht.
- [x] 4.3 Matchday-Regeln für die Karten in `matchday.css`; Gates grün (Tokens, Typografie, Matchday).
- [x] 4.4 Profil: Gruppe „Dienst-Einladungen“ (Push/Anzeige). Vitest.
- [x] 4.5 Einstellungs-Tab „Dienst-Motivation“. Vitest.

## 5. Doku und Verifikation

- [x] 5.1 `docs/agent/domains/dienste.md` (Gotcha Dienst-Motivation), Index in `06-gotchas.md`, `04-api-db.md` (`user_events`-Kategorie).
- [x] 5.2 Screenshots klassisch/matchday (Sheet je Variante, Danke, Einstellungen, Profil) über `make ui-vergleich` und aufs vboard.
- [x] 5.3 `/verify-change`, `openspec validate dienst-motivation`.
