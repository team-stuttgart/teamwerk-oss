DROP TABLE IF EXISTS chat_report_keys;
DROP TABLE IF EXISTS chat_reports;
DROP TRIGGER IF EXISTS chat_identity_user_deleted;
DROP TABLE IF EXISTS chat_epoch_members;
DROP TABLE IF EXISTS chat_identity_keys;
ALTER TABLE conversation_members DROP COLUMN history_after_id;
ALTER TABLE messages DROP COLUMN enc_body;
