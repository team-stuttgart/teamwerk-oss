-- SV Musterstadt: Einstellungen, die sonst der Vorstand in der App pflegt.
-- Läuft einmal nach den Migrationen (scripts/local.sh); spätere Änderungen in
-- der App bleiben erhalten.
INSERT OR IGNORE INTO system_settings (key, value) VALUES
  ('club_aliases', '["SV Musterstadt","SV Musterstadt 2","SV Musterstadt 3"]'),
  ('welcome_mail_subject', 'Willkommen in der Handballabteilung des {{Verein}}'),
  ('welcome_mail_body', '{{Anrede}} {{Vorname}},

schön, dass Du seit dem {{Eintrittsdatum}} bei uns bist (Mitgliedsnummer {{Mitgliedsnummer}}).
Termine, Dienste und Mitfahrgelegenheiten findest Du ab sofort in TeamWERK.

Sportliche Grüße
Abteilungsleitung Handball, {{Verein}}'),
  ('privacy_markdown', '## Verantwortlicher

SV Musterstadt 1890 e. V., Am Sportpark 1, 12345 Musterstadt
E-Mail: vorstand@sv-musterstadt.example

## Zweck

Wir verarbeiten Mitgliedsdaten zur Organisation des Spiel- und Trainingsbetriebs (Art. 6 Abs. 1 lit. b DSGVO).
Spielpläne und Ergebnisse stammen aus den öffentlichen Daten des Handballverbands.

## Speicherdauer

Bis zum Ende der Mitgliedschaft, danach gemäß gesetzlicher Aufbewahrungsfristen.');

-- Zusätzliche Vereinsfunktion: Jugendleitung mit Lese- und Trainingsrechten.
INSERT OR IGNORE INTO club_functions (key, label, description, scope, leadership_group, chat_visible_default, sort_order)
VALUES ('jugendleitung', 'Jugendleitung', 'Koordiniert den Jugendbereich der Abteilung', 'verein', 1, 1, 35);
INSERT OR IGNORE INTO club_function_permissions (function_id, block, level)
SELECT id, b.block, b.level FROM club_functions,
  (SELECT 'mitglieder' AS block, 'read' AS level UNION ALL
   SELECT 'kader', 'read' UNION ALL SELECT 'training', 'write' UNION ALL SELECT 'mitteilungen', 'write') b
WHERE key = 'jugendleitung';
