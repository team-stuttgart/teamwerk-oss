-- vereinsfunktionen-rechte: Vereinsfunktionen werden Daten.
--
-- 1) club_functions: eine Zeile je Funktion. `key` ist unveränderlich und das
--    Ziel aller Referenzen (member_club_functions, Dienst-Zielgruppen,
--    folder_permissions.principal_ref). Für die sieben Bestandsfunktionen ist der
--    Schlüssel der bisherige Name, damit Daten und Vorgänger-Binary weiterlaufen.
-- 2) club_function_permissions: Stufe je Rechte-Block. „kein Zugriff“ = keine
--    Zeile. `block` hat bewusst keinen CHECK: der Katalog lebt im Code
--    (internal/rights), unbekannte Blöcke werden bei der Auswertung ignoriert.
-- 3) member_club_functions: CHECK über sieben Namen → Fremdschlüssel auf
--    club_functions(key). Rebuild wie 024; FK-Enforcement ist während Migrate()
--    auf Connection-Ebene aus.
--
-- Seed = Seed S1 aus openspec/changes/vereinsfunktionen-rechte/seed-mapping.md.
-- chat_visible_default spiegelt Migration 047.

CREATE TABLE club_functions (
    id                   INTEGER  PRIMARY KEY,
    key                  TEXT     NOT NULL UNIQUE,
    label                TEXT     NOT NULL,
    description          TEXT     NOT NULL DEFAULT '',
    scope                TEXT     NOT NULL CHECK (scope IN ('verein','mannschaft')),
    extern_allowed       INTEGER  NOT NULL DEFAULT 0,
    leadership_group     INTEGER  NOT NULL DEFAULT 0,
    chat_visible_default INTEGER  NOT NULL DEFAULT 0,
    is_player            INTEGER  NOT NULL DEFAULT 0,
    is_system            INTEGER  NOT NULL DEFAULT 0,
    sort_order           INTEGER  NOT NULL DEFAULT 0,
    archived_at          DATETIME,
    created_at           DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at           DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE club_function_permissions (
    function_id INTEGER NOT NULL REFERENCES club_functions(id) ON DELETE CASCADE,
    block       TEXT    NOT NULL,
    level       TEXT    NOT NULL CHECK (level IN ('read','write')),
    PRIMARY KEY (function_id, block)
);

INSERT INTO club_functions
    (id, key, label, scope, extern_allowed, leadership_group, chat_visible_default, is_player, is_system, sort_order)
VALUES
    (1, 'spieler',            'Spieler',             'verein',     0, 0, 0, 1, 1, 10),
    (2, 'trainer',            'Trainer',             'mannschaft', 1, 0, 1, 0, 1, 20),
    (3, 'sportliche_leitung', 'Sportliche Leitung',  'verein',     0, 1, 1, 0, 0, 30),
    (4, 'vorstand',           'Vorstand',            'verein',     0, 1, 1, 0, 0, 40),
    (5, 'vorstand_beisitzer', 'Vorstands-Beisitzer', 'verein',     0, 1, 1, 0, 0, 50),
    (6, 'kassierer',          'Kassierer',           'verein',     0, 0, 1, 0, 0, 60),
    (7, 'medien',             'Medien',              'verein',     1, 0, 0, 0, 0, 70);

INSERT INTO club_function_permissions (function_id, block, level) VALUES
    -- trainer (mannschaftsgebunden)
    (2, 'spielbetrieb', 'write'),
    (2, 'kader',        'write'),
    (2, 'training',     'write'),
    (2, 'dienste',      'write'),
    (2, 'videos',       'write'),
    (2, 'mitteilungen', 'write'),
    -- sportliche_leitung
    (3, 'vereinsdaten', 'read'),
    (3, 'spielbetrieb', 'write'),
    (3, 'kader',        'write'),
    (3, 'training',     'write'),
    (3, 'dienste',      'write'),
    (3, 'videos',       'write'),
    (3, 'mitteilungen', 'write'),
    -- vorstand
    (4, 'mitglieder',         'write'),
    (4, 'nutzer',             'write'),
    (4, 'finanzen',           'write'),
    (4, 'vereinsdaten',       'write'),
    (4, 'spielbetrieb',       'write'),
    (4, 'spielplan_import',   'write'),
    (4, 'kader',              'write'),
    (4, 'training',           'read'),
    (4, 'dienste',            'write'),
    (4, 'dienste_verwaltung', 'write'),
    (4, 'dienste_massenlauf', 'write'),
    (4, 'spielberichte',      'write'),
    (4, 'videos',             'write'),
    (4, 'dokumente',          'write'),
    (4, 'mitteilungen',       'write'),
    (4, 'termine_still',      'write'),
    -- kassierer
    (6, 'mitglieder',   'read'),
    (6, 'finanzen',     'write'),
    (6, 'vereinsdaten', 'read'),
    -- medien
    (7, 'spielberichte', 'write');
    -- spieler, vorstand_beisitzer: keine Blöcke (E3, E4)

CREATE TABLE member_club_functions_new (
    member_id INTEGER NOT NULL REFERENCES members(id) ON DELETE CASCADE,
    function  TEXT    NOT NULL REFERENCES club_functions(key) ON UPDATE RESTRICT ON DELETE RESTRICT,
    PRIMARY KEY (member_id, function)
);

INSERT INTO member_club_functions_new (member_id, function)
SELECT member_id, function FROM member_club_functions;

DROP TABLE member_club_functions;
ALTER TABLE member_club_functions_new RENAME TO member_club_functions;
