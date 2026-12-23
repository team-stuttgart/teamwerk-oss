-- Analysen aus SpielWERK am Video (Change spielwerk-analyse). Eine Analyse je
-- Video; das Archiv liegt unter VIDEO_ANALYSIS_DIR/<video_id>.zip. Die Zeile
-- lebt nicht länger als ihr Video (ON DELETE CASCADE), die Datei entfernt der
-- Lösch-Handler.
CREATE TABLE video_analyses (
    video_id          INTEGER PRIMARY KEY REFERENCES videos(id) ON DELETE CASCADE,
    size_bytes        INTEGER NOT NULL,
    unpacked_bytes    INTEGER NOT NULL,
    format_version    INTEGER NOT NULL,
    spielwerk_version TEXT NOT NULL,
    sha256            TEXT NOT NULL,
    uploaded_by       INTEGER REFERENCES users(id) ON DELETE SET NULL,
    uploaded_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
