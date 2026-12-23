package games_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	appdb "github.com/team-stuttgart/teamwerk-oss/internal/db"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

func teamIDsInOrder(t *testing.T, url string, res *http.Response) ([]int, []int) {
	t.Helper()
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("%s: erwartet 200, bekommen %d", url, res.StatusCode)
	}
	var out []struct {
		ID   int `json:"id"`
		Rank int `json:"rank"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		t.Fatalf("%s: decode: %v", url, err)
	}
	ids := make([]int, len(out))
	ranks := make([]int, len(out))
	for i, tm := range out {
		ids[i] = tm.ID
		ranks[i] = tm.Rank
	}
	return ids, ranks
}

// TestListTeamsForUser_EigeneMannschaftenZuerst: der Mannschaftsfilter bietet
// zuerst die trainierte Mannschaft, dann den Stamm des Kindes, dann dessen
// erweiterten Kader und zuletzt fremde Mannschaften an — unabhängig von der
// kanonischen Reihenfolge (hier per Anlage genau umgekehrt).
func TestListTeamsForUser_EigeneMannschaftenZuerst(t *testing.T) {
	db := testutil.NewDB(t)
	seasonID := testutil.CreateSeason(t, db, "2025/26")
	team := func(name string) (int, int) {
		id := testutil.CreateTeam(t, db, name)
		return id, testutil.CreateKader(t, db, id, seasonID)
	}
	fremd, _ := team("fremd")
	childExt, kChildExt := team("Aushilfe Kind")
	child, kChild := team("Stamm Kind")
	trained, kTrained := team("trainiert")

	userID := testutil.CreateUser(t, db, "standard")
	me := testutil.CreateMember(t, db, userID)
	testutil.AddKaderTrainer(t, db, kTrained, me)
	kid := testutil.CreateMember(t, db, 0)
	testutil.AddFamilyLink(t, db, userID, kid)
	testutil.AddKaderMember(t, db, kChild, kid)
	testutil.AddExtendedKaderMember(t, db, kChildExt, kid)

	srv := teamsServer(t, db)

	trainer := testutil.Token(t, userID, "standard", []string{"trainer"})
	got, ranks := teamIDsInOrder(t, "/api/teams", testutil.Get(t, srv, "/api/teams", trainer))
	if want := []int{trained, child, childExt}; !slices.Equal(got, want) {
		t.Errorf("Trainer+Elternteil: got %v, want %v", got, want)
	}
	// Die Stufe geht mit, damit der Filter zwischen den Gruppen trennen kann.
	if want := []int{appdb.TeamRankOwn, appdb.TeamRankChild, appdb.TeamRankExtended}; !slices.Equal(ranks, want) {
		t.Errorf("Trainer+Elternteil rank: got %v, want %v", ranks, want)
	}

	// Vereinsweite Sicht: alle Mannschaften, die eigenen vorn, fremde hinten.
	admin := testutil.Token(t, userID, "admin", nil)
	got, ranks = teamIDsInOrder(t, "/api/teams", testutil.Get(t, srv, "/api/teams", admin))
	if want := []int{trained, child, childExt, fremd}; !slices.Equal(got, want) {
		t.Errorf("vereinsweit: got %v, want %v", got, want)
	}
	if ranks[3] != appdb.TeamRankOther {
		t.Errorf("fremde Mannschaft rank = %d, want %d", ranks[3], appdb.TeamRankOther)
	}
}

func TestListTeamsForUser_OhneToken401(t *testing.T) {
	db := testutil.NewDB(t)
	srv := teamsServer(t, db)
	res := testutil.Get(t, srv, "/api/teams", "")
	defer res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Errorf("erwartet 401, bekommen %d", res.StatusCode)
	}
}
