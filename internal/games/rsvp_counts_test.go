package games

import (
	"context"
	"database/sql"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// columnCounts rechnet die Zähler über die korrelierten Spalten
// (gameRsvpCountCols, wie GetGame) — das Orakel für rsvpCountsFor.
func columnCounts(t *testing.T, db *sql.DB, gameID int) rsvpCounts {
	t.Helper()
	var c rsvpCounts
	if err := db.QueryRow(`SELECT `+gameRsvpCountCols+` FROM games g WHERE g.id = ?`, gameID).
		Scan(&c.confirmed, &c.declined, &c.maybe); err != nil {
		t.Fatalf("columnCounts(%d): %v", gameID, err)
	}
	return c
}

// TestRsvpCountsFor_GleichWieSpaltenVariante: die gebündelte Abfrage muss für
// jede Kombination der Voreinstellungen dieselben Zähler liefern wie die
// korrelierten Spalten. Die Besetzung deckt die Randfälle ab: Stab mit eigener
// Antwort und zugleich im Stammkader, Mitglied in Stamm- und erweitertem
// Kader, Spiel mit zwei Teams, Kader einer anderen Saison, Spiel ohne Kader.
func TestRsvpCountsFor_GleichWieSpaltenVariante(t *testing.T) {
	db := testutil.NewDB(t)
	season := testutil.CreateSeason(t, db, "2026/27")
	oldSeason := testutil.CreateSeason(t, db, "2025/26")
	teamA := testutil.CreateTeam(t, db, "Herren 1")
	teamB := testutil.CreateTeam(t, db, "Herren 2")
	teamC := testutil.CreateTeam(t, db, "Herren 3")
	kaderA := testutil.CreateKader(t, db, teamA, season)
	kaderB := testutil.CreateKader(t, db, teamB, season)
	kaderOld := testutil.CreateKader(t, db, teamA, oldSeason)

	member := func() int { return testutil.CreateMember(t, db, testutil.CreateUser(t, db, "standard")) }
	regResp, regNoResp, regB, both, extOnly, extB, trainer, oldOnly := member(), member(), member(), member(), member(), member(), member(), member()
	testutil.AddKaderMember(t, db, kaderA, regResp)
	testutil.AddKaderMember(t, db, kaderA, regNoResp)
	testutil.AddKaderMember(t, db, kaderB, regB)
	testutil.AddKaderMember(t, db, kaderA, both)
	testutil.AddExtendedKaderMember(t, db, kaderB, both)
	testutil.AddExtendedKaderMember(t, db, kaderA, extOnly)
	testutil.AddExtendedKaderMember(t, db, kaderB, extB)
	testutil.AddKaderMember(t, db, kaderA, trainer)
	testutil.AddKaderTrainer(t, db, kaderA, trainer)
	testutil.AddKaderMember(t, db, kaderOld, oldOnly)

	twoTeams := testutil.CreateGame(t, db, season, teamA, "2026-10-01")
	if _, err := db.Exec(`INSERT INTO game_teams (game_id, team_id) VALUES (?, ?)`, twoTeams, teamB); err != nil {
		t.Fatal(err)
	}
	oldGame := testutil.CreateGame(t, db, oldSeason, teamA, "2025-10-01")
	noResp := testutil.CreateGame(t, db, season, teamA, "2026-10-08")
	noKader := testutil.CreateGame(t, db, season, teamC, "2026-10-15")

	responder := testutil.CreateUser(t, db, "standard")
	respond := func(game, member int, status string) {
		t.Helper()
		if _, err := db.Exec(`INSERT INTO game_responses (game_id, member_id, responded_by, status) VALUES (?, ?, ?, ?)`, game, member, responder, status); err != nil {
			t.Fatalf("respond: %v", err)
		}
	}
	respond(twoTeams, regResp, "confirmed")
	respond(twoTeams, regB, "declined")
	respond(twoTeams, extB, "maybe")
	respond(twoTeams, trainer, "confirmed")
	respond(oldGame, oldOnly, "declined")

	games := []int{twoTeams, oldGame, noResp, noKader}
	for _, dp := range []string{"none", "confirmed", "declined"} {
		for _, de := range []string{"none", "confirmed", "declined"} {
			if _, err := db.Exec(`UPDATE games SET rsvp_default_players = ?, rsvp_default_extended = ?`, dp, de); err != nil {
				t.Fatal(err)
			}
			got, err := rsvpCountsFor(context.Background(), db, games)
			if err != nil {
				t.Fatalf("rsvpCountsFor: %v", err)
			}
			for _, g := range games {
				if want := columnCounts(t, db, g); got[g] != want {
					t.Errorf("players=%s extended=%s game %d: gebündelt %+v, Spalten %+v", dp, de, g, got[g], want)
				}
			}
		}
	}

	// Stichprobe gegen die fachliche Erwartung, damit nicht beide Varianten
	// gemeinsam falsch liegen: players=confirmed, extended=declined.
	db.Exec(`UPDATE games SET rsvp_default_players = 'confirmed', rsvp_default_extended = 'declined'`) //nolint:errcheck
	got, _ := rsvpCountsFor(context.Background(), db, []int{twoTeams})
	// Zusage: regResp + regNoResp, both (Stammkader A, Voreinstellung) — der
	// Trainer zählt nicht. Absage: regB + extOnly (nur erweitert, ohne Antwort);
	// both ist im Stammkader und zählt dort. Vielleicht: extB.
	if want := (rsvpCounts{confirmed: 3, declined: 2, maybe: 1}); got[twoTeams] != want {
		t.Errorf("fachliche Stichprobe: %+v, erwartet %+v", got[twoTeams], want)
	}
}

func TestRsvpCountsFor_LeereListe(t *testing.T) {
	db := testutil.NewDB(t)
	got, err := rsvpCountsFor(context.Background(), db, nil)
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v, err %v", got, err)
	}
}
