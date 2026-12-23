package games_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil/prodserver"
)

// Für andere antworten (seed-mapping.md Δ18): ein Trainer darf es nur für
// Mitglieder eines Kaders des Spiels, in dem er selbst Trainer ist; der
// Vorstand (vereinsweit training: read) weiterhin für jedes Mitglied.
func TestRespondToGame_FuerAndere_NurImEigenenKader(t *testing.T) {
	db := testutil.NewDB(t)
	season := testutil.CreateSeason(t, db, "2025/26")
	teamA, teamB := testutil.CreateTeam(t, db, "Team A"), testutil.CreateTeam(t, db, "Team B")
	kaderA := testutil.CreateKader(t, db, teamA, season)
	kaderB := testutil.CreateKader(t, db, teamB, season)
	gameA := testutil.CreateGame(t, db, season, teamA, "2027-03-07")
	gameB := testutil.CreateGame(t, db, season, teamB, "2027-03-07")
	playerA, playerB := testutil.CreateMember(t, db, 0), testutil.CreateMember(t, db, 0)
	testutil.AddKaderMember(t, db, kaderA, playerA)
	testutil.AddKaderMember(t, db, kaderB, playerB)

	trainer := testutil.CreateUser(t, db, "standard")
	tm := testutil.CreateMember(t, db, trainer)
	testutil.AddClubFunction(t, db, tm, "trainer")
	testutil.AddKaderTrainer(t, db, kaderA, tm)
	vorstand := testutil.CreateUser(t, db, "standard")
	testutil.AddClubFunction(t, db, testutil.CreateMember(t, db, vorstand), "vorstand")
	srv := prodserver.New(t, db)

	cases := []struct {
		name         string
		user         int
		game, member int
		want         int
	}{
		{"Trainer A für Spieler A", trainer, gameA, playerA, http.StatusNoContent},
		{"Trainer A für Spieler B auf Spiel B", trainer, gameB, playerB, http.StatusForbidden},
		{"Trainer A für Spieler B auf Spiel A", trainer, gameA, playerB, http.StatusForbidden},
		{"Vorstand für Spieler B", vorstand, gameB, playerB, http.StatusNoContent},
	}
	for _, c := range cases {
		res := testutil.Post(t, srv, fmt.Sprintf("/api/games/%d/respond", c.game), testutil.DBToken(t, db, c.user),
			map[string]any{"status": "declined", "reason": "Grund", "member_id": c.member})
		res.Body.Close()
		if res.StatusCode != c.want {
			t.Errorf("%s: Status %d, erwartet %d", c.name, res.StatusCode, c.want)
		}
	}
}
