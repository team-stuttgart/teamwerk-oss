package auth_test

import (
	"context"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// TestGameIDsVisibleToUser_BypassUeberSpielbetriebLesen: uneingeschränkte
// Spiel-Sicht hat, wer vereinsweit spielbetrieb: read trägt (Seed:
// sportliche_leitung, vorstand) — auch über eine neu angelegte Funktion.
// training: read allein öffnet keine Spiele; der Seed-Trainer ist
// mannschaftsgebunden und deshalb nicht uneingeschränkt.
func TestGameIDsVisibleToUser_BypassUeberSpielbetriebLesen(t *testing.T) {
	db := testutil.NewDB(t)
	season := testutil.CreateSeason(t, db, "2025/26")
	newFn := func(key, block string) {
		res, err := db.Exec(`INSERT INTO club_functions (key, label, scope) VALUES (?, ?, 'verein')`, key, key)
		if err != nil {
			t.Fatal(err)
		}
		fid, _ := res.LastInsertId()
		db.Exec(`INSERT INTO club_function_permissions (function_id, block, level) VALUES (?, ?, 'read')`, fid, block)
	}
	newFn("beirat_spiele", "spielbetrieb")
	newFn("beirat_training", "training")
	user := func(fn string) int {
		uid := testutil.CreateUser(t, db, "standard")
		testutil.AddClubFunction(t, db, testutil.CreateMember(t, db, uid), fn)
		return uid
	}
	for fn, want := range map[string]bool{
		"beirat_spiele": true, "vorstand": true, "sportliche_leitung": true,
		"trainer": true, "beirat_training": false, "kassierer": false,
	} {
		_, unrestricted, err := auth.GameIDsVisibleToUser(context.Background(), db, user(fn), season)
		if err != nil {
			t.Fatal(err)
		}
		if unrestricted != want {
			t.Errorf("%s: uneingeschränkt = %v, erwartet %v", fn, unrestricted, want)
		}
	}
}

// TestUserCanSeeGame_NachRechteBlock: Spiele sieht, wer spielbetrieb: read hat;
// wer nur training: read hat, sieht sie nicht (Fehlerfall: 404 im Handler).
func TestUserCanSeeGame_NachRechteBlock(t *testing.T) {
	db := testutil.NewDB(t)
	season := testutil.CreateSeason(t, db, "2025/26")
	team := testutil.CreateTeam(t, db, "Test-Team")
	game := testutil.CreateGame(t, db, season, team, "2026-05-01")
	for fn, block := range map[string]string{"beirat_spiele": "spielbetrieb", "beirat_training": "training"} {
		res, err := db.Exec(`INSERT INTO club_functions (key, label, scope) VALUES (?, ?, 'verein')`, fn, fn)
		if err != nil {
			t.Fatal(err)
		}
		fid, _ := res.LastInsertId()
		db.Exec(`INSERT INTO club_function_permissions (function_id, block, level) VALUES (?, ?, 'read')`, fid, block)
		uid := testutil.CreateUser(t, db, "standard")
		testutil.AddClubFunction(t, db, testutil.CreateMember(t, db, uid), fn)
		ok, err := auth.UserCanSeeGame(context.Background(), db, uid, game)
		if err != nil {
			t.Fatal(err)
		}
		if want := block == "spielbetrieb"; ok != want {
			t.Errorf("%s: sieht Spiel = %v, erwartet %v", fn, ok, want)
		}
	}
}
