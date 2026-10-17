package db_test

import (
	"testing"

	"github.com/golang-migrate/migrate/v4"
)

// TestMigration077_UsersKontaktAusMitglied: leere Profilfelder werden aus dem
// einzigen verknüpften Mitglied gefüllt; selbst gepflegte Werte, Nutzer ohne
// Mitglied und Nutzer mit mehreren Mitgliedern bleiben unverändert.
func TestMigration077_UsersKontaktAusMitglied(t *testing.T) {
	sqlDB, m := newMigrator(t)
	if err := m.Migrate(76); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up to 76: %v", err)
	}
	if _, err := sqlDB.Exec(`
		INSERT INTO users (id, email, first_name, last_name, street, zip, city, date_of_birth) VALUES
			(1, 'leer@test.local',   '',      '',           NULL,          '',      NULL,        NULL),
			(2, 'eigen@test.local',  'Erika', 'Musterfrau', 'Eigenweg 2',  NULL,    NULL,        '1990-01-01'),
			(3, 'nurnutzer@test.local', '',   '',           NULL,          NULL,    NULL,        NULL),
			(4, 'zwei@test.local',   '',      '',           NULL,          NULL,    NULL,        NULL);
		INSERT INTO members (id, first_name, last_name, status, user_id, street, zip, city, date_of_birth) VALUES
			(10, 'Max',   'Mustermann', 'aktiv', 1, 'Musterweg 1', '12345', 'Musterstadt', '2008-04-15T00:00:00Z'),
			(11, 'Erika', 'Vorstand',   'aktiv', 2, 'Vorstandsweg', '12346', 'Nachbarstadt', '1980-02-02'),
			(12, 'Kind',  'Eins',       'aktiv', 4, 'A-Weg', '1', 'A', NULL),
			(13, 'Kind',  'Zwei',       'aktiv', 4, 'B-Weg', '2', 'B', NULL);
	`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := m.Migrate(77); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up to 77: %v", err)
	}

	type row struct{ fn, ln, street, zip, city, dob string }
	read := func(id int) row {
		t.Helper()
		var r row
		if err := sqlDB.QueryRow(`SELECT first_name, last_name, COALESCE(street,''), COALESCE(zip,''), COALESCE(city,''), COALESCE(date_of_birth,'') FROM users WHERE id=?`, id).
			Scan(&r.fn, &r.ln, &r.street, &r.zip, &r.city, &r.dob); err != nil {
			t.Fatalf("read %d: %v", id, err)
		}
		return r
	}

	if got, want := read(1), (row{"Max", "Mustermann", "Musterweg 1", "12345", "Musterstadt", "2008-04-15"}); got != want {
		t.Errorf("leerer Nutzer: %+v, erwartet %+v", got, want)
	}
	// Selbst gepflegte Felder bleiben, nur die leeren werden ergänzt.
	if got, want := read(2), (row{"Erika", "Musterfrau", "Eigenweg 2", "12346", "Nachbarstadt", "1990-01-01"}); got != want {
		t.Errorf("selbst gepflegter Nutzer: %+v, erwartet %+v", got, want)
	}
	if got := read(3); got != (row{}) {
		t.Errorf("Nutzer ohne Mitglied verändert: %+v", got)
	}
	if got := read(4); got != (row{}) {
		t.Errorf("Nutzer mit zwei Mitgliedern verändert: %+v", got)
	}

	if err := m.Migrate(76); err != nil {
		t.Fatalf("migrate down to 76: %v", err)
	}
}
