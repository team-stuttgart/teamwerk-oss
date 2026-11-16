-- Change kinderschutz-datensparsam (§ 72a Abs. 5 SGB VIII): Daten auf das
-- Nötige kürzen. Ausstellungs- und Schulungsdatum nur noch auf den Monat
-- (Monatserster), beim Führungszeugnis entfällt das Datum der Einsichtnahme
-- (done_on = issued_on).
UPDATE child_protection_records SET issued_on = substr(issued_on, 1, 7) || '-01' WHERE issued_on IS NOT NULL;
UPDATE child_protection_records SET done_on = issued_on WHERE kind = 'fuehrungszeugnis';
UPDATE child_protection_records SET done_on = substr(done_on, 1, 7) || '-01' WHERE kind <> 'fuehrungszeugnis';
