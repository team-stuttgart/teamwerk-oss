package db_test

import (
	"testing"

	"github.com/golang-migrate/migrate/v4"
)

// TestMigration092_TickerToken: die Spalte kommt mit leerem Standard, der
// Bestand bleibt, Down entfernt sie wieder.
func TestMigration092_TickerToken(t *testing.T) {
	sqlDB, m := newMigrator(t)
	if err := m.Migrate(91); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up to 91: %v", err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO bwhv_staffeln (id, season_id, code, name, org_id, period_id)
		VALUES (1, 1, 'X', 'X', 216, '142')`); err != nil {
		t.Fatalf("seed staffel: %v", err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO bwhv_games (staffel_id, game_no, date) VALUES (1, '1', '2026-10-25')`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := m.Migrate(92); err != nil {
		t.Fatalf("migrate up to 92: %v", err)
	}
	var tok string
	if err := sqlDB.QueryRow(`SELECT ticker_token FROM bwhv_games WHERE game_no = '1'`).Scan(&tok); err != nil || tok != "" {
		t.Errorf("Bestand: token = %q, err = %v, want leer", tok, err)
	}
	if err := m.Migrate(91); err != nil {
		t.Fatalf("migrate down to 91: %v", err)
	}
	if _, err := sqlDB.Exec(`SELECT ticker_token FROM bwhv_games`); err == nil {
		t.Error("Down: Spalte ticker_token besteht noch")
	}
	if got := queryInt(t, sqlDB, `SELECT COUNT(*) FROM bwhv_games`); got != 1 {
		t.Errorf("Down: %d Zeilen, want 1", got)
	}
}
