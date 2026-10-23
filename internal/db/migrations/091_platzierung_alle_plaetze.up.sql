-- Platzierungs-Meldung für jeden Platz (Change ergebnis-meldung): ab Platz 4
-- zeigt das Modal eine Holzmedaille mit der Platznummer. Der CHECK aus 090
-- erlaubte nur Platz 1–3; SQLite ändert keinen CHECK in-place → Rebuild.
--
-- sqlite_sequence wird mitgenommen: game_result_acks.last_id ist ein
-- Wasserstand, eine nach dem Rebuild wiederverwendete ID gälte als gesehen.

CREATE TABLE result_announcements_new (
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
            AND place >= 1))
);
INSERT INTO result_announcements_new (id, kind, bwhv_game_id, game_id, staffel_id, team_id, team_name, place, created_at, notified_at)
SELECT id, kind, bwhv_game_id, game_id, staffel_id, team_id, team_name, place, created_at, notified_at FROM result_announcements;
DELETE FROM sqlite_sequence WHERE name = 'result_announcements_new';
INSERT INTO sqlite_sequence (name, seq)
SELECT 'result_announcements_new', seq FROM sqlite_sequence WHERE name = 'result_announcements';
DROP TABLE result_announcements;
ALTER TABLE result_announcements_new RENAME TO result_announcements;
CREATE UNIQUE INDEX idx_result_announcements_placement
    ON result_announcements(staffel_id, team_id) WHERE kind = 'placement';
CREATE INDEX idx_result_announcements_created ON result_announcements(created_at);
CREATE INDEX idx_result_announcements_unsent ON result_announcements(id) WHERE notified_at IS NULL;
