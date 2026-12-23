package calendar_test

import (
	"net/http"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil/prodserver"
)

// Der Feed eines geschlossenen Kontos liefert 404 — auch dann, wenn sein
// Token noch in der Tabelle steht (etwa im Zeitfenster eines noch gültigen
// Access-Tokens neu angelegt).
func TestFeed_GeschlossenesKonto_404(t *testing.T) {
	db := testutil.NewDB(t)
	userID := testutil.CreateUser(t, db, "standard")
	srv := prodserver.New(t, db)
	tok := postToken(t, srv, testutil.Token(t, userID, "standard", nil), allTogglesOn())
	feed := "/api/calendar/feed/" + tok["token"].(string)

	res := testutil.Get(t, srv, feed, "")
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("offenes Konto: erwartet 200, bekommen %d", res.StatusCode)
	}
	if _, err := db.Exec(`UPDATE users SET closed_at = CURRENT_TIMESTAMP WHERE id = ?`, userID); err != nil {
		t.Fatal(err)
	}
	res = testutil.Get(t, srv, feed, "")
	res.Body.Close()
	if res.StatusCode != http.StatusNotFound {
		t.Errorf("geschlossenes Konto: erwartet 404, bekommen %d", res.StatusCode)
	}
}
