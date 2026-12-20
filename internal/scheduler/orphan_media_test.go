package scheduler

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// Nie versendete Bilder verschwinden nach 24 h samt Datei; verwendete und
// frische bleiben.
func TestPurgeOrphanMedia(t *testing.T) {
	db := testutil.NewDB(t)
	cfg := testutil.TestConfig()
	cfg.MediaDir = t.TempDir()
	uid := testutil.CreateUser(t, db, "standard")

	add := func(disk, age string) int {
		os.WriteFile(filepath.Join(cfg.MediaDir, disk), []byte("x"), 0o644)
		res, err := db.Exec(`INSERT INTO media (disk_name, mime_type, size, uploaded_by, created_at)
			VALUES (?, 'image/png', 1, ?, strftime('%Y-%m-%dT%H:%M:%SZ', 'now', ?))`, disk, uid, age)
		if err != nil {
			t.Fatal(err)
		}
		id, _ := res.LastInsertId()
		return int(id)
	}
	orphan := add("alt.png", "-2 days")
	fresh := add("frisch.png", "-1 hour")
	used := add("benutzt.png", "-2 days")

	conv, err := db.Exec(`INSERT INTO conversations (type, created_by) VALUES ('group', ?)`, uid)
	if err != nil {
		t.Fatal(err)
	}
	convID, _ := conv.LastInsertId()
	msg, err := db.Exec(`INSERT INTO messages (conversation_id, sender_id, body) VALUES (?, ?, 'Bild')`, convID, uid)
	if err != nil {
		t.Fatal(err)
	}
	msgID, _ := msg.LastInsertId()
	if _, err := db.Exec(`INSERT INTO message_media (message_id, media_id, position) VALUES (?, ?, 0)`, msgID, used); err != nil {
		t.Fatal(err)
	}

	New(db, cfg, nil).purgeOrphanMedia()

	exists := func(id int) bool {
		var n int
		db.QueryRow(`SELECT COUNT(*) FROM media WHERE id = ?`, id).Scan(&n)
		return n == 1
	}
	if exists(orphan) {
		t.Error("verwaistes altes Bild nicht gelöscht")
	}
	if _, err := os.Stat(filepath.Join(cfg.MediaDir, "alt.png")); !os.IsNotExist(err) {
		t.Error("Datei des verwaisten Bildes liegt noch da")
	}
	if !exists(fresh) || !exists(used) {
		t.Error("frisches oder verwendetes Bild darf nicht gelöscht werden")
	}
}
