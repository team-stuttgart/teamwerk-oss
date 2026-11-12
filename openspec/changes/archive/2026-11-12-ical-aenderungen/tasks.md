# Tasks

## 1. Datenmodell

- [x] 1.1 Migration `094_kalender_revision`: `revision`/`updated_at` an `games` und `training_sessions`, Trigger auf Feed-relevante Spalten und `game_lineup`. Bestand einmalig auf Revision 1. `TestMigration094_KalenderRevision`: Bestand 1 mit Zeitpunkt, Feed-fremde und unveränderte Spalten zählen nicht, Anwurf/Aufstellung/Absage zählen, Down entfernt alles.

## 2. Feed

- [x] 2.1 `internal/calendar`: `SEQUENCE`, `LAST-MODIFIED`, `DTSTAMP` aus `COALESCE(updated_at, created_at)`, `REFRESH-INTERVAL`/`X-PUBLISHED-TTL` PT1H. `TestFeed_NachtraeglichAufgestellt_ErhoehtSequence`: SEQUENCE steigt nach dem Nominieren, unveränderter Abruf liefert denselben Body.

## 3. Doku

- [x] 3.1 Gotcha in `docs/agent/04-api-db.md` (Tabellen-Neubau muss die Trigger neu anlegen).
