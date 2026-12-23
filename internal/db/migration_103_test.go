package db_test

import (
	"testing"

	"github.com/golang-migrate/migrate/v4"
)

// TestMigration103_AnalyseGehtMitDemVideo: die Analyse-Zeile verschwindet mit
// ihrem Video (Change spielwerk-analyse), und die Migration lässt sich
// zurücknehmen.
func TestMigration103_AnalyseGehtMitDemVideo(t *testing.T) {
	sqlDB, m := newMigrator(t)
	if err := m.Migrate(103); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up to 103: %v", err)
	}
	if _, err := sqlDB.Exec(`
		INSERT INTO users (id, email, password, role) VALUES (1, 'max@example.org', 'x', 'standard');
		INSERT INTO seasons (id, name, start_date, end_date, is_active) VALUES (1, '2026/27', '2026-07-01', '2027-06-30', 1);
		INSERT INTO teams (id, name, age_class, gender) VALUES (1, 'Team A', 'Erwachsene', 'mixed');
		INSERT INTO videos (id, title, team_id, season_id, status, created_by) VALUES (1, 'Spiel', 1, 1, 'ready', 1);
		INSERT INTO video_analyses (video_id, size_bytes, unpacked_bytes, format_version, spielwerk_version, sha256, uploaded_by)
			VALUES (1, 10, 20, 1, '0.9.0', 'abc', 1);
	`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	// Der Migrator läuft ohne Fremdschlüssel; die App öffnet mit foreign_keys=ON.
	if _, err := sqlDB.Exec(`PRAGMA foreign_keys = ON`); err != nil {
		t.Fatalf("pragma on: %v", err)
	}
	if _, err := sqlDB.Exec(`DELETE FROM videos WHERE id = 1`); err != nil {
		t.Fatalf("delete video: %v", err)
	}
	var n int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM video_analyses`).Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	if n != 0 {
		t.Errorf("video_analyses: %d Zeilen nach dem Löschen des Videos, erwartet 0", n)
	}
	if _, err := sqlDB.Exec(`PRAGMA foreign_keys = OFF`); err != nil {
		t.Fatalf("pragma off: %v", err)
	}
	if err := m.Migrate(102); err != nil {
		t.Fatalf("migrate down to 102: %v", err)
	}
}
