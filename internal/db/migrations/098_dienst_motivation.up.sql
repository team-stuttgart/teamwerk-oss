-- Dienst-Motivation (Change dienst-motivation): freundliche Einladungen zu
-- freien Diensten an Familien unter der Schwelle der Dienst-Bilanz.
--
-- duty_nudges ist zugleich Mindestabstand (jüngste Zeile je Konto),
-- Idempotenz (dedup_key je Anlass) und Feed des Einladungs-Sheets (seen_at).

CREATE TABLE duty_nudges (
    id           INTEGER  PRIMARY KEY AUTOINCREMENT,
    user_id      INTEGER  NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    kind         TEXT     NOT NULL CHECK (kind IN ('teamziel','einladung','countdown')),
    team_id      INTEGER  REFERENCES teams(id) ON DELETE CASCADE,
    game_id      INTEGER  REFERENCES games(id) ON DELETE CASCADE,
    slot_id      INTEGER  REFERENCES duty_slots(id) ON DELETE SET NULL,
    day          TEXT,
    dedup_key    TEXT     NOT NULL,
    created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    seen_at      DATETIME,
    response     TEXT     CHECK (response IN ('accepted','declined')),
    responded_at DATETIME,
    UNIQUE (user_id, dedup_key)
);
CREATE INDEX idx_duty_nudges_user_created ON duty_nudges(user_id, created_at);

-- Einstellungen. Default aus: eine neue Push-Quelle schaltet der Verein bewusst ein.
-- Ausgenommen sind Daten (Funktionsschlüssel), keine Namen im Code; nur Schlüssel,
-- die es in dieser Instanz gibt.
INSERT OR IGNORE INTO system_settings (key, value) VALUES
    ('dienst_motivation_aktiv', '0'),
    ('dienst_motivation_varianten', 'einladung,countdown,teamziel'),
    ('dienst_motivation_modus', 'gezielt'),
    ('dienst_motivation_schwelle', '60'),
    ('dienst_motivation_abstand_tage', '14'),
    ('dienst_motivation_danke', '1');
INSERT OR IGNORE INTO system_settings (key, value)
SELECT 'dienst_motivation_ausgenommen', COALESCE(json_group_array(key), '[]')
FROM (SELECT key FROM club_functions
      WHERE key IN ('trainer','vorstand','sportliche_leitung','spieler')
      ORDER BY sort_order, key);

-- notification_preferences: Kategorie dienst_einladungen (Rebuild, Muster 090).
CREATE TABLE notification_preferences_new (
    user_id         INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    category        TEXT    NOT NULL,
    push_enabled    INTEGER NOT NULL DEFAULT 1,
    email_enabled   INTEGER NOT NULL DEFAULT 0,
    display_enabled INTEGER NOT NULL DEFAULT 1,
    PRIMARY KEY (user_id, category),
    CHECK (category IN ('games','trainings','duties','duty_reminders','carpooling','membership','chat','operativ','sonstiges',
                        'ergebnisse_eigene','ergebnisse_verein','dienst_einladungen'))
);
INSERT INTO notification_preferences_new (user_id, category, push_enabled, email_enabled, display_enabled)
SELECT user_id, category, push_enabled, email_enabled, display_enabled FROM notification_preferences;
DROP TABLE notification_preferences;
ALTER TABLE notification_preferences_new RENAME TO notification_preferences;

-- user_events: CHECK um dienst_einladungen erweitern (Muster 090).
CREATE TABLE user_events_new (
    id         INTEGER  PRIMARY KEY AUTOINCREMENT,
    user_id    INTEGER  NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    category   TEXT     NOT NULL
               CHECK (category IN ('games','trainings','duties','duty_reminders',
                                   'carpooling','membership','operativ','sonstiges',
                                   'admin','ergebnisse_eigene','ergebnisse_verein',
                                   'dienst_einladungen')),
    title      TEXT     NOT NULL,
    body       TEXT     NOT NULL DEFAULT '',
    url        TEXT     NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    seen_at    DATETIME
);
INSERT INTO user_events_new (id, user_id, category, title, body, url, created_at, seen_at)
SELECT id, user_id, category, title, body, url, created_at, seen_at FROM user_events;
DROP TABLE user_events;
ALTER TABLE user_events_new RENAME TO user_events;
CREATE INDEX idx_user_events_user_created ON user_events(user_id, created_at DESC);
CREATE INDEX idx_user_events_retention ON user_events(seen_at, created_at);
