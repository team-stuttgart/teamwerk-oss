package db_test

import (
	"testing"

	"github.com/golang-migrate/migrate/v4"
)

// TestMigration087_TrainingsspielScoreboard: Kennzeichen und Dienst-Merkmal
// starten bei 0, die Tafel-Tabellen erzwingen Seite und Ereignisart, und das
// Löschen eines Spiels räumt die Tafel ab (Change trainingsspiel-scoreboard).
func TestMigration087_TrainingsspielScoreboard(t *testing.T) {
	sqlDB, m := newMigrator(t)
	if err := m.Migrate(86); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up to 86: %v", err)
	}
	if _, err := sqlDB.Exec(`
		INSERT INTO seasons (id, name, start_date, end_date, is_active) VALUES (1, '2026/27', '2026-07-01', '2027-06-30', 1);
		INSERT INTO games (id, season_id, opponent, date) VALUES (1, 1, 'Gegner', '2026-10-17');
		INSERT INTO duty_types (id, name, hours_value) VALUES (900, 'Zeitnehmer', 1.0);
	`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := m.Migrate(87); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up to 87: %v", err)
	}

	var isTraining, grants int
	if err := sqlDB.QueryRow(`SELECT is_training FROM games WHERE id = 1`).Scan(&isTraining); err != nil || isTraining != 0 {
		t.Fatalf("is_training Bestand = %d (%v), erwartet 0", isTraining, err)
	}
	if err := sqlDB.QueryRow(`SELECT grants_scoreboard FROM duty_types WHERE id = 900`).Scan(&grants); err != nil || grants != 0 {
		t.Fatalf("grants_scoreboard Bestand = %d (%v), erwartet 0", grants, err)
	}
	if _, err := sqlDB.Exec(`UPDATE games SET is_training = 2 WHERE id = 1`); err == nil {
		t.Error("is_training = 2 muss am CHECK scheitern")
	}

	if _, err := sqlDB.Exec(`
		INSERT INTO game_scoreboards (game_id, home_name, away_name) VALUES (1, 'Herren 1', 'Auswahl');
		INSERT INTO scoreboard_periods (id, game_id, position, name, minutes) VALUES (1, 1, 0, 'Drittel 1', 20);
		INSERT INTO scoreboard_events (game_id, seq, period_id, clock_sec, side, kind) VALUES (1, 1, 1, 30, 'home', 'seven_m_goal');
	`); err != nil {
		t.Fatalf("Tafel anlegen: %v", err)
	}
	for _, bad := range []string{
		`INSERT INTO scoreboard_events (game_id, seq, period_id, side, kind) VALUES (1, 2, 1, 'mitte', 'goal')`,
		`INSERT INTO scoreboard_events (game_id, seq, period_id, side, kind) VALUES (1, 2, 1, 'home', 'gruen')`,
		`INSERT INTO scoreboard_events (game_id, seq, period_id, side, kind) VALUES (1, 1, 1, 'home', 'goal')`,
		`INSERT INTO scoreboard_periods (game_id, position, name, minutes) VALUES (1, 1, 'X', 0)`,
	} {
		if _, err := sqlDB.Exec(bad); err == nil {
			t.Errorf("muss scheitern: %s", bad)
		}
	}

	if _, err := sqlDB.Exec(`PRAGMA foreign_keys = ON`); err != nil { // newMigrator schaltet sie ab
		t.Fatalf("pragma on: %v", err)
	}
	if _, err := sqlDB.Exec(`DELETE FROM games WHERE id = 1`); err != nil {
		t.Fatalf("Spiel löschen: %v", err)
	}
	var n int
	for _, table := range []string{"game_scoreboards", "scoreboard_periods", "scoreboard_events"} {
		if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM ` + table).Scan(&n); err != nil || n != 0 {
			t.Errorf("%s nach Spiel-Löschung: %d Zeilen (%v), erwartet 0", table, n, err)
		}
	}
	if err := m.Migrate(86); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate down to 86: %v", err)
	}
}
