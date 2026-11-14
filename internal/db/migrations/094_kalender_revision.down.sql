DROP TRIGGER IF EXISTS training_sessions_kalender_revision;
DROP TRIGGER IF EXISTS game_lineup_kalender_revision_del;
DROP TRIGGER IF EXISTS game_lineup_kalender_revision_ins;
DROP TRIGGER IF EXISTS games_kalender_revision;
ALTER TABLE training_sessions DROP COLUMN updated_at;
ALTER TABLE training_sessions DROP COLUMN revision;
ALTER TABLE games DROP COLUMN updated_at;
ALTER TABLE games DROP COLUMN revision;
