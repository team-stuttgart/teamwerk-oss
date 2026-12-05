-- Rückweg: Kommaliste und Entwicklungsprofil (höchstens drei Positionen, wie
-- vor 101) aus dem Sportprofil füllen, dann die neuen Spalten entfernen.

ALTER TABLE members ADD COLUMN position TEXT;
ALTER TABLE player_development_profiles ADD COLUMN positions TEXT NOT NULL DEFAULT '[]';
ALTER TABLE player_development_profiles ADD COLUMN throwing_hand TEXT NOT NULL DEFAULT ''
    CHECK (throwing_hand IN ('','rechts','links','beidseitig'));

UPDATE members SET position = (
    SELECT group_concat(value, ', ') FROM (SELECT j.value FROM json_each(members.positions) j ORDER BY CAST(j.key AS INTEGER))
)
WHERE json_valid(positions) AND json_array_length(positions) > 0;

UPDATE player_development_profiles SET
    positions = (
        SELECT json_group_array(value) FROM (
            SELECT j.value FROM members m, json_each(m.positions) j
            WHERE m.id = player_development_profiles.member_id
            ORDER BY CAST(j.key AS INTEGER) LIMIT 3
        )
    ),
    throwing_hand = (SELECT m.throwing_hand FROM members m WHERE m.id = player_development_profiles.member_id);

ALTER TABLE members DROP COLUMN positions;
ALTER TABLE members DROP COLUMN throwing_hand;
