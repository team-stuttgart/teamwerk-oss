CREATE TABLE message_reads (
    message_id INTEGER NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
    user_id    INTEGER NOT NULL REFERENCES users(id),
    read_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (message_id, user_id)
);
CREATE INDEX idx_message_reads_user ON message_reads(user_id);
CREATE INDEX idx_message_reads_message_id ON message_reads(message_id);

-- Je fremder Nachricht unter dem Wasserstand eine Zeile; Lesezeit wie in der
-- Leserliste: früheste abdeckende Marke, frühestens die Sendezeit.
INSERT INTO message_reads (message_id, user_id, read_at)
SELECT m.id, cm.user_id,
       datetime(MAX(
         COALESCE((SELECT MIN(mk.read_at) FROM message_read_marks mk
                   WHERE mk.conversation_id = cm.conversation_id AND mk.user_id = cm.user_id
                     AND mk.up_to_message_id >= m.id), 0),
         CAST(strftime('%s', m.sent_at) AS INTEGER)), 'unixepoch')
FROM conversation_members cm
JOIN messages m ON m.conversation_id = cm.conversation_id
WHERE m.id <= cm.last_read_message_id AND m.sender_id != cm.user_id;

DROP INDEX idx_messages_conv_id;
DROP TABLE message_read_marks;
ALTER TABLE conversation_members DROP COLUMN last_read_message_id;
