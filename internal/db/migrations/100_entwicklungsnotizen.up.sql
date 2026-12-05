-- Change spielerentwicklung-integration: Schnellnotizen des Stabs zu einem
-- Spieler, optional an einem Training oder Spiel und an einer Kompetenz.
-- Gedächtnisstütze bis zur nächsten Bewertungsrunde; der Scheduler löscht
-- Notizen zwölf Monate nach noted_on. Kein ON DELETE CASCADE an der
-- Kompetenz: eine benutzte Kompetenz wird archiviert, nicht gelöscht.
CREATE TABLE development_notes (
    id                  INTEGER  PRIMARY KEY,
    member_id           INTEGER  NOT NULL REFERENCES members(id) ON DELETE CASCADE,
    kader_id            INTEGER  NOT NULL REFERENCES kader(id) ON DELETE CASCADE,
    author_user_id      INTEGER  REFERENCES users(id) ON DELETE SET NULL,
    training_session_id INTEGER  REFERENCES training_sessions(id) ON DELETE SET NULL,
    game_id             INTEGER  REFERENCES games(id) ON DELETE SET NULL,
    competency_id       INTEGER  REFERENCES competencies(id),
    noted_on            DATE     NOT NULL,
    text                TEXT     NOT NULL CHECK (length(text) BETWEEN 1 AND 500),
    created_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at          DATETIME,
    CHECK (training_session_id IS NULL OR game_id IS NULL)
);
CREATE INDEX idx_development_notes_member ON development_notes(member_id, noted_on);
CREATE INDEX idx_development_notes_noted_on ON development_notes(noted_on);
