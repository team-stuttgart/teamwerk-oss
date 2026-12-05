-- Sportprofil am Mitglied (Change spielerentwicklung-integriert): eine geordnete
-- Positionsliste (erste = Hauptposition) und die Wurfhand. Überführt die
-- Kommaliste members.position und Positionen/Wurfhand des Entwicklungsprofils;
-- keine bisher gespeicherte Position geht verloren (unbekannte Werte bleiben
-- stehen, bis jemand sie in der Oberfläche entfernt).

ALTER TABLE members ADD COLUMN positions TEXT NOT NULL DEFAULT '[]';
ALTER TABLE members ADD COLUMN throwing_hand TEXT NOT NULL DEFAULT ''
    CHECK (throwing_hand IN ('','rechts','links','beidseitig'));

-- Bezeichnungen vereinheitlichen (Katalog internal/members/positions.go),
-- Groß-/Kleinschreibung egal, Kürzel inklusive.
CREATE TEMP TABLE pos_alias (alias TEXT PRIMARY KEY COLLATE NOCASE, name TEXT NOT NULL);
INSERT INTO pos_alias (alias, name) VALUES
    ('Torwart', 'Torwart'), ('Tor', 'Torwart'), ('TW', 'Torwart'),
    ('Linksaußen', 'Linksaußen'), ('Links außen', 'Linksaußen'), ('LA', 'Linksaußen'),
    ('Rechtsaußen', 'Rechtsaußen'), ('Rechts außen', 'Rechtsaußen'), ('RA', 'Rechtsaußen'),
    ('Rückraum links', 'Rückraum links'), ('RL', 'Rückraum links'),
    ('Rückraum Mitte', 'Rückraum Mitte'), ('RM', 'Rückraum Mitte'),
    ('Rückraum rechts', 'Rückraum rechts'), ('RR', 'Rückraum rechts'),
    ('Kreisläufer', 'Kreisläufer'), ('Kreis', 'Kreisläufer'), ('KL', 'Kreisläufer'),
    ('Universal', 'Universal'), ('UN', 'Universal');

-- Quelle 0: Entwicklungsprofil in seiner Reihenfolge; Quelle 1: Kommaliste.
CREATE TEMP TABLE pos_src (member_id INTEGER NOT NULL, src INTEGER NOT NULL, ord INTEGER NOT NULL, raw TEXT NOT NULL);

INSERT INTO pos_src (member_id, src, ord, raw)
SELECT p.member_id, 0, CAST(j.key AS INTEGER), trim(j.value)
FROM player_development_profiles p, json_each(p.positions) j
WHERE json_valid(p.positions) AND trim(COALESCE(j.value, '')) <> '';

WITH RECURSIVE split(member_id, ord, item, rest) AS (
    SELECT id, 0, '', replace(replace(position, ';', ','), '/', ',') || ','
    FROM members WHERE trim(COALESCE(position, '')) <> ''
    UNION ALL
    SELECT member_id, ord + 1,
           trim(substr(rest, 1, instr(rest, ',') - 1)),
           substr(rest, instr(rest, ',') + 1)
    FROM split WHERE rest <> ''
)
INSERT INTO pos_src (member_id, src, ord, raw)
SELECT member_id, 1, ord, item FROM split WHERE item <> '';

UPDATE members SET positions = (
    SELECT json_group_array(name) FROM (
        SELECT COALESCE(a.name, s.raw) AS name, MIN(s.src * 100000 + s.ord) AS k
        FROM pos_src s LEFT JOIN pos_alias a ON a.alias = s.raw
        WHERE s.member_id = members.id
        GROUP BY COALESCE(a.name, s.raw)
        ORDER BY k
    )
)
WHERE id IN (SELECT member_id FROM pos_src);

UPDATE members SET throwing_hand = (
    SELECT p.throwing_hand FROM player_development_profiles p WHERE p.member_id = members.id
)
WHERE id IN (SELECT member_id FROM player_development_profiles WHERE throwing_hand <> '');

DROP TABLE pos_src;
DROP TABLE pos_alias;

ALTER TABLE members DROP COLUMN position;
ALTER TABLE player_development_profiles DROP COLUMN positions;
ALTER TABLE player_development_profiles DROP COLUMN throwing_hand;
