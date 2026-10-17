package db_test

import (
	"database/sql"
	"sort"
	"strings"
	"testing"

	"github.com/golang-migrate/migrate/v4"
)

// TestMigration080_ChatGruppen: jede vereinsweite Funktion mit
// `mitteilungen: write` bekommt `chat_gruppen: write` (auch eine nach 078 vom
// Verein angelegte), mannschaftsgebundene Funktionen nicht; Down entfernt nur
// die chat_gruppen-Zeilen (Change chat-gruppen-block).
func TestMigration080_ChatGruppen(t *testing.T) {
	sqlDB, m := newMigrator(t)
	if err := m.Migrate(79); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up to 79: %v", err)
	}
	if _, err := sqlDB.Exec(`
		INSERT INTO club_functions (id, key, label, scope) VALUES
			(100, 'foerderverein', 'Vorstand Förderverein', 'verein'),
			(101, 'co_trainer',    'Co-Trainer',            'mannschaft');
		INSERT INTO club_function_permissions (function_id, block, level) VALUES
			(100, 'mitteilungen', 'write'),
			(101, 'mitteilungen', 'write');
	`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	countBefore := countPermissions(t, sqlDB)

	if err := m.Migrate(80); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up to 80: %v", err)
	}
	if got, want := chatGruppenHolders(t, sqlDB), "foerderverein,sportliche_leitung,vorstand"; got != want {
		t.Errorf("chat_gruppen nach 080: %s, erwartet %s", got, want)
	}

	if err := m.Migrate(79); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate down to 79: %v", err)
	}
	if got := chatGruppenHolders(t, sqlDB); got != "" {
		t.Errorf("chat_gruppen nach Down: %s, erwartet keine", got)
	}
	if got := countPermissions(t, sqlDB); got != countBefore {
		t.Errorf("Down hat andere Zeilen verändert: %d Zeilen, vorher %d", got, countBefore)
	}
}

func chatGruppenHolders(t *testing.T, sqlDB *sql.DB) string {
	t.Helper()
	rows, err := sqlDB.Query(`
		SELECT cf.key FROM club_function_permissions p
		JOIN club_functions cf ON cf.id = p.function_id
		WHERE p.block = 'chat_gruppen' AND p.level = 'write'`)
	if err != nil {
		t.Fatalf("read chat_gruppen: %v", err)
	}
	defer rows.Close()
	var got []string
	for rows.Next() {
		var s string
		rows.Scan(&s)
		got = append(got, s)
	}
	sort.Strings(got)
	return strings.Join(got, ",")
}

func countPermissions(t *testing.T, sqlDB *sql.DB) int {
	t.Helper()
	var n int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM club_function_permissions`).Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	return n
}
