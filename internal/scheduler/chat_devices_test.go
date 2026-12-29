package scheduler

import (
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

func TestPurgeChatDevices_NurLangeUnbenutzte(t *testing.T) {
	db := testutil.NewDB(t)
	a := testutil.CreateUser(t, db, "standard")
	for _, seen := range []string{"-91 days", "-89 days"} {
		if _, err := db.Exec(`INSERT INTO chat_devices (user_id, label, registration, identity, signed_id, signed_key, signed_sig, kyber_id, kyber_key, kyber_sig, last_seen_at)
			VALUES (?, 'x', 1, 'x', 1, 'x', 'x', 1, 'x', 'x', datetime('now', ?))`, a, seen); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`INSERT INTO chat_queue (device_id, sender_user_id, sender_device_id, kind, body) SELECT id, 1, 1, 2, 'x' FROM chat_devices`); err != nil {
		t.Fatal(err)
	}
	New(db, testutil.TestConfig(), nil).purgeChatDevices()
	var active, queued int
	db.QueryRow(`SELECT COUNT(*) FROM chat_devices WHERE removed_at IS NULL`).Scan(&active)
	db.QueryRow(`SELECT COUNT(*) FROM chat_queue`).Scan(&queued)
	if active != 1 || queued != 1 {
		t.Errorf("%d aktive Geräte, %d Umschläge; erwartet 1 und 1", active, queued)
	}
}
