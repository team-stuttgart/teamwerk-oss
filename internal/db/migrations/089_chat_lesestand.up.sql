-- Lesestand als Wasserstand (chat-lesestand). Bisher eine Zeile je Nachricht
-- und Leser in message_reads — MarkRead markierte stets alle fremden Nachrichten
-- einer Konversation, die gelesene Menge ist also immer „alle fremden mit
-- id <= X“. Der Wasserstand X ersetzt die Zeilen verlustfrei.
ALTER TABLE conversation_members ADD COLUMN last_read_message_id INTEGER NOT NULL DEFAULT 0;

-- Lese-Marken: eine Zeile je Öffnen, das den Wasserstand vorrückt (junge Marken
-- verlängert MarkRead, siehe unten). Nur für die Lesezeit der Leserliste
-- (früheste Marke, die eine Nachricht abdeckt). Kompakt, weil im ungünstigsten
-- Fall (jede Nachricht einzeln gelesen) so viele Zeilen entstehen wie bisher in
-- message_reads: WITHOUT ROWID mit dem Zugriffspfad als Primärschlüssel (keine
-- zweite Indexkopie), read_at in Unix-Sekunden statt 19 Zeichen Text.
-- user_id ohne Fremdschlüssel: die Prüfung beim Löschen eines Nutzers bräuchte
-- einen eigenen Index; DeleteUser entfernt die Marken ausdrücklich.
CREATE TABLE message_read_marks (
    conversation_id  INTEGER NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    user_id          INTEGER NOT NULL,
    up_to_message_id INTEGER NOT NULL,
    read_at          INTEGER NOT NULL DEFAULT (CAST(strftime('%s', 'now') AS INTEGER)),
    PRIMARY KEY (conversation_id, user_id, up_to_message_id)
) WITHOUT ROWID;

-- Ungelesen als Bereichsabfrage je Konversation.
CREATE INDEX idx_messages_conv_id ON messages(conversation_id, id);

UPDATE conversation_members SET last_read_message_id = COALESCE((
    SELECT MAX(mr.message_id) FROM message_reads mr
    JOIN messages m ON m.id = mr.message_id
    WHERE m.conversation_id = conversation_members.conversation_id
      AND mr.user_id = conversation_members.user_id), 0);

-- Lese-Marken aus dem Bestand: je (Konversation, Leser, 2-Minuten-Fenster) die
-- höchste gelesene Nachricht mit der frühesten Lesezeit — dieselbe
-- Zusammenfassung, die MarkRead ab jetzt macht (readMarkWindow). Die Lesezeit
-- einer Nachricht (früheste abdeckende Marke, frühestens die Sendezeit) weicht
-- damit um höchstens zwei Minuten nach vorn ab. Eine Marke je Nachricht und
-- Leser übernähme die Größe von message_reads: bei offenem Chat liest der
-- Client jede Nachricht einzeln.
-- Zwei Fenster mit derselben höchsten Nachricht (unstetiger Bestand) fallen
-- zur früheren Lesezeit zusammen, statt am Primärschlüssel zu scheitern.
INSERT INTO message_read_marks (conversation_id, user_id, up_to_message_id, read_at)
SELECT conversation_id, user_id, up_to, MIN(read_at)
FROM (
    SELECT m.conversation_id, mr.user_id, MAX(mr.message_id) AS up_to,
           MIN(CAST(strftime('%s', mr.read_at) AS INTEGER)) AS read_at
    FROM message_reads mr
    JOIN messages m ON m.id = mr.message_id
    GROUP BY m.conversation_id, mr.user_id, CAST(strftime('%s', mr.read_at) AS INTEGER) / 120
)
GROUP BY conversation_id, user_id, up_to;

DROP TABLE message_reads;
