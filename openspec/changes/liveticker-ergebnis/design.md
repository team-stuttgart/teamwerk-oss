# Design: Liveticker-Ergebnis

## Context

- Der Abruf (`gamestats`) läuft im Cron-Prozess `scheduler:run`, synchron, jede Minute,
  mit `flock`-Sperre. Er hat keinen Hub; der Versand der Ergebnis-Meldung ist von der
  Erkennung getrennt (`result_announcements`, `SendAnnouncements`, Change
  `ergebnis-meldung`).
- Heute löst nur der Spielbericht (`sGID`) die Meldung aus (`schedule.go`). Die
  Homepage des Vereins nutzt dieselbe Handball4All-Schnittstelle bereits für
  einen Live-Ticker (`if_ticker_data.php`, Befehle `getGameInfo`,
  `getAllTickerMessages`, `getAllGameInfo`, POST mit `token` und `cmd`).
- **Befunde der Homepage (Oktober 2026):** `gToken` steht nur während des Spiels und
  fehlt in der Halbzeitpause (dort sind auch die Tore leer); nach Spielende stehen die
  Tore wieder. Meldungen tragen `game_time`, `message`, `home_score`, `guest_score`;
  Unterbrechungen heißen „Spielzeit gestartet/gestoppt", die Halbzeit „Spielstand …
  Halbzeit". Das Wort für den Abpfiff ist **nicht** dokumentiert und wird in Task 1.1
  aus einer Aufzeichnung gewonnen.
- `GET /api/games/{id}` liefert den Termin der Detailseite; `GET /api/instance` liefert
  `homepage_url` (`CLUB_HOMEPAGE_URL`).

## Goals / Non-Goals

**Goals:** Meldung zum frühestmöglichen Zeitpunkt (≈ eine Minute nach dem Abpfiff);
Link vom Termin zum Ticker der Homepage.

**Non-Goals:** eigene Ticker-Ansicht, Push je Tor, Sekundentakt (der Cron-Takt bleibt
eine Minute), Änderungen an der Homepage.

## Decisions

### D1 Token an der Begegnung, nie überschreiben
`bwhv_games.ticker_token TEXT NOT NULL DEFAULT ''`. Der Upsert in `SaveSchedule` setzt es
nur, wenn der neue Wert nicht leer ist (`CASE WHEN excluded.ticker_token <> '' …`) und
zählt eine Token-Änderung nicht als „geändert" (kein Broadcast wegen Token allein).
*Alternative:* Cache wie die Homepage (`hash`-Cache, TTL). Verworfen: Der Cron-Prozess hat
keinen gemeinsamen Cache mit dem Server; die DB ist der einzige geteilte Zustand und
passt zum Grundsatz „Zustand aus `bwhv_games` ableiten".

Geprüft (25.10.2026): `cmd=ps` liefert `gToken` und `live` wie `cmd=pcu` (gleiche Felder je
Begegnung). Ein Umweg über `pcu` und eine Vereins-ID in der Konfiguration entfällt.

### D2 Ticker-Client in `internal/bwhv`
`Client.FetchTicker(ctx, token)` ruft `getAllTickerMessages` per POST ab, mit denselben
Höflichkeits- und Größengrenzen wie die übrigen Abrufe, und liefert getypte Meldungen. Die
Erkennung steht als reine Funktion `FinishedTicker(messages)` mit Tabellentest: Das Ende ist
die letzte Meldung „Spielstand … 2. Halbzeit“ (Unterbrechungen „Spielzeit gestartet/gestoppt“
zählen nicht, ein späteres Tor hebt das Ende auf); sie liefert den Endstand. Der Wortlaut
stammt aus der Vereins-Homepage, die dieselbe Schnittstelle liest (Handball4All nimmt das
Token erst Minuten nach dem Ende zurück); die Bestätigung an einem eigenen Spiel steht in
Aufgabe 1.1 aus. Bei HTTP 429 (Anfragelimit) bricht der Ticker-Schritt den Tick ab.
Wie bei der Homepage gilt: sinkt der Gesamtstand, wurde ein Tor zurückgenommen
(`normalize`); der Endstand ist der letzte gültige.

### D3 Ticker-Fenster: Spielplan im Minutentakt, dann Ticker
Das Berichts-Fenster beginnt erst 2 h nach Anwurf, das Token gibt es aber nur während des
Spiels. Ohne eigenes Fenster würde es nie gemerkt. `dueFor` kennt deshalb zusätzlich das
**Ticker-Fenster**: eigene Begegnung (`game_id IS NOT NULL`, ohne Derby), Datum heute,
Anwurf erreicht, höchstens 5 h her, keine Zeile in `result_announcements`. Die Staffel ist
dann im Minutentakt fällig (`Reason: "ticker"`, Kadenz 55 s über `polled_at`, ein Request
`cmd=ps` je Staffel mit laufendem eigenem Spiel). Das Fenster ist abgeleitet, ohne
Zustandsfeld, und endet mit der Meldung von selbst.
`runPollTick` ruft nach dem Staffel-Abruf `Store.TickerStep` auf: für jede Begegnung des
Fensters mit Token wird der Ticker abgefragt. Alles synchron im selben Tick, unter
derselben `flock`-Sperre.

### D4 Spielende → Meldung, Stand gegen den Ticker prüfen
Erkennt `FinishedTicker` das Ende, legt der Schritt die Meldung über das bestehende
`announceResult` an, **nur wenn** der im selben Tick geholte Stand
`bwhv_games.home_goals/guest_goals` dem Ticker-Endstand entspricht. Der
Feed (`/api/game-results/pending`) liest den Stand live aus `bwhv_games`; eine Meldung
mit abweichendem Stand zeigte Spielern kurz eine falsche Zahl. Weicht er ab, wartet der
Schritt den nächsten Tick ab (Logzeile mit dem Ticker-Stand); spätestens löst der
`sGID`-Auslöser.
`announceResult` bleibt der einzige Schreibweg; `INSERT OR IGNORE` über
`bwhv_game_id UNIQUE` macht beide Auslöser idempotent. Die Voraussetzung `sGID` in
`SaveSchedule` bleibt für den Rückfall bestehen.
*Alternative:* Endstand aus dem Ticker in `result_announcements` kopieren. Verworfen:
zweite Wahrheit neben `bwhv_games`, und der Feed müsste umgebaut werden.

### D5 Link: Server liefert die fertige URL
`GET /api/games/{id}` ergänzt `live_ticker_url` (leer, wenn kein Token, Anwurf nicht
erreicht oder `CLUB_HOMEPAGE_URL` leer). Der Server baut `<homepage>/liveticker?token=…`
(Token URL-kodiert), das Frontend zeigt nur einen Link (`target="_blank"`,
`rel="noopener noreferrer"`, Icon aus `lucide-react`, `HEADER_CTRL`-Stil bzw. Detail-Link
wie die übrigen). Das Token liest `internal/games` per eigenem SQL aus `bwhv_games`
(Domain-Packages importieren sich nicht gegenseitig). „Gestartet" heißt Anwurf erreicht;
nach Spielende bleibt der Link, bis das Token nicht mehr trägt (die Homepage zeigt dann
das Endergebnis) — wir blenden ihn spätestens 6 h nach Anwurf aus.

### D6 Diagnose im Betrieb
Der Ticker ist undokumentiert; im Betrieb soll sichtbar sein, wie seine Daten aussehen und
ob sie berücksichtigt werden. Je Begegnung und Tick eine slog-Zeile
`event="ticker_diag"` (Entscheidung, letzte Meldung, Ticker- und gespeicherter Stand) und
bei Token-Erhalt, -Wechsel oder -Ausbleiben im Spielplan eine Zeile `source="ps"`. Dazu
eine Roh-Aufzeichnung der letzten Meldungen als JSON-Zeilen unter dem vorhandenen
`BWHV_REPORT_DIR` (kein neuer Storage-Pfad), nur bei Änderung, 30 Tage. Der Cron-Prozess
loggt nach `/var/log/teamwerk-scheduler.log`, nicht ins journald; der Log-Dienst erreicht
die Zeilen über eine Vector-Datei-Quelle im Betriebs-Repository der Instanz (Filter auf `ticker_diag`).
*Alternative:* Zeilen an `scheduler:run` vorbei ins journald schicken (Wrapper-Änderung auf
dem Server). Verworfen: Eingriff in alle Instanzen statt einer Betriebsregel.

## Risks / Trade-offs

- **Undokumentierte Schnittstelle:** Format oder Wortlaut können sich ändern. Gegenmittel:
  Fehler und unbekannte Formate zählen nie als „Spielende" (nur der `sGID`-Rückfall
  greift), Fixture-Test, Logzeile `Ticker: Spielende erkannt` mit `minuten_nach_anwurf`
  und der Vergleich zum späteren `sGID`.
- **Falsches Spielende:** Ein Abpfiff zur Halbzeit oder eine Unterbrechung darf nicht
  zählen. Gegenmittel: das Ende wird nur nach der 2. Halbzeit-Marke akzeptiert (Muster
  „Spielstand … Halbzeit" zuvor gesehen) und gegen den Stand aus `cmd=ps` geprüft.
- **Last:** eine Abfrage je laufendem eigenem Spiel und Minute (bei neun Mannschaften an
  einem Spieltag höchstens neun gleichzeitig), mit der bestehenden Höflichkeitspause.
- **Token öffentlich:** Das Token steht auf der Homepage im Link; keine zusätzliche
  Schutzwirkung nötig, aber nie in Logs mit Nutzerbezug.
- **Reihenfolge:** Der Change setzt `ergebnis-meldung` voraus und ändert dieselbe
  Anforderung in `bwhv-spielberichte`; zuerst archivieren, dann dieser.
