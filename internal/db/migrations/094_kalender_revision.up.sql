-- Änderungsstand je Termin für den iCal-Feed (openspec ical-aenderungen).
-- Kalender-Apps erkennen eine geänderte Fassung eines abonnierten Termins an
-- SEQUENCE/LAST-MODIFIED. Bisher trug der Feed nur DTSTAMP aus created_at, eine
-- Aufstellung oder verschobene Anwurfzeit sah für sie unverändert aus.
--
-- revision zählt nur aufwärts (SEQUENCE muss monoton sein), updated_at ist der
-- Zeitpunkt der letzten Änderung (NULL = seit Anlage unverändert). Gepflegt
-- werden beide per Trigger, damit jeder Schreibpfad (Formular, H4A-Import,
-- Treffzeit, Aufstellung) erfasst ist, ohne dass ihn jemand vergessen kann.
-- Die WHEN-Bedingungen lassen Spalten aus, die der Feed nicht zeigt
-- (Rückmelde-Vorgaben, Anwesenheit, Vorlage) und verhindern, dass ein
-- unverändertes UPDATE den Stand hochzählt.
ALTER TABLE games ADD COLUMN revision INTEGER NOT NULL DEFAULT 0;
ALTER TABLE games ADD COLUMN updated_at DATETIME;
ALTER TABLE training_sessions ADD COLUMN revision INTEGER NOT NULL DEFAULT 0;
ALTER TABLE training_sessions ADD COLUMN updated_at DATETIME;

-- Bestand einmalig auf Revision 1: bisher galt implizit SEQUENCE 0, und
-- Änderungen der Vergangenheit (z. B. eine Aufstellung vor dem Update) waren
-- für Apps unsichtbar. Mit 1 übernimmt jede App den aktuellen Stand einmal neu.
-- Vor den Triggern, damit sie hier nicht mitzählen.
UPDATE games SET revision = 1, updated_at = datetime('now');
UPDATE training_sessions SET revision = 1, updated_at = datetime('now');

CREATE TRIGGER games_kalender_revision AFTER UPDATE ON games
WHEN OLD.date IS NOT NEW.date OR OLD.time IS NOT NEW.time
  OR OLD.end_time IS NOT NEW.end_time OR OLD.end_date IS NOT NEW.end_date
  OR OLD.opponent IS NOT NEW.opponent OR OLD.event_type IS NOT NEW.event_type
  OR OLD.is_home IS NOT NEW.is_home OR OLD.note IS NOT NEW.note
  OR OLD.venue_id IS NOT NEW.venue_id OR OLD.season_id IS NOT NEW.season_id
  OR OLD.meet_offset_minutes IS NOT NEW.meet_offset_minutes
  OR OLD.meet_place IS NOT NEW.meet_place
BEGIN
  UPDATE games SET revision = revision + 1, updated_at = datetime('now') WHERE id = NEW.id;
END;

-- Die Aufstellung ändert den Status aller Kadermitglieder am Spiel (auch
-- „offen" → „nicht aufgestellt"), deshalb zählt jede Zeile.
CREATE TRIGGER game_lineup_kalender_revision_ins AFTER INSERT ON game_lineup
BEGIN
  UPDATE games SET revision = revision + 1, updated_at = datetime('now') WHERE id = NEW.game_id;
END;

CREATE TRIGGER game_lineup_kalender_revision_del AFTER DELETE ON game_lineup
BEGIN
  UPDATE games SET revision = revision + 1, updated_at = datetime('now') WHERE id = OLD.game_id;
END;

CREATE TRIGGER training_sessions_kalender_revision AFTER UPDATE ON training_sessions
WHEN OLD.date IS NOT NEW.date OR OLD.start_time IS NOT NEW.start_time
  OR OLD.end_time IS NOT NEW.end_time OR OLD.note IS NOT NEW.note
  OR OLD.venue_id IS NOT NEW.venue_id OR OLD.status IS NOT NEW.status
  OR OLD.kader_id IS NOT NEW.kader_id OR OLD.team_id IS NOT NEW.team_id
BEGIN
  UPDATE training_sessions SET revision = revision + 1, updated_at = datetime('now') WHERE id = NEW.id;
END;
