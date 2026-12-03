-- Change spielerentwicklung: vereinsweites Kompetenzprofil, Bewertungsrunden je
-- Kader, eine Bewertung je Bewertendem (Konto) und Spieler, trainerinternes
-- Entwicklungsprofil je Mitglied. Rechte über den Block spielerentwicklung.

CREATE TABLE competencies (
    id          INTEGER  PRIMARY KEY AUTOINCREMENT,
    label       TEXT     NOT NULL CHECK (length(label) BETWEEN 1 AND 60),
    description TEXT     NOT NULL DEFAULT '',
    sort_order  INTEGER  NOT NULL,
    archived_at DATETIME NULL,
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE UNIQUE INDEX ux_competencies_label_active ON competencies(lower(label)) WHERE archived_at IS NULL;

INSERT INTO competencies (label, sort_order) VALUES
    ('Passqualität', 1),
    ('Wurftechnik', 2),
    ('1-gegen-1', 3),
    ('Entscheidungsverhalten', 4),
    ('Abwehrverhalten', 5),
    ('Schnelligkeit', 6),
    ('Teamverhalten', 7);

CREATE TABLE development_rounds (
    id         INTEGER  PRIMARY KEY AUTOINCREMENT,
    kader_id   INTEGER  NOT NULL REFERENCES kader(id) ON DELETE CASCADE,
    title      TEXT     NOT NULL CHECK (length(title) BETWEEN 1 AND 100),
    held_on    TEXT     NOT NULL,
    status     TEXT     NOT NULL DEFAULT 'open' CHECK (status IN ('open','closed')),
    created_by INTEGER  NULL REFERENCES users(id) ON DELETE SET NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    closed_at  DATETIME NULL
);
CREATE INDEX idx_development_rounds_kader ON development_rounds(kader_id);

-- Beim Anlegen eingefrorene Kompetenzen; die Bezeichnung kommt live aus
-- competencies. Kein CASCADE auf competency_id: eine benutzte Kompetenz lässt
-- sich nicht löschen (409), nur archivieren.
CREATE TABLE development_round_competencies (
    round_id      INTEGER NOT NULL REFERENCES development_rounds(id) ON DELETE CASCADE,
    competency_id INTEGER NOT NULL REFERENCES competencies(id),
    sort_order    INTEGER NOT NULL,
    PRIMARY KEY (round_id, competency_id)
);
CREATE INDEX idx_development_round_competencies_comp ON development_round_competencies(competency_id);

CREATE TABLE development_assessments (
    id            INTEGER  PRIMARY KEY AUTOINCREMENT,
    round_id      INTEGER  NOT NULL REFERENCES development_rounds(id) ON DELETE CASCADE,
    member_id     INTEGER  NOT NULL REFERENCES members(id) ON DELETE CASCADE,
    rater_user_id INTEGER  NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    observation   TEXT     NOT NULL DEFAULT '',
    next_goal     TEXT     NOT NULL DEFAULT '',
    updated_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (round_id, member_id, rater_user_id)
);
CREATE INDEX idx_development_assessments_member ON development_assessments(member_id);
CREATE INDEX idx_development_assessments_rater ON development_assessments(rater_user_id);

CREATE TABLE development_scores (
    assessment_id INTEGER NOT NULL REFERENCES development_assessments(id) ON DELETE CASCADE,
    competency_id INTEGER NOT NULL REFERENCES competencies(id),
    score         INTEGER NOT NULL CHECK (score BETWEEN 1 AND 10),
    PRIMARY KEY (assessment_id, competency_id)
);
CREATE INDEX idx_development_scores_comp ON development_scores(competency_id);

CREATE TABLE player_development_profiles (
    member_id         INTEGER  PRIMARY KEY REFERENCES members(id) ON DELETE CASCADE,
    positions         TEXT     NOT NULL DEFAULT '[]',
    throwing_hand     TEXT     NOT NULL DEFAULT '' CHECK (throwing_hand IN ('','rechts','links','beidseitig')),
    strengths         TEXT     NOT NULL DEFAULT '',
    development_areas TEXT     NOT NULL DEFAULT '',
    current_goal      TEXT     NOT NULL DEFAULT '',
    updated_by        INTEGER  NULL REFERENCES users(id) ON DELETE SET NULL,
    updated_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Seed: jede Funktion mit training:write bekommt spielerentwicklung:write im
-- selben Geltungsbereich (Muster 096).
INSERT INTO club_function_permissions (function_id, block, level)
SELECT p.function_id, 'spielerentwicklung', 'write'
FROM club_function_permissions p
WHERE p.block = 'training' AND p.level = 'write'
  AND NOT EXISTS (
    SELECT 1 FROM club_function_permissions x
    WHERE x.function_id = p.function_id AND x.block = 'spielerentwicklung'
  );
