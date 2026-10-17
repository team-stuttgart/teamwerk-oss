package db_test

import (
	"testing"

	"github.com/golang-migrate/migrate/v4"
)

// TestMigration079_KaderStaff: Trainer-Zuordnungen wandern nach kader_staff,
// kader_trainers bleibt als View lesbar und über INSTEAD-OF-Trigger
// beschreibbar (die Schreiber in kader/practicegroups laufen unverändert),
// kader_staff_rights liefert Stufen nur für getragene Funktionen, und der
// Rückweg stellt die Tabelle wieder her.
func TestMigration079_KaderStaff(t *testing.T) {
	sqlDB, m := newMigrator(t)
	if err := m.Migrate(78); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up to 78: %v", err)
	}
	if _, err := sqlDB.Exec(`
		INSERT INTO seasons (id, name, start_date, end_date, is_active) VALUES (1, 'S', '2026-07-01', '2027-06-30', 1);
		INSERT INTO teams (id, name, age_class, gender) VALUES (1, 'Team A', 'Erwachsene', 'mixed'), (2, 'Team B', 'Erwachsene', 'mixed');
		INSERT INTO kader (id, season_id, age_class, gender, team_id, team_number) VALUES
			(1, 1, 'Erwachsene', 'mixed', 1, 1), (2, 1, 'Erwachsene', 'mixed', 2, 2);
		INSERT INTO users (id, email, password, role) VALUES (1, 'a@test.local', '', 'standard'), (2, 'b@test.local', '', 'standard');
		INSERT INTO members (id, first_name, last_name, status, user_id) VALUES
			(10, 'Max', 'Mustermann', 'aktiv', 1), (11, 'Erika', 'Musterfrau', 'aktiv', 2);
		INSERT INTO member_club_functions (member_id, function) VALUES (10, 'trainer');
		INSERT INTO kader_trainers (kader_id, member_id) VALUES (1, 10), (1, 11);
	`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := m.Migrate(79); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up to 79: %v", err)
	}
	count := func(q string, args ...any) int {
		t.Helper()
		var n int
		if err := sqlDB.QueryRow(q, args...).Scan(&n); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		return n
	}
	if n := count(`SELECT COUNT(*) FROM kader_staff WHERE function_key = 'trainer'`); n != 2 {
		t.Errorf("kader_staff: %d Trainer-Zeilen, erwartet 2", n)
	}
	if n := count(`SELECT COUNT(*) FROM kader_trainers`); n != 2 {
		t.Errorf("View kader_trainers: %d Zeilen, erwartet 2", n)
	}
	// Schreiber wie in kader/practicegroups.
	if _, err := sqlDB.Exec(`INSERT OR IGNORE INTO kader_trainers (kader_id, member_id) VALUES (2, 10), (1, 10)`); err != nil {
		t.Fatalf("INSERT OR IGNORE über die View: %v", err)
	}
	if n := count(`SELECT COUNT(*) FROM kader_trainers`); n != 3 {
		t.Errorf("nach INSERT OR IGNORE: %d Zeilen, erwartet 3 (Dublette ignoriert)", n)
	}
	if _, err := sqlDB.Exec(`DELETE FROM kader_trainers WHERE kader_id = 1 AND member_id = 11`); err != nil {
		t.Fatalf("DELETE über die View: %v", err)
	}
	if n := count(`SELECT COUNT(*) FROM kader_staff WHERE member_id = 11`); n != 0 {
		t.Errorf("DELETE über die View hat kader_staff nicht erreicht")
	}
	if n := count(`SELECT COUNT(*) FROM trainer_memberships WHERE member_id = 10`); n != 2 {
		t.Errorf("trainer_memberships: %d, erwartet 2", n)
	}
	if n := count(`SELECT COUNT(*) FROM user_accessible_teams WHERE user_id = 1`); n != 2 {
		t.Errorf("user_accessible_teams: %d, erwartet 2", n)
	}
	// Archivierte Funktionen verleihen über die Zuordnung keine Rechte mehr.
	sqlDB.Exec(`INSERT INTO kader_staff (kader_id, member_id, function_key) VALUES (1, 11, 'medien')`)
	if n := count(`SELECT COUNT(*) FROM kader_staff_rights WHERE member_id = 11`); n != 0 {
		t.Errorf("kader_staff_rights für vereinsweite Funktion: %d Zeilen", n)
	}
	sqlDB.Exec(`UPDATE club_functions SET archived_at = CURRENT_TIMESTAMP WHERE key = 'trainer'`)
	if n := count(`SELECT COUNT(*) FROM kader_staff_rights WHERE member_id = 10`); n != 0 {
		t.Errorf("kader_staff_rights für archivierte Funktion: %d Zeilen", n)
	}
	sqlDB.Exec(`UPDATE club_functions SET archived_at = NULL WHERE key = 'trainer'`)
	sqlDB.Exec(`DELETE FROM kader_staff WHERE member_id = 11`)
	if n := count(`SELECT COUNT(*) FROM kader_staff_rights WHERE member_id = 10 AND kader_id = 1 AND block = 'training' AND level = 'write'`); n != 1 {
		t.Errorf("kader_staff_rights für Trainer: %d, erwartet 1", n)
	}
	// Zuordnung zu einer unbekannten Funktion scheitert am Fremdschlüssel.
	sqlDB.Exec(`PRAGMA foreign_keys = ON`)
	if _, err := sqlDB.Exec(`INSERT INTO kader_staff (kader_id, member_id, function_key) VALUES (1, 10, 'gibtsnicht')`); err == nil {
		t.Error("kader_staff mit unbekannter Funktion angenommen")
	}
	sqlDB.Exec(`PRAGMA foreign_keys = OFF`)

	if err := m.Migrate(78); err != nil {
		t.Fatalf("migrate down to 78: %v", err)
	}
	if n := count(`SELECT COUNT(*) FROM kader_trainers`); n != 2 {
		t.Errorf("Rückweg: kader_trainers %d Zeilen, erwartet 2", n)
	}
	if n := count(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'kader_trainers'`); n != 1 {
		t.Error("Rückweg: kader_trainers ist keine Tabelle")
	}
}
