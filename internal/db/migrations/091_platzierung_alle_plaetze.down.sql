-- Rückbau 091. BEWUSST VERLUSTBEHAFTET: Platzierungs-Meldungen ab Platz 4
-- entfallen, sonst scheitert der engere CHECK aus 090.

DELETE FROM result_announcements WHERE kind = 'placement' AND place > 3;
CREATE TABLE result_announcements_old (
    id            INTEGER  PRIMARY KEY AUTOINCREMENT,
    kind          TEXT     NOT NULL CHECK (kind IN ('result','placement')),
    bwhv_game_id  INTEGER  UNIQUE REFERENCES bwhv_games(id) ON DELETE CASCADE,
    game_id       INTEGER  REFERENCES games(id) ON DELETE CASCADE,
    staffel_id    INTEGER  REFERENCES bwhv_staffeln(id) ON DELETE CASCADE,
    team_id       INTEGER  REFERENCES teams(id) ON DELETE CASCADE,
    team_name     TEXT,
    place         INTEGER,
    created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    notified_at   DATETIME,
    CHECK ((kind = 'result' AND bwhv_game_id IS NOT NULL AND game_id IS NOT NULL)
        OR (kind = 'placement' AND staffel_id IS NOT NULL AND team_id IS NOT NULL
            AND place BETWEEN 1 AND 3))
);
INSERT INTO result_announcements_old (id, kind, bwhv_game_id, game_id, staffel_id, team_id, team_name, place, created_at, notified_at)
SELECT id, kind, bwhv_game_id, game_id, staffel_id, team_id, team_name, place, created_at, notified_at FROM result_announcements;
DELETE FROM sqlite_sequence WHERE name = 'result_announcements_old';
INSERT INTO sqlite_sequence (name, seq)
SELECT 'result_announcements_old', seq FROM sqlite_sequence WHERE name = 'result_announcements';
DROP TABLE result_announcements;
ALTER TABLE result_announcements_old RENAME TO result_announcements;
CREATE UNIQUE INDEX idx_result_announcements_placement
    ON result_announcements(staffel_id, team_id) WHERE kind = 'placement';
CREATE INDEX idx_result_announcements_created ON result_announcements(created_at);
CREATE INDEX idx_result_announcements_unsent ON result_announcements(id) WHERE notified_at IS NULL;
