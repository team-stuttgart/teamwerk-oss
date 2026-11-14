DELETE FROM club_function_permissions WHERE block = 'konten_schliessen';
DROP INDEX IF EXISTS users_pseudonym_unique;
ALTER TABLE users DROP COLUMN pseudonym;
ALTER TABLE users DROP COLUMN anonymization;
ALTER TABLE users DROP COLUMN closed_by;
ALTER TABLE users DROP COLUMN closed_at;
