-- Trainingsspiel-Scoreboard (Change trainingsspiel-scoreboard).
--
-- games.is_training kennzeichnet ein Spiel als Trainingsspiel: es bleibt ein
-- normales Heim-/Auswärtsspiel (Zusagen, Dienste), zählt aber in keiner
-- Auswertung. duty_types.grants_scoreboard markiert den Zeitnehmer-Dienst
-- (Vorbild grants_video_upload, Migration 064): wer am Spiel so einen Dienst
-- trägt, bedient die Anzeigetafel.
--
-- Rein additiv, kein Backfill: Default 0 IST das bisherige Verhalten.
ALTER TABLE games ADD COLUMN is_training INTEGER NOT NULL DEFAULT 0
    CHECK(is_training IN (0,1));
ALTER TABLE duty_types ADD COLUMN grants_scoreboard INTEGER NOT NULL DEFAULT 0
    CHECK(grants_scoreboard IN (0,1));

-- Eine Tafel je Spiel. Die Spieluhr läuft im Browser; der Server hält nur den
-- Zustand zum Wiederherstellen (clock_sec = Stand beim letzten Stopp,
-- clock_started_at = Start des laufenden Abschnitts, NULL wenn die Uhr steht).
-- operator_* ist die Schreibsperre (genau ein Bediener, Ablauf über operator_seen_at).
CREATE TABLE game_scoreboards (
    game_id           INTEGER PRIMARY KEY REFERENCES games(id) ON DELETE CASCADE,
    home_name         TEXT    NOT NULL DEFAULT '',
    away_name         TEXT    NOT NULL DEFAULT '',
    current_period_id INTEGER,
    clock_sec         INTEGER NOT NULL DEFAULT 0 CHECK(clock_sec >= 0),
    clock_started_at  DATETIME,
    operator_user_id  INTEGER REFERENCES users(id) ON DELETE SET NULL,
    operator_seen_at  DATETIME,
    created_by        INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE scoreboard_periods (
    id        INTEGER PRIMARY KEY AUTOINCREMENT,
    game_id   INTEGER NOT NULL REFERENCES game_scoreboards(game_id) ON DELETE CASCADE,
    position  INTEGER NOT NULL CHECK(position >= 0),
    name      TEXT    NOT NULL CHECK(length(name) BETWEEN 1 AND 40),
    minutes   INTEGER CHECK(minutes IS NULL OR minutes BETWEEN 1 AND 180),
    UNIQUE (game_id, position)
);

-- Ereignisse werden nie gelöscht, nur zurückgenommen (undone = 1): der Verlauf
-- bleibt nachvollziehbar. Eine neue Art braucht eine Migration (CHECK).
CREATE TABLE scoreboard_events (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    game_id    INTEGER NOT NULL REFERENCES game_scoreboards(game_id) ON DELETE CASCADE,
    seq        INTEGER NOT NULL,
    period_id  INTEGER NOT NULL REFERENCES scoreboard_periods(id) ON DELETE CASCADE,
    clock_sec  INTEGER NOT NULL DEFAULT 0 CHECK(clock_sec >= 0),
    side       TEXT    NOT NULL CHECK(side IN ('home','away')),
    kind       TEXT    NOT NULL CHECK(kind IN
                   ('goal','seven_m_goal','seven_m_miss','yellow','two_min','red','blue','timeout')),
    undone     INTEGER NOT NULL DEFAULT 0 CHECK(undone IN (0,1)),
    created_by INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (game_id, seq)
);
CREATE INDEX idx_scoreboard_events_period ON scoreboard_events(period_id);
