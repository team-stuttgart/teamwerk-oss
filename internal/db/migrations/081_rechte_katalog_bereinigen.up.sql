-- Change rechte-katalog-bereinigen: `nutzer` und `spielberichte` sind Schalter
-- (keine Lesestufe), `termine_still` ist nicht mannschaftsfähig. Die Zeilen,
-- die das bisher erlaubte, verliehen nichts (rights.Combine verwarf sie);
-- sie werden entfernt, damit Matrix und Vorschau nichts Wirkungsloses zeigen.
DELETE FROM club_function_permissions
 WHERE block IN ('nutzer', 'spielberichte') AND level = 'read';

DELETE FROM club_function_permissions
 WHERE block = 'termine_still'
   AND function_id IN (SELECT id FROM club_functions WHERE scope = 'mannschaft');
