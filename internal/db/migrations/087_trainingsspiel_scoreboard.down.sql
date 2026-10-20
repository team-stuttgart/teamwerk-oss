DROP TABLE scoreboard_events;
DROP TABLE scoreboard_periods;
DROP TABLE game_scoreboards;
ALTER TABLE duty_types DROP COLUMN grants_scoreboard;
ALTER TABLE games DROP COLUMN is_training;
