# Proposal: Liveticker-Ergebnis

## Why

Die Ergebnis-Meldung kommt heute frühestens, wenn der PDF-Spielbericht freigegeben ist
(`sGID`), oft Stunden nach dem Abpfiff. Handball4All führt für jedes Spiel einen
Live-Ticker, aus dem sich das Spielende genau ablesen lässt. Außerdem wollen Spieler und
Eltern am Spieltag vom Termin aus direkt zum Ticker auf der Vereins-Homepage kommen.

## What Changes

- **Früherer Auslöser:** Erkennt der Abruf über den Ticker, dass das Spiel nach der
  2. Halbzeit beendet (abgepfiffen) ist, legt er die Ergebnis-Meldung sofort an. Der
  Spielbericht (`sGID`) bleibt als Rückfall bestehen; eine Meldung gibt es weiterhin
  höchstens einmal je Begegnung.
- **Ticker-Token merken:** Handball4All liefert das Token (`gToken`) nur während des
  Spiels und nimmt es in der Halbzeitpause zurück. TeamWERK speichert es beim ersten
  Auftauchen an der Begegnung (`bwhv_games.ticker_token`) und überschreibt es nie mit
  einem leeren Wert.
- **Link zum Live-Ticker:** Die Termin-Detailseite eines Spiels (`/termine/spiel/{id}`)
  zeigt einen Link „Live-Ticker" auf die Ticker-Seite der Vereins-Homepage
  (`<CLUB_HOMEPAGE_URL>/liveticker?token=…`), sobald das Spiel gestartet ist und ein Token
  bekannt ist. Eine eigene Ticker-Anzeige in TeamWERK gibt es **nicht**.
- Nicht Teil dieses Changes: Ticker-Ansicht in der App, Tor-für-Tor-Benachrichtigungen,
  Änderungen an der Homepage.

## Capabilities

### New Capabilities
- `spiel-liveticker`: Ticker-Token je Begegnung, Erkennung des Spielendes über den Ticker
  als früherer Auslöser der Ergebnis-Meldung, Link zum Live-Ticker der Homepage am Termin.

### Modified Capabilities

Keine. Das Berichts-Fenster in `bwhv-spielberichte` bleibt unverändert; das Ticker-Fenster
steht als eigene Anforderung in `spiel-liveticker`.

## Impact

- **Backend:** `internal/bwhv` (Ticker-Client, `Game.Token`), `internal/gamestats`
  (Token speichern, Ticker-Schritt im Minuten-Tick, früherer Auslöser),
  `internal/games` (`GET /api/games/{id}` liefert `live_ticker_url`), eine Migration.
- **Frontend:** `TermineDetailPage` zeigt den Link. Keine neue Seite, keine neue Route.
- **Betrieb:** zusätzliche Abrufe an Spieltagen, nur für eigene Begegnungen mit Token
  (ein bis zwei Requests je Spiel und Minute, nur zwischen Anpfiff und Spielende).
  Kein neuer externer Dienst: dieselbe Handball4All-Schnittstelle, die die Homepage
  bereits nutzt.
- **Abhängigkeit:** setzt den Change `ergebnis-meldung` voraus (`result_announcements`,
  Versand).
- **Rechte:** keine neuen Blöcke; der Link steht jedem, der den Termin sehen darf. Das
  Token ist kein Geheimnis (die Homepage zeigt es öffentlich).

## Test-Anforderungen

- `GET /api/games/{id}`: Token vorhanden und Spiel gestartet → `live_ticker_url` gesetzt
  (200); ohne Token, vor Anpfiff oder ohne `CLUB_HOMEPAGE_URL` → Feld leer; fremdes Spiel
  → 403/404 wie bisher.
- Erkennung: Spielende-Meldung nach der 2. Halbzeit → genau eine Meldung; Halbzeit-Meldung
  → keine; Ticker-Ende und später `sGID` → weiterhin eine Meldung.
