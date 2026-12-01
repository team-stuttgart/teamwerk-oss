package db_test

import (
	"testing"

	"github.com/golang-migrate/migrate/v4"
)

// TestMigration098_Bestand: Präferenzen samt Anzeige-Schalter und Event-Log
// überstehen den Rebuild, die Kategorie dienst_einladungen ist danach
// speicherbar, die Einstellungen sind gesät (Default aus, Ausnahmen nur
// vorhandene Funktionen), und die Down-Migration räumt auf (Change dienst-motivation).
func TestMigration098_Bestand(t *testing.T) {
	sqlDB, m := newMigrator(t)
	if err := m.Migrate(97); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up to 97: %v", err)
	}
	if _, err := sqlDB.Exec(`
		INSERT INTO users (id, email, login_name, first_name, last_name, can_login) VALUES (1, 'a@x', 'a', 'Max', 'Mustermann', 1);
		INSERT INTO notification_preferences (user_id, category, push_enabled, email_enabled, display_enabled) VALUES (1, 'ergebnisse_verein', 1, 0, 0);
		INSERT INTO user_events (id, user_id, category, title) VALUES (7, 1, 'ergebnisse_eigene', 'Männer 2: 28:24');
	`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := m.Migrate(98); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up to 98: %v", err)
	}
	if got := queryInt(t, sqlDB, `SELECT display_enabled FROM notification_preferences WHERE user_id = 1 AND category = 'ergebnisse_verein'`); got != 0 {
		t.Errorf("Anzeige-Schalter nach Rebuild = %d, want 0", got)
	}
	if got := queryInt(t, sqlDB, `SELECT COUNT(*) FROM user_events WHERE id = 7`); got != 1 {
		t.Errorf("Event-Log-Zeile verloren")
	}
	if _, err := sqlDB.Exec(`
		INSERT INTO notification_preferences (user_id, category, push_enabled, display_enabled) VALUES (1, 'dienst_einladungen', 1, 0);
		INSERT INTO user_events (user_id, category, title) VALUES (1, 'dienst_einladungen', 'Hilfst du am Samstag?');
		INSERT INTO duty_nudges (user_id, kind, dedup_key) VALUES (1, 'teamziel', 'teamziel:1:2026-W49');
	`); err != nil {
		t.Fatalf("neue Kategorie bzw. Einladung nicht speicherbar: %v", err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO duty_nudges (user_id, kind, dedup_key) VALUES (1, 'teamziel', 'teamziel:1:2026-W49')`); err == nil {
		t.Error("doppelter dedup_key je Konto wurde angenommen")
	}
	if got := queryInt(t, sqlDB, `SELECT CAST(value AS INTEGER) FROM system_settings WHERE key = 'dienst_motivation_aktiv'`); got != 0 {
		t.Errorf("Default aktiv = %d, want 0", got)
	}
	var exempt string
	if err := sqlDB.QueryRow(`SELECT value FROM system_settings WHERE key = 'dienst_motivation_ausgenommen'`).Scan(&exempt); err != nil {
		t.Fatalf("Ausnahmen nicht gesät: %v", err)
	}
	if got := queryInt(t, sqlDB, `SELECT COUNT(*) FROM json_each((SELECT value FROM system_settings WHERE key = 'dienst_motivation_ausgenommen')) j
		WHERE NOT EXISTS (SELECT 1 FROM club_functions cf WHERE cf.key = j.value)`); got != 0 {
		t.Errorf("Ausnahmen enthalten unbekannte Funktionen: %s", exempt)
	}
	if got := queryInt(t, sqlDB, `SELECT json_array_length(value) FROM system_settings WHERE key = 'dienst_motivation_ausgenommen'`); got == 0 {
		t.Errorf("keine Ausnahmen gesät: %s", exempt)
	}

	if err := m.Migrate(97); err != nil {
		t.Fatalf("migrate down to 97: %v", err)
	}
	if got := queryInt(t, sqlDB, `SELECT COUNT(*) FROM user_events WHERE id = 7`); got != 1 {
		t.Errorf("Down: Bestandszeile verloren")
	}
	if got := queryInt(t, sqlDB, `SELECT COUNT(*) FROM system_settings WHERE key LIKE 'dienst_motivation%'`); got != 0 {
		t.Errorf("Down: Einstellungen übrig")
	}
	if got := queryInt(t, sqlDB, `SELECT COUNT(*) FROM sqlite_master WHERE name = 'duty_nudges'`); got != 0 {
		t.Errorf("Down: duty_nudges übrig")
	}
}
