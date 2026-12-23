package trainings_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

func listSeriesIDs(t *testing.T, sc unavailScenario, token string) []int {
	t.Helper()
	res := testutil.Get(t, sc.srv, fmt.Sprintf("/api/training-series?team_id=%d", sc.teamID), token)
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", res.StatusCode)
	}
	var out []struct {
		ID int `json:"id"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	ids := make([]int, len(out))
	for i, s := range out {
		ids[i] = s.ID
	}
	return ids
}

// Vereinsweit training: write ohne Eintragung im Kader-Stab (Vorstand mit
// Trainingsrecht, sportliche Leitung) sieht die Serie. Sonst fand der
// Termin-Dialog sie nicht und sperrte "Alle der Serie" beim Speichern.
func TestListSeries_VereinsweitesTrainingsrecht_SiehtSerie(t *testing.T) {
	_, sc := setupUnavail(t)
	slUser := testutil.CreateUser(t, sc.db, "standard")
	testutil.CreateMember(t, sc.db, slUser)
	token := testutil.Token(t, slUser, "standard", []string{"sportliche_leitung"})

	ids := listSeriesIDs(t, sc, token)
	if len(ids) != 1 || ids[0] != sc.seriesID {
		t.Fatalf("expected series %d, got %v", sc.seriesID, ids)
	}
}

func TestListSeries_TrainerDesKaders_SiehtSerie(t *testing.T) {
	_, sc := setupUnavail(t)
	ids := listSeriesIDs(t, sc, sc.trainerToken)
	if len(ids) != 1 || ids[0] != sc.seriesID {
		t.Fatalf("expected series %d, got %v", sc.seriesID, ids)
	}
}

func TestListSeries_FremderTrainer_SiehtNichts(t *testing.T) {
	_, sc := setupUnavail(t)
	otherTeam := testutil.CreateTeam(t, sc.db, "Team B")
	otherKader := testutil.CreateKader(t, sc.db, otherTeam, sc.seasonID)
	foreignUser := testutil.CreateUser(t, sc.db, "standard")
	foreignMember := testutil.CreateMember(t, sc.db, foreignUser)
	sc.db.Exec(`INSERT INTO member_club_functions (member_id, function) VALUES (?, ?)`, foreignMember, "trainer")
	testutil.AddKaderTrainer(t, sc.db, otherKader, foreignMember)
	token := testutil.Token(t, foreignUser, "standard", []string{"trainer"})

	if ids := listSeriesIDs(t, sc, token); len(ids) != 0 {
		t.Fatalf("foreign trainer must not see series, got %v", ids)
	}
}

func TestListSeries_OhneTrainingsrecht_403(t *testing.T) {
	_, sc := setupUnavail(t)
	playerUser := testutil.CreateUser(t, sc.db, "standard")
	testutil.CreateMember(t, sc.db, playerUser)
	token := testutil.Token(t, playerUser, "standard", nil)
	res := testutil.Get(t, sc.srv, "/api/training-series", token)
	defer res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", res.StatusCode)
	}
}
