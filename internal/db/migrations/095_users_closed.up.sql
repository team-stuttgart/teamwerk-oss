-- Change nutzerkonto-schliessen: ein Konto lässt sich endgültig schließen,
-- optional mit Datenreduktion (pseudonym/anonym). `can_login` allein taugt
-- nicht als Merker (0 heißt auch „Kinderkonto noch nicht aktiviert“), und
-- Reset/Aktivierung setzen es wieder auf 1. Das Vorgänger-Binary ignoriert
-- die Spalten und den unbekannten Block.
ALTER TABLE users ADD COLUMN closed_at DATETIME NULL;
ALTER TABLE users ADD COLUMN closed_by INTEGER NULL REFERENCES users(id) ON DELETE SET NULL;
ALTER TABLE users ADD COLUMN anonymization TEXT NOT NULL DEFAULT 'none'
  CHECK (anonymization IN ('none','pseudonym','anonym'));
ALTER TABLE users ADD COLUMN pseudonym TEXT NULL;
CREATE UNIQUE INDEX users_pseudonym_unique ON users(pseudonym) WHERE pseudonym IS NOT NULL;

-- Seed: jede vereinsweite Funktion mit `nutzer: write` bekommt den Block
-- (Muster 080). Mannschaftsgebundene Funktionen bleiben unverändert.
INSERT INTO club_function_permissions (function_id, block, level)
SELECT p.function_id, 'konten_schliessen', 'write'
FROM club_function_permissions p
JOIN club_functions cf ON cf.id = p.function_id
WHERE p.block = 'nutzer' AND p.level = 'write' AND cf.scope = 'verein'
  AND NOT EXISTS (
    SELECT 1 FROM club_function_permissions x
    WHERE x.function_id = p.function_id AND x.block = 'konten_schliessen'
  );
