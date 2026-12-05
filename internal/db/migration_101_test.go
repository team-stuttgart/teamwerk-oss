package db_test

import (
	"database/sql"
	"testing"

	"github.com/golang-migrate/migrate/v4"
)

// TestMigration101_UeberfuehrtPositionen: Positionen des Entwicklungsprofils
// zuerst (in ihrer Reihenfolge), danach die fehlenden Einträge der Kommaliste;
// Bezeichnungen vereinheitlicht, Wurfhand übernommen, keine Position verloren.
// Die alten Spalten sind weg (Change spielerentwicklung-integriert).
func TestMigration101_UeberfuehrtPositionen(t *testing.T) {
	sqlDB, m := newMigrator(t)
	if err := m.Migrate(100); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up to 100: %v", err)
	}
	if _, err := sqlDB.Exec(`
		INSERT INTO members (id, first_name, last_name, status, position) VALUES
			(1, 'Max', 'Mustermann', 'aktiv', 'Torwart, Kreisläufer'),
			(2, 'Erika', 'Musterfrau', 'aktiv', 'Rückraum Links/Tor'),
			(3, 'Moritz', 'Muster', 'aktiv', NULL),
			(4, 'Lena', 'Beispiel', 'aktiv', 'Kreis; Spielmacherin'),
			(5, 'Paul', 'Probe', 'aktiv', '');
		INSERT INTO player_development_profiles (member_id, positions, throwing_hand) VALUES
			(1, '["Kreis","Rückraum Mitte"]', 'links'),
			(3, '["Rückraum Rechts"]', ''),
			(5, '[]', 'beidseitig');
	`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := m.Migrate(101); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up to 101: %v", err)
	}

	for _, c := range []struct {
		id        int
		positions string
		hand      string
	}{
		// Spec-Szenario „Beide Quellen“.
		{1, `["Kreisläufer","Rückraum Mitte","Torwart"]`, "links"},
		{2, `["Rückraum links","Torwart"]`, ""},
		{3, `["Rückraum rechts"]`, ""},
		// Unbekannter Wert bleibt erhalten.
		{4, `["Kreisläufer","Spielmacherin"]`, ""},
		{5, `[]`, "beidseitig"},
	} {
		var pos, hand string
		if err := sqlDB.QueryRow(`SELECT positions, throwing_hand FROM members WHERE id = ?`, c.id).Scan(&pos, &hand); err != nil {
			t.Fatalf("member %d: %v", c.id, err)
		}
		if pos != c.positions || hand != c.hand {
			t.Errorf("member %d: positions=%s hand=%q, erwartet %s %q", c.id, pos, hand, c.positions, c.hand)
		}
	}

	for _, q := range []string{
		`SELECT position FROM members`,
		`SELECT positions FROM player_development_profiles`,
		`SELECT throwing_hand FROM player_development_profiles`,
	} {
		if _, err := sqlDB.Exec(q); err == nil {
			t.Errorf("alte Spalte noch vorhanden: %s", q)
		}
	}
	if _, err := sqlDB.Exec(`UPDATE members SET throwing_hand = 'mitte' WHERE id = 1`); err == nil {
		t.Error("CHECK auf throwing_hand greift nicht")
	}

	// Rückweg: Kommaliste und Profil (höchstens drei) wieder gefüllt.
	if err := m.Migrate(100); err != nil {
		t.Fatalf("migrate down to 100: %v", err)
	}
	var list sql.NullString
	var prof, hand string
	if err := sqlDB.QueryRow(`SELECT m.position, p.positions, p.throwing_hand FROM members m
		JOIN player_development_profiles p ON p.member_id = m.id WHERE m.id = 1`).Scan(&list, &prof, &hand); err != nil {
		t.Fatal(err)
	}
	if list.String != "Kreisläufer, Rückraum Mitte, Torwart" || prof != `["Kreisläufer","Rückraum Mitte","Torwart"]` || hand != "links" {
		t.Errorf("down: position=%q profil=%s hand=%q", list.String, prof, hand)
	}
}
