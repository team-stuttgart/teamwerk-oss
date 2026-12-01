# Tasks

## 1. Datenmodell

- [ ] 1.1 Migration `098_dienst_motivation`: `duty_nudges`, Einstellungs-Seeds in `system_settings`, Rebuild `notification_preferences` und `user_events` (CHECK + `dienst_einladungen`), Bestand 1:1; Down rückwärts. Test `TestMigration098_Bestand`.
- [ ] 1.2 `push.ValidCategories` und `DisplayCategories` um `dienst_einladungen`. Test in `prefs_test.go`.

## 2. Lauf (`internal/dutynudge`)

- [ ] 2.1 `dutyfairness.Snapshot.AccountsOf(memberID)` (eigenes Konto + Eltern). Test.
- [ ] 2.2 Einstellungen laden/speichern (`settings.go`) mit Validierung. Tests.
- [ ] 2.3 Empfänger (`recipients.go`): Schwelle, Ausnahmen, Login-Fähigkeit, Abstand. Tests `TestRun_*`.
- [ ] 2.4 Varianten (`variants.go`): Einladung, Countdown, Teamziel; Modus gezielt/zufällig. Tests.
- [ ] 2.5 Lauf (`job.go`): Zeitfenster, Tagesmarker, `INSERT OR IGNORE`, `notify.Send` mit `NoEmail`; Texte ohne persönliche Zahl. `syncNotifyAllowlist`, Package in `arch_test.go` klassifizieren, `main.go` `AddJob`. Tests.

## 3. API

- [ ] 3.1 `GET /api/duty-nudges/pending` (Authenticated). Tests Happy-Path, 401, Anzeige aus, ohne freien Dienst.
- [ ] 3.2 `POST /api/duty-nudges/{id}/respond`. Tests 204, 404 fremd, 400 ungültig; Broadcast. Objektrechte-Matrix-Fixture.
- [ ] 3.3 `GET`/`PUT /api/settings/duty-nudges` (`dienste_verwaltung: write`). Tests 200, 204, 400, 403. Tier-Matrix.

## 4. Frontend

- [ ] 4.1 `lib/dutyNudges.ts`, Hook `useDutyNudges` (Start, Fokus, SW-Push, SSE `duty-nudges`). Vitest.
- [ ] 4.2 `DutyNudgeModal` mit Karten Teamziel, Einladung, Countdown und Danke; in `AppShell` nach Ergebnis-Modal. Vitest: Varianten, Eintragen → Danke, Diesmal nicht.
- [ ] 4.3 Matchday-Regeln für die Karten in `matchday.css`; Gates grün (Tokens, Typografie, Matchday).
- [ ] 4.4 Profil: Gruppe „Dienst-Einladungen“ (Push/Anzeige). Vitest.
- [ ] 4.5 Einstellungs-Tab „Dienst-Motivation“. Vitest.

## 5. Doku und Verifikation

- [ ] 5.1 `docs/agent/domains/dienste.md` (Gotcha Dienst-Motivation), Index in `06-gotchas.md`, `04-api-db.md` (`user_events`-Kategorie).
- [ ] 5.2 Screenshots klassisch/matchday (Sheet je Variante, Danke, Einstellungen, Profil) über `make ui-vergleich` und aufs vboard.
- [ ] 5.3 `/verify-change`, `openspec validate dienst-motivation`.
