package db_test

import (
	"testing"

	"github.com/golang-migrate/migrate/v4"
)

// TestMigration095_KontenSchliessen: jede vereinsweite Funktion mit nutzer:write
// bekommt konten_schliessen:write; Funktionen ohne nutzer:write, mit nutzer
// auf read und mannschaftsgebundene bekommen ihn nicht (Change
// nutzerkonto-schliessen). Die Spalten haben die dokumentierten Defaults.
func TestMigration095_KontenSchliessen(t *testing.T) {
	sqlDB, m := newMigrator(t)
	if err := m.Migrate(94); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up to 94: %v", err)
	}
	if _, err := sqlDB.Exec(`
		INSERT INTO club_functions (id, key, label, scope) VALUES
			(100, 'sekretariat', 'Sekretariat', 'verein'),
			(101, 'nur_lesen',   'Nur lesen',   'verein'),
			(102, 'co_trainer',  'Co-Trainer',  'mannschaft');
		INSERT INTO club_function_permissions (function_id, block, level) VALUES
			(100, 'nutzer', 'write'),
			(101, 'nutzer', 'read'),
			(102, 'nutzer', 'write');
		INSERT INTO users (id, email, password) VALUES (900, 'alt@test.local', 'x');
	`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := m.Migrate(95); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up to 95: %v", err)
	}
	has := func(fn int) bool {
		t.Helper()
		var n int
		if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM club_function_permissions
			WHERE function_id = ? AND block = 'konten_schliessen' AND level = 'write'`, fn).Scan(&n); err != nil {
			t.Fatalf("query: %v", err)
		}
		return n > 0
	}
	var vorstand int
	if err := sqlDB.QueryRow(`SELECT id FROM club_functions WHERE key = 'vorstand'`).Scan(&vorstand); err != nil {
		t.Fatalf("vorstand: %v", err)
	}
	for _, c := range []struct {
		name string
		fn   int
		want bool
	}{
		{"vereinsweit nutzer:write", 100, true},
		{"nutzer nur read", 101, false},
		{"mannschaftsgebunden", 102, false},
		{"Seed-Vorstand", vorstand, true},
	} {
		if got := has(c.fn); got != c.want {
			t.Errorf("%s: konten_schliessen=%v, erwartet %v", c.name, got, c.want)
		}
	}
	var closedAt, closedBy, pseudonym *string
	var level string
	if err := sqlDB.QueryRow(`SELECT closed_at, closed_by, anonymization, pseudonym FROM users WHERE id = 900`).
		Scan(&closedAt, &closedBy, &level, &pseudonym); err != nil {
		t.Fatalf("users: %v", err)
	}
	if closedAt != nil || closedBy != nil || pseudonym != nil || level != "none" {
		t.Errorf("bestehendes Konto muss offen bleiben: %v %v %q %v", closedAt, closedBy, level, pseudonym)
	}
	if _, err := sqlDB.Exec(`UPDATE users SET anonymization = 'bogus' WHERE id = 900`); err == nil {
		t.Error("CHECK auf anonymization fehlt")
	}
	// Das Kürzel ist eindeutig.
	if _, err := sqlDB.Exec(`INSERT INTO users (id, email, password, pseudonym) VALUES (901, 'a@test.local', 'x', 'ABCD'), (902, 'b@test.local', 'x', 'ABCD')`); err == nil {
		t.Error("Partial-Unique-Index auf pseudonym fehlt")
	}
	// Mehrere Konten ohne Kürzel sind erlaubt (NULL).
	if _, err := sqlDB.Exec(`INSERT INTO users (id, email, password) VALUES (903, 'c@test.local', 'x'), (904, 'd@test.local', 'x')`); err != nil {
		t.Errorf("NULL-Kürzel müssen mehrfach vorkommen dürfen: %v", err)
	}

	if err := m.Migrate(94); err != nil {
		t.Fatalf("down to 94: %v", err)
	}
	var n int
	sqlDB.QueryRow(`SELECT COUNT(*) FROM club_function_permissions WHERE block = 'konten_schliessen'`).Scan(&n)
	if n != 0 {
		t.Errorf("down muss die Seed-Zeilen entfernen, %d übrig", n)
	}
	if err := m.Migrate(95); err != nil {
		t.Fatalf("re-up to 95: %v", err)
	}
}
