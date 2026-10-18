package games_test

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/UlrichFrank/teamwerk-oss/internal/testutil"
)

type windowResp struct {
	Items []struct {
		ID   int    `json:"id"`
		Date string `json:"date"`
	} `json:"items"`
	Total int `json:"total"`
}

func decodeWindow(t *testing.T, res *http.Response) windowResp {
	t.Helper()
	defer res.Body.Close()
	var out windowResp
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return out
}

func ids(w windowResp) map[int]bool {
	m := map[int]bool{}
	for _, it := range w.Items {
		m[it.ID] = true
	}
	return m
}

// Kalender-Wochensicht: from/to liefert genau die Spiele, deren Zeitraum das
// Fenster berührt — auch ein mehrtägiges Event, das vor dem Fenster beginnt.
func TestListGames_Wochenfenster(t *testing.T) {
	db := testutil.NewDB(t)
	seasonID := testutil.CreateSeason(t, db, "2026/27")
	teamID := testutil.CreateTeam(t, db, "Team A")
	davor := testutil.CreateGame(t, db, seasonID, teamID, "2026-10-18")
	montag := testutil.CreateGame(t, db, seasonID, teamID, "2026-10-19")
	sonntag := testutil.CreateGame(t, db, seasonID, teamID, "2026-10-25")
	danach := testutil.CreateGame(t, db, seasonID, teamID, "2026-10-26")
	turnier := testutil.CreateGame(t, db, seasonID, teamID, "2026-10-17")
	if _, err := db.Exec(`UPDATE games SET end_date='2026-10-20', event_type='generisch' WHERE id=?`, turnier); err != nil {
		t.Fatal(err)
	}

	admin := testutil.CreateUser(t, db, "admin")
	srv := testServer(t, db)
	res := testutil.Get(t, srv, "/api/games?from=2026-10-19&to=2026-10-25", testutil.Token(t, admin, "admin", nil))
	if res.StatusCode != http.StatusOK {
		t.Fatalf("erwartet 200, got %d", res.StatusCode)
	}
	got := ids(decodeWindow(t, res))
	for _, id := range []int{montag, sonntag, turnier} {
		if !got[id] {
			t.Errorf("Spiel %d fehlt im Fenster", id)
		}
	}
	for _, id := range []int{davor, danach} {
		if got[id] {
			t.Errorf("Spiel %d liegt außerhalb des Fensters, wurde aber geliefert", id)
		}
	}
}

// Das Fenster unterliegt nicht der 200er-Kappung von httpx.Paging: sonst
// fehlten im Kalender die späten Spiele einer vollen Woche.
func TestListGames_Wochenfenster_OhneKappung(t *testing.T) {
	db := testutil.NewDB(t)
	seasonID := testutil.CreateSeason(t, db, "2026/27")
	teamID := testutil.CreateTeam(t, db, "Team A")
	for i := 0; i < 210; i++ {
		testutil.CreateGame(t, db, seasonID, teamID, "2026-10-24")
	}
	admin := testutil.CreateUser(t, db, "admin")
	srv := testServer(t, db)
	res := testutil.Get(t, srv, "/api/games?from=2026-10-19&to=2026-10-25", testutil.Token(t, admin, "admin", nil))
	if res.StatusCode != http.StatusOK {
		t.Fatalf("erwartet 200, got %d", res.StatusCode)
	}
	if n := len(decodeWindow(t, res).Items); n != 210 {
		t.Errorf("erwartet 210 Spiele, got %d", n)
	}
}

// Ungültige oder halbe Fenster werden abgewiesen statt still ignoriert.
func TestListGames_UngueltigesDatum(t *testing.T) {
	db := testutil.NewDB(t)
	testutil.CreateSeason(t, db, "2026/27")
	admin := testutil.CreateUser(t, db, "admin")
	srv := testServer(t, db)
	token := testutil.Token(t, admin, "admin", nil)
	for _, q := range []string{
		"from=foobar&to=2026-10-25",
		"from=2026-10-19",
		"to=2026-10-25",
		"from=2026-10-25&to=2026-10-19",
	} {
		res := testutil.Get(t, srv, "/api/games?"+q, token)
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode != http.StatusBadRequest {
			t.Errorf("%s: erwartet 400, got %d", q, res.StatusCode)
		}
		if !strings.Contains(string(body), `"invalid_date"`) {
			t.Errorf("%s: erwartet invalid_date, got %s", q, body)
		}
	}
}

// Das Fenster ändert die Sichtbarkeit nicht: ein Spieler sieht auch im
// Fenster nur die Spiele seiner Mannschaft.
func TestListGames_Wochenfenster_Sichtbarkeit(t *testing.T) {
	db := testutil.NewDB(t)
	seasonID := testutil.CreateSeason(t, db, "2026/27")
	db.Exec(`UPDATE seasons SET is_active=1 WHERE id=?`, seasonID)
	teamA := testutil.CreateTeam(t, db, "Team A")
	teamB := testutil.CreateTeam(t, db, "Team B")
	kaderA := testutil.CreateKader(t, db, teamA, seasonID)
	eigenes := testutil.CreateGame(t, db, seasonID, teamA, "2026-10-21")
	fremdes := testutil.CreateGame(t, db, seasonID, teamB, "2026-10-21")

	uid := testutil.CreateUser(t, db, "standard")
	mid := testutil.CreateMember(t, db, uid)
	db.Exec(`INSERT INTO kader_members (kader_id, member_id) VALUES (?, ?)`, kaderA, mid)

	srv := testServer(t, db)
	res := testutil.Get(t, srv, "/api/games?from=2026-10-19&to=2026-10-25", testutil.Token(t, uid, "standard", nil))
	if res.StatusCode != http.StatusOK {
		t.Fatalf("erwartet 200, got %d", res.StatusCode)
	}
	got := ids(decodeWindow(t, res))
	if !got[eigenes] || got[fremdes] || len(got) != 1 {
		t.Errorf("erwartet nur Spiel %d, got %v", eigenes, got)
	}
}

// Ein Fenster über mehr als 62 Tage wird abgewiesen: ohne Grenze lieferte ein
// Fenster über Jahrzehnte tausende Spiele mit je drei Zählabfragen.
func TestListGames_FensterZuGross(t *testing.T) {
	db := testutil.NewDB(t)
	testutil.CreateSeason(t, db, "2026/27")
	admin := testutil.CreateUser(t, db, "admin")
	srv := testServer(t, db)
	token := testutil.Token(t, admin, "admin", nil)

	ok := testutil.Get(t, srv, "/api/games?from=2026-10-01&to=2026-12-02", token) // 62 Tage
	ok.Body.Close()
	if ok.StatusCode != http.StatusOK {
		t.Errorf("62 Tage: erwartet 200, got %d", ok.StatusCode)
	}
	for _, q := range []string{"from=2026-10-01&to=2026-12-03", "from=2000-01-01&to=2100-12-31"} {
		res := testutil.Get(t, srv, "/api/games?"+q, token)
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode != http.StatusBadRequest || !strings.Contains(string(body), `"date_range_too_large"`) {
			t.Errorf("%s: erwartet 400 date_range_too_large, got %d %s", q, res.StatusCode, body)
		}
	}
}

// Im Fenster ist total die Zahl der gelieferten Spiele (keine zweite Zählabfrage).
func TestListGames_Wochenfenster_Total(t *testing.T) {
	db := testutil.NewDB(t)
	seasonID := testutil.CreateSeason(t, db, "2026/27")
	teamID := testutil.CreateTeam(t, db, "Team A")
	testutil.CreateGame(t, db, seasonID, teamID, "2026-10-20")
	testutil.CreateGame(t, db, seasonID, teamID, "2026-10-22")
	testutil.CreateGame(t, db, seasonID, teamID, "2026-11-20")
	admin := testutil.CreateUser(t, db, "admin")
	srv := testServer(t, db)
	res := testutil.Get(t, srv, "/api/games?from=2026-10-19&to=2026-10-25", testutil.Token(t, admin, "admin", nil))
	w := decodeWindow(t, res)
	if len(w.Items) != 2 || w.Total != 2 {
		t.Errorf("erwartet 2 Spiele und total=2, got %d/%d", len(w.Items), w.Total)
	}
}
