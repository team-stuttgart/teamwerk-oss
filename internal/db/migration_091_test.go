package db_test

import (
	"testing"

	"github.com/golang-migrate/migrate/v4"
)

// TestMigration091_PlatzAbVier: nach dem Rebuild nimmt result_announcements
// Platzierungen ab Platz 4 an, der Bestand bleibt, und die nächste ID setzt
// hinter der höchsten je vergebenen fort (Wasserstand game_result_acks.last_id).
// Down verwirft Platz ≥ 4 und behält ebenfalls den Zähler.
func TestMigration091_PlatzAbVier(t *testing.T) {
	sqlDB, m := newMigrator(t)
	if err := m.Migrate(90); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up to 90: %v", err)
	}
	// ID 5 vergeben und wieder gelöscht: der Zähler steht auf 5, die Tabelle endet bei 2
	if _, err := sqlDB.Exec(`
		INSERT INTO result_announcements (id, kind, staffel_id, team_id, place) VALUES (1, 'placement', 1, 1, 1), (2, 'placement', 1, 2, 3);
		INSERT INTO result_announcements (id, kind, staffel_id, team_id, place) VALUES (5, 'placement', 2, 1, 2);
		DELETE FROM result_announcements WHERE id = 5;
	`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := m.Migrate(91); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up to 91: %v", err)
	}
	if got := queryInt(t, sqlDB, `SELECT COUNT(*) FROM result_announcements WHERE id IN (1, 2)`); got != 2 {
		t.Errorf("Bestand nach Rebuild = %d Zeilen, want 2", got)
	}
	if _, err := sqlDB.Exec(`INSERT INTO result_announcements (kind, staffel_id, team_id, place) VALUES ('placement', 3, 1, 7)`); err != nil {
		t.Fatalf("Platz 7 nicht speicherbar: %v", err)
	}
	if got := queryInt(t, sqlDB, `SELECT id FROM result_announcements WHERE place = 7`); got != 6 {
		t.Errorf("neue ID = %d, want 6 (Zähler aus 090 übernommen)", got)
	}
	if _, err := sqlDB.Exec(`INSERT INTO result_announcements (kind, staffel_id, team_id, place) VALUES ('placement', 4, 1, 0)`); err == nil {
		t.Error("Platz 0 wurde angenommen")
	}

	if err := m.Migrate(90); err != nil {
		t.Fatalf("migrate down to 90: %v", err)
	}
	if got := queryInt(t, sqlDB, `SELECT COUNT(*) FROM result_announcements`); got != 2 {
		t.Errorf("Down: %d Zeilen, want 2 (Platz 7 verworfen)", got)
	}
	if _, err := sqlDB.Exec(`INSERT INTO result_announcements (kind, staffel_id, team_id, place) VALUES ('placement', 5, 1, 1)`); err != nil {
		t.Fatalf("Down: Insert: %v", err)
	}
	if got := queryInt(t, sqlDB, `SELECT id FROM result_announcements WHERE staffel_id = 5`); got != 7 {
		t.Errorf("Down: neue ID = %d, want 7 (Zähler behalten)", got)
	}
}
