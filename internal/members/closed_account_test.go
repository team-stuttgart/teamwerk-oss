package members_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// Ein pseudonymisiertes Konto hängt noch am Mitglied. Bearbeitet der Vorstand
// das Mitglied, darf der echte Name nicht ins Konto zurückfließen (Change
// nutzerkonto-schliessen).
func TestMemberUpdate_GeschlossenesKontoBleibtPseudonym(t *testing.T) {
	db := testutil.NewDB(t)
	uid := testutil.CreateUser(t, db, "standard")
	mid := testutil.CreateMember(t, db, uid)
	if _, err := db.Exec(`UPDATE users SET closed_at = CURRENT_TIMESTAMP, can_login = 0, anonymization = 'pseudonym',
		pseudonym = 'K7QX', first_name = 'Ehemaliges Mitglied', last_name = '#K7QX', street = NULL WHERE id = ?`, uid); err != nil {
		t.Fatal(err)
	}
	vu := testutil.CreateUser(t, db, "standard")
	srv := newMembersServer(t, db)
	tok := testutil.Token(t, vu, "standard", []string{"vorstand"})
	body := memberBody()
	body["street"] = "Musterweg 1"
	res := testutil.Do(t, srv, http.MethodPut, fmt.Sprintf("/api/members/%d", mid), tok, body)
	res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("Mitglied bearbeiten: %d", res.StatusCode)
	}
	var first, last string
	var street *string
	db.QueryRow(`SELECT first_name, last_name, street FROM users WHERE id = ?`, uid).Scan(&first, &last, &street)
	if first != "Ehemaliges Mitglied" || last != "#K7QX" || street != nil {
		t.Errorf("Konto verändert: %q %q %v", first, last, street)
	}
}

// Ein geschlossenes Konto lässt sich keinem Mitglied (wieder) zuordnen.
func TestLinkUser_GeschlossenesKonto409(t *testing.T) {
	db := testutil.NewDB(t)
	closed := testutil.CreateUser(t, db, "standard")
	db.Exec(`UPDATE users SET closed_at = CURRENT_TIMESTAMP, can_login = 0 WHERE id = ?`, closed)
	open := testutil.CreateUser(t, db, "standard")
	mid := testutil.CreateMember(t, db, 0)
	srv := newMembersServer(t, db)
	tok := testutil.Token(t, testutil.CreateUser(t, db, "admin"), "admin", nil)

	res := testutil.Do(t, srv, http.MethodPut, fmt.Sprintf("/api/members/%d/user", mid), tok, map[string]any{"user_id": closed})
	res.Body.Close()
	if res.StatusCode != http.StatusConflict {
		t.Errorf("geschlossenes Konto: %d, erwartet 409", res.StatusCode)
	}
	var linked *int
	db.QueryRow(`SELECT user_id FROM members WHERE id = ?`, mid).Scan(&linked)
	if linked != nil {
		t.Errorf("Mitglied trotz 409 verknüpft: %v", *linked)
	}
	res = testutil.Do(t, srv, http.MethodPut, fmt.Sprintf("/api/members/%d/user", mid), tok, map[string]any{"user_id": open})
	res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Errorf("offenes Konto: %d, erwartet 204", res.StatusCode)
	}
}
