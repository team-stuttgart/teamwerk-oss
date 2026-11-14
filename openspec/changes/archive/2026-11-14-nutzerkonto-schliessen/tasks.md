# Tasks

## 1. Schema und Rechte-Block

- [x] 1.1 Migration `095_users_closed.up.sql`/`.down.sql` anlegen (vorher `ls internal/db/migrations/` prüfen: höchste Nummer ist `094`). Inhalt: `closed_at`, `closed_by`, `anonymization` (CHECK), `pseudonym` mit Partial-Unique-Index, Seed `konten_schliessen: write` für vereinsweite Funktionen mit `nutzer: write` (Muster `080`). Verifikation: `make migrate-up && make migrate-down && make migrate-up` lokal grün; Migrationstest in `internal/db` prüft den Seed (Funktion mit `nutzer: write` bekommt den Block, ohne bekommt sie ihn nicht).
- [x] 1.2 Block `KontenSchliessen` in `internal/rights/catalog.go` (`HasRead=false`, `TeamCapable=false`, `SensitiveFrom=Write`), Seed S1 in `rights.SeedGrant`/Testpersonas nachziehen. Spec `funktionsrechte`: Katalog-Liste. Verifikation: `go test ./internal/rights/... ./internal/clubfunctions/...`. Tests: `read`-Stufe → 400, Pflegefunktion ohne admin vergibt → 403, Mannschaftsfunktion verleiht nichts. `TestEveryBlockHasCheck` wird erst mit 2.4 grün.
- [x] 1.3 Capability `close_users` in `internal/policy/rules.go` und `web/src` (Capability-Typ). Verifikation: Policy-Test „vorstand (Seed) hat `close_users`, trainer nicht“.

## 2. Konto schließen (Backend)

- [x] 2.1 `internal/auth/close.go`: `closeUser(ctx, tx, targetID, actorID)` setzt `closed_at`, `closed_by`, `can_login=0` und löscht Refresh-/Reset-/E-Mail-Änderungs-/Einladungs-Tokens, Push-Abos, Kalender-Token und künftige Dienst-Zuteilungen (D2). Verifikation: Unit-Test mit `testutil.NewDB` prüft jede Tabelle sowie vergangene vs. künftige Dienste.
- [x] 2.2 Handler `CloseUser` (`POST /api/users/{id}/close`) mit der Prüfreihenfolge aus D7, `httpx.WriteError`, Broadcast `users`, `permissions-changed` an das Ziel, `slog.Warn`. Verifikation: Tests `TestCloseUser_OK` (204, Konto geschlossen, Mitglied unverändert), `_Unauthorized` (403 ohne Block), `_NotFound` (404), `_Self` (400), `_AdminByNonAdmin` (403), `_AlreadyClosed` (409 `account_closed`), `_InvalidLevel` (400).
- [x] 2.3 Zugang sperren: Login (E-Mail und Login-Name), Refresh, Passwort-Reset-Anforderung und -Einlösung, `UpdateUser`-Aktivierung, Kinder-Konto-Aktivierung prüfen `closed_at IS NULL`. Verifikation: Tests „Login nach Schließen → 401“, „Refresh mit altem Cookie → 401“, „Reset-Mail wird nicht versandt, Antwort identisch“, „Aktivierung eines geschlossenen Kontos → 409“, „neues Konto mit gleicher E-Mail → 201“. iCal-Feed eines geschlossenen Kontos → 404 (Test in `internal/calendar`).
- [x] 2.4 Route in `internal/app/router.go` in eigener Gruppe `RequireClubPermission(rights.KontenSchliessen, rights.Write)`. Tier-Matrix (`matrix_test.go`) und Objektrechte-Matrix (`object_matrix_test.go`, Fixture: Konto von B, Aufruf als A ohne Block → 403) ergänzen. Verifikation: `go test ./internal/permissions/... ./internal/arch/...` grün, inkl. Broadcast-Gate und `TestEveryBlockHasCheck`.

## 3. Geschlossene Konten aus Empfängern und Auswahllisten

- [x] 3.1 `notify.Send` filtert geschlossene Empfänger vor dem Event-Log. `TeamAudience`, `ClubAudience` und `rights.UsersWith` filtern ebenfalls. Verifikation: Test in `internal/notify`: geschlossenes Konto bekommt weder `user_events`-Zeile noch Push-Double-Aufruf (`background.Wait()` vor der Prüfung).
- [x] 3.2 Scheduler-Mailpfade (`internal/scheduler/scheduler.go`, Dienst-Erinnerungen) schließen geschlossene Konten aus. Verifikation: Scheduler-Test mit Mailer-Double, kein Versand an ein geschlossenes Konto.
- [x] 3.3 Picker und Listen: `UsersPicker`, Chat-Kontakte (`/api/chat/users`), Mitteilungs-Empfänger, Dienst-Zuteilungs-Auswahl schließen `closed_at IS NOT NULL` aus. Verifikation: je Route ein Test, dass das geschlossene Konto fehlt.
- [x] 3.4 Chat: Direktnachricht an geschlossenes Konto → 409 `account_closed`. Lesebestätigungs-Zähler ignorieren geschlossene Mitglieder. Verifikation: Tests in `internal/chat` (Senden 409, Zähler „gelesen von alle“ ohne das geschlossene Konto).
- [x] 3.5 `GET /api/users` liefert `closed_at`, `anonymization`, filtert `?status=open|closed|all` (Default `open`). Verifikation: Test Default ohne geschlossene, `closed` nur geschlossene, ungültiger Wert → 400.

## 4. Datenreduktion (Backend)

- [x] 4.1 `reduceUser` Stufe `pseudonym`: Personenfelder leeren, Konto-Tabellen löschen (D5), Kürzel mit `crypto/rand` und Kollisionsschleife, Name „Ehemaliges Mitglied #XXXX“. Rückgabe der zu löschenden Dateien. Verifikation: Unit-Test prüft Felder, Tabellen, zwei Konten → verschiedene Kürzel, Kürzel bleibt bei erneutem Lesen gleich.
- [x] 4.2 Chat-Teil von `reduceUser` (D6): Texte durch Platzhalter ersetzen, `deleted_at` setzen, Bilder (`message_media`, `messages.media_id`, `media`) und Umfrage-Labels entfernen; Stimmen, Reaktionen, `reply_to_id`, Lesestände bleiben. Verifikation: Tests „kein Originaltext mehr in `messages`, auch bei vorher gelöschten“, „Antwort eines anderen bleibt mit Text“, „ungelesen-Zähler anderer unverändert“, „Suche findet das Wort nicht“, „Medien-Route des Bildes → 404“.
- [x] 4.3 Stufe `anonym`: zusätzlich Kürzel löschen, Name „Ehemaliges Mitglied“, `members.user_id = NULL`, `family_links` des Elternkontos löschen. Verifikation: Test „Mitglied ohne Konto, Stammdaten gleich“, „Kinder ohne dieses Elternteil, sonst unverändert“.
- [x] 4.4 `CloseUser` ruft bei Stufe ≠ `none` `reduceUser` in derselben Transaktion auf. Dateien werden nach dem Commit über `background.Go` gelöscht, Chat-Events an die betroffenen Konversationen über den Chat-Hub gesendet. Verifikation: `TestCloseUser_Pseudonym`/`_Anonym` (End-to-End über HTTP), Datei nach `background.Wait()` weg.
- [x] 4.5 Handler `AnonymizeUser` (`POST /api/users/{id}/anonymize`), Route in derselben Gruppe, Matrix-Einträge. Verifikation: Tests OK `none→pseudonym`, OK `pseudonym→anonym`, 409 bei Senkung/Gleichstand (`anonymization_not_higher`), 409 offenes Konto (`account_not_closed`), 403 ohne Block, 404 unbekannt, 400 ungültige Stufe.

## 5. Frontend

- [x] 5.1 Typen und Fehlertexte: `closed_at`, `anonymization` im Nutzer-Typ; `account_closed`, `account_not_closed`, `anonymization_not_higher` in `web/src/lib/errors.ts`. Verifikation: `pnpm -C web test` (errors-Test deckt neue Codes ab).
- [x] 5.2 `AdminUsersPage.tsx`: Filter-Chip offen/geschlossen/alle in der Kopfzeile (`HEADER_CTRL`), Badge für geschlossene/pseudonymisierte/anonymisierte Konten, Aktionsmenü nur mit `close_users`. Verifikation: Vitest „ohne Capability keine Aktion“, „Filter sendet `status`“, `useLiveUpdates('users')` lädt neu.
- [x] 5.3 Modal „Konto schließen“ (Wirkung, Radio der drei Stufen, Name eintippen, `BTN_DANGER` erst bei Übereinstimmung) und Modal „Daten reduzieren“ (nur höhere Stufen). Verifikation: Vitest für Freischaltung des Buttons, gesendeten Body und Fehleranzeige bei 409. Gates `buttonStyles`/`typography`/`designTokens` grün.

## 6. Doku und Abschluss

- [x] 6.1 Doku: `docs/agent/03-go.md` bzw. `06-gotchas.md` (Gotcha „Geschlossene Konten“: neuer Empfänger-, Picker- oder Mailpfad filtert `closed_at IS NULL`; `can_login` allein reicht nicht), `10-deployment.md` (Backups enthalten bis zur Rotation Klartext), Benutzerhandbuch-Abschnitt Nutzerverwaltung. Verifikation: Review des Diffs, keine echten Namen (PII-Hook grün).
- [x] 6.2 Gesamtprüfung: `/verify-change` (Build, `make test`, Lint, `pnpm -C web build/test/lint`, `openspec validate nutzerkonto-schliessen`). Verifikation: alle Schritte grün.
