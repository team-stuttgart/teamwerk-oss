package db_test

import (
	"context"
	"maps"
	"testing"

	appdb "github.com/team-stuttgart/teamwerk-oss/internal/db"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// Ein Account, der Trainer, Spieler und Elternteil zugleich ist: trainierte
// und eigene Stamm-Mannschaft sind Hauptmannschaften (0), der Stamm des Kindes
// folgt (1), erweiterte Kader von Kind und eigenem Mitglied danach (2). Ein
// Team, das über mehrere Wege verbunden ist, nimmt die beste Stufe; eine
// inaktive Saison und Ausgetretene zählen nicht.
func TestUserTeamRanks(t *testing.T) {
	db := testutil.NewDB(t)
	old := testutil.CreateSeason(t, db, "2024/25")
	teamOld := testutil.CreateTeam(t, db, "Alt")
	kOld := testutil.CreateKader(t, db, teamOld, old)
	season := testutil.CreateSeason(t, db, "2025/26")
	team := func(name string) (int, int) {
		id := testutil.CreateTeam(t, db, name)
		return id, testutil.CreateKader(t, db, id, season)
	}
	trained, kTrained := team("trainiert")
	own, kOwn := team("eigene Stammmannschaft")
	ownExt, kOwnExt := team("eigene Aushilfe")
	child, kChild := team("Stamm Kind")
	childExt, kChildExt := team("Aushilfe Kind")
	both, kBoth := team("Aushilfe eigen, Stamm Kind")
	_, kGone := team("Aushilfe ausgetretenes Kind")
	team("fremd")

	user := testutil.CreateUser(t, db, "standard")
	me := testutil.CreateMember(t, db, user)
	testutil.AddKaderTrainer(t, db, kTrained, me)
	testutil.AddKaderMember(t, db, kOwn, me)
	testutil.AddExtendedKaderMember(t, db, kOwnExt, me)
	testutil.AddExtendedKaderMember(t, db, kBoth, me)
	testutil.AddKaderMember(t, db, kOld, me)

	kid := testutil.CreateMember(t, db, 0)
	testutil.AddFamilyLink(t, db, user, kid)
	testutil.AddKaderMember(t, db, kChild, kid)
	testutil.AddKaderMember(t, db, kBoth, kid)
	testutil.AddExtendedKaderMember(t, db, kChildExt, kid)

	gone := testutil.CreateMember(t, db, 0)
	db.Exec(`UPDATE members SET status='ausgetreten' WHERE id=?`, gone)
	testutil.AddFamilyLink(t, db, user, gone)
	testutil.AddExtendedKaderMember(t, db, kGone, gone)

	got, err := appdb.UserTeamRanks(context.Background(), db, user)
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]int{
		trained:  appdb.TeamRankOwn,
		own:      appdb.TeamRankOwn,
		child:    appdb.TeamRankChild,
		both:     appdb.TeamRankChild,
		ownExt:   appdb.TeamRankExtended,
		childExt: appdb.TeamRankExtended,
	}
	if !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSortByTeamRank_StabilInnerhalbDerStufe(t *testing.T) {
	ids := []int{1, 2, 3, 4, 5}
	appdb.SortByTeamRank(ids, map[int]int{4: appdb.TeamRankOwn, 2: appdb.TeamRankOwn, 5: appdb.TeamRankExtended},
		func(id int) int { return id })
	want := []int{2, 4, 5, 1, 3}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("got %v, want %v", ids, want)
		}
	}
}
