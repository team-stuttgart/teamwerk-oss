-- Ende-zu-Ende-Verschlüsselung für Direkt- und Gruppenchats (Change
-- chat-ende-zu-ende). Der Server speichert nur öffentliche Schlüssel, für ihn
-- unlesbare Umschläge und den mit dem Wiederherstellungscode verschlüsselten
-- Konto-Schlüssel.

-- Verschlüsselte Nachrichten tragen den Umschlag hier; messages.body enthält
-- dann nur einen Platzhalter (CHECK auf body, ältere gecachte Clients, Push).
ALTER TABLE messages ADD COLUMN enc_body TEXT;

-- Neue Gruppenmitglieder sehen nur Nachrichten mit id > history_after_id.
ALTER TABLE conversation_members ADD COLUMN history_after_id INTEGER NOT NULL DEFAULT 0;

-- Bewusst ohne FK auf users: die öffentlichen Schlüssel eines gelöschten Kontos
-- bleiben nötig, um Schlüssel-Freigaben zu prüfen, die es anderen erteilt hat.
CREATE TABLE chat_identity_keys (
    id         INTEGER  PRIMARY KEY AUTOINCREMENT,
    user_id    INTEGER  NOT NULL,
    kem_pub    TEXT     NOT NULL,
    sign_pub   TEXT     NOT NULL,
    self_sig   TEXT     NOT NULL,
    backup     TEXT     NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    revoked_at DATETIME
);
CREATE UNIQUE INDEX idx_chat_identity_active ON chat_identity_keys(user_id) WHERE revoked_at IS NULL;
CREATE INDEX idx_chat_identity_user ON chat_identity_keys(user_id);

CREATE TRIGGER chat_identity_user_deleted AFTER DELETE ON users
BEGIN
    UPDATE chat_identity_keys SET backup = '', revoked_at = COALESCE(revoked_at, CURRENT_TIMESTAMP)
    WHERE user_id = OLD.id;
END;

-- Eine Zeile je Mitglied und Schlüssel-Generation. key_id/wrapped sind NULL,
-- solange die Person noch keinen Schlüssel hat (wird nachgereicht).
CREATE TABLE chat_epoch_members (
    conversation_id INTEGER NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    epoch           INTEGER NOT NULL CHECK (epoch > 0),
    user_id         INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    key_id          INTEGER,
    wrapped         TEXT,
    signer_key_id   INTEGER,
    sig             TEXT,
    PRIMARY KEY (conversation_id, epoch, user_id)
) WITHOUT ROWID;
CREATE INDEX idx_chat_epoch_members_user ON chat_epoch_members(user_id);

-- Meldungen: sealed ist der Inhalt, den das meldende Gerät für die zuständigen
-- Personen (Block kinderschutz) verschlüsselt hat; je Person ein Umschlag.
CREATE TABLE chat_reports (
    id               INTEGER  PRIMARY KEY AUTOINCREMENT,
    message_id       INTEGER  NOT NULL,
    reported_user_id INTEGER  NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    reporter_id      INTEGER  NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    sealed           TEXT     NOT NULL,
    created_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    closed_at        DATETIME
);
CREATE UNIQUE INDEX idx_chat_reports_once ON chat_reports(message_id, reporter_id);
CREATE INDEX idx_chat_reports_reported ON chat_reports(reported_user_id);
CREATE INDEX idx_chat_reports_reporter ON chat_reports(reporter_id);
CREATE TABLE chat_report_keys (
    report_id     INTEGER NOT NULL REFERENCES chat_reports(id) ON DELETE CASCADE,
    user_id       INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    key_id        INTEGER NOT NULL,
    wrapped       TEXT    NOT NULL,
    signer_key_id INTEGER NOT NULL,
    sig           TEXT    NOT NULL,
    PRIMARY KEY (report_id, user_id)
) WITHOUT ROWID;
CREATE INDEX idx_chat_report_keys_user ON chat_report_keys(user_id);
