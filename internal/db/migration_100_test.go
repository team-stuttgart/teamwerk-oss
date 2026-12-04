package db_test

import (
	"strconv"
	"testing"

	"github.com/golang-migrate/migrate/v4"
)

// TestMigration100_Entwicklungsnotizen: Notizen hängen am Mitglied (Cascade),
// Text 1–500 Zeichen, nie Training und Spiel zugleich, eine Kompetenz mit
// Notiz lässt sich nicht löschen; down entfernt die Tabelle.
func TestMigration100_Entwicklungsnotizen(t *testing.T) {
	sqlDB, m := newMigrator(t)
	if err := m.Migrate(100); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up to 100: %v", err)
	}
	mustExec := func(q string, args ...any) {
		t.Helper()
		if _, err := sqlDB.Exec(q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	mustExec(`PRAGMA foreign_keys = ON`)
	mustExec(`INSERT INTO seasons (id, name, start_date, end_date, is_active) VALUES (1, '2026/27', '2026-08-01', '2027-07-31', 1)`)
	mustExec(`INSERT INTO kader (id, season_id, age_class, gender) VALUES (1, 1, 'D-Jugend', 'm')`)
	mustExec(`INSERT INTO members (id, first_name, last_name) VALUES (1, 'Max', 'Mustermann')`)
	var comp int
	if err := sqlDB.QueryRow(`SELECT id FROM competencies ORDER BY id LIMIT 1`).Scan(&comp); err != nil {
		t.Fatalf("competency: %v", err)
	}
	mustExec(`INSERT INTO development_notes (member_id, kader_id, competency_id, noted_on, text) VALUES (1, 1, ?, '2026-10-01', 'Sperre sauber')`, comp)

	for name, q := range map[string]string{
		"leerer Text":    `INSERT INTO development_notes (member_id, kader_id, noted_on, text) VALUES (1, 1, '2026-10-01', '')`,
		"Training+Spiel": `INSERT INTO development_notes (member_id, kader_id, training_session_id, game_id, noted_on, text) VALUES (1, 1, 1, 1, '2026-10-01', 'x')`,
		"Kompetenz weg":  `DELETE FROM competencies WHERE id = ` + strconv.Itoa(comp),
	} {
		if _, err := sqlDB.Exec(q); err == nil {
			t.Errorf("%s: erwartet Fehler", name)
		}
	}
	mustExec(`DELETE FROM members WHERE id = 1`)
	var n int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM development_notes`).Scan(&n); err != nil || n != 0 {
		t.Errorf("Cascade am Mitglied: %d Notizen (%v)", n, err)
	}
	mustExec(`PRAGMA foreign_keys = OFF`)
	if err := m.Migrate(99); err != nil {
		t.Fatalf("migrate down to 99: %v", err)
	}
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE name = 'development_notes'`).Scan(&n); err != nil || n != 0 {
		t.Errorf("Tabelle nach down noch da: %d (%v)", n, err)
	}
}
