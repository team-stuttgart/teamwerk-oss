package games_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// TestListMyGames_VereinsweiterSpielbetriebSiehtAlle: wer spielbetrieb
// vereinsweit liest, sieht unter /api/games/my alle Spiele — seit
// vereinsfunktionen-rechte auch der Vorstand (seed-mapping.md Δ12), nicht nur
// die sportliche Leitung. Ein Spieler ohne Mannschaft sieht nichts.
func TestListMyGames_VereinsweiterSpielbetriebSiehtAlle(t *testing.T) {
	db := testutil.NewDB(t)
	seasonID := testutil.CreateSeason(t, db, "2025/26")
	teamID := testutil.CreateTeam(t, db, "Herren")
	testutil.CreateKader(t, db, teamID, seasonID)
	testutil.CreateGame(t, db, seasonID, teamID, "2026-01-15")
	srv := testServer(t, db)

	count := func(fns ...string) int {
		t.Helper()
		uid := testutil.CreateUser(t, db, "standard")
		res := testutil.Get(t, srv, "/api/games/my", testutil.Token(t, uid, "standard", fns))
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			t.Fatalf("%v: expected 200, got %d", fns, res.StatusCode)
		}
		var list []map[string]any
		json.NewDecoder(res.Body).Decode(&list)
		return len(list)
	}
	if n := count("vorstand"); n != 1 {
		t.Errorf("vorstand: %d Spiele, erwartet 1 (Δ12)", n)
	}
	if n := count("sportliche_leitung"); n != 1 {
		t.Errorf("sportliche_leitung: %d Spiele, erwartet 1", n)
	}
	if n := count("spieler"); n != 0 {
		t.Errorf("spieler ohne Mannschaft: %d Spiele, erwartet 0", n)
	}
}
