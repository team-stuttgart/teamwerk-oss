# Termine: Treffzeit, Kalender-Sprung, H4A-Import

> Nicht per `@` importiert — lesen, bevor du hier arbeitest: `internal/games` (Treffzeit, H4A-Import), `internal/timez`, `KalenderPage`, `calendarLink`, `internal/h4aimport`.

## Gotchas

**Spiel-Treffzeit (`games.meet_offset_minutes`/`meet_place`, Migration `073`, `spiel-treffpunkt`):** Die Treffzeit ist **kein Uhrzeit-Feld**, sondern der Abstand in Minuten **vor** dem Anwurf (`0..720`, `NULL` = keine). Der Kalender-Dialog (`GameInfoEditor`) pflegt direkt den Abstand („Treffen vor Anwurf“, Eingabe wie bei den Diensttyp-Versätzen: `1h 30min`, `meet_offset_minutes` im Request und in jeder Spiel-Antwort); `PUT /api/games/{id}/meeting` nimmt alternativ weiter eine Uhrzeit (`meet_time`) an und rechnet sie gegen den **gespeicherten** Anwurf um; gelesen wird immer `Anwurf − Abstand`. Dadurch zieht jede Anwurf-Verlegung (Bearbeiten, H4A-Import, der nur `time` schreibt) die Treffzeit mit, ohne dass ein Schreibpfad auf `games.time` von ihr wissen muss — ein neuer Pfad, der `time` ändert, braucht deshalb **nichts** nachzuziehen. Die Umrechnung steht **nur** in `timez.MeetTime` (Foundation, damit `games`, `calendar`, `dashboard`, `scheduler` sie teilen); sie liefert auch das Datum, weil eine Verlegung das Treffen vor 00:00 des Spieltags schieben kann (`meet_date`, Anzeige „(Vortag)"). Kein SQL-Ausdruck wie `time(g.time, '-' || … || ' minutes')` — der verliert den Tageswechsel. Der Ort existiert nur mit Treffzeit (`400 meet_place_without_time`). Die Änderungs-Push läuft gebündelt über `pending_game_meeting_push` und meldet den **Netto-Unterschied**: `prev_offset`/`prev_place` halten den Stand **vor der ersten** Änderung des 5-Minuten-Fensters (der Upsert überschreibt sie nicht); eine innerhalb des Fensters zurückgenommene Korrektur löst nichts aus, eine entfernte Treffzeit meldet „Treffzeit entfällt". Der Meldungstext entsteht erst beim Senden aus dem aktuellen Stand. Erinnerungen (24 h/3 h) nennen die Treffzeit, feuern aber weiter am Anwurf. Live-Update ist das bestehende Ereignis `games`, kein eigener Name. Rechte teilt sich die Route mit dem Hinweistext (`canEditGameInfo`).

**Kalender-Sprung (`/kalender?date=…&focus=<game|training>-<id>`, `kalender-sprung`):** `/termine` und `/dienste` springen über `calendarLink` in den Kalender; `KalenderPage` öffnet nach den Erstdaten den Termin-Dialog und entfernt `focus` per `replace` wieder (ein Ref verhindert erneutes Öffnen nach SSE-Reloads). **Die Spieleliste des Kalenders ist unvollständig:** er lädt `GET /api/games?limit=500`, `ListGames` deckelt aber per `httpx.Paging(r, 50, 200)` auf 200 und sortiert ab Saisonbeginn — in einer Saison mit mehr als 200 sichtbaren Terminen fehlen die späten Spiele im Gitter (offener Befund, nicht durch diesen Change behoben). Der Fokus umgeht das mit einem Einzelabruf (`GET /api/games/{id}` bzw. `/api/training-sessions/{id}`). Die Spiel-Einzelroute trägt **keine** `slot_count`/`filled_count`/`total_count` — ein so nachgeladenes Spiel zeigt im Dialog „In Diensten öffnen“ gesperrt.

**H4A-Spielimport (fremde Zugangsdaten):** `internal/h4aimport` (Client + HTML-Parser, reine Foundation) + `internal/games/h4aimport_handler.go` (die beiden HTTP-Routen, weil `apply` den unexportierten `runAutoRegen` braucht). Der Import ist die **einzige Stelle im System, an der TeamWERK ein fremdes Passwort entgegennimmt** — gegenläufig zum Zero-Knowledge-Kurs beim Rest und deshalb hart eingegrenzt: Zugangsdaten kommen **nur** im `preview`-Request, werden **nie geloggt, nie persistiert** (kein DB-Feld, keine Datei, kein Cache) und leben serverseitig nur für die Dauer des Requests; ausgehende Requests **nur über HTTPS**; Login-Fehler antwortet generisch (`{"error":"h4a_login_failed"}`, HTTP 502) ohne H4A-Interna. Der Test `TestPreviewH4A_CredentialsWerdenNichtPersistiertOderGeloggt` prüft das mechanisch (Log-Buffer + vollständiger DB-Scan, inkl. Poison-Sanity für den Scanner). Im Frontend wird das Modal nur im geöffneten Zustand gemountet, damit die Eingaben mit dem Unmount verschwinden. **Kein Cron/Unattended-Login** — der Import ist immer admin-getriggert (auch aus ToS-Gründen, siehe `docs/agent/10-deployment.md`).
**Zwei Phasen:** `preview` (liest H4A, schreibt nichts → steht mit Begründung in der `broadcastAllowlist`) liefert einen self-contained Plan; `apply` (ohne Zugangsdaten, ohne H4A-Zugriff) re-validiert **jede** Zeile gegen die DB und schreibt. Anker der Idempotenz ist `games.external_id` = BWHV-Spielnummer; **Löschungen werden nie abgeleitet** (ein im Abruf fehlendes Spiel heißt nicht „abgesagt", die Auslosung wächst über die Saison). Vor dem ersten Lauf trägt kein Bestandsspiel eine `external_id` — deshalb markiert `markPossibleDuplicate` handangelegte Spiele mit gleichem Datum + Gegner als Dublettenkandidat, statt stumm daneben zu schreiben. `apply` macht **einen** Broadcast und **einen** `runAutoRegen` über die Vereinigungsmenge aller Datumsfenster (146 Einzel-`CreateGame` wären ein Push-/SSE-/Regen-Sturm) und unterdrückt Spieler-Pushes bewusst.
**Sprödigkeit:** `edit.php` liefert keine API, sondern eine HTML-Tabelle in einer xajax-JSON-Hülle; jeder xajax-Wert braucht das `S`-Typ-Präfix (Sonderzeichen zusätzlich CDATA), sonst antwortet H4A leer. Der Parser ankert auf `<tr id="game<n>">` (die Zeilen sind nicht sauber geschlossen und enthalten eine verschachtelte Tabelle) und **fehlt lieber laut** („Format geändert?") als still Teilergebnisse zu liefern. Regressionsschutz ist die eingecheckte Fixture `internal/h4aimport/testdata/` — **kein** Live-Abruf im Test. Sichtbarkeit des Import-Buttons hängt an der Capability `import_games` (Vorstand/Admin), bewusst enger als `manage_games`.

## H4A-Import: Betriebsvorbehalte

**ToS (vor Produktivnahme klären):** Der Import meldet sich mit den Zugangsdaten des
geteilten Vereins-Accounts server-seitig bei Handball4All an und liest `edit.php`.
Automatisierter Login-Zugriff kann die H4A-Nutzungsbedingungen berühren. Die gewählte
Form ist die mildeste (**admin-getriggert, kein Cron, kein Dauer-Polling**) — vor dem
ersten produktiven Lauf trotzdem kurz mit BWHV/H4A abstimmen. Kein Rechtsrat, nur ein
festgehaltener Vorbehalt aus `openspec/changes/h4a-import/design.md` §2.

**Vor dem ersten Lauf auf Prod:**
1. Hallenliste unter `/veranstaltungsorte` neu importieren — erst dadurch bekommen die
   Bestands-Venues ihre `hall_number`, über die der Spielimport den Spielort auflöst.
   Den ausgewiesenen Report (zugeordnet / mehrdeutig / ohne Treffer) mit der lokalen
   Verifikation abgleichen; Abweichungen sind unkritisch (fail-safe: unsichere Zeilen
   bleiben NULL), sagen aber, wie viel Handarbeit im Diff anfällt.
2. Aktive Saison muss gesetzt sein (`/admin/saisons`) — `apply` antwortet sonst HTTP 400.
3. Manuell gepflegte Bestandsspiele tragen keine `external_id`. Der erste Import meldet
   sie als **mögliche Dubletten**; diese Zeilen im Modal prüfen und ggf. abwählen, statt
   sie blind zu übernehmen.

**Der Vereins-Account ist geteilt.** Der Server sieht das Passwort transient (er stellt den
H4A-Request), speichert es aber nirgends. Diese Modellgrenze muss dem Vorstand bewusst
sein — sie ist bewusst schwächer als der Zero-Knowledge-Kurs bei den Bankdaten.
