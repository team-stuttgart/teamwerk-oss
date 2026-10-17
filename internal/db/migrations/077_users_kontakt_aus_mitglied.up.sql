-- Nutzerprofil aus dem verknüpften Mitglied nachfüllen.
--
-- Das Profil liest Name, Adresse und Geburtsdatum aus users, der Vorstand pflegt
-- members; bis zu dieser Version wurde nichts übertragen. Zusätzlich leerte
-- PUT /api/profile/me beim Wechsel der Karten-App (Tab „Sonstiges", nur
-- maps_provider im Body) alle übrigen Profilfelder.
--
-- Gefüllt werden nur LEERE users-Felder, und nur wenn dem Nutzer genau ein
-- Mitglied gehört (sonst ist kein Datensatz maßgeblich). Selbst gepflegte Werte
-- bleiben unangetastet. Reine Nutzer ohne Mitglied deckt diese Migration nicht
-- ab — dafür deploy/restore-profile.sql (aus einem Backup, manuell).

UPDATE users SET first_name = (SELECT m.first_name FROM members m WHERE m.user_id = users.id)
WHERE COALESCE(first_name, '') = ''
  AND (SELECT COUNT(*) FROM members m WHERE m.user_id = users.id) = 1
  AND (SELECT COALESCE(m.first_name, '') FROM members m WHERE m.user_id = users.id) <> '';

UPDATE users SET last_name = (SELECT m.last_name FROM members m WHERE m.user_id = users.id)
WHERE COALESCE(last_name, '') = ''
  AND (SELECT COUNT(*) FROM members m WHERE m.user_id = users.id) = 1
  AND (SELECT COALESCE(m.last_name, '') FROM members m WHERE m.user_id = users.id) <> '';

UPDATE users SET street = (SELECT m.street FROM members m WHERE m.user_id = users.id)
WHERE COALESCE(street, '') = ''
  AND (SELECT COUNT(*) FROM members m WHERE m.user_id = users.id) = 1
  AND (SELECT COALESCE(m.street, '') FROM members m WHERE m.user_id = users.id) <> '';

UPDATE users SET zip = (SELECT m.zip FROM members m WHERE m.user_id = users.id)
WHERE COALESCE(zip, '') = ''
  AND (SELECT COUNT(*) FROM members m WHERE m.user_id = users.id) = 1
  AND (SELECT COALESCE(m.zip, '') FROM members m WHERE m.user_id = users.id) <> '';

UPDATE users SET city = (SELECT m.city FROM members m WHERE m.user_id = users.id)
WHERE COALESCE(city, '') = ''
  AND (SELECT COUNT(*) FROM members m WHERE m.user_id = users.id) = 1
  AND (SELECT COALESCE(m.city, '') FROM members m WHERE m.user_id = users.id) <> '';

-- members.date_of_birth kann als Timestamp vorliegen ("2008-04-15T00:00:00Z") —
-- users führt reines Datum.
UPDATE users SET date_of_birth = (SELECT substr(m.date_of_birth, 1, 10) FROM members m WHERE m.user_id = users.id)
WHERE COALESCE(date_of_birth, '') = ''
  AND (SELECT COUNT(*) FROM members m WHERE m.user_id = users.id) = 1
  AND (SELECT COALESCE(m.date_of_birth, '') FROM members m WHERE m.user_id = users.id) <> '';
