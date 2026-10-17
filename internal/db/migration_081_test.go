package db_test

import (
	"testing"

	"github.com/golang-migrate/migrate/v4"
)

// TestMigration081_RechteBereinigt: wirkungslose Lesestufen an nutzer und
// spielberichte sowie termine_still an Mannschaftsfunktionen verschwinden,
// alles andere bleibt (Change rechte-katalog-bereinigen).
func TestMigration081_RechteBereinigt(t *testing.T) {
	sqlDB, m := newMigrator(t)
	if err := m.Migrate(80); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up to 80: %v", err)
	}
	if _, err := sqlDB.Exec(`
		INSERT INTO club_functions (id, key, label, scope) VALUES
			(100, 'presse',      'Presse',      'verein'),
			(101, 'co_trainer',  'Co-Trainer',  'mannschaft');
		INSERT INTO club_function_permissions (function_id, block, level) VALUES
			(100, 'spielberichte', 'read'),
			(100, 'nutzer',        'read'),
			(100, 'videos',        'read'),
			(100, 'termine_still', 'write'),
			(101, 'termine_still', 'write'),
			(101, 'training',      'write');
	`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	before := countPermissions(t, sqlDB)

	if err := m.Migrate(81); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up to 81: %v", err)
	}
	has := func(fn int, block string) bool {
		t.Helper()
		var n int
		if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM club_function_permissions WHERE function_id = ? AND block = ?`, fn, block).Scan(&n); err != nil {
			t.Fatalf("query: %v", err)
		}
		return n > 0
	}
	vorstand := 0
	if err := sqlDB.QueryRow(`SELECT id FROM club_functions WHERE key = 'vorstand'`).Scan(&vorstand); err != nil {
		t.Fatalf("vorstand: %v", err)
	}
	for _, c := range []struct {
		fn    int
		block string
		want  bool
	}{
		{100, "spielberichte", false},
		{100, "nutzer", false},
		{100, "videos", true},
		{100, "termine_still", true},
		{101, "termine_still", false},
		{101, "training", true},
		{vorstand, "termine_still", true},
		{vorstand, "nutzer", true},
		{vorstand, "spielberichte", true},
	} {
		if got := has(c.fn, c.block); got != c.want {
			t.Errorf("Funktion %d, Block %s: vorhanden=%v, erwartet %v", c.fn, c.block, got, c.want)
		}
	}
	if got := countPermissions(t, sqlDB); got != before-3 {
		t.Errorf("%d Zeilen nach 081, erwartet %d (genau drei gelöscht)", got, before-3)
	}
	if err := m.Migrate(80); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate down to 80: %v", err)
	}
}
