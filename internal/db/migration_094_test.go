package db_test

import (
	"database/sql"
	"testing"

	"github.com/golang-migrate/migrate/v4"
)

// TestMigration094_KalenderRevision: Bestand startet einmalig bei Revision 1
// mit updated_at; Änderungen, die der Feed zeigt (Zeit, Aufstellung, Absage),
// zählen hoch, Spalten außerhalb des Feeds und ein unverändertes UPDATE nicht.
// Down entfernt Spalten und Trigger.
func TestMigration094_KalenderRevision(t *testing.T) {
	sqlDB, m := newMigrator(t)
	if err := m.Migrate(93); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up to 93: %v", err)
	}
	if _, err := sqlDB.Exec(`
		INSERT INTO seasons (id, name, start_date, end_date, is_active) VALUES (1, '26/27', '2026-07-01', '2027-06-30', 1);
		INSERT INTO kader (id, season_id, kind, name) VALUES (1, 1, 'practice', 'Gruppe');
		INSERT INTO games (id, season_id, opponent, date, time) VALUES (1, 1, 'TSV', '2026-10-11', '15:00');
		INSERT INTO training_sessions (id, kader_id, season_id, date, start_time, end_time)
			VALUES (1, 1, 1, '2026-10-12', '18:00', '19:30');
		INSERT INTO members (id, first_name, last_name, status) VALUES (1, 'Max', 'Mustermann', 'aktiv');`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := m.Migrate(94); err != nil {
		t.Fatalf("migrate up to 94: %v", err)
	}

	gameRev := func() int { return queryInt(t, sqlDB, `SELECT revision FROM games WHERE id = 1`) }
	exec := func(q string) {
		t.Helper()
		if _, err := sqlDB.Exec(q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}

	if got := gameRev(); got != 1 {
		t.Errorf("Bestand: revision = %d, want 1", got)
	}
	var updatedAt sql.NullString
	if err := sqlDB.QueryRow(`SELECT updated_at FROM games WHERE id = 1`).Scan(&updatedAt); err != nil || !updatedAt.Valid {
		t.Errorf("Bestand: updated_at = %v, err = %v, want gesetzt", updatedAt, err)
	}

	exec(`UPDATE games SET rsvp_default_players = 'confirmed', attendance_tracked = 1 WHERE id = 1`)
	exec(`UPDATE games SET time = '15:00' WHERE id = 1`)
	if got := gameRev(); got != 1 {
		t.Errorf("Feed-fremde bzw. unveränderte Spalten: revision = %d, want 1", got)
	}

	exec(`UPDATE games SET time = '16:00' WHERE id = 1`)
	if got := gameRev(); got != 2 {
		t.Errorf("Anwurf verschoben: revision = %d, want 2", got)
	}
	if err := sqlDB.QueryRow(`SELECT updated_at FROM games WHERE id = 1`).Scan(&updatedAt); err != nil || !updatedAt.Valid {
		t.Errorf("Anwurf verschoben: updated_at = %v, err = %v, want gesetzt", updatedAt, err)
	}

	exec(`INSERT INTO game_lineup (game_id, member_id) VALUES (1, 1)`)
	if got := gameRev(); got != 3 {
		t.Errorf("aufgestellt: revision = %d, want 3", got)
	}
	exec(`DELETE FROM game_lineup WHERE game_id = 1`)
	if got := gameRev(); got != 4 {
		t.Errorf("aus der Aufstellung genommen: revision = %d, want 4", got)
	}

	exec(`UPDATE training_sessions SET attendance_tracked = 1 WHERE id = 1`)
	if got := queryInt(t, sqlDB, `SELECT revision FROM training_sessions WHERE id = 1`); got != 1 {
		t.Errorf("Training, Feed-fremde Spalte: revision = %d, want 1", got)
	}
	exec(`UPDATE training_sessions SET status = 'cancelled' WHERE id = 1`)
	if got := queryInt(t, sqlDB, `SELECT revision FROM training_sessions WHERE id = 1`); got != 2 {
		t.Errorf("Training abgesagt: revision = %d, want 2", got)
	}

	if err := m.Migrate(93); err != nil {
		t.Fatalf("migrate down to 93: %v", err)
	}
	for _, q := range []string{`SELECT revision FROM games`, `SELECT updated_at FROM training_sessions`} {
		if _, err := sqlDB.Exec(q); err == nil {
			t.Errorf("Down: %q läuft noch", q)
		}
	}
	if got := queryInt(t, sqlDB, `SELECT COUNT(*) FROM sqlite_master WHERE type = 'trigger' AND name LIKE '%kalender_revision%'`); got != 0 {
		t.Errorf("Down: %d Trigger übrig, want 0", got)
	}
	exec(`INSERT INTO game_lineup (game_id, member_id) VALUES (1, 1)`)
}
