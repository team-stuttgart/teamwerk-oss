package rights_test

import (
	"context"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// Wer das Recht über eine Funktion trägt, aber ein geschlossenes Konto hat,
// ist kein Empfänger mehr.
func TestUsersWith_GeschlossenesKontoFehlt(t *testing.T) {
	db := testutil.NewDB(t)
	open := testutil.CreateUser(t, db, "standard")
	closed := testutil.CreateUser(t, db, "standard")
	for _, uid := range []int{open, closed} {
		m := testutil.CreateMember(t, db, uid)
		if _, err := db.Exec(`INSERT INTO member_club_functions (member_id, function) VALUES (?, 'vorstand')`, m); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`UPDATE users SET closed_at = CURRENT_TIMESTAMP WHERE id = ?`, closed); err != nil {
		t.Fatal(err)
	}
	ids, err := rights.UsersWith(context.Background(), db, rights.Nutzer, rights.Write, rights.AnyScope)
	if err != nil {
		t.Fatal(err)
	}
	var hasOpen, hasClosed bool
	for _, id := range ids {
		hasOpen = hasOpen || id == open
		hasClosed = hasClosed || id == closed
	}
	if !hasOpen || hasClosed {
		t.Errorf("UsersWith = %v (open=%d closed=%d)", ids, open, closed)
	}
}
