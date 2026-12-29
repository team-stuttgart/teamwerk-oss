-- Chat-Verschlüsselung mit dem Signal-Protokoll (Change chat-signal-protokoll).
-- Jeder Browser ist ein eigenes Gerät mit eigenen Schlüsseln. Der Server kennt
-- nur öffentliche Schlüssel und stellt Umschläge zu; nach der Zustellung löscht
-- er sie. Die Tabellen aus 105 bleiben ungenutzt stehen (Rückweg der Alternative).

CREATE TABLE chat_devices (
    id           INTEGER  PRIMARY KEY AUTOINCREMENT,
    user_id      INTEGER  NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    label        TEXT     NOT NULL,
    registration INTEGER  NOT NULL,
    identity     TEXT     NOT NULL,
    signed_id    INTEGER  NOT NULL,
    signed_key   TEXT     NOT NULL,
    signed_sig   TEXT     NOT NULL,
    kyber_id     INTEGER  NOT NULL,
    kyber_key    TEXT     NOT NULL,
    kyber_sig    TEXT     NOT NULL,
    created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    last_seen_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    removed_at   DATETIME,
    -- 'expired' = lange nicht benutzt oder verdrängt, 'removed' = von der Person abgemeldet
    removed_why  TEXT CHECK (removed_why IN ('expired', 'removed'))
);
CREATE INDEX idx_chat_devices_user ON chat_devices(user_id) WHERE removed_at IS NULL;

-- Einmal-Schlüssel: der Server gibt jeden genau einmal heraus.
CREATE TABLE chat_prekeys (
    device_id INTEGER NOT NULL REFERENCES chat_devices(id) ON DELETE CASCADE,
    key_id    INTEGER NOT NULL,
    key       TEXT    NOT NULL,
    PRIMARY KEY (device_id, key_id)
) WITHOUT ROWID;

-- Zustell-Warteschlange je Gerät. kind 2/3 = Umschlag für genau dieses Gerät,
-- 7 = Gruppennachricht, deren Inhalt in messages.enc_body steht, 0 = Nachricht
-- wurde gelöscht (das Gerät entfernt sie aus seinem Verlauf).
CREATE TABLE chat_queue (
    id               INTEGER  PRIMARY KEY AUTOINCREMENT,
    device_id        INTEGER  NOT NULL REFERENCES chat_devices(id) ON DELETE CASCADE,
    message_id       INTEGER  REFERENCES messages(id) ON DELETE CASCADE,
    report_id        INTEGER  REFERENCES chat_reports(id) ON DELETE CASCADE,
    sender_user_id   INTEGER  NOT NULL,
    sender_device_id INTEGER  NOT NULL,
    kind             INTEGER  NOT NULL CHECK (kind IN (0, 2, 3, 7)),
    body             TEXT     NOT NULL,
    created_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_chat_queue_device ON chat_queue(device_id, id);
CREATE INDEX idx_chat_queue_message ON chat_queue(message_id);
CREATE INDEX idx_chat_queue_report ON chat_queue(report_id);

-- Nachrichten, die das Gerät des Absenders noch einmal verschlüsseln soll.
-- device_id 0 = die Person hatte beim Senden noch gar kein Gerät.
CREATE TABLE chat_resends (
    message_id INTEGER NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    device_id  INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (message_id, user_id, device_id)
) WITHOUT ROWID;
CREATE INDEX idx_chat_resends_user ON chat_resends(user_id);

-- Prüfwerte gesendeter Fassungen (SHA-256 über Inhalt und Zufallswert). Nur
-- damit lässt sich bei einer Meldung belegen, was jemand geschrieben hat.
CREATE TABLE chat_franks (
    message_id INTEGER NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
    frank      TEXT    NOT NULL,
    PRIMARY KEY (message_id, frank)
) WITHOUT ROWID;

-- Prüfwerte der gemeldeten Nachricht und der Nachrichten davor, gesichert beim
-- Melden (JSON).
ALTER TABLE chat_reports ADD COLUMN franks TEXT NOT NULL DEFAULT '[]';

CREATE TABLE chat_report_recipients (
    report_id INTEGER NOT NULL REFERENCES chat_reports(id) ON DELETE CASCADE,
    user_id   INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    PRIMARY KEY (report_id, user_id)
) WITHOUT ROWID;
CREATE INDEX idx_chat_report_recipients_user ON chat_report_recipients(user_id);

-- Verlauf zwischen zwei eigenen Geräten, verschlüsselt mit dem Geheimnis aus dem
-- QR-Code. Lebt nur Minuten.
CREATE TABLE chat_transfers (
    id         TEXT     NOT NULL,
    user_id    INTEGER  NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    device_id  INTEGER  NOT NULL REFERENCES chat_devices(id) ON DELETE CASCADE,
    data       BLOB     NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id, device_id)
);
