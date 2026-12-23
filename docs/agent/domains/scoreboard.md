# Training game and scoreboard

> Not imported via `@` — read before you work here: `internal/scoreboard`, `games.is_training`, `ScoreboardPanel`/`ScoreboardPage`, every query that counts games. Spec: `openspec/specs/game-scoreboard`.

## Gotchas

**A training game is a flag, not an event type (Trainingsspiel ist ein Flag):** `games.is_training` (migration `087`) belongs to a normal home or away game; responses, duties, line-up and video duty work unchanged. `event_type = 'generisch'` means „Sonstiges" and is **not** a game: the flag is rejected there with 400 (`training_not_for_generic`), and switching to `generisch` clears it. The association side (`SpielberichtPanel`, `bwhv_games`) is untouched; a training game shows the scoreboard instead.

**Statistics filter, planning does not (Auswertungen filtern, Planung nicht):** whoever **counts or evaluates** games sets `AND g.is_training = 0` (attendance and member statistics, attendance still to be recorded and its reminder, duty balance). Whoever **plans or displays** (response matrix, dashboard, absences, calendar, duty board) keeps training games. There is no central query for games: `internal/arch/training_games_test.go` reports every `FROM games`/`JOIN games` query without `is_training` in `attendance`, `dutyfairness`, `dashboard`, `absences`, `gamestats`, `matchreports`, `scheduler`, unless justified in `trainingAllowlist` (with orphan check and poison test).

**The right to operate comes from the duty, never from its name (Bedienrecht über den Dienst):** `duty_types.grants_scoreboard`, modelled on `grants_video_upload`. `scoreboard.canOperate`: a duty assignment (`assigned`/`fulfilled`, not `cash_substitute`) for **this game**, or `spielbetrieb: write` club-wide, or coach of a team involved. `GET …/scoreboard` returns it as `can_operate`/`can_take_over`; it is **not** in the game detail, because `games` and `scoreboard` are separate domains. Uninvolved users and normal games get 404, not 403.

**Exactly one operator (Genau ein Bediener):** `game_scoreboards.operator_user_id` + `operator_seen_at` are the write lock. Writing extends it; while someone else holds it (10 minutes, `operatorTTL`), every write route answers 409 `operator_busy`. `POST …/claim` takes it over explicitly. The lock is a row, not a connection: a second session of the same user shares it.

**Closed is derived (Abgeschlossen ist abgeleitet):** `closedAt`: from the day **after** `games.date` (Berlin, `date[:10]`), all write routes answer 409 `scoreboard_closed`, even for admin. No status field, no job.

**Clock and events (Uhr und Ereignisse):**
- The clock runs in the browser. The server stores `clock_sec` (at the last stop) and `clock_started_at`; the client uses `server_time` to remove the device's offset.
- Events are never deleted, only undone (`undone = 1`), and only the latest can be undone. Score = `goal` + `seven_m_goal` not undone; `seven_m_miss`, cards, penalties and timeouts do not change it. A new kind of event needs a migration (CHECK).
- The scoreboard only records. It does not apply disqualification rules.
- Without a connection, events wait in a queue (`localStorage`, `scoreboard-pending-<id>`) and are sent in order; a rejected one (409) is discarded and reported.

**No push, no event log (Kein Push, kein Event-Log):** the scoreboard neither calls `notify.Send` nor writes `user_events`. Live updates run only through `broadcastChanged` (`scoreboard-changed` to the game's audience and the operator).

**SSE connections and HTTP/1.1 (SSE-Verbindungen):** a tab holds one `EventSource` per channel (`useEventStream`). Over HTTP/1.1 (locally without nginx, E2E), all tabs of a browser share six connections per host; several open tabs can thus make a `GET` hang. Production runs behind nginx with HTTP/2 and is not affected. The scoreboard E2E test follows along on the full-screen page (without the shell).

**Full-screen page without the app shell (Vollbild-Seite ohne App-Hülle):** `/termine/spiel/:id/tafel` is directly under `PrivateRoute`, not `AppShell`. The configuration sheet (`Sheet`) must render **outside** the dark scoreboard container, otherwise it inherits the white text.
