-- vereinsfunktionen-rechte, Gruppe 6: mannschaftsgebundene Funktionen über
-- Trainer hinaus.
--
-- 1) kader_staff: Zuordnung Person → Kader je mannschaftsgebundener Funktion.
--    Backfill aus kader_trainers mit function_key = 'trainer'.
-- 2) kader_trainers wird eine View auf die Trainer-Zuordnungen; INSTEAD-OF-
--    Trigger halten die bestehenden Schreiber (kader, practicegroups)
--    unverändert lauffähig. Die äußere Konfliktklausel (INSERT OR IGNORE)
--    gilt dabei auch für das INSERT im Trigger.
-- 3) team_memberships und user_accessible_teams zählen alle Mannschafts-
--    funktionen (ein Teammanager sieht die Termine seiner Mannschaft wie ein
--    Trainer); trainer_memberships bleibt bei der Trainer-Funktion.
-- 4) kader_staff_rights: Zuordnung samt Stufen der Funktion — nur nicht
--    archivierte, mannschaftsgebundene Funktionen. Wie bisher bei
--    kader_trainers zählt die Eintragung; ob die Person die Funktion noch
--    trägt, prüft das Router-Gate über den Token. Baustein aller
--    Mannschaftsprüfungen (appdb.StaffOf).
--
-- Additiv für das Vorgänger-Binary: kader_trainers bleibt lesbar und
-- beschreibbar, die drei Views liefern für den Seed dieselben Zeilen.

CREATE TABLE kader_staff (
    kader_id     INTEGER NOT NULL REFERENCES kader(id)   ON DELETE CASCADE,
    member_id    INTEGER NOT NULL REFERENCES members(id) ON DELETE CASCADE,
    function_key TEXT    NOT NULL REFERENCES club_functions(key) ON UPDATE RESTRICT ON DELETE RESTRICT,
    PRIMARY KEY (kader_id, member_id, function_key)
);
CREATE INDEX idx_kader_staff_member ON kader_staff(member_id);

INSERT INTO kader_staff (kader_id, member_id, function_key)
SELECT kader_id, member_id, 'trainer' FROM kader_trainers;

DROP VIEW team_memberships;
DROP VIEW trainer_memberships;
DROP VIEW user_accessible_teams;
DROP TABLE kader_trainers;

CREATE VIEW kader_trainers AS
SELECT kader_id, member_id FROM kader_staff WHERE function_key = 'trainer';

CREATE TRIGGER kader_trainers_insert INSTEAD OF INSERT ON kader_trainers
BEGIN
    INSERT INTO kader_staff (kader_id, member_id, function_key)
    VALUES (NEW.kader_id, NEW.member_id, 'trainer');
END;

CREATE TRIGGER kader_trainers_delete INSTEAD OF DELETE ON kader_trainers
BEGIN
    DELETE FROM kader_staff
    WHERE kader_id = OLD.kader_id AND member_id = OLD.member_id AND function_key = 'trainer';
END;

CREATE VIEW team_memberships AS
SELECT km.id, km.member_id, k.team_id, k.season_id, 0 AS is_primary
FROM kader_members km
JOIN kader k ON k.id = km.kader_id
WHERE k.team_id IS NOT NULL
UNION
SELECT ks.kader_id * 100000 + ks.member_id, ks.member_id, k.team_id, k.season_id, 0
FROM (SELECT DISTINCT kader_id, member_id FROM kader_staff) ks
JOIN kader k ON k.id = ks.kader_id
WHERE k.team_id IS NOT NULL;

CREATE VIEW trainer_memberships AS
SELECT kt.kader_id * 100000 + kt.member_id AS id, kt.member_id, k.team_id, k.season_id
FROM kader_trainers kt
JOIN kader k ON k.id = kt.kader_id
WHERE k.team_id IS NOT NULL;

CREATE VIEW user_accessible_teams AS
SELECT m.user_id, k.team_id, k.season_id
FROM kader_members km
JOIN kader k ON k.id = km.kader_id
JOIN members m ON m.id = km.member_id
WHERE k.team_id IS NOT NULL
UNION ALL
SELECT fl.parent_user_id AS user_id, k.team_id, k.season_id
FROM family_links fl
JOIN kader_members km ON km.member_id = fl.member_id
JOIN kader k ON k.id = km.kader_id
WHERE k.team_id IS NOT NULL
UNION ALL
SELECT m.user_id, k.team_id, k.season_id
FROM (SELECT DISTINCT kader_id, member_id FROM kader_staff) ks
JOIN kader k ON k.id = ks.kader_id
JOIN members m ON m.id = ks.member_id
WHERE k.team_id IS NOT NULL
UNION ALL
SELECT m.user_id, k.team_id, k.season_id
FROM kader_extended_members kem
JOIN kader k ON k.id = kem.kader_id
JOIN members m ON m.id = kem.member_id
WHERE k.team_id IS NOT NULL
UNION ALL
SELECT fl.parent_user_id AS user_id, k.team_id, k.season_id
FROM family_links fl
JOIN kader_extended_members kem ON kem.member_id = fl.member_id
JOIN kader k ON k.id = kem.kader_id
WHERE k.team_id IS NOT NULL;

CREATE VIEW kader_staff_rights AS
SELECT ks.kader_id, ks.member_id, ks.function_key, p.block, p.level
FROM kader_staff ks
JOIN club_functions cf ON cf.key = ks.function_key AND cf.archived_at IS NULL AND cf.scope = 'mannschaft'
JOIN club_function_permissions p ON p.function_id = cf.id;
