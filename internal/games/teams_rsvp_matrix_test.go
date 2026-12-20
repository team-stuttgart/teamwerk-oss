package games_test

import (
	"encoding/json"
	"net/http"
	"sort"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// ?scope=rsvp-matrix liefert genau die Mannschaften, deren Rückmelde-Matrix
// der Aufrufer lesen darf (Change rechte-katalog-bereinigen, Δ19).

func teamIDs(t *testing.T, res *http.Response) []int {
	t.Helper()
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", res.StatusCode)
	}
	var teams []struct {
		ID int `json:"id"`
	}
	json.NewDecoder(res.Body).Decode(&teams)
	ids := []int{}
	for _, tm := range teams {
		ids = append(ids, tm.ID)
	}
	sort.Ints(ids)
	return ids
}

func TestListTeamsForUser_ScopeRsvpMatrix(t *testing.T) {
	db := testutil.NewDB(t)
	season := testutil.CreateSeason(t, db, "2025/26")
	teamA := testutil.CreateTeam(t, db, "Team A")
	teamB := testutil.CreateTeam(t, db, "Team B")
	kaderA := testutil.CreateKader(t, db, teamA, season)
	testutil.CreateKader(t, db, teamB, season)

	// Funktion mit vereinsweitem Spielbetrieb, aber ohne Training.
	res, err := db.Exec(`INSERT INTO club_functions (key, label, scope) VALUES ('spielleitung', 'Spielleitung', 'verein')`)
	if err != nil {
		t.Fatalf("Funktion: %v", err)
	}
	fid, _ := res.LastInsertId()
	if _, err := db.Exec(`INSERT INTO club_function_permissions (function_id, block, level) VALUES (?, 'spielbetrieb', 'read')`, fid); err != nil {
		t.Fatalf("Block: %v", err)
	}
	spielleitung := testutil.CreateUser(t, db, "standard")
	testutil.AddClubFunction(t, db, testutil.CreateMember(t, db, spielleitung), "spielleitung")

	vorstand := testutil.CreateUser(t, db, "standard")
	testutil.AddClubFunction(t, db, testutil.CreateMember(t, db, vorstand), "vorstand")

	kind := testutil.CreateMember(t, db, testutil.CreateUser(t, db, "standard"))
	testutil.AddKaderMember(t, db, kaderA, kind)
	elternteil := testutil.CreateUser(t, db, "standard")
	testutil.AddFamilyLink(t, db, elternteil, kind)

	srv := teamsServer(t, db)

	sl := testutil.DBToken(t, db, spielleitung)
	if got := teamIDs(t, testutil.Get(t, srv, "/api/teams", sl)); len(got) != 2 {
		t.Errorf("Spielleitung ohne Scope: %v, erwartet beide Teams", got)
	}
	if got := teamIDs(t, testutil.Get(t, srv, "/api/teams?scope=rsvp-matrix", sl)); len(got) != 0 {
		t.Errorf("Spielleitung scope=rsvp-matrix: %v, erwartet keine", got)
	}
	if got := teamIDs(t, testutil.Get(t, srv, "/api/teams?scope=rsvp-matrix", testutil.DBToken(t, db, vorstand))); len(got) != 2 {
		t.Errorf("Vorstand scope=rsvp-matrix: %v, erwartet beide Teams", got)
	}
	got := teamIDs(t, testutil.Get(t, srv, "/api/teams?scope=rsvp-matrix", testutil.DBToken(t, db, elternteil)))
	if len(got) != 1 || got[0] != teamA {
		t.Errorf("Elternteil scope=rsvp-matrix: %v, erwartet [%d]", got, teamA)
	}
}

func TestListTeamsForUser_ScopeRsvpMatrix_OhneToken401(t *testing.T) {
	db := testutil.NewDB(t)
	res := testutil.Get(t, teamsServer(t, db), "/api/teams?scope=rsvp-matrix", "")
	res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Errorf("ohne Token: %d, erwartet 401", res.StatusCode)
	}
}
