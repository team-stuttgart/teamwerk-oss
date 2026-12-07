-- Admin-Rolle auf Zeit (Change admin-rolle-auf-zeit): Endzeit der angenommenen
-- Admin-Rolle je Anmeldung. NULL = Sitzung ohne Admin-Rolle. Die
-- Refresh-Rotation übernimmt den Wert, verlängert ihn aber nie.
ALTER TABLE refresh_tokens ADD COLUMN admin_until DATETIME;
