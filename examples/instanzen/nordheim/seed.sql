-- HSG Nordheim-Südhausen: Spielgemeinschaft mit zwei Stammvereinen.
INSERT OR IGNORE INTO system_settings (key, value) VALUES
  ('club_aliases', '["HSG Nordheim-Südhausen","HSG Nordheim-Südhausen 2","HSG N-S"]'),
  ('welcome_mail_subject', 'Herzlich willkommen in der {{Verein}}!'),
  ('welcome_mail_body', 'Hallo {{Vorname}},

willkommen in unserer Spielgemeinschaft! Deine Mitgliedsnummer lautet {{Mitgliedsnummer}}.
Bei Fragen hilft Dir die Koordination der Spielgemeinschaft weiter.

Eure {{Verein}}');
-- Datenschutz bewusst ungepflegt: /datenschutz zeigt die neutrale Vorlage mit Hinweis.

INSERT OR IGNORE INTO stammvereine (name, sort_order) VALUES
  ('TV Nordheim 1888', 10),
  ('SC Südhausen', 20);

-- Koordination der Spielgemeinschaft: pflegt Kader und Spielbetrieb vereinsweit.
INSERT OR IGNORE INTO club_functions (key, label, description, scope, leadership_group, chat_visible_default, sort_order)
VALUES ('sg_koordination', 'SG-Koordination', 'Abstimmung zwischen den Stammvereinen', 'verein', 1, 1, 36);
INSERT OR IGNORE INTO club_function_permissions (function_id, block, level)
SELECT id, b.block, b.level FROM club_functions,
  (SELECT 'kader' AS block, 'write' AS level UNION ALL SELECT 'spielbetrieb', 'write' UNION ALL
   SELECT 'mitglieder', 'read' UNION ALL SELECT 'vereinsdaten', 'read') b
WHERE key = 'sg_koordination';
