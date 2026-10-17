-- Begrüßungs-Anhänge (opensource-2-entbranding): der Vorstand markiert Dateien
-- im Dokumente-Bereich, die der Begrüßungsmail beiliegen. Ersetzt die früher
-- in die Binary eingebetteten Vereins-PDFs.
ALTER TABLE files ADD COLUMN welcome_attachment INTEGER NOT NULL DEFAULT 0
    CHECK (welcome_attachment IN (0, 1));
