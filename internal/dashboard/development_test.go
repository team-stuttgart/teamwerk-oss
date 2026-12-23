package dashboard_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/dashboard"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// TestDashboard_OffeneRunde: der Trainer des Kaders sieht die offene Runde mit
// eigenem Fortschritt; ein Spieler und der Trainer eines anderen Kaders nicht,
// eine abgeschlossene Runde erscheint nicht.
func TestDashboard_OffeneRunde(t *testing.T) {
	db := testutil.NewDB(t)
	season := testutil.CreateSeason(t, db, "2026/27")
	db.Exec(`UPDATE seasons SET is_active = 1 WHERE id = ?`, season)
	kaderA := testutil.CreateKader(t, db, testutil.CreateTeam(t, db, "Team A"), season)
	kaderB := testutil.CreateKader(t, db, testutil.CreateTeam(t, db, "Team B"), season)

	trainer := func(kader int) (int, string) {
		uid := testutil.CreateUser(t, db, "standard")
		mid := testutil.CreateMember(t, db, uid)
		testutil.AddClubFunction(t, db, mid, "trainer")
		testutil.AddKaderTrainer(t, db, kader, mid)
		return uid, testutil.DBToken(t, db, uid)
	}
	uidA, tokA := trainer(kaderA)
	_, tokB := trainer(kaderB)
	p1 := testutil.CreateMember(t, db, 0)
	testutil.AddKaderMember(t, db, kaderA, p1)
	p2 := testutil.CreateMember(t, db, 0)
	testutil.AddExtendedKaderMember(t, db, kaderA, p2)

	exec := func(q string, args ...any) int {
		t.Helper()
		res, err := db.Exec(q, args...)
		if err != nil {
			t.Fatal(err)
		}
		id, _ := res.LastInsertId()
		return int(id)
	}
	open := exec(`INSERT INTO development_rounds (kader_id, title, held_on) VALUES (?, 'Winter', '2026-12-01')`, kaderA)
	exec(`INSERT INTO development_rounds (kader_id, title, held_on, status, closed_at) VALUES (?, 'Herbst', '2026-10-01', 'closed', CURRENT_TIMESTAMP)`, kaderA)
	exec(`INSERT INTO development_assessments (round_id, member_id, rater_user_id) VALUES (?, ?, ?)`, open, p1, uidA)

	srv := testServer(t, dashboard.NewHandler(db))
	get := func(tok string) []map[string]any {
		t.Helper()
		res := testutil.Get(t, srv, "/api/dashboard", tok)
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			t.Fatalf("status %d", res.StatusCode)
		}
		var body struct {
			DevelopmentRounds []map[string]any `json:"developmentRounds"`
		}
		if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body.DevelopmentRounds == nil {
			t.Fatal("developmentRounds fehlt (erwartet leere Liste statt null)")
		}
		return body.DevelopmentRounds
	}

	got := get(tokA)
	if len(got) != 1 || got[0]["title"] != "Winter" || got[0]["ownAssessed"].(float64) != 1 || got[0]["players"].(float64) != 2 {
		t.Errorf("Trainer A: %v", got)
	}
	if got := get(tokB); len(got) != 0 {
		t.Errorf("Trainer B sieht fremde Runde: %v", got)
	}
	pu := testutil.CreateUser(t, db, "standard")
	if got := get(testutil.Token(t, pu, "standard", []string{"spieler"})); len(got) != 0 {
		t.Errorf("Spieler sieht Karte: %v", got)
	}
}
