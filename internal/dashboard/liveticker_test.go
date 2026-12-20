package dashboard_test

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/team-stuttgart/teamwerk-oss/internal/dashboard"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
	"github.com/team-stuttgart/teamwerk-oss/internal/timez"
)

type liveFixture struct {
	db       *sql.DB
	today    string
	token    string
	ownGame  int
	fremd    int
	playerID int
}

// newLiveFixture legt ein Spiel des eigenen und eines fremden Teams für heute an
// (Anwurf 18:00), beide mit Ticker-Token. Die SQL-Vorfilter der Abfrage rechnet
// mit dem echten Datum, deshalb ist "heute" hier das echte heute.
func newLiveFixture(t *testing.T) liveFixture {
	t.Helper()
	db := testutil.NewDB(t)
	seasonID := testutil.CreateSeason(t, db, "2025/26")
	db.Exec(`UPDATE seasons SET is_active=1 WHERE id=?`, seasonID)
	teamA := testutil.CreateTeam(t, db, "Team A")
	teamB := testutil.CreateTeam(t, db, "Team B")
	kaderA := testutil.CreateKader(t, db, teamA, seasonID)
	uid := testutil.CreateUser(t, db, "standard")
	mid := testutil.CreateMember(t, db, uid)
	db.Exec(`INSERT INTO kader_members (kader_id, member_id) VALUES (?, ?)`, kaderA, mid)

	today := time.Now().In(timez.Berlin()).Format("2006-01-02")
	own := testutil.CreateGame(t, db, seasonID, teamA, today)
	fremd := testutil.CreateGame(t, db, seasonID, teamB, today)

	res, err := db.Exec(`INSERT INTO bwhv_staffeln (season_id, code, org_id) VALUES (?, 'X', 216)`, seasonID)
	if err != nil {
		t.Fatal(err)
	}
	sid, _ := res.LastInsertId()
	for i, gid := range []int{own, fremd} {
		if _, err := db.Exec(`INSERT INTO bwhv_games (staffel_id, game_no, game_id, date, ticker_token)
			VALUES (?, ?, ?, ?, 'tok')`, sid, i+1, gid, today); err != nil {
			t.Fatal(err)
		}
	}
	return liveFixture{db: db, today: today, token: "tok", ownGame: own, fremd: fremd, playerID: uid}
}

func (f liveFixture) liveGames(t *testing.T, homepage, clock string) []map[string]any {
	t.Helper()
	h := dashboard.NewHandler(f.db)
	h.SetLiveTicker(homepage)
	h.SetNow(func() time.Time { return timez.ParseDT(f.today, clock, timez.Berlin()) })
	srv := testServer(t, h)
	res := testutil.Get(t, srv, "/api/dashboard", testutil.Token(t, f.playerID, "standard", nil))
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("erwartet 200, bekam %d", res.StatusCode)
	}
	var body struct {
		LiveGames []map[string]any `json:"liveGames"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.LiveGames == nil {
		t.Fatal("liveGames fehlt (null statt [])")
	}
	return body.LiveGames
}

func TestDashboard_LiveTicker_LaufendesEigenesSpiel(t *testing.T) {
	f := newLiveFixture(t)
	got := f.liveGames(t, "https://example.org/", "18:30")
	if len(got) != 1 {
		t.Fatalf("liveGames = %v, erwartet genau das eigene Spiel", got)
	}
	g := got[0]
	if int(g["id"].(float64)) != f.ownGame {
		t.Errorf("id = %v, erwartet %d", g["id"], f.ownGame)
	}
	if g["url"] != "https://example.org/liveticker?token=tok" {
		t.Errorf("url = %v", g["url"])
	}
	// Heimspiel: eigene Mannschaft zuerst (Kurzform wie in "Meine Termine").
	team, _ := g["teamName"].(string)
	if title, _ := g["title"].(string); team == "" || title != team+" – Test Opponent" {
		t.Errorf("title = %q, teamName = %q", g["title"], team)
	}
	if g["isHome"] != true || g["time"] != "18:00" {
		t.Errorf("isHome/time = %v / %v", g["isHome"], g["time"])
	}
}

func TestDashboard_LiveTicker_FremdesTeamNie(t *testing.T) {
	f := newLiveFixture(t)
	for _, g := range f.liveGames(t, "https://example.org", "18:30") {
		if int(g["id"].(float64)) == f.fremd {
			t.Errorf("Spiel eines fremden Teams im Live-Ticker: %v", g)
		}
	}
}

func TestDashboard_LiveTicker_LeerAusserhalbDesFensters(t *testing.T) {
	f := newLiveFixture(t)
	if got := f.liveGames(t, "https://example.org", "17:59"); len(got) != 0 {
		t.Errorf("vor Anwurf: %v", got)
	}
	if got := f.liveGames(t, "https://example.org", "00:00"); len(got) != 0 {
		t.Errorf("lange vor Anwurf: %v", got)
	}
}

func TestDashboard_LiveTicker_LeerOhneHomepageOderToken(t *testing.T) {
	f := newLiveFixture(t)
	if got := f.liveGames(t, "", "18:30"); len(got) != 0 {
		t.Errorf("ohne Homepage: %v", got)
	}
	f.db.Exec(`UPDATE bwhv_games SET ticker_token = ''`)
	if got := f.liveGames(t, "https://example.org", "18:30"); len(got) != 0 {
		t.Errorf("ohne Token: %v", got)
	}
}

func TestDashboard_LiveTicker_TrainingsspielNie(t *testing.T) {
	f := newLiveFixture(t)
	f.db.Exec(`UPDATE games SET is_training = 1 WHERE id = ?`, f.ownGame)
	if got := f.liveGames(t, "https://example.org", "18:30"); len(got) != 0 {
		t.Errorf("Trainingsspiel im Live-Ticker: %v", got)
	}
}

// Mit der Ergebnis-Meldung ist das Spiel zu Ende: der Link verschwindet sofort,
// nicht erst sechs Stunden nach Anwurf.
func TestDashboard_LiveTicker_EndetMitErgebnisMeldung(t *testing.T) {
	f := newLiveFixture(t)
	if got := f.liveGames(t, "https://example.org", "19:15"); len(got) != 1 {
		t.Fatalf("vor der Meldung: %v, erwartet das eigene Spiel", got)
	}
	if _, err := f.db.Exec(`INSERT INTO result_announcements (kind, bwhv_game_id, game_id)
		SELECT 'result', id, game_id FROM bwhv_games WHERE game_id = ?`, f.ownGame); err != nil {
		t.Fatal(err)
	}
	if got := f.liveGames(t, "https://example.org", "19:16"); len(got) != 0 {
		t.Errorf("nach der Ergebnis-Meldung: %v, erwartet leer", got)
	}
}

// Die Karte steht immer da, sobald die Homepage konfiguriert ist; ohne Homepage
// gibt es keinen Ticker und keine Karte.
func TestDashboard_LiveTicker_KarteNurMitHomepage(t *testing.T) {
	f := newLiveFixture(t)
	for _, c := range []struct {
		homepage string
		want     bool
	}{{"https://example.org", true}, {"  ", false}} {
		h := dashboard.NewHandler(f.db)
		h.SetLiveTicker(c.homepage)
		srv := testServer(t, h)
		res := testutil.Get(t, srv, "/api/dashboard", testutil.Token(t, f.playerID, "standard", nil))
		var body struct {
			LiveTicker *bool `json:"liveTicker"`
		}
		if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if body.LiveTicker == nil || *body.LiveTicker != c.want {
			t.Errorf("Homepage %q: liveTicker = %v, erwartet %v", c.homepage, body.LiveTicker, c.want)
		}
	}
}
