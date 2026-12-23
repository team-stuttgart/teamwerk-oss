package carpooling_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/team-stuttgart/teamwerk-oss/internal/carpooling"
	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

func gotEvent(ch chan string, want string) bool {
	for {
		select {
		case ev := <-ch:
			if ev == want {
				return true
			}
		case <-time.After(300 * time.Millisecond):
			return false
		}
	}
}

// TestUpsert_MitfahrEventNurAnZuschauerDesSpiels: eine Mitfahr-Eintragung geht
// an Stamm- und erweiterten Kader des Spiel-Teams, nicht an Spieler anderer
// Teams. Vorher ging sie an alle Clients, und jede offene Startseite lud neu.
func TestUpsert_MitfahrEventNurAnZuschauerDesSpiels(t *testing.T) {
	db := testutil.NewDB(t)
	season := testutil.CreateSeason(t, db, "2026/27")
	db.Exec(`UPDATE seasons SET is_active = 1 WHERE id = ?`, season) //nolint:errcheck
	teamA := testutil.CreateTeam(t, db, "Herren 1")
	teamB := testutil.CreateTeam(t, db, "Herren 2")
	kaderA := testutil.CreateKader(t, db, teamA, season)
	kaderB := testutil.CreateKader(t, db, teamB, season)
	gameID := testutil.CreateGame(t, db, season, teamA, "2099-10-01")

	user := func(kader int, extended bool) int {
		uid := testutil.CreateUser(t, db, "standard")
		mid := testutil.CreateMember(t, db, uid)
		if extended {
			testutil.AddExtendedKaderMember(t, db, kader, mid)
		} else {
			testutil.AddKaderMember(t, db, kader, mid)
		}
		return uid
	}
	actor, teammate, extended, foreign := user(kaderA, false), user(kaderA, false), user(kaderA, true), user(kaderB, false)

	sharedHub := hub.NewHub()
	srv := testFullServer(t, carpooling.NewHandler(db, testutil.TestConfig(), sharedHub))
	teammateCh := sharedHub.SubscribeUser(teammate)
	extendedCh := sharedHub.SubscribeUser(extended)
	foreignCh := sharedHub.SubscribeUser(foreign)

	res := testutil.Post(t, srv, "/api/mitfahrgelegenheiten", testutil.Token(t, actor, "standard", nil),
		map[string]any{"gameId": gameID, "typ": "biete", "plaetze": 3})
	res.Body.Close()
	if res.StatusCode != http.StatusOK && res.StatusCode != http.StatusCreated && res.StatusCode != http.StatusNoContent {
		t.Fatalf("Upsert: status %d", res.StatusCode)
	}

	if !gotEvent(teammateCh, "mitfahrgelegenheiten") {
		t.Error("Mitspieler bekam kein Event")
	}
	if !gotEvent(extendedCh, "mitfahrgelegenheiten") {
		t.Error("erweiterter Kader bekam kein Event")
	}
	if gotEvent(foreignCh, "mitfahrgelegenheiten") {
		t.Error("Spieler eines anderen Teams bekam das Event")
	}
}

// TestUpsert_SpielOhneTeamBroadcastetGlobal: ohne auflösbares Team ist die
// Zielgruppe unbekannt — dann lieber alle als niemand.
func TestUpsert_SpielOhneTeamBroadcastetGlobal(t *testing.T) {
	db := testutil.NewDB(t)
	season := testutil.CreateSeason(t, db, "2026/27")
	res, err := db.Exec(`INSERT INTO games (season_id, opponent, date, time, event_type, is_home) VALUES (?, 'Vereinsfest', '2099-10-01', '18:00', 'heim', 1)`, season)
	if err != nil {
		t.Fatal(err)
	}
	gameID, _ := res.LastInsertId()
	admin := testutil.CreateUser(t, db, "admin")

	sharedHub := hub.NewHub()
	srv := testFullServer(t, carpooling.NewHandler(db, testutil.TestConfig(), sharedHub))
	global := sharedHub.Subscribe()

	resp := testutil.Post(t, srv, "/api/mitfahrgelegenheiten", testutil.Token(t, admin, "admin", nil),
		map[string]any{"gameId": gameID, "typ": "biete", "plaetze": 2})
	resp.Body.Close()
	if resp.StatusCode >= 300 {
		t.Fatalf("Upsert: status %d", resp.StatusCode)
	}
	if !gotEvent(global, "mitfahrgelegenheiten") {
		t.Error("ohne Team kein globaler Broadcast")
	}
}
