package db_test

import (
	"sort"
	"strings"
	"testing"

	"github.com/golang-migrate/migrate/v4"
)

// TestMigration078_ClubFunctions: Bestandszuweisungen bleiben, die sieben
// Funktionen sind mit Schlüssel = altem Namen geseedet, ein unbekannter
// Schlüssel (auch `elternteil`, `sportvorstand`) scheitert am Fremdschlüssel,
// und chat_visible_default spiegelt Migration 047.
func TestMigration078_ClubFunctions(t *testing.T) {
	sqlDB, m := newMigrator(t)
	if err := m.Migrate(77); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up to 77: %v", err)
	}
	if _, err := sqlDB.Exec(`
		INSERT INTO members (id, first_name, last_name, status) VALUES
			(10, 'Max',   'Mustermann', 'aktiv'),
			(11, 'Erika', 'Musterfrau', 'aktiv');
		INSERT INTO member_club_functions (member_id, function) VALUES
			(10, 'spieler'), (10, 'trainer'), (11, 'vorstand'), (11, 'medien');
	`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := m.Migrate(78); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up to 78: %v", err)
	}

	assignments := func() string {
		t.Helper()
		rows, err := sqlDB.Query(`SELECT member_id || ':' || function FROM member_club_functions ORDER BY 1`)
		if err != nil {
			t.Fatalf("read assignments: %v", err)
		}
		defer rows.Close()
		var got []string
		for rows.Next() {
			var s string
			rows.Scan(&s)
			got = append(got, s)
		}
		return strings.Join(got, ",")
	}
	if got, want := assignments(), "10:spieler,10:trainer,11:medien,11:vorstand"; got != want {
		t.Errorf("Zuweisungen nach 078: %s, erwartet %s", got, want)
	}

	keys := func(where string) []string {
		t.Helper()
		rows, err := sqlDB.Query(`SELECT key FROM club_functions WHERE ` + where)
		if err != nil {
			t.Fatalf("read keys: %v", err)
		}
		defer rows.Close()
		var got []string
		for rows.Next() {
			var s string
			rows.Scan(&s)
			got = append(got, s)
		}
		sort.Strings(got)
		return got
	}
	if got := strings.Join(keys("1=1"), ","); got != "kassierer,medien,spieler,sportliche_leitung,trainer,vorstand,vorstand_beisitzer" {
		t.Errorf("geseedete Schlüssel: %s", got)
	}
	// Gleiche Menge wie 047_member_chat_visible.up.sql.
	if got := strings.Join(keys("chat_visible_default = 1"), ","); got != "kassierer,sportliche_leitung,trainer,vorstand,vorstand_beisitzer" {
		t.Errorf("chat_visible_default: %s", got)
	}
	if got := strings.Join(keys("is_system = 1"), ","); got != "spieler,trainer" {
		t.Errorf("Systemfunktionen: %s", got)
	}
	if got := strings.Join(keys("scope = 'mannschaft'"), ","); got != "trainer" {
		t.Errorf("mannschaftsgebunden: %s", got)
	}

	// Ab hier mit FK-Enforcement wie im Betrieb.
	if _, err := sqlDB.Exec(`PRAGMA foreign_keys = ON`); err != nil {
		t.Fatalf("pragma on: %v", err)
	}
	for _, fn := range []string{"elternteil", "sportvorstand", "jugendleitung"} {
		if _, err := sqlDB.Exec(`INSERT INTO member_club_functions (member_id, function) VALUES (10, ?)`, fn); err == nil {
			t.Errorf("Zuweisung %q ohne club_functions-Zeile wurde angenommen", fn)
		}
	}
	// Eine zur Laufzeit angelegte Funktion ist zuweisbar.
	if _, err := sqlDB.Exec(`INSERT INTO club_functions (key, label, scope) VALUES ('jugendleitung', 'Jugendleitung', 'verein')`); err != nil {
		t.Fatalf("neue Funktion: %v", err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO member_club_functions (member_id, function) VALUES (10, 'jugendleitung')`); err != nil {
		t.Errorf("Zuweisung einer neuen Funktion: %v", err)
	}
	if _, err := sqlDB.Exec(`PRAGMA foreign_keys = OFF`); err != nil {
		t.Fatalf("pragma off: %v", err)
	}

	if err := m.Migrate(77); err != nil {
		t.Fatalf("migrate down to 77: %v", err)
	}
	if got, want := assignments(), "10:spieler,10:trainer,11:medien,11:vorstand"; got != want {
		t.Errorf("Zuweisungen nach Rückweg: %s, erwartet %s", got, want)
	}
}
