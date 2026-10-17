-- Rückweg zu 078: kader_trainers wieder als Tabelle (nur die Trainer-
-- Zuordnungen), Views wie in 001. Zuordnungen anderer Mannschaftsfunktionen
-- gehen dabei verloren.

DROP VIEW kader_staff_rights;
DROP VIEW team_memberships;
DROP VIEW trainer_memberships;
DROP VIEW user_accessible_teams;
DROP TRIGGER kader_trainers_insert;
DROP TRIGGER kader_trainers_delete;
DROP VIEW kader_trainers;

CREATE TABLE kader_trainers (
    kader_id  INTEGER NOT NULL REFERENCES kader(id)   ON DELETE CASCADE,
    member_id INTEGER NOT NULL REFERENCES members(id) ON DELETE CASCADE,
    PRIMARY KEY (kader_id, member_id)
);
INSERT INTO kader_trainers (kader_id, member_id)
SELECT kader_id, member_id FROM kader_staff WHERE function_key = 'trainer';

CREATE VIEW team_memberships AS
SELECT km.id, km.member_id, k.team_id, k.season_id, 0 AS is_primary
FROM kader_members km
JOIN kader k ON k.id = km.kader_id
WHERE k.team_id IS NOT NULL
UNION
SELECT kt.kader_id * 100000 + kt.member_id, kt.member_id, k.team_id, k.season_id, 0
FROM kader_trainers kt
JOIN kader k ON k.id = kt.kader_id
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
FROM kader_trainers kt
JOIN kader k ON k.id = kt.kader_id
JOIN members m ON m.id = kt.member_id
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

DROP TABLE kader_staff;
