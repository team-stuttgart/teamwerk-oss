-- Change chat-gruppen-block: der Block `mitteilungen` verleiht keine Sicht mehr
-- auf fremde Mannschafts- und Übungsgruppen-Chats; die steckt im neuen Block
-- `chat_gruppen`. Damit sich für bestehende Funktionen nichts ändert, bekommt
-- jede vereinsweite Funktion mit `mitteilungen: write` auch `chat_gruppen:
-- write`. Mannschaftsgebundene Funktionen bleiben unverändert (chat_gruppen ist
-- nicht mannschaftsfähig). Das Vorgänger-Binary ignoriert den unbekannten Block.
INSERT INTO club_function_permissions (function_id, block, level)
SELECT p.function_id, 'chat_gruppen', 'write'
FROM club_function_permissions p
JOIN club_functions cf ON cf.id = p.function_id
WHERE p.block = 'mitteilungen' AND p.level = 'write' AND cf.scope = 'verein'
  AND NOT EXISTS (
    SELECT 1 FROM club_function_permissions x
    WHERE x.function_id = p.function_id AND x.block = 'chat_gruppen'
  );
