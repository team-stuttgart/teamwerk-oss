package db_test

import (
	"testing"

	"github.com/golang-migrate/migrate/v4"
)

// TestMigration096_Kinderschutz: trainer wird pflichtig, vereinsweite
// Funktionen mit mitglieder:write bekommen kinderschutz:write, Funktionen mit
// mitglieder:read und mannschaftsgebundene nicht. Ein Führungszeugnis ohne
// Ausstellungsdatum oder ohne „kein Eintrag“ lehnt der CHECK ab (Change
// kinderschutz-nachweise).
func TestMigration096_Kinderschutz(t *testing.T) {
	sqlDB, m := newMigrator(t)
	if err := m.Migrate(95); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up to 95: %v", err)
	}
	if _, err := sqlDB.Exec(`
		INSERT INTO club_functions (id, key, label, scope) VALUES
			(100, 'sekretariat', 'Sekretariat', 'verein'),
			(101, 'nur_lesen',   'Nur lesen',   'verein'),
			(102, 'co_trainer',  'Co-Trainer',  'mannschaft');
		INSERT INTO club_function_permissions (function_id, block, level) VALUES
			(100, 'mitglieder', 'write'),
			(101, 'mitglieder', 'read'),
			(102, 'mitglieder', 'write');
		INSERT INTO members (id, first_name, last_name, status) VALUES (900, 'Max', 'Mustermann', 'aktiv');
	`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := m.Migrate(96); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up to 96: %v", err)
	}
	has := func(fn int) bool {
		t.Helper()
		var n int
		if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM club_function_permissions
			WHERE function_id = ? AND block = 'kinderschutz' AND level = 'write'`, fn).Scan(&n); err != nil {
			t.Fatalf("query: %v", err)
		}
		return n > 0
	}
	for _, c := range []struct {
		name string
		fn   int
		want bool
	}{
		{"vereinsweit mitglieder:write", 100, true},
		{"mitglieder nur read", 101, false},
		{"mannschaftsgebunden", 102, false},
	} {
		if got := has(c.fn); got != c.want {
			t.Errorf("%s: kinderschutz=%v, erwartet %v", c.name, got, c.want)
		}
	}
	required := func(key string) int {
		t.Helper()
		var v int
		if err := sqlDB.QueryRow(`SELECT child_protection_required FROM club_functions WHERE key = ?`, key).Scan(&v); err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		return v
	}
	if required("trainer") != 1 {
		t.Error("trainer muss nachweispflichtig sein")
	}
	if required("sekretariat") != 0 {
		t.Error("andere Funktionen bleiben ohne Pflicht")
	}
	var months string
	if err := sqlDB.QueryRow(`SELECT value FROM system_settings WHERE key = 'kinderschutz_gueltigkeit_fuehrungszeugnis'`).Scan(&months); err != nil || months != "60" {
		t.Errorf("Vorgabe Führungszeugnis: %q, %v", months, err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO child_protection_records (member_id, kind, done_on) VALUES (900, 'fuehrungszeugnis', '2026-10-01')`); err == nil {
		t.Error("Führungszeugnis ohne Ausstellungsdatum muss am CHECK scheitern")
	}
	if _, err := sqlDB.Exec(`INSERT INTO child_protection_records (member_id, kind, done_on, issued_on) VALUES (900, 'fuehrungszeugnis', '2026-10-01', '2026-09-01')`); err == nil {
		t.Error("Führungszeugnis ohne no_relevant_entry muss am CHECK scheitern")
	}
	if _, err := sqlDB.Exec(`INSERT INTO child_protection_records (member_id, kind, done_on, issued_on, no_relevant_entry) VALUES (900, 'fuehrungszeugnis', '2026-10-01', '2026-09-01', 1)`); err != nil {
		t.Errorf("gültiges Führungszeugnis: %v", err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO child_protection_records (member_id, kind, done_on) VALUES (900, 'unbekannt', '2026-10-01')`); err == nil {
		t.Error("unbekannte Art muss am CHECK scheitern")
	}

	if err := m.Migrate(95); err != nil {
		t.Fatalf("down to 95: %v", err)
	}
	var n int
	sqlDB.QueryRow(`SELECT COUNT(*) FROM club_function_permissions WHERE block = 'kinderschutz'`).Scan(&n)
	if n != 0 {
		t.Errorf("down muss die Seed-Zeilen entfernen, %d übrig", n)
	}
	if err := m.Migrate(96); err != nil {
		t.Fatalf("re-up to 96: %v", err)
	}
}
