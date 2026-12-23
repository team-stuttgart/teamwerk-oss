package notify

import (
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/background"
	appconfig "github.com/team-stuttgart/teamwerk-oss/internal/config"
)

// Ein geschlossenes Konto bekommt weder Log-Zeile noch Push noch Mail — alle
// anderen Empfänger unverändert.
func TestSend_GeschlossenesKontoBekommtNichts(t *testing.T) {
	db := newTestDB(t)
	open := insertUser(t, db, "open@test.local")
	closed := insertUser(t, db, "closed@test.local")
	if _, err := db.Exec(`UPDATE users SET closed_at = CURRENT_TIMESTAMP WHERE id = ?`, closed); err != nil {
		t.Fatal(err)
	}
	setEmailPref(t, db, open, "duties", true)
	setEmailPref(t, db, closed, "duties", true)
	pushes := stubPush(t)
	mails := stubMail(t)
	cfg := &appconfig.Config{BaseURL: "https://tw.test"}

	Send(db, cfg, []int{open, closed}, "duties", "Titel", "Text", "/x")
	background.Wait()

	if n := len(eventRowsFor(t, db, closed)); n != 0 {
		t.Errorf("geschlossenes Konto: %d Log-Zeilen, erwartet 0", n)
	}
	if n := len(eventRowsFor(t, db, open)); n != 1 {
		t.Errorf("offenes Konto: %d Log-Zeilen, erwartet 1", n)
	}
	for _, p := range pushes() {
		for _, id := range p.userIDs {
			if id == closed {
				t.Error("Push an geschlossenes Konto")
			}
		}
	}
	for _, m := range mails() {
		if m.to == "closed@test.local" {
			t.Error("Mail an geschlossenes Konto")
		}
	}
}

func TestSend_NurGeschlossene_NichtsPassiert(t *testing.T) {
	db := newTestDB(t)
	closed := insertUser(t, db, "closed2@test.local")
	db.Exec(`UPDATE users SET closed_at = CURRENT_TIMESTAMP WHERE id = ?`, closed)
	pushes := stubPush(t)
	Send(db, &appconfig.Config{}, []int{closed}, "duties", "T", "B", "/x")
	if len(pushes()) != 0 || len(eventRowsFor(t, db, closed)) != 0 {
		t.Error("nur geschlossene Empfänger: nichts darf entstehen")
	}
}

func TestDropClosed_UnbekannteIDsBleiben(t *testing.T) {
	db := newTestDB(t)
	a := insertUser(t, db, "a@test.local")
	b := insertUser(t, db, "b@test.local")
	db.Exec(`UPDATE users SET closed_at = CURRENT_TIMESTAMP WHERE id = ?`, b)
	got := DropClosed(db, []int{a, b, 99999})
	if len(got) != 2 || got[0] != a || got[1] != 99999 {
		t.Errorf("DropClosed = %v", got)
	}
}
