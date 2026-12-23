# Tasks

## 1. Format klären (Aufzeichnung)

- [ ] 1.1 Aufzeichnung eines echten Spiels auswerten (Wortlaut „Spielstand … 2. Halbzeit“ ist aus der Vereins-Homepage übernommen und nur noch zu bestätigen) (`getAllTickerMessages`, `getGameInfo`, `pcu`; Recorder 25.10.2026, Spiel 907134). Festhalten: Wortlaut des Spielendes, Halbzeit-Marke, Zeitpunkt des Tokens, ob `cmd=ps` `gToken` liefert. Ergebnis als Fixtures unter `internal/bwhv/testdata/ticker_*.json` (nur Pseudonyme, keine Spielernamen) und Korrektur von D1/D2, falls nötig. Verifikation: Fixtures liegen im Repo, `design.md` nennt den Wortlaut.

## 2. Ticker-Client (`internal/bwhv`)

- [x] 2.1 `Client.FetchTicker(ctx, token)` (POST `if_ticker_data.php`, `getAllTickerMessages`) in `internal/bwhv/ticker.go`, getypte Meldungen, Größen- und Höflichkeitsgrenzen wie `get` (neu: `do` mit Methode). Tests `TestFetchTicker_*`: Happy-Path (POST, Token, Felder als String oder Zahl), leeres Token, HTTP 502 und Objekt statt Liste → Fehler.
- [x] 2.2 `FinishedTicker(messages)` + `NormalizeTicker` (Tor-Rücknahme). `TestFinishedTicker`: Ende nach Halbzeit → Endstand; nur Halbzeit, Ende ohne Halbzeit, Unterbrechung, leer → nicht; zurückgenommenes Tor → richtiger Endstand. Ende = letzte Meldung „Spielstand … 2. Halbzeit“ (Wortlaut aus der Vereins-Homepage), Abgleich am eigenen Spiel in 1.1.
- [x] 2.3 `Game.Token` aus `gToken` (`cmd=ps` liefert es, geprüft 25.10.2026). Test über `TestSaveSchedule_TickerTokenWirdGemerktUndNieGeleert`.

## 3. Datenmodell

- [x] 3.1 Migration `092_ticker_token`: `bwhv_games.ticker_token TEXT NOT NULL DEFAULT ''`, Down entfernt die Spalte. `TestMigration092_TickerToken`: Bestand unverändert, Spalte vorhanden, Down läuft.
- [x] 3.2 `SaveSchedule`: Token nur setzen (eigenes `UPDATE` außerhalb des Upserts), nie leeren; Token-Änderung allein zählt nicht als `changed`. `TestSaveSchedule_TickerTokenWirdGemerktUndNieGeleert`: bleibt nach leerer Lieferung (Halbzeit) erhalten, neues ersetzt, kein `changed`.

## 4. Ticker-Schritt und Auslöser (`internal/gamestats`)

- [x] 4.1 Ticker-Fenster: `Store.tickerGames` (eigene Begegnungen, heute, Anwurf erreicht, ≤ 5 h, ohne Meldung, kein Derby) und Zweig `"ticker"` in `dueFor` (Kadenz 55 s). `TestPollFenster_Ticker`: vor Anwurf, Minutentakt, fremde Begegnung, mit Meldung, nach 5 h → je erwartet.
- [x] 4.2 `Store.TickerStep` im Minuten-Tick (`runPollTick`, nach dem Spielplan-Abruf): Ticker abfragen, bei `FinishedTicker` und gleichem Stand `announceResult`. `TestTickerStep`: Ende → 1 Meldung ohne Spielbericht, zweiter Tick 0; später `sGID` → weiter 1; nur Halbzeit 0; Stand abweichend 0; Ticker-Fehler 0; ohne Token und vor Anwurf kein Abruf.
- [x] 4.3 Rückfall und Protokoll: bei abweichendem Stand wartet der nächste Tick, spätestens löst der Spielbericht (kein eigener Zeitgeber); Logzeile `Ticker: Spielende erkannt` mit `minuten_nach_anwurf`. Abgedeckt durch `TestTickerStep` (Doppelauslöser → eine Meldung).

## 5. API und Frontend

- [x] 5.1 `GET /api/games/{id}`: `live_ticker_url` (leer ohne Token, vor Anwurf, nach Anwurf + 6 h, ohne `CLUB_HOMEPAGE_URL`, bei Trainingsspiel; Token URL-kodiert). `TestLiveTickerURL` in `internal/games`; Objektrechte unverändert (Zugriff wie bisher über `UserCanSeeGame`).
- [x] 5.2 `LiveTickerLink` (`lucide-react` `Radio`, `target="_blank"`, `rel="noopener noreferrer"`) in `TermineDetailPage`, nur bei gesetztem `live_ticker_url`. Vitest `LiveTickerLink.test.tsx`, `TermineDetailPage.liveticker.test.tsx`.

## 6. Doku und Abschluss

- [x] 6.1 `docs/agent/domains/bwhv.md` (Ticker-Auslöser, Token wird in der Halbzeit zurückgenommen, `ticker_token` nie überschreiben, Rückfall `sGID`) und Index in `06-gotchas.md`; `docs/agent/domains/benachrichtigungen.md`, falls der Auslöser dort steht.
- [x] 6.2 `/verify-change`: Build, Test, Lint, `openspec validate liveticker-ergebnis`. Danach `make metrics-gate`, falls Schwellwerte berührt sind.

## 7. Diagnose

- [x] 7.1 `ticker_diag.go`: slog-Zeile `event="ticker_diag"` je Begegnung und Tick (`TickerStep`), `source="ps"` bei Token-Erhalt/-Wechsel/-Ausbleiben (`logTokenChange`), Roh-Aufzeichnung unter `BWHV_REPORT_DIR/ticker-diag/` nur bei Änderung. Test `TestTickerStep_Diagnose`: erste Zeile `kein_ende`, unveränderter Tick schreibt nichts, Ende → zweite Zeile `ende_gemeldet` mit Ticker- und gespeichertem Stand.
- [ ] 7.2 Vector-Datei-Quelle für `/var/log/teamwerk-scheduler.log` (nur `ticker_diag`) im Betriebs-Repository der Instanz: vorbereitet, noch nicht ausgerollt. Verifikation: nach dem Rollout erscheint eine Zeile `event:ticker_diag` im Log-Dienst.

