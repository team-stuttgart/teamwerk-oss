-- Change kinderschutz-nachweise: Ehrenkodex, Selbstverpflichtung, erweitertes
-- Führungszeugnis und Sensibilisierungsschulung je Mitglied. Pflichtig ist,
-- wer eine Funktion mit child_protection_required trägt. Vom Führungszeugnis
-- wird nur die Einsichtnahme festgehalten (§ 72a SGB VIII), nie eine Kopie.

ALTER TABLE club_functions ADD COLUMN child_protection_required INTEGER NOT NULL DEFAULT 0
  CHECK (child_protection_required IN (0,1));
UPDATE club_functions SET child_protection_required = 1 WHERE key = 'trainer';

CREATE TABLE child_protection_records (
    id                INTEGER  PRIMARY KEY AUTOINCREMENT,
    member_id         INTEGER  NOT NULL REFERENCES members(id) ON DELETE CASCADE,
    kind              TEXT     NOT NULL
                      CHECK (kind IN ('ehrenkodex','selbstverpflichtung','fuehrungszeugnis','schulung')),
    done_on           TEXT     NOT NULL,
    issued_on         TEXT     NULL,
    no_relevant_entry INTEGER  NOT NULL DEFAULT 0 CHECK (no_relevant_entry IN (0,1)),
    recorded_by       INTEGER  NULL REFERENCES users(id) ON DELETE SET NULL,
    recorded_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CHECK (kind <> 'fuehrungszeugnis' OR (issued_on IS NOT NULL AND no_relevant_entry = 1))
);
CREATE INDEX idx_child_protection_records_member ON child_protection_records(member_id, kind);
CREATE INDEX idx_child_protection_records_recorded_by ON child_protection_records(recorded_by);

-- Wann ein Mitglied zuletzt nachweispflichtig war; Grundlage der Löschfrist
-- für Führungszeugnis-Angaben (sechs Monate, § 72a Abs. 5 SGB VIII).
CREATE TABLE child_protection_presence (
    member_id        INTEGER PRIMARY KEY REFERENCES members(id) ON DELETE CASCADE,
    last_required_on TEXT    NOT NULL
);

-- Gültigkeit je Nachweisart in Monaten, 0 = unbefristet.
INSERT OR IGNORE INTO system_settings (key, value) VALUES
    ('kinderschutz_gueltigkeit_ehrenkodex', '0'),
    ('kinderschutz_gueltigkeit_selbstverpflichtung', '0'),
    ('kinderschutz_gueltigkeit_fuehrungszeugnis', '60'),
    ('kinderschutz_gueltigkeit_schulung', '48');

-- Seed: jede vereinsweite Funktion mit `mitglieder: write` bekommt
-- `kinderschutz: write` (Muster 080/095).
INSERT INTO club_function_permissions (function_id, block, level)
SELECT p.function_id, 'kinderschutz', 'write'
FROM club_function_permissions p
JOIN club_functions cf ON cf.id = p.function_id
WHERE p.block = 'mitglieder' AND p.level = 'write' AND cf.scope = 'verein'
  AND NOT EXISTS (
    SELECT 1 FROM club_function_permissions x
    WHERE x.function_id = p.function_id AND x.block = 'kinderschutz'
  );
