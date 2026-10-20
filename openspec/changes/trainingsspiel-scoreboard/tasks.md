## 1. Datenbank

- [x] 1.1 Migration `087_trainingsspiel_scoreboard.up/.down.sql` (vorher `ls internal/db/migrations` auf die nächste freie Nummer prüfen): `games.is_training`, `duty_types.grants_scoreboard`, Tabellen `game_scoreboards` (operator, `operator_seen_at`, Namen, `clock_running_since`), `scoreboard_periods`, `scoreboard_events` (inkl. `seq`, `undone`), alle mit `ON DELETE CASCADE` auf `games`. Verifikation: `make migrate-up` und `make migrate-down` laufen; Test lädt das Schema und prüft die CHECK-Constraints.

## 2. Trainingsspiel-Kennzeichen (games)

- [x] 2.1 `internal/games`: `is_training` in Create/Update/Liste/Detail lesen und schreiben, `generisch` + Kennzeichen → 400, Feld in allen Spiel-Antworten. Verifikation: Tests Happy-Path (anlegen/ändern, Dienste werden wie bei Heimspiel erzeugt) und Fehlerfall (400) grün.
- [x] 2.2 `GameEditModal`: Schalter „Trainingsspiel“ mit Erklärung, nur für Heim/Auswärts. Verifikation: Vitest für Sichtbarkeit und gesendetes Feld.
- [x] 2.3 Stempel „Trainingsspiel“ in Kalender, Terminliste und Kopf-Tag der Detailseite (`Stamp`, Marker für matchday). Verifikation: Vitest; Bildpaar via `make ui-vergleich FILTER=…`.

## 3. Auswertungen ausschließen

- [x] 3.1 Inventur: jede Abfrage auf `games` in `attendance`, `dutyfairness`, `dashboard`, `absences`, `gamestats` (Verknüpfung `games`), `matchreports`, `calendar`, `carpooling`, `scheduler` als „Auswertung“ oder „Planung“ klassifizieren und das Ergebnis in `design.md` unter Decisions eintragen. Verifikation: Liste vollständig, jede Abfrage hat ein Urteil.
- [x] 3.2 `AND g.is_training = 0` in allen als Auswertung eingestuften Abfragen; Tests je Package: Trainingsspiel erhöht weder Spielzahl noch Quote noch Dienst-Bilanz. Verifikation: `go test ./internal/attendance/... ./internal/dutyfairness/... ./internal/dashboard/...` grün.
- [x] 3.3 Arch-Test `internal/arch/training_games_test.go` (Allowlist mit Begründung, Verwaist-Check, Poison-Test). Verifikation: `go test ./internal/arch/...` grün, Poison-Test beweist, dass der Filter fehlend gemeldet wird.

## 4. Dienst-Merkmal Zeitnehmer

- [x] 4.1 `internal/duties`: `grants_scoreboard` in Diensttyp lesen/anlegen/ändern (Spiegel von `grants_video_upload`); Diensttyp-Formular im Frontend mit Schalter. Verifikation: Handler-Tests (Happy-Path, 400/403) und Vitest für den Schalter.

## 5. Scoreboard-Backend

- [x] 5.1 Package `internal/scoreboard` anlegen, in `internal/arch` klassifizieren; `CanOperate` (Dienst am Spiel mit `grants_scoreboard`, Trainer via `CanInKader`, admin), Abschluss-Prüfung (`timez.Berlin`, `date[:10]`). Verifikation: Tabellentests für Recht und Abschluss (Spieltag/Folgetag/fremdes Spiel).
- [x] 5.2 Routen `GET`/`PUT /api/games/{id}/scoreboard`, Einrichten mit Vorbelegung aus dem Termin, Abschnittsliste (Validierung der Dauer). Verifikation: Tests Happy-Path und 400/403/404; 404 bei `is_training = 0`.
- [x] 5.3 Ereignis-Routen (`POST …/events`, `DELETE …/events/{eventId}`), Arten `goal`, `seven_m_goal`, `seven_m_miss`, `yellow`, `two_min`, `red`, `blue`, `timeout`; Stand aus nicht zurückgenommenen `goal`/`seven_m_goal`, 7m-Bilanz und Zähler je Seite in der Antwort, `seq`. Verifikation: Tests Tor, 7m getroffen (Stand +1), 7m nicht getroffen (Stand unverändert), je Karte/Strafe, Rückgängig für jede Art, ungültige Art/Seite (400), Fremdobjekt (404).
- [x] 5.4 Bediener-Sperre (`operator_*`, 10 min, 409, `POST …/claim`). Verifikation: Tests zweiter Bediener (409), Übernahme, Ablauf.
- [x] 5.5 `h.hub.Broadcast("scoreboard-changed")` in jeder Mutation, Routen in `internal/app/router.go`, Eintrag in Objektrechte-Matrix (Fixture) und ggf. `broadcastAllowlist` nicht nötig. Verifikation: `go test ./internal/arch/... ./internal/permissions/...` grün; Test, dass kein `notify.Send`/Event-Log entsteht.
- [x] 5.6 Bedienrecht in der Antwort: `GET …/scoreboard` liefert `can_operate`/`can_take_over` (das Spiel-Detail liefert `is_training`, Task 2.1; `games` darf `scoreboard` nicht importieren). Verifikation: Handler-Test für Zeitnehmer, Trainer, admin (true) und Mitglied (false).

## 6. Scoreboard-Frontend

- [x] 6.1 API-Client und Hook `useScoreboard` (Laden, `useLiveUpdates('scoreboard-changed')`, Ereignis-Puffer mit Nachsenden bei Funkloch). Verifikation: Vitest mit gemocktem `api`.
- [x] 6.2 `ScoreboardPanel` auf der Detailseite: Lesesicht für alle, „Tafel öffnen“/„Abschnitte ändern“ nur mit `can.operate_scoreboard`, ersetzt bei Trainingsspielen die Spielbericht-Zone (kein „noch kein Spielbericht“-Hinweis). Verifikation: Vitest für beide Sichten; Bildpaar matchday.
- [x] 6.3 `ScoreboardPage` (`/termine/spiel/:id/tafel`) als Vollbild: Spieluhr lokal, Tor, 7m getroffen/nicht getroffen, Gelb, 2 min, Rot, Blau, Timeout, Zähler je Seite, Rückgängig, Abschnitt weiter, Wake Lock, 409-Meldung mit Übernahme-Knopf. Verifikation: Vitest für Uhr/Tor/409; Design-Token-, Typografie- und Button-Gates grün.
- [x] 6.4 Konfig-Blatt mit der gemeinsamen `Sheet`-Komponente (abgedunkelter Hintergrund wie die Absage in 1.2; außerhalb des dunklen Tafel-Containers rendern, sonst erbt der Inhalt weiße Schrift): Vorlagen, beliebig viele Abschnitte, Mannschaftsnamen. Verifikation: Vitest für Vorlage und Hinzufügen.
- [x] 6.5 E2E (Playwright, klein): Zeitnehmer erfasst ein Tor, zweite Sitzung sieht es live. Verifikation: `make test-e2e` für diesen Fall grün.

## 7. Abschluss

- [ ] 7.1 Dokumentation: `docs/agent/domains/` um `scoreboard.md` ergänzen und im Index von `06-gotchas.md` verlinken (Flag statt Typ, Auswertungs-Filter, Abschluss abgeleitet, Sperre); Benutzerhandbuch-Abschnitt. Verifikation: `grep -r scoreboard docs/agent/` findet die Datei, Handbuch rendert.
- [ ] 7.2 `/verify-change` und `openspec validate trainingsspiel-scoreboard`. Verifikation: beide ohne Befund; pre-push-Gate lokal grün.
