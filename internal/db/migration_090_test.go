package db_test

import (
	"testing"

	"github.com/golang-migrate/migrate/v4"
)

// TestMigration090_Bestand: Präferenzen und Event-Log überstehen den Rebuild
// unverändert, die Ergebnis-Kategorien sind danach speicherbar, die Anzeige
// defaultet auf an, und die Down-Migration läuft (Change ergebnis-meldung).
func TestMigration090_Bestand(t *testing.T) {
	sqlDB, m := newMigrator(t)
	if err := m.Migrate(89); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up to 89: %v", err)
	}
	if _, err := sqlDB.Exec(`
		INSERT INTO users (id, email, login_name, first_name, last_name, can_login) VALUES (1, 'a@x', 'a', 'Anna', 'A', 1);
		INSERT INTO notification_preferences (user_id, category, push_enabled, email_enabled) VALUES (1, 'games', 0, 1);
		INSERT INTO user_events (id, user_id, category, title) VALUES (7, 1, 'admin', 'Hinweis');
	`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := m.Migrate(90); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up to 90: %v", err)
	}
	if got := queryInt(t, sqlDB, `SELECT push_enabled * 10 + email_enabled FROM notification_preferences WHERE user_id = 1 AND category = 'games'`); got != 1 {
		t.Errorf("games-Präferenz nach Rebuild = %d, want 1 (push 0, email 1)", got)
	}
	if got := queryInt(t, sqlDB, `SELECT display_enabled FROM notification_preferences WHERE user_id = 1 AND category = 'games'`); got != 1 {
		t.Errorf("display_enabled Default = %d, want 1", got)
	}
	if got := queryInt(t, sqlDB, `SELECT COUNT(*) FROM user_events WHERE id = 7 AND category = 'admin'`); got != 1 {
		t.Errorf("Event-Log-Zeile verloren")
	}
	if _, err := sqlDB.Exec(`
		INSERT INTO notification_preferences (user_id, category, push_enabled, display_enabled) VALUES (1, 'ergebnisse_verein', 1, 0);
		INSERT INTO user_events (user_id, category, title) VALUES (1, 'ergebnisse_eigene', 'Männer 2: 28:24');
	`); err != nil {
		t.Fatalf("Ergebnis-Kategorien nicht speicherbar: %v", err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO result_announcements (kind, staffel_id, team_id, place) VALUES ('placement', NULL, NULL, 4)`); err == nil {
		t.Error("Platzierung ohne Staffel und mit Platz 4 wurde angenommen")
	}

	if err := m.Migrate(89); err != nil {
		t.Fatalf("migrate down to 89: %v", err)
	}
	if got := queryInt(t, sqlDB, `SELECT COUNT(*) FROM user_events WHERE id = 7`); got != 1 {
		t.Errorf("Down: Bestandszeile verloren")
	}
	if got := queryInt(t, sqlDB, `SELECT COUNT(*) FROM notification_preferences WHERE category = 'ergebnisse_verein'`); got != 0 {
		t.Errorf("Down: Ergebnis-Präferenz übrig")
	}
}
