-- Ergebnis-Meldung (Change ergebnis-meldung): neue Endstände eigener Begegnungen
-- und Platzierungen 1–3 am Staffelende werden gemeldet (Push, Event-Log, Modal).
--
-- result_announcements ist zugleich Idempotenz (eine Zeile je Begegnung bzw. je
-- Staffel+Mannschaft) und Feed des Modals. AUTOINCREMENT ist Pflicht: die
-- Bestätigung ist ein Wasserstand (game_result_acks.last_id), eine
-- wiederverwendete ID gälte sonst als gesehen (Lehre aus dem Chat-Lesestand).

CREATE TABLE result_announcements (
    id            INTEGER  PRIMARY KEY AUTOINCREMENT,
    kind          TEXT     NOT NULL CHECK (kind IN ('result','placement')),
    bwhv_game_id  INTEGER  UNIQUE REFERENCES bwhv_games(id) ON DELETE CASCADE,
    game_id       INTEGER  REFERENCES games(id) ON DELETE CASCADE,
    staffel_id    INTEGER  REFERENCES bwhv_staffeln(id) ON DELETE CASCADE,
    team_id       INTEGER  REFERENCES teams(id) ON DELETE CASCADE,
    team_name     TEXT,
    place         INTEGER,
    created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- Versand beansprucht: gesetzt, bevor Push und Event-Log rausgehen. Erkennen
    -- (im Abruf, gleiche Transaktion wie der Endstand) und Versenden (danach)
    -- sind getrennt, damit ein Absturz dazwischen keine Meldung verliert.
    notified_at   DATETIME,
    CHECK ((kind = 'result' AND bwhv_game_id IS NOT NULL AND game_id IS NOT NULL)
        OR (kind = 'placement' AND staffel_id IS NOT NULL AND team_id IS NOT NULL
            AND place BETWEEN 1 AND 3))
);
CREATE UNIQUE INDEX idx_result_announcements_placement
    ON result_announcements(staffel_id, team_id) WHERE kind = 'placement';
CREATE INDEX idx_result_announcements_created ON result_announcements(created_at);
CREATE INDEX idx_result_announcements_unsent ON result_announcements(id) WHERE notified_at IS NULL;

CREATE TABLE game_result_acks (
    user_id  INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    last_id  INTEGER NOT NULL
);

-- notification_preferences: zwei Kategorien und der Anzeige-Schalter. SQLite
-- ändert keinen CHECK in-place → Rebuild (Muster 027), Bestand 1:1.
CREATE TABLE notification_preferences_new (
    user_id         INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    category        TEXT    NOT NULL,
    push_enabled    INTEGER NOT NULL DEFAULT 1,
    email_enabled   INTEGER NOT NULL DEFAULT 0,
    display_enabled INTEGER NOT NULL DEFAULT 1,
    PRIMARY KEY (user_id, category),
    CHECK (category IN ('games','trainings','duties','duty_reminders','carpooling','membership','chat','operativ','sonstiges',
                        'ergebnisse_eigene','ergebnisse_verein'))
);
INSERT INTO notification_preferences_new (user_id, category, push_enabled, email_enabled)
SELECT user_id, category, push_enabled, email_enabled FROM notification_preferences;
DROP TABLE notification_preferences;
ALTER TABLE notification_preferences_new RENAME TO notification_preferences;

-- user_events: CHECK um die Ergebnis-Kategorien erweitern (Muster 060).
CREATE TABLE user_events_new (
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
INSERT INTO user_events_new (id, user_id, category, title, body, url, created_at, seen_at)
SELECT id, user_id, category, title, body, url, created_at, seen_at FROM user_events;
DROP TABLE user_events;
ALTER TABLE user_events_new RENAME TO user_events;
CREATE INDEX idx_user_events_user_created ON user_events(user_id, created_at DESC);
CREATE INDEX idx_user_events_retention ON user_events(seen_at, created_at);
