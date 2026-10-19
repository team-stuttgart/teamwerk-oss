-- Indizes auf Fremdschlüssel-Spalten im Chat (Performance-Review 10/2026).
--
-- Ohne Index prüft SQLite beim Löschen einer Nachricht bzw. eines Mediums
-- jeden Verweis per Scan über die ganze messages-Tabelle. Gemessen: Konto mit
-- 500 Nachrichten löschen hielt die Schreibsperre 4,8 s (mit Index 0,17 s);
-- das Aufräumen verwaister Bilder scannt je Bild einmal messages.
-- Partiell, weil die Spalten meist NULL sind.
CREATE INDEX IF NOT EXISTS idx_messages_reply_to ON messages(reply_to_id) WHERE reply_to_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_messages_media ON messages(media_id) WHERE media_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_broadcasts_media ON broadcasts(media_id) WHERE media_id IS NOT NULL;
