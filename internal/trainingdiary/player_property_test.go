package trainingdiary_test

import (
	"net/http"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// TestCreateEntry_SpielerEigenschaftStattName: das eigene Tagebuch hängt an
// der Eigenschaft „zählt als Spieler“ (is_player), nicht am Schlüssel
// `spieler` — eine neu angelegte Spielerfunktion genügt, `spieler` ohne
// Eigenschaft nicht (vereinsfunktionen-rechte, Task 3.5).
func TestCreateEntry_SpielerEigenschaftStattName(t *testing.T) {
	db := testutil.NewDB(t)
	testutil.CreateSeason(t, db, "25/26")
	srv, _ := newDiaryServer(t, db)

	token := func(g rights.Grant) string {
		t.Helper()
		uid := testutil.CreateUser(t, db, "standard")
		testutil.CreateMember(t, db, uid)
		tok, err := auth.IssueTestToken(testutil.TestJWTSecret, uid, "x@test.local", "standard", g, false)
		if err != nil {
			t.Fatal(err)
		}
		return "Bearer " + tok
	}
	cases := []struct {
		name string
		g    rights.Grant
		want int
	}{
		{"neue Spielerfunktion", rights.Grant{Keys: []string{"jugendspieler"}, Player: true}, http.StatusCreated},
		{"Schlüssel spieler ohne Eigenschaft", rights.Grant{Keys: []string{"spieler"}}, http.StatusForbidden},
	}
	for _, c := range cases {
		res := testutil.Do(t, srv, http.MethodPost, "/api/training-diary", token(c.g), validBody())
		res.Body.Close()
		if res.StatusCode != c.want {
			t.Errorf("%s: status %d, erwartet %d", c.name, res.StatusCode, c.want)
		}
	}
}
