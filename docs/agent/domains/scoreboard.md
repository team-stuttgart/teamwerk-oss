# Trainingsspiel und Anzeigetafel

> Nicht per `@` importiert — lesen, bevor du hier arbeitest: `internal/scoreboard`, `games.is_training`, `ScoreboardPanel`/`ScoreboardPage`, jede Abfrage, die Spiele zählt. Spec: `openspec/specs/game-scoreboard`.

## Gotchas

**Trainingsspiel ist ein Flag, kein Termintyp:** `games.is_training` (Migration 087) hängt an einem normalen Heim-/Auswärtsspiel; Zusagen, Dienste, Aufstellung und Video-Dienst laufen unverändert. `event_type = 'generisch'` heißt „Sonstiges“ und ist **kein** Spiel: das Flag dort wird mit 400 (`training_not_for_generic`) abgelehnt, eine Umstellung auf `generisch` löscht es. Die Verbands-Seite (`SpielberichtPanel`, `bwhv_games`) bleibt unberührt, ein Trainingsspiel zeigt statt ihrer die Tafel.

**Auswertungen filtern, Planung nicht:** Wer Spiele **zählt oder wertet**, setzt `AND g.is_training = 0` (Anwesenheits- und Mitgliedsstatistik, offene Erfassungen, Erinnerung an die Erfassung, Dienst-Bilanz in `dutyfairness`). Wer **plant oder anzeigt** (Zusagen-Matrix, Dashboard, Abwesenheiten, Kalender, Dienstbörse), führt Trainingsspiele weiter. Es gibt keine zentrale Spiele-Abfrage: `internal/arch/training_games_test.go` meldet jede `FROM games`/`JOIN games`-Abfrage in `attendance`, `dutyfairness`, `dashboard`, `absences`, `gamestats`, `matchreports`, `scheduler` ohne `is_training`, außer sie steht mit Begründung in `trainingAllowlist` (Verwaist-Check und Poison-Test inklusive). Eine neue Abfrage zwingt also zur Entscheidung.

**Bedienrecht über den Dienst, nie über den Namen:** `duty_types.grants_scoreboard` (Vorbild `grants_video_upload`). `scoreboard.canOperate`: Dienst-Zuweisung (`assigned`/`fulfilled`, nicht `cash_substitute`) am **konkreten Spiel**, oder `spielbetrieb: write` vereinsweit, oder Trainer einer beteiligten Mannschaft. Das Recht kommt in `GET …/scoreboard` als `can_operate`/`can_take_over`; `games` und `scoreboard` sind getrennte Domänen und importieren sich nicht, deshalb steht es **nicht** im Spiel-Detail. Nicht beteiligte Nutzer und normale Spiele bekommen 404, nicht 403.

**Genau ein Bediener:** `game_scoreboards.operator_user_id` + `operator_seen_at` sind die Schreibsperre. Schreiben verlängert sie; hält ein anderer sie noch (10 Minuten, `operatorTTL`), antwortet jede Schreib-Route 409 `operator_busy`. `POST …/claim` übernimmt sie ausdrücklich. Die Sperre ist eine Zeile, keine Verbindung: eine zweite Sitzung desselben Nutzers teilt sie.

**Abgeschlossen ist abgeleitet:** `closedAt`: ab dem Tag **nach** `games.date` (Berlin, `date[:10]`) antworten alle Schreib-Routen 409 `scoreboard_closed`, auch für admin. Kein Statusfeld, kein Job.

**Uhr und Ereignisse:** Die Spieluhr läuft im Browser; der Server speichert `clock_sec` (Stand beim letzten Stopp) und `clock_started_at`, der Client rechnet mit `server_time` den Geräteversatz heraus. Ereignisse werden nie gelöscht, nur zurückgenommen (`undone = 1`), und nur das jüngste lässt sich zurücknehmen. Stand = nicht zurückgenommene `goal` + `seven_m_goal`; `seven_m_miss`, Karten, Strafen und Timeouts ändern ihn nicht. Eine neue Ereignisart braucht eine Migration (CHECK). Die Tafel erfasst nur, Disqualifikationsregeln (dritte 2 min, Rot) wendet sie nicht an. Im Funkloch warten Ereignisse in einer Warteschlange (`localStorage`, `scoreboard-pending-<id>`) und gehen der Reihe nach raus; ein abgelehntes (409) wird verworfen und gemeldet.

**Kein Push, kein Event-Log:** Die Tafel ruft weder `notify.Send` noch schreibt sie `user_events`. Live-Aktualisierung läuft nur über `broadcastChanged` (`scoreboard-changed` an die Spiel-Zielgruppe und den Bediener).

**SSE-Verbindungen und HTTP/1.1:** Jeder `useLiveUpdates`-Aufruf öffnet eine eigene `EventSource`; die App-Hülle hält mehrere. Über HTTP/1.1 (lokal ohne nginx, die E2E) teilen sie sich sechs Browser-Verbindungen, ein weiterer Stream lässt das nachladende GET hängen. Produktion läuft hinter nginx mit HTTP/2 und ist nicht betroffen. Die Scoreboard-E2E liest deshalb auf der Vollbild-Seite (ohne Hülle) mit.

**Vollbild-Seite ohne App-Hülle:** `/termine/spiel/:id/tafel` hängt direkt unter `PrivateRoute`, nicht unter `AppShell`. Das Konfig-Blatt (`Sheet`) muss **außerhalb** des dunklen Tafel-Containers rendern, sonst erbt es die weiße Schrift.
