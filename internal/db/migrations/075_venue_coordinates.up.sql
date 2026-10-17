-- Koordinaten einer Spielstätte (WGS84). Der Apple-Karten-Link setzt damit die
-- Stecknadel exakt, statt eine Adresse zu suchen: Apple übergeht bei der
-- Adresssuche die PLZ und landet in einem Nachbarort mit gleichnamiger Straße.
-- Nullable: ermittelt beim Speichern per Geocoding, von Hand korrigierbar.
ALTER TABLE venues ADD COLUMN latitude REAL;
ALTER TABLE venues ADD COLUMN longitude REAL;
