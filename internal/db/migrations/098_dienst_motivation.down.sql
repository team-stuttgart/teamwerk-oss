-- Rückbau dienst-motivation. BEWUSST VERLUSTBEHAFTET: Event-Log-Zeilen und
-- Präferenzen der Kategorie dienst_einladungen entfallen, sonst scheitert der engere CHECK.

DELETE FROM user_events WHERE category = 'dienst_einladungen';
CREATE TABLE user_events_old (
    id         INTEGER  PRIMARY KEY AUTOINCREMENT,
    user_id    INTEGER  NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    category   TEXT     NOT NULL
               CHECK (category IN ('games','trainings','duties','duty_reminders',
                                   'carpooling','membership','operativ','sonstiges',
                                   'admin','ergebnisse_eigene','ergebnisse_verein')),
    title      TEXT     NOT NULL,
    body       TEXT     NOT NULL DEFAULT '',
    url        TEXT     NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    seen_at    DATETIME
);
INSERT INTO user_events_old (id, user_id, category, title, body, url, created_at, seen_at)
SELECT id, user_id, category, title, body, url, created_at, seen_at FROM user_events;
DROP TABLE user_events;
ALTER TABLE user_events_old RENAME TO user_events;
CREATE INDEX idx_user_events_user_created ON user_events(user_id, created_at DESC);
CREATE INDEX idx_user_events_retention ON user_events(seen_at, created_at);

DELETE FROM notification_preferences WHERE category = 'dienst_einladungen';
CREATE TABLE notification_preferences_old (
    user_id         INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    category        TEXT    NOT NULL,
    push_enabled    INTEGER NOT NULL DEFAULT 1,
    email_enabled   INTEGER NOT NULL DEFAULT 0,
    display_enabled INTEGER NOT NULL DEFAULT 1,
    PRIMARY KEY (user_id, category),
    CHECK (category IN ('games','trainings','duties','duty_reminders','carpooling','membership','chat','operativ','sonstiges',
                        'ergebnisse_eigene','ergebnisse_verein'))
);
INSERT INTO notification_preferences_old (user_id, category, push_enabled, email_enabled, display_enabled)
SELECT user_id, category, push_enabled, email_enabled, display_enabled FROM notification_preferences;
DROP TABLE notification_preferences;
ALTER TABLE notification_preferences_old RENAME TO notification_preferences;

DELETE FROM system_settings WHERE key LIKE 'dienst\_motivation\_%' ESCAPE '\';
DROP TABLE duty_nudges;
