DELETE FROM club_function_permissions WHERE block = 'kinderschutz';
DELETE FROM system_settings WHERE key LIKE 'kinderschutz_gueltigkeit_%';
DROP TABLE IF EXISTS child_protection_presence;
DROP TABLE IF EXISTS child_protection_records;
ALTER TABLE club_functions DROP COLUMN child_protection_required;
