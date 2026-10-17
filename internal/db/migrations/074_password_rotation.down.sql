DROP TABLE IF EXISTS password_rotations;
DELETE FROM system_settings WHERE key IN ('password_max_age_days', 'password_warn_days');
DROP TABLE IF EXISTS password_history;
ALTER TABLE users DROP COLUMN password_changed_at;
