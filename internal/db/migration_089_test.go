package db_test

import (
	"database/sql"
	"fmt"
	"testing"

	"github.com/golang-migrate/migrate/v4"
)

// TestMigration089_Wasserstand: der Lesestand aus message_reads wird verlustfrei
// in Wasserstand und Lese-Marken übertragen — Ungelesen, readCount und Lesezeit
// sind vorher und nachher gleich; die Down-Migration baut message_reads wieder
// auf (Change chat-lesestand).
func TestMigration089_Wasserstand(t *testing.T) {
	sqlDB, m := newMigrator(t)
	if err := m.Migrate(88); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up to 88: %v", err)
	}
	// Bob (1) schreibt 1–3, 5, 6; Anna (2) schreibt 4. Anna liest um 10:00 bis 3
	// und um 12:00 bis 5, Carl (3) um 10:00 bis 4. Dazu ein Live-Leser-Fall:
	// Carl liest 5 eine Minute nach der ersten Lesung — gleiches 2-Minuten-
	// Fenster, also eine gemeinsame Marke.
	if _, err := sqlDB.Exec(`
		INSERT INTO users (id, email, login_name, first_name, last_name, can_login) VALUES
			(1, 'b@x', 'b', 'Bob', 'B', 1), (2, 'a@x', 'a', 'Anna', 'A', 1), (3, 'c@x', 'c', 'Carl', 'C', 1);
		INSERT INTO conversations (id, type, name, created_by) VALUES (1, 'group', 'G', 1);
		INSERT INTO conversation_members (conversation_id, user_id) VALUES (1, 1), (1, 2), (1, 3);
		INSERT INTO messages (id, conversation_id, sender_id, body, sent_at) VALUES
			(1, 1, 1, 'a', '2026-10-01 09:00:00'), (2, 1, 1, 'b', '2026-10-01 09:00:00'),
			(3, 1, 1, 'c', '2026-10-01 09:00:00'), (4, 1, 2, 'd', '2026-10-01 09:30:00'),
			(5, 1, 1, 'e', '2026-10-01 10:00:30'), (6, 1, 1, 'f', '2026-10-01 13:00:00');
		INSERT INTO message_reads (message_id, user_id, read_at) VALUES
			(1, 2, '2026-10-01 10:00:00'), (2, 2, '2026-10-01 10:00:00'), (3, 2, '2026-10-01 10:00:00'),
			(5, 2, '2026-10-01 12:00:00'),
			(1, 3, '2026-10-01 10:00:00'), (2, 3, '2026-10-01 10:00:00'), (3, 3, '2026-10-01 10:00:00'),
			(4, 3, '2026-10-01 10:00:00'), (5, 3, '2026-10-01 10:01:00');
	`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	unreadOld := func(user int) int {
		return queryInt(t, sqlDB, `SELECT COUNT(*) FROM messages m WHERE m.conversation_id = 1 AND m.sender_id != ?
			AND NOT EXISTS (SELECT 1 FROM message_reads mr WHERE mr.message_id = m.id AND mr.user_id = ?)`, user, user)
	}
	readCountOld := func(msg int) int {
		return queryInt(t, sqlDB, `SELECT COUNT(*) FROM message_reads mr JOIN messages m ON m.id = mr.message_id
			WHERE mr.message_id = ? AND mr.user_id != m.sender_id`, msg)
	}
	before := map[string]int{}
	for u := 1; u <= 3; u++ {
		before[fmt.Sprint("unread", u)] = unreadOld(u)
	}
	for msg := 1; msg <= 6; msg++ {
		before[fmt.Sprint("read", msg)] = readCountOld(msg)
	}

	if err := m.Migrate(89); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up to 89: %v", err)
	}
	for u, want := range map[int]int{1: 0, 2: 5, 3: 5} {
		if got := queryInt(t, sqlDB, `SELECT last_read_message_id FROM conversation_members WHERE conversation_id = 1 AND user_id = ?`, u); got != want {
			t.Errorf("Wasserstand Nutzer %d = %d, erwartet %d", u, got, want)
		}
	}
	if got := queryInt(t, sqlDB, `SELECT COUNT(*) FROM message_read_marks`); got != 3 {
		t.Errorf("%d Lese-Marken, erwartet 3 (Anna 2×, Carl 1× für zwei Lesungen im selben Fenster)", got)
	}
	for u := 1; u <= 3; u++ {
		got := queryInt(t, sqlDB, `SELECT COUNT(*) FROM messages m JOIN conversation_members cm
			ON cm.conversation_id = m.conversation_id AND cm.user_id = ?
			WHERE m.conversation_id = 1 AND m.sender_id != ? AND m.id > cm.last_read_message_id`, u, u)
		if want := before[fmt.Sprint("unread", u)]; got != want {
			t.Errorf("ungelesen Nutzer %d: %d, vorher %d", u, got, want)
		}
	}
	for msg := 1; msg <= 6; msg++ {
		got := queryInt(t, sqlDB, `SELECT COUNT(*) FROM conversation_members cm JOIN messages m ON m.conversation_id = cm.conversation_id
			WHERE m.id = ? AND cm.user_id != m.sender_id AND cm.last_read_message_id >= m.id`, msg)
		if want := before[fmt.Sprint("read", msg)]; got != want {
			t.Errorf("readCount Nachricht %d: %d, vorher %d", msg, got, want)
		}
	}
	readAt := func(user, msg int) string {
		var s string
		if err := sqlDB.QueryRow(`SELECT strftime('%H:%M', MIN(read_at), 'unixepoch') FROM message_read_marks
			WHERE conversation_id = 1 AND user_id = ? AND up_to_message_id >= ?`, user, msg).Scan(&s); err != nil {
			t.Fatalf("readAt: %v", err)
		}
		return s
	}
	if got := readAt(2, 2); got != "10:00" {
		t.Errorf("Anna liest Nachricht 2 um %s, erwartet 10:00", got)
	}
	if got := readAt(2, 5); got != "12:00" {
		t.Errorf("Anna liest Nachricht 5 um %s, erwartet 12:00", got)
	}
	if tableExists(t, sqlDB, "message_reads") {
		t.Error("message_reads besteht nach 089 noch")
	}

	if err := m.Migrate(88); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate down to 88: %v", err)
	}
	if got := queryInt(t, sqlDB, `SELECT COUNT(*) FROM message_reads`); got != 9 {
		t.Errorf("%d message_reads nach Down, erwartet 9", got)
	}
	var at string
	// Carls Live-Lesung von 5 (10:01) liegt in der Marke ab 10:00; die Lesezeit
	// ist die Sendezeit 10:00:30 — im Fenster, nie vor dem Senden.
	if err := sqlDB.QueryRow(`SELECT strftime('%H:%M:%S', read_at) FROM message_reads WHERE message_id = 5 AND user_id = 3`).Scan(&at); err != nil || at != "10:00:30" {
		t.Errorf("Carls read_at nach Down = %q (%v), erwartet 10:00:30", at, err)
	}
	if err := sqlDB.QueryRow(`SELECT strftime('%H:%M', read_at) FROM message_reads WHERE message_id = 5 AND user_id = 2`).Scan(&at); err != nil || at != "12:00" {
		t.Errorf("read_at nach Down = %q (%v), erwartet 12:00", at, err)
	}
	for u := 1; u <= 3; u++ {
		if got, want := unreadOld(u), before[fmt.Sprint("unread", u)]; got != want {
			t.Errorf("ungelesen nach Down Nutzer %d: %d, vorher %d", u, got, want)
		}
	}
}

func queryInt(t *testing.T, db *sql.DB, q string, args ...any) int {
	t.Helper()
	var n int
	if err := db.QueryRow(q, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	return n
}
