# Tasks

## 1. Format klären (Aufzeichnung)

- [ ] 1.1 Aufzeichnung eines echten Spiels auswerten (`getAllTickerMessages`, `getGameInfo`, `pcu`; Recorder 25.10.2026, Spiel 907134). Festhalten: Wortlaut des Spielendes, Halbzeit-Marke, Zeitpunkt des Tokens, ob `cmd=ps` `gToken` liefert. Ergebnis als Fixtures unter `internal/bwhv/testdata/ticker_*.json` (nur Pseudonyme, keine Spielernamen) und Korrektur von D1/D2, falls nötig. Verifikation: Fixtures liegen im Repo, `design.md` nennt den Wortlaut.

## 2. Ticker-Client (`internal/bwhv`)

- [ ] 2.1 `Client.FetchTicker(ctx, token)` (POST `if_ticker_data.php`, `getAllTickerMessages`), getypte Meldungen, Größen- und Höflichkeitsgrenzen wie `get`. Test mit `httptest`: Happy-Path, 502/Timeout → Fehler, ungültiges JSON → Fehler.
- [ ] 2.2 `Finished(messages)` + `normalize` (Tor-Rücknahme): Tabellentest gegen die Fixtures aus 1.1: nach 2. Halbzeit beendet → `Finished`; Halbzeit → nicht; Unterbrechung → nicht; leere Liste → nicht; zurückgenommenes Tor → richtiger Endstand.
- [ ] 2.3 `Game.Token` aus `gToken` lesen (bzw. über `pcu`, je nach 1.1). Test: Token gelesen, leer bleibt leer.

## 3. Datenmodell

- [ ] 3.1 Migration `092_ticker_token`: `bwhv_games.ticker_token TEXT NOT NULL DEFAULT ''`, Down entfernt die Spalte. Nummer gegen `ls internal/db/migrations/` prüfen. Test `TestMigration092`: Bestand unverändert, Spalte vorhanden, Down läuft.
- [ ] 3.2 `SaveSchedule`: Token nur setzen, wenn nicht leer; Token-Änderung allein zählt nicht als `changed`. Test: Token bleibt nach Abruf ohne Token erhalten (Halbzeit), neues Token überschreibt, kein `changed` nur wegen Token.

## 4. Ticker-Schritt und Auslöser (`internal/gamestats`)

- [ ] 4.1 `tickerCandidates`: eigene Begegnungen von heute mit Token, Anwurf erreicht (≤ Anwurf + 5 h), ohne Meldung, ohne Derby. Test: fremde Begegnung, ohne Token, vor Anwurf, mit Meldung, nach 5 h → keine Kandidaten.
- [ ] 4.2 `tickerStep` im Minuten-Tick (`runPollTick`): Ticker abfragen, bei `Finished` die Staffel nachladen, bei übereinstimmendem Stand `announceResult`. Test mit `httptest`-Ticker: Ende erkannt und Stand gleich → 1 Meldung ohne `sGID`; Stand abweichend → keine, nächster Tick → 1; Halbzeit → 0; Ticker-Fehler → 0 und `sGID`-Rückfall meldet.
- [ ] 4.3 Rückfall nach 10 min Abweichung und Logzeile `Ticker: Spielende erkannt` mit `minuten_nach_anwurf`. Test: Doppelauslöser (Ticker, dann `sGID`) → genau eine Meldung.

## 5. API und Frontend

- [ ] 5.1 `GET /api/games/{id}`: `live_ticker_url` (leer ohne Token, vor Anwurf, nach Anwurf + 6 h oder ohne `CLUB_HOMEPAGE_URL`; Token URL-kodiert). Tests in `internal/games`: Happy-Path (Link gesetzt), Fehlerfälle (ohne Token, vor Anwurf, ohne Homepage → leer), Token mit Sonderzeichen kodiert; fremdes Spiel weiter 403/404 (Objektrechte-Matrix unverändert grün).
- [ ] 5.2 `TermineDetailPage`: Link „Live-Ticker" (`lucide-react`-Icon, `brand-*`-Tokens, `target="_blank"` + `rel="noopener noreferrer"`) nur bei gesetztem `live_ticker_url`. Vitest: Link mit Ziel sichtbar; ohne Feld nicht vorhanden.

## 6. Doku und Abschluss

- [ ] 6.1 `docs/agent/domains/bwhv.md` (Ticker-Auslöser, Token wird in der Halbzeit zurückgenommen, `ticker_token` nie überschreiben, Rückfall `sGID`) und Index in `06-gotchas.md`; `docs/agent/domains/benachrichtigungen.md`, falls der Auslöser dort steht.
- [ ] 6.2 `/verify-change`: Build, Test, Lint, `openspec validate liveticker-ergebnis`. Danach `make metrics-gate`, falls Schwellwerte berührt sind.
