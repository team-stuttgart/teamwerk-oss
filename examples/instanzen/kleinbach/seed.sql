-- TV Kleinbach: nur die Datenschutzerklärung, sonst Standardwerte.
INSERT OR IGNORE INTO system_settings (key, value) VALUES
  ('club_aliases', '["TV Kleinbach"]'),
  ('privacy_markdown', '## Verantwortlicher

TV Kleinbach 1920 e. V., Dorfstraße 3, 45678 Kleinbach
E-Mail: handball@tv-kleinbach.example

Wir nutzen TeamWERK ausschließlich für die Organisation unserer Handballmannschaften.
Es findet keine Analyse des Nutzungsverhaltens statt, und es werden keine Daten von externen Diensten abgerufen.');

-- Hallenwart: pflegt Dienste und Diensttypen, sonst keine Verwaltungsrechte.
INSERT OR IGNORE INTO club_functions (key, label, description, scope, sort_order)
VALUES ('hallenwart', 'Hallenwart', 'Hallendienste und Kioskplan', 'verein', 60);
INSERT OR IGNORE INTO club_function_permissions (function_id, block, level)
SELECT id, b.block, b.level FROM club_functions,
  (SELECT 'dienste_verwaltung' AS block, 'write' AS level UNION ALL SELECT 'dienste', 'write') b
WHERE key = 'hallenwart';
