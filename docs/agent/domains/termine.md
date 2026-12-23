# Events: meeting time, visibility, calendar jump, H4A import, live ticker link

> Not imported via `@` — read before you work here: `internal/games` (meeting time, H4A import), `internal/timez`, `KalenderPage`, `calendarLink`, `internal/h4aimport`, `internal/liveticker`.

## Gotchas

**Meeting time of a game (Spiel-Treffzeit, `games.meet_offset_minutes`/`meet_place`, migration `073`, change `spiel-treffpunkt`):** the meeting time is **not a time field** but the number of minutes **before** kick-off (`0..720`, `NULL` = none).
- The calendar dialog (`GameInfoEditor`) maintains the offset directly („Treffen vor Anwurf"). `PUT /api/games/{id}/meeting` alternatively accepts a time (`meet_time`) and converts it against the **stored** kick-off. Reading always computes `kick-off − offset`.
- Every change of kick-off (editing, H4A import) thus moves the meeting time along. A new path that changes `time` needs to update **nothing**.
- The conversion is **only** in `timez.MeetTime` (foundation, shared by `games`, `calendar`, `dashboard`, `scheduler`). It returns the date too, because the meeting may fall before 00:00 of the match day (`meet_date`, shown as „(Vortag)"). Do not use an SQL expression such as `time(g.time, …)`: it loses the change of day.
- A place exists only with a meeting time (`400 meet_place_without_time`).
- The push for changes is bundled in `pending_game_meeting_push` and reports the **net difference**: `prev_offset`/`prev_place` keep the state **before the first** change in the 5-minute window (the upsert does not overwrite them). A correction taken back within the window triggers nothing; a removed meeting time reports „Treffzeit entfällt". The text is built only when sending.
- Reminders (24 h/3 h) mention the meeting time but still fire relative to kick-off. The live update is the existing event `games`. The route shares its permission with the note text (`canEditGameInfo`).

**Visibility of games depends on the block `spielbetrieb`, of training on `training` (Spiel-Sichtbarkeit):** `auth.UserCanSeeGame`/`GameVisibilityClause` (`internal/auth/event_visibility.go`) open all games to anyone whose functions grant `spielbetrieb: read` (`rights.Effective`, the same source as the token and `ListMyGames`). `training: read` alone opens **no** games, and `spielbetrieb` opens no training sessions (`ListSessions`/`GetSession` check `training`). `GetParticipants` shows readers of `spielbetrieb` the participants of all teams (name, status), but reasons for absence only through `training: read` or as staff. New game routes check with `UserCanSeeGame`, never with another block.

**Calendar jump (Kalender-Sprung, `/kalender?date=…&focus=<game|training>-<id>`):** `/termine` and `/dienste` jump into the calendar via `calendarLink`. `KalenderPage` opens the event dialog after the first data and removes `focus` with `replace` (a ref prevents reopening after SSE reloads).
- **The calendar loads week by week:** `GET /api/games?from=…&to=…` filters by `date`/`end_date` and is not subject to the cap of 200 from `httpx.Paging`. Without `from`/`to`, `ListGames` still caps at 200 from the start of the season.
- The focus additionally fetches the single event (`GET /api/games/{id}` or `/api/training-sessions/{id}`). The single game route has **no** `slot_count`/`filled_count`/`total_count`, so a game loaded this way shows „In Diensten öffnen" disabled.

**H4A fixture import, third-party credentials (H4A-Spielimport, fremde Zugangsdaten):** `internal/h4aimport` (client + HTML parser, foundation) and `internal/games/h4aimport_handler.go` (both HTTP routes, because `apply` needs the unexported `runAutoRegen`).
- The import is the **only place where TeamWERK accepts a third-party password**. Credentials come **only** in the `preview` request, are **never logged or stored** and live only for the duration of the request; outgoing requests use **HTTPS only**; a login error answers generically (`{"error":"h4a_login_failed"}`, HTTP 502). `TestPreviewH4A_CredentialsWerdenNichtPersistiertOderGeloggt` checks this (log buffer + full DB scan). The frontend mounts the modal only while open, so the input disappears with it. **No cron or unattended login.**
- **Two phases:** `preview` reads H4A, writes nothing (entry in `broadcastAllowlist`) and returns a self-contained plan. `apply` (no credentials, no access to H4A) revalidates **every** row against the DB and writes.
- Idempotency hangs on `games.external_id` = BWHV match number. **Deletions are never derived:** a game missing from the response is not cancelled. Before the first run, no game has an `external_id`, so `markPossibleDuplicate` marks games created by hand with the same date and opponent.
- `apply` makes **one** broadcast and **one** `runAutoRegen` over the union of all date windows, and deliberately suppresses pushes to players.
- **Brittleness:** `edit.php` is not an API but an HTML table in an xajax JSON envelope. Every xajax value needs the type prefix `S` (special characters also CDATA), otherwise H4A answers empty. The parser anchors on `<tr id="game<n>">` (rows are not closed properly and contain a nested table) and **fails loudly** rather than returning partial results. The fixture in `internal/h4aimport/testdata/` protects against regressions; tests **never** fetch live.
- The import button depends on the capability `import_games`, deliberately narrower than `manage_games`.

**Live ticker link (Live-Ticker-Link, `internal/liveticker`, foundation):** one rule for the event (`live_ticker_url` in `GET /api/games/{id}`) and the dashboard card „Live-Ticker" (`liveGames` in `GET /api/dashboard`).
- A game runs from kick-off until its result announcement (`result_announcements`, created at the final whistle in the ticker or with the match report), at most `ShowFor` (6 h). The link `<CLUB_HOMEPAGE_URL>/liveticker?token=…` needs the ticker token from `bwhv_games`, stored by gamestats.
- The card is always present if `CLUB_HOMEPAGE_URL` is set (`liveTicker` in the response) and says so if no game is running. It shows only games of the **user's own teams** (`user_accessible_teams`) and no training games (`is_training = 0`).
- A game starts without an event. The dashboard therefore reloads silently every minute (`LIVE_REFRESH_MS`, only while visible). Like every request, this marks the delivered events as seen (`queryEvents`).
- `TestSpieltagSimulation` (`internal/gamestats/spieltag_sim_test.go`) plays a whole match day minute by minute against a rebuilt Handball4All service.

## H4A import: operational constraints (Betriebsvorbehalte)

**Terms of use:** the import signs in to Handball4All on the server with the club's credentials and reads `edit.php`. Automated access may touch their terms of use. The import is therefore triggered by hand only, without cron or polling. Operators should clear this with their association before the first productive run.

**Before the first run on an instance:**
1. Import the hall list again (`/einstellungen/verein?tab=orte`). Only then do existing venues get the `hall_number` by which the import finds the venue. Uncertain rows stay NULL (fail-safe); the report shows how much manual work remains.
2. Set an active season (`/einstellungen/verein`); otherwise `apply` answers HTTP 400.
3. Games maintained by hand have no `external_id`. The first import reports them as **possible duplicates**: check these rows and deselect them if necessary.

**The club account is shared.** The server sees the password briefly but stores it nowhere. This is deliberately weaker than the zero-knowledge model for bank details; the board should know.
