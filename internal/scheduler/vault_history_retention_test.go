package scheduler

import (
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// Alte Tresor-Stände verschwinden nach dem Wiederherstellungsfenster, sonst
// entschlüsselte eine weggerottierte Passphrase sie unbegrenzt weiter.
func TestPurgeVaultHistory_LoeschtNurAlteEintraege(t *testing.T) {
	db := testutil.NewDB(t)
	if _, err := db.Exec(`INSERT INTO vault_history (group_private_key_enc, replaced_at) VALUES
		('alt', datetime('now', '-31 days')), ('frisch', datetime('now', '-1 day'))`); err != nil {
		t.Fatal(err)
	}
	New(db, testutil.TestConfig(), nil).purgeVaultHistory()

	var left []string
	rows, _ := db.Query(`SELECT group_private_key_enc FROM vault_history`)
	for rows.Next() {
		var v string
		rows.Scan(&v)
		left = append(left, v)
	}
	rows.Close()
	if len(left) != 1 || left[0] != "frisch" {
		t.Errorf("erwartet nur den frischen Eintrag, übrig: %v", left)
	}
}
