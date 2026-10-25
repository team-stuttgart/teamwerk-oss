-- Ticker-Token einer BWHV-Begegnung (gToken). Handball4All setzt es nur während
-- des Spiels und nimmt es in der Halbzeitpause zurück; es wird deshalb beim
-- ersten Auftauchen gemerkt und nie mit einem leeren Wert überschrieben. Es
-- trägt den Link zum Live-Ticker der Homepage und das früheste Spielende
-- (openspec liveticker-ergebnis).
ALTER TABLE bwhv_games ADD COLUMN ticker_token TEXT NOT NULL DEFAULT '';
