package db_test

import (
	"testing"

	"github.com/golang-migrate/migrate/v4"
)

// TestMigration099_Spielerentwicklung: Funktionen mit training:write bekommen
// spielerentwicklung:write, training:read nichts, ein vorhandener Eintrag
// bleibt. Sieben Startkompetenzen, Skala 1–10 per CHECK, eine benutzte
// Kompetenz lässt sich nicht löschen (Change spielerentwicklung).
func TestMigration099_Spielerentwicklung(t *testing.T) {
	sqlDB, m := newMigrator(t)
	if err := m.Migrate(98); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up to 98: %v", err)
	}
	if _, err := sqlDB.Exec(`
		INSERT INTO club_functions (id, key, label, scope) VALUES
			(100, 'co_trainer',  'Co-Trainer',  'mannschaft'),
			(101, 'nur_lesen',   'Nur lesen',   'verein'),
			(102, 'vorbelegt',   'Vorbelegt',   'verein');
		INSERT INTO club_function_permissions (function_id, block, level) VALUES
			(100, 'training', 'write'),
			(101, 'training', 'read'),
			(102, 'training', 'write'),
			(102, 'spielerentwicklung', 'read');
	`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := m.Migrate(99); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up to 99: %v", err)
	}
	level := func(fn int) string {
		t.Helper()
		var l string
		err := sqlDB.QueryRow(`SELECT level FROM club_function_permissions
			WHERE function_id = ? AND block = 'spielerentwicklung'`, fn).Scan(&l)
		if err != nil {
			return ""
		}
		return l
	}
	for _, c := range []struct {
		name string
		fn   int
		want string
	}{
		{"mannschaftsgebunden training:write", 100, "write"},
		{"training nur read", 101, ""},
		{"vorhandener Eintrag bleibt", 102, "read"},
	} {
		if got := level(c.fn); got != c.want {
			t.Errorf("%s: %q, erwartet %q", c.name, got, c.want)
		}
	}
	var trainer string
	if err := sqlDB.QueryRow(`SELECT p.level FROM club_function_permissions p
		JOIN club_functions cf ON cf.id = p.function_id
		WHERE cf.key = 'trainer' AND p.block = 'spielerentwicklung'`).Scan(&trainer); err != nil || trainer != "write" {
		t.Errorf("trainer: %q, %v", trainer, err)
	}
	var n int
	sqlDB.QueryRow(`SELECT COUNT(*) FROM competencies WHERE archived_at IS NULL`).Scan(&n)
	if n != 7 {
		t.Errorf("Startkompetenzen: %d, erwartet 7", n)
	}

	if _, err := sqlDB.Exec(`PRAGMA foreign_keys = ON`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`
		INSERT INTO seasons (id, name, start_date, end_date, is_active) VALUES (900, '2026/27', '2026-08-01', '2027-07-31', 1);
		INSERT INTO kader (id, season_id, age_class, gender) VALUES (900, 900, 'C', 'm');
		INSERT INTO members (id, first_name, last_name, status) VALUES (900, 'Max', 'Mustermann', 'aktiv');
		INSERT INTO users (id, email, password) VALUES (900, 'trainer@example.org', 'x');
		INSERT INTO development_rounds (id, kader_id, title, held_on) VALUES (900, 900, 'Herbst', '2026-10-01');
		INSERT INTO development_round_competencies (round_id, competency_id, sort_order) VALUES (900, 1, 1);
		INSERT INTO development_assessments (id, round_id, member_id, rater_user_id) VALUES (900, 900, 900, 900);
	`); err != nil {
		t.Fatalf("fixture: %v", err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO development_scores (assessment_id, competency_id, score) VALUES (900, 1, 11)`); err == nil {
		t.Error("Wert 11 muss am CHECK scheitern")
	}
	if _, err := sqlDB.Exec(`INSERT INTO development_scores (assessment_id, competency_id, score) VALUES (900, 1, 10)`); err != nil {
		t.Errorf("Wert 10: %v", err)
	}
	if _, err := sqlDB.Exec(`DELETE FROM competencies WHERE id = 1`); err == nil {
		t.Error("benutzte Kompetenz darf nicht löschbar sein")
	}
	if _, err := sqlDB.Exec(`INSERT INTO competencies (label, sort_order) VALUES ('passqualität', 8)`); err == nil {
		t.Error("doppelte Bezeichnung (ohne Groß/Klein) muss scheitern")
	}
	if _, err := sqlDB.Exec(`PRAGMA foreign_keys = OFF`); err != nil {
		t.Fatal(err)
	}

	if err := m.Migrate(98); err != nil {
		t.Fatalf("down to 98: %v", err)
	}
	sqlDB.QueryRow(`SELECT COUNT(*) FROM club_function_permissions WHERE block = 'spielerentwicklung'`).Scan(&n)
	if n != 0 {
		t.Errorf("down muss die Seed-Zeilen entfernen, %d übrig", n)
	}
	if err := m.Migrate(99); err != nil {
		t.Fatalf("re-up to 99: %v", err)
	}
}
