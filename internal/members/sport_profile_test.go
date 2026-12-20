package members_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil/prodserver"
)

// Sportprofil (Change spielerentwicklung-integriert): PUT/GET
// /api/members/{id}/sport-profile. Trainer von Kader A, Spieler P1 in A
// (P2 im erweiterten Kader A), P3 in Kader B.
type sportEnv struct {
	t          *testing.T
	do         func(method, path, tok string, body any) (int, map[string]any)
	trainerA   string
	vorstand   string
	player     string
	p1, p2, p3 int
}

func newSportEnv(t *testing.T) *sportEnv {
	t.Helper()
	db := testutil.NewDB(t)
	season := testutil.CreateSeason(t, db, "2026/27")
	kaderA := testutil.CreateKader(t, db, testutil.CreateTeam(t, db, "Team A"), season)
	kaderB := testutil.CreateKader(t, db, testutil.CreateTeam(t, db, "Team B"), season)

	tu := testutil.CreateUser(t, db, "standard")
	tm := testutil.CreateMember(t, db, tu)
	testutil.AddClubFunction(t, db, tm, "trainer")
	testutil.AddKaderTrainer(t, db, kaderA, tm)

	vu := testutil.CreateUser(t, db, "standard")

	pu := testutil.CreateUser(t, db, "standard")
	e := &sportEnv{t: t, trainerA: testutil.DBToken(t, db, tu),
		vorstand: testutil.Token(t, vu, "standard", []string{"vorstand"})}
	e.p1 = testutil.CreateMember(t, db, pu)
	testutil.AddClubFunction(t, db, e.p1, "spieler")
	testutil.AddKaderMember(t, db, kaderA, e.p1)
	e.player = testutil.DBToken(t, db, pu)
	e.p2 = testutil.CreateMember(t, db, 0)
	testutil.AddExtendedKaderMember(t, db, kaderA, e.p2)
	e.p3 = testutil.CreateMember(t, db, 0)
	testutil.AddKaderMember(t, db, kaderB, e.p3)

	srv := prodserver.New(t, db)
	e.do = func(method, path, tok string, body any) (int, map[string]any) {
		t.Helper()
		res := testutil.Do(t, srv, method, path, tok, body)
		defer res.Body.Close()
		out := map[string]any{}
		_ = json.NewDecoder(res.Body).Decode(&out)
		return res.StatusCode, out
	}
	return e
}

func (e *sportEnv) put(member int, tok string, body any, want int) map[string]any {
	e.t.Helper()
	code, out := e.do(http.MethodPut, fmt.Sprintf("/api/members/%d/sport-profile", member), tok, body)
	if code != want {
		e.t.Fatalf("PUT sport-profile %d: %d, erwartet %d (%v)", member, code, want, out)
	}
	return out
}

func positionsOf(out map[string]any) []string {
	list := []string{}
	for _, p := range out["positions"].([]any) {
		list = append(list, p.(string))
	}
	return list
}

func TestSportProfile_TrainerDesKaders(t *testing.T) {
	e := newSportEnv(t)
	body := map[string]any{"positions": []string{"Rückraum Mitte", "Kreisläufer", "Universal"}, "throwing_hand": "links"}
	e.put(e.p1, e.trainerA, body, http.StatusOK)
	// Erweiterter Kader zählt ebenfalls.
	e.put(e.p2, e.trainerA, map[string]any{"positions": []string{"Torwart"}}, http.StatusOK)

	code, out := e.do(http.MethodGet, fmt.Sprintf("/api/members/%d/sport-profile", e.p1), e.trainerA, nil)
	if code != http.StatusOK {
		t.Fatalf("GET: %d", code)
	}
	got := positionsOf(out)
	if len(got) != 3 || got[0] != "Rückraum Mitte" || got[1] != "Kreisläufer" || got[2] != "Universal" {
		t.Errorf("Reihenfolge: %v", got)
	}
	if out["throwing_hand"] != "links" || out["can_edit"] != true {
		t.Errorf("Antwort: %v", out)
	}
	// Mitgliederliste und Kader lesen dieselbe Quelle.
	_, m := e.do(http.MethodGet, fmt.Sprintf("/api/members/%d", e.p1), e.vorstand, nil)
	if p := positionsOf(m); len(p) != 3 || p[0] != "Rückraum Mitte" || m["throwing_hand"] != "links" {
		t.Errorf("GET /api/members/{id}: %v", m)
	}
}

func TestSportProfile_FremderKader(t *testing.T) {
	e := newSportEnv(t)
	e.put(e.p3, e.trainerA, map[string]any{"positions": []string{"Torwart"}}, http.StatusNotFound)
	if code, _ := e.do(http.MethodGet, fmt.Sprintf("/api/members/%d/sport-profile", e.p3), e.trainerA, nil); code != http.StatusNotFound {
		t.Errorf("GET fremder Kader: %d, erwartet 404", code)
	}
	e.put(99999, e.trainerA, map[string]any{"positions": []string{}}, http.StatusNotFound)
}

func TestSportProfile_SpielerSelbst(t *testing.T) {
	e := newSportEnv(t)
	e.put(e.p1, e.player, map[string]any{"positions": []string{"Torwart"}}, http.StatusForbidden)
	code, out := e.do(http.MethodGet, fmt.Sprintf("/api/members/%d/sport-profile", e.p1), e.player, nil)
	if code != http.StatusOK || out["can_edit"] != false {
		t.Errorf("Spieler liest eigenes Profil: %d %v", code, out)
	}
}

func TestSportProfile_UnbekanntOderDoppelt(t *testing.T) {
	e := newSportEnv(t)
	for _, body := range []map[string]any{
		{"positions": []string{"Mittelfeld"}},
		{"positions": []string{"Kreisläufer", "Kreisläufer"}},
		// Alte Bezeichnungen sind kein Katalogwert mehr.
		{"positions": []string{"Kreis"}},
		{"positions": []string{}, "throwing_hand": "beide"},
	} {
		e.put(e.p1, e.trainerA, body, http.StatusBadRequest)
	}
}

func TestSportProfile_VorstandOhneKader(t *testing.T) {
	e := newSportEnv(t)
	out := e.put(e.p3, e.vorstand, map[string]any{
		"positions":     []string{"Torwart", "Linksaußen", "Rechtsaußen", "Rückraum links", "Rückraum Mitte", "Rückraum rechts", "Kreisläufer", "Universal"},
		"throwing_hand": "beidseitig",
	}, http.StatusOK)
	// Keine Höchstzahl.
	if len(positionsOf(out)) != 8 {
		t.Errorf("acht Positionen erwartet: %v", out)
	}
}

func TestPositionsKatalog(t *testing.T) {
	e := newSportEnv(t)
	code, out := e.do(http.MethodGet, "/api/members/positions", e.player, nil)
	if code != http.StatusOK {
		t.Fatalf("GET /api/members/positions: %d", code)
	}
	list := out["positions"].([]any)
	if len(list) != 8 || list[0].(map[string]any)["name"] != "Torwart" || list[7].(map[string]any)["short"] != "UN" {
		t.Errorf("Katalog: %v", list)
	}
	if code, _ := e.do(http.MethodGet, "/api/members/positions", "", nil); code != http.StatusUnauthorized {
		t.Errorf("ohne Login: %d, erwartet 401", code)
	}
}
