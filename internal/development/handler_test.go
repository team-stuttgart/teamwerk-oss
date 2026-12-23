package development_test

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil/prodserver"
)

// env: zwei Mannschaftskader der aktiven Saison, je ein Trainer (Seed:
// spielerentwicklung write im Kader), eine sportliche Leitung (vereinsweit
// write), ein Beobachter (Mannschaftsfunktion mit read in A), ein Spieler ohne
// Recht. Spieler P1 im Stammkader A, P2 im erweiterten Kader A, P3 in B.
type env struct {
	t                *testing.T
	db               *sql.DB
	srv              *httptest.Server
	season           int
	kaderA, kaderB   int
	trainerA, tokA   string
	trainerAUser     int
	trainerA2User    int
	trainerA2        string
	tokB, sl, reader string
	player           string
	p1, p2, p3       int
}

func newEnv(t *testing.T) *env {
	t.Helper()
	db := testutil.NewDB(t)
	e := &env{t: t, db: db}
	e.season = testutil.CreateSeason(t, db, "2026/27")
	e.kaderA = testutil.CreateKader(t, db, testutil.CreateTeam(t, db, "Team A"), e.season)
	e.kaderB = testutil.CreateKader(t, db, testutil.CreateTeam(t, db, "Team B"), e.season)

	trainer := func(kader int) (int, string) {
		uid := testutil.CreateUser(t, db, "standard")
		mid := testutil.CreateMember(t, db, uid)
		testutil.AddClubFunction(t, db, mid, "trainer")
		testutil.AddKaderTrainer(t, db, kader, mid)
		return uid, testutil.DBToken(t, db, uid)
	}
	e.trainerAUser, e.tokA = trainer(e.kaderA)
	e.trainerA = e.tokA
	e.trainerA2User, e.trainerA2 = trainer(e.kaderA)
	_, e.tokB = trainer(e.kaderB)

	slUser := testutil.CreateUser(t, db, "standard")
	e.sl = testutil.Token(t, slUser, "standard", []string{"sportliche_leitung"})

	testutil.CreateTeamFunction(t, db, "beobachter", map[string]string{"spielerentwicklung": "read"})
	ru := testutil.CreateUser(t, db, "standard")
	rm := testutil.CreateMember(t, db, ru)
	testutil.AddClubFunction(t, db, rm, "beobachter")
	testutil.AddKaderStaff(t, db, e.kaderA, rm, "beobachter")
	e.reader = testutil.DBToken(t, db, ru)

	pu := testutil.CreateUser(t, db, "standard")
	e.player = testutil.Token(t, pu, "standard", []string{"spieler"})

	e.p1 = testutil.CreateMember(t, db, 0)
	testutil.AddKaderMember(t, db, e.kaderA, e.p1)
	e.p2 = testutil.CreateMember(t, db, 0)
	testutil.AddExtendedKaderMember(t, db, e.kaderA, e.p2)
	e.p3 = testutil.CreateMember(t, db, 0)
	testutil.AddKaderMember(t, db, e.kaderB, e.p3)

	e.srv = prodserver.New(t, db)
	return e
}

func (e *env) do(method, path, tok string, body any) (int, map[string]any) {
	e.t.Helper()
	res := testutil.Do(e.t, e.srv, method, path, tok, body)
	defer res.Body.Close()
	out := map[string]any{}
	_ = json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}

func (e *env) want(method, path, tok string, body any, want int) map[string]any {
	e.t.Helper()
	code, out := e.do(method, path, tok, body)
	if code != want {
		e.t.Fatalf("%s %s: %d, erwartet %d (%v)", method, path, code, want, out)
	}
	return out
}

func (e *env) round(kader int, tok string) int {
	e.t.Helper()
	out := e.want(http.MethodPost, fmt.Sprintf("/api/kader/%d/development-rounds", kader), tok,
		map[string]any{"title": "Herbst", "held_on": "2026-10-01"}, http.StatusCreated)
	return int(out["id"].(float64))
}

func (e *env) competencyIDs() []int {
	e.t.Helper()
	out := e.want(http.MethodGet, "/api/competencies", e.sl, nil, http.StatusOK)
	ids := []int{}
	for _, it := range out["items"].([]any) {
		ids = append(ids, int(it.(map[string]any)["id"].(float64)))
	}
	return ids
}

func assessPath(round, member int) string {
	return fmt.Sprintf("/api/development-rounds/%d/players/%d/assessment", round, member)
}

// --- Kompetenzen ---

func TestCompetencies_List_Ok(t *testing.T) {
	e := newEnv(t)
	out := e.want(http.MethodGet, "/api/competencies", e.tokA, nil, http.StatusOK)
	items := out["items"].([]any)
	if len(items) != 7 || items[0].(map[string]any)["label"] != "Passqualität" {
		t.Errorf("Seed-Liste: %v", items)
	}
}

func TestCompetencies_List_OhneRecht_403(t *testing.T) {
	e := newEnv(t)
	e.want(http.MethodGet, "/api/competencies", e.player, nil, http.StatusForbidden)
}

func TestCompetencies_Create_Ok(t *testing.T) {
	e := newEnv(t)
	e.want(http.MethodPost, "/api/competencies", e.sl, map[string]any{"label": "Antizipation", "description": "Spiel lesen"}, http.StatusCreated)
	items := e.want(http.MethodGet, "/api/competencies", e.sl, nil, http.StatusOK)["items"].([]any)
	last := items[len(items)-1].(map[string]any)
	if len(items) != 8 || last["label"] != "Antizipation" || last["description"] != "Spiel lesen" {
		t.Errorf("neue Kompetenz nicht am Ende: %v", last)
	}
}

func TestCompetencies_Create_Fehler(t *testing.T) {
	e := newEnv(t)
	e.want(http.MethodPost, "/api/competencies", e.sl, map[string]any{"label": "  "}, http.StatusBadRequest)
	e.want(http.MethodPost, "/api/competencies", e.sl, map[string]any{"label": "WURFTECHNIK"}, http.StatusConflict)
	// Trainer trägt den Block nur im Kader → pflegt keine Kompetenzen.
	e.want(http.MethodPost, "/api/competencies", e.tokA, map[string]any{"label": "Neu"}, http.StatusForbidden)
}

func TestCompetencies_Update_Archiv(t *testing.T) {
	e := newEnv(t)
	ids := e.competencyIDs()
	e.want(http.MethodPut, fmt.Sprintf("/api/competencies/%d", ids[0]), e.sl, map[string]any{"archived": true}, http.StatusNoContent)
	if n := len(e.competencyIDs()); n != 6 {
		t.Errorf("nach Archivieren %d aktiv, erwartet 6", n)
	}
	all := e.want(http.MethodGet, "/api/competencies?archived=1", e.sl, nil, http.StatusOK)["items"].([]any)
	if len(all) != 7 {
		t.Errorf("mit Archiv: %d", len(all))
	}
	e.want(http.MethodPut, "/api/competencies/99999", e.sl, map[string]any{"label": "x"}, http.StatusNotFound)
	e.want(http.MethodPut, fmt.Sprintf("/api/competencies/%d", ids[1]), e.sl, map[string]any{"label": "Schnelligkeit"}, http.StatusConflict)
}

func TestCompetencies_Order(t *testing.T) {
	e := newEnv(t)
	ids := e.competencyIDs()
	rev := make([]int, len(ids))
	for i, id := range ids {
		rev[len(ids)-1-i] = id
	}
	e.want(http.MethodPut, "/api/competencies/order", e.sl, map[string]any{"ids": rev}, http.StatusNoContent)
	if got := e.competencyIDs(); got[0] != rev[0] || got[6] != rev[6] {
		t.Errorf("Reihenfolge: %v, erwartet %v", got, rev)
	}
	e.want(http.MethodPut, "/api/competencies/order", e.sl, map[string]any{"ids": rev[:6]}, http.StatusBadRequest)
	e.want(http.MethodPut, "/api/competencies/order", e.sl, map[string]any{"ids": append(rev[:6:6], 99999)}, http.StatusBadRequest)
}

func TestCompetencies_Delete(t *testing.T) {
	e := newEnv(t)
	created := e.want(http.MethodPost, "/api/competencies", e.sl, map[string]any{"label": "Probe"}, http.StatusCreated)
	unused := int(created["id"].(float64))
	e.want(http.MethodDelete, fmt.Sprintf("/api/competencies/%d", unused), e.sl, nil, http.StatusNoContent)
	ids := e.competencyIDs()
	e.round(e.kaderA, e.tokA)
	e.want(http.MethodDelete, fmt.Sprintf("/api/competencies/%d", ids[0]), e.sl, nil, http.StatusConflict)
	e.want(http.MethodDelete, "/api/competencies/99999", e.sl, nil, http.StatusNotFound)
}

// --- Kader und Runden ---

func TestDevKader_NurEigeneKader(t *testing.T) {
	e := newEnv(t)
	items := e.want(http.MethodGet, "/api/player-development/kader", e.tokA, nil, http.StatusOK)["items"].([]any)
	if len(items) != 1 || int(items[0].(map[string]any)["id"].(float64)) != e.kaderA {
		t.Fatalf("Trainer A sieht %v", items)
	}
	if k := items[0].(map[string]any); k["players"].(float64) != 2 || k["can_write"] != true || k["team_id"] == nil {
		t.Errorf("Kader A: %v", k)
	}
	items = e.want(http.MethodGet, "/api/player-development/kader", e.reader, nil, http.StatusOK)["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["can_write"] != false {
		t.Errorf("Beobachter: %v", items)
	}
	items = e.want(http.MethodGet, "/api/player-development/kader", e.sl, nil, http.StatusOK)["items"].([]any)
	if len(items) != 2 {
		t.Errorf("sportliche Leitung sieht %d Kader, erwartet 2", len(items))
	}
}

func TestRounds_Create_FriertKompetenzenEin(t *testing.T) {
	e := newEnv(t)
	ids := e.competencyIDs()
	r := e.round(e.kaderA, e.tokA)
	e.want(http.MethodPut, fmt.Sprintf("/api/competencies/%d", ids[0]), e.sl, map[string]any{"archived": true, "label": "Passspiel"}, http.StatusNoContent)
	e.want(http.MethodPost, "/api/competencies", e.sl, map[string]any{"label": "Antizipation"}, http.StatusCreated)

	out := e.want(http.MethodGet, fmt.Sprintf("/api/development-rounds/%d", r), e.tokA, nil, http.StatusOK)
	comps := out["competencies"].([]any)
	first := comps[0].(map[string]any)
	if len(comps) != 7 || first["label"] != "Passspiel" || first["archived"] != true {
		t.Errorf("eingefrorene Runde: %v", comps)
	}
	if players := out["players"].([]any); len(players) != 2 {
		t.Errorf("Spieler aus Stamm- und erweitertem Kader: %v", players)
	}
	r2 := e.round(e.kaderA, e.tokA)
	comps = e.want(http.MethodGet, fmt.Sprintf("/api/development-rounds/%d", r2), e.tokA, nil, http.StatusOK)["competencies"].([]any)
	if len(comps) != 7 || comps[6].(map[string]any)["label"] != "Antizipation" {
		t.Errorf("neue Runde: %v", comps)
	}
}

func TestRounds_Fehler(t *testing.T) {
	e := newEnv(t)
	path := fmt.Sprintf("/api/kader/%d/development-rounds", e.kaderA)
	e.want(http.MethodPost, path, e.tokA, map[string]any{"title": "", "held_on": "2026-10-01"}, http.StatusBadRequest)
	e.want(http.MethodPost, path, e.tokA, map[string]any{"title": "x", "held_on": "01.10.2026"}, http.StatusBadRequest)
	e.want(http.MethodPost, path, e.tokB, map[string]any{"title": "x", "held_on": "2026-10-01"}, http.StatusNotFound)
	e.want(http.MethodGet, path, e.tokB, nil, http.StatusNotFound)
	if players := e.want(http.MethodGet, path, e.reader, nil, http.StatusOK)["players"].([]any); len(players) != 2 {
		t.Errorf("Kaderspieler in der Rundenliste: %v", players)
	}
	e.want(http.MethodPost, path, e.reader, map[string]any{"title": "x", "held_on": "2026-10-01"}, http.StatusForbidden)

	pg := testutil.CreatePracticeGroup(t, e.db, e.season, "Torwarttraining")
	e.want(http.MethodPost, fmt.Sprintf("/api/kader/%d/development-rounds", pg), e.sl,
		map[string]any{"title": "x", "held_on": "2026-10-01"}, http.StatusConflict)

	if _, err := e.db.Exec(`UPDATE competencies SET archived_at = CURRENT_TIMESTAMP`); err != nil {
		t.Fatal(err)
	}
	_, out := e.do(http.MethodPost, path, e.tokA, map[string]any{"title": "x", "held_on": "2026-10-01"})
	if out["error"] != "no_competencies" {
		t.Errorf("ohne Kompetenz: %v", out)
	}
}

func TestRounds_Close_Reopen_Delete(t *testing.T) {
	e := newEnv(t)
	r := e.round(e.kaderA, e.tokA)
	rp := fmt.Sprintf("/api/development-rounds/%d", r)
	ids := e.competencyIDs()
	e.want(http.MethodPut, rp, e.reader, map[string]any{"status": "closed"}, http.StatusForbidden)
	e.want(http.MethodPut, rp, e.tokB, map[string]any{"status": "closed"}, http.StatusNotFound)
	e.want(http.MethodGet, rp, e.tokB, nil, http.StatusNotFound)
	e.want(http.MethodPut, rp, e.tokA, map[string]any{"status": "zu"}, http.StatusBadRequest)

	e.want(http.MethodPut, rp, e.tokA, map[string]any{"status": "closed"}, http.StatusNoContent)
	out := e.want(http.MethodGet, rp, e.reader, nil, http.StatusOK)
	if out["round"].(map[string]any)["status"] != "closed" || out["round"].(map[string]any)["closed_at"] == nil || out["can_rate"] != false {
		t.Errorf("abgeschlossen: %v", out["round"])
	}
	_, body := e.do(http.MethodPut, assessPath(r, e.p1), e.tokA, map[string]any{"scores": map[string]int{fmt.Sprint(ids[0]): 5}})
	if body["error"] != "round_closed" {
		t.Errorf("Bewertung in geschlossener Runde: %v", body)
	}
	e.want(http.MethodPut, rp, e.tokA, map[string]any{"status": "open", "title": "Herbst neu"}, http.StatusNoContent)
	e.want(http.MethodPut, assessPath(r, e.p1), e.tokA, map[string]any{"scores": map[string]int{fmt.Sprint(ids[0]): 5}}, http.StatusNoContent)

	e.want(http.MethodDelete, rp, e.reader, nil, http.StatusForbidden)
	e.want(http.MethodDelete, rp, e.tokA, nil, http.StatusNoContent)
	e.want(http.MethodGet, rp, e.tokA, nil, http.StatusNotFound)
	var n int
	e.db.QueryRow(`SELECT COUNT(*) FROM development_assessments`).Scan(&n)
	if n != 0 {
		t.Errorf("Bewertungen nach Löschen der Runde: %d", n)
	}
}

// --- Bewertung ---

func TestAssessment_EigeneSpalte(t *testing.T) {
	e := newEnv(t)
	ids := e.competencyIDs()
	r := e.round(e.kaderA, e.tokA)
	c0, c1 := fmt.Sprint(ids[0]), fmt.Sprint(ids[1])
	e.want(http.MethodPut, assessPath(r, e.p1), e.tokA,
		map[string]any{"scores": map[string]int{c0: 6, c1: 5}, "observation": "Guter Pass", "next_goal": "Wurf"}, http.StatusNoContent)
	e.want(http.MethodPut, assessPath(r, e.p1), e.trainerA2,
		map[string]any{"scores": map[string]int{c0: 8}}, http.StatusNoContent)
	// Zweite Abgabe ersetzt nur die eigene Spalte.
	e.want(http.MethodPut, assessPath(r, e.p1), e.trainerA2,
		map[string]any{"scores": map[string]int{c0: 8}, "observation": "Ruhig"}, http.StatusNoContent)

	out := e.want(http.MethodGet, fmt.Sprintf("/api/development-rounds/%d/players/%d", r, e.p1), e.reader, nil, http.StatusOK)
	raters := out["raters"].([]any)
	if len(raters) != 2 {
		t.Fatalf("Spalten: %v", raters)
	}
	avgs := out["averages"].(map[string]any)
	if avgs[c0] != 7.0 || avgs[c1] != 5.0 || out["overall"] != 6.0 {
		t.Errorf("Durchschnitte: %v gesamt %v", avgs, out["overall"])
	}
	for _, raw := range raters {
		c := raw.(map[string]any)
		if int(c["user_id"].(float64)) == e.trainerAUser {
			if c["scores"].(map[string]any)[c1] != 5.0 || c["observation"] != "Guter Pass" {
				t.Errorf("erste Spalte verändert: %v", c)
			}
		}
	}
	round := e.want(http.MethodGet, fmt.Sprintf("/api/development-rounds/%d", r), e.tokA, nil, http.StatusOK)
	for _, raw := range round["players"].([]any) {
		p := raw.(map[string]any)
		if int(p["member_id"].(float64)) == e.p1 && (p["assessments"].(float64) != 2 || p["own_assessed"] != true || p["average"] != 6.0) {
			t.Errorf("Rundenübersicht P1: %v", p)
		}
	}

	// Leere Abgabe zieht zurück.
	e.want(http.MethodPut, assessPath(r, e.p1), e.trainerA2, map[string]any{}, http.StatusNoContent)
	out = e.want(http.MethodGet, fmt.Sprintf("/api/development-rounds/%d/players/%d", r, e.p1), e.tokA, nil, http.StatusOK)
	if len(out["raters"].([]any)) != 1 {
		t.Errorf("zurückgezogene Spalte noch da: %v", out["raters"])
	}
	// Erweiterter Kader ist bewertbar.
	e.want(http.MethodPut, assessPath(r, e.p2), e.tokA, map[string]any{"scores": map[string]int{c0: 4}}, http.StatusNoContent)
}

func TestAssessment_Fehler(t *testing.T) {
	e := newEnv(t)
	ids := e.competencyIDs()
	r := e.round(e.kaderA, e.tokA)
	c0 := fmt.Sprint(ids[0])
	for _, v := range []int{0, 11} {
		e.want(http.MethodPut, assessPath(r, e.p1), e.tokA, map[string]any{"scores": map[string]int{c0: v}}, http.StatusBadRequest)
	}
	created := e.want(http.MethodPost, "/api/competencies", e.sl, map[string]any{"label": "Neu"}, http.StatusCreated)
	foreign := fmt.Sprint(int(created["id"].(float64)))
	e.want(http.MethodPut, assessPath(r, e.p1), e.tokA, map[string]any{"scores": map[string]int{foreign: 5}}, http.StatusBadRequest)
	e.want(http.MethodPut, assessPath(r, e.p3), e.tokA, map[string]any{"scores": map[string]int{c0: 5}}, http.StatusNotFound)
	e.want(http.MethodGet, fmt.Sprintf("/api/development-rounds/%d/players/%d", r, e.p3), e.tokA, nil, http.StatusNotFound)
	e.want(http.MethodPut, assessPath(r, e.p1), e.reader, map[string]any{"scores": map[string]int{c0: 5}}, http.StatusForbidden)
	e.want(http.MethodPut, assessPath(r, e.p1), e.tokB, map[string]any{"scores": map[string]int{c0: 5}}, http.StatusNotFound)
	var n int
	e.db.QueryRow(`SELECT COUNT(*) FROM development_assessments`).Scan(&n)
	if n != 0 {
		t.Errorf("Fehlerfälle haben %d Bewertungen gespeichert", n)
	}
}

// --- Spieler ---

func TestMemberDev_Verlauf(t *testing.T) {
	e := newEnv(t)
	ids := e.competencyIDs()
	c0, c1 := fmt.Sprint(ids[0]), fmt.Sprint(ids[1])

	// Vorsaison: Spieler in einem anderen Kader, Runde abgeschlossen.
	oldSeason := testutil.CreateSeason(t, e.db, "2025/26")
	oldKader := testutil.CreateKader(t, e.db, testutil.CreateTeam(t, e.db, "Team Alt"), oldSeason)
	testutil.AddKaderMember(t, e.db, oldKader, e.p1)
	if _, err := e.db.Exec(`UPDATE seasons SET is_active = (id = ?)`, e.season); err != nil {
		t.Fatal(err)
	}
	old := e.want(http.MethodPost, fmt.Sprintf("/api/kader/%d/development-rounds", oldKader), e.sl,
		map[string]any{"title": "Frühjahr", "held_on": "2026-03-01"}, http.StatusCreated)
	oldID := int(old["id"].(float64))
	e.want(http.MethodPut, assessPath(oldID, e.p1), e.sl, map[string]any{"scores": map[string]int{c0: 4, c1: 6}, "observation": "Anfang"}, http.StatusNoContent)
	e.want(http.MethodPut, fmt.Sprintf("/api/development-rounds/%d", oldID), e.sl, map[string]any{"status": "closed"}, http.StatusNoContent)

	r := e.round(e.kaderA, e.tokA)
	e.want(http.MethodPut, assessPath(r, e.p1), e.tokA, map[string]any{"scores": map[string]int{c0: 8}, "next_goal": "Kreis"}, http.StatusNoContent)

	out := e.want(http.MethodGet, fmt.Sprintf("/api/members/%d/development", e.p1), e.tokA, nil, http.StatusOK)
	series := out["series"].([]any)
	if len(series) != 2 || series[0].(map[string]any)["title"] != "Frühjahr" || series[0].(map[string]any)["average"] != 5.0 ||
		series[1].(map[string]any)["status"] != "open" || series[1].(map[string]any)["average"] != 8.0 {
		t.Errorf("Verlauf: %v", series)
	}
	latest := out["latest_profile"].(map[string]any)
	if int(latest["round_id"].(float64)) != oldID {
		t.Errorf("Kompetenzprofil aus jüngster abgeschlossener Runde: %v", latest)
	}
	if obs := out["observations"].([]any); len(obs) != 2 || obs[0].(map[string]any)["next_goal"] != "Kreis" {
		t.Errorf("Beobachtungen: %v", obs)
	}
	if raters := out["raters"].([]any); len(raters) != 2 {
		t.Errorf("Vergleich: %v", raters)
	}

	// Filter auf Trainer A: nur dessen Runde.
	out = e.want(http.MethodGet, fmt.Sprintf("/api/members/%d/development?rater=%d", e.p1, e.trainerAUser), e.tokA, nil, http.StatusOK)
	if series := out["series"].([]any); len(series) != 1 || series[0].(map[string]any)["average"] != 8.0 {
		t.Errorf("gefilterter Verlauf: %v", series)
	}
}

func TestMemberDev_Zugriff(t *testing.T) {
	e := newEnv(t)
	e.want(http.MethodGet, fmt.Sprintf("/api/members/%d/development", e.p3), e.tokA, nil, http.StatusNotFound)
	e.want(http.MethodGet, fmt.Sprintf("/api/members/%d/development", e.p1), e.player, nil, http.StatusNotFound)
	e.want(http.MethodGet, "/api/members/99999/development", e.sl, nil, http.StatusNotFound)
	out := e.want(http.MethodGet, fmt.Sprintf("/api/members/%d/development", e.p2), e.reader, nil, http.StatusOK)
	if out["can_write"] != false || out["latest_profile"] != nil {
		t.Errorf("Beobachter auf erweitertem Kader: %v", out)
	}
	e.want(http.MethodGet, fmt.Sprintf("/api/members/%d/development", e.p3), e.sl, nil, http.StatusOK)
}

func TestDevProfile_Save(t *testing.T) {
	e := newEnv(t)
	path := fmt.Sprintf("/api/members/%d/development-profile", e.p1)
	e.want(http.MethodPut, path, e.tokA, map[string]any{
		"strengths": "Übersicht", "development_areas": "Abwehr", "current_goal": "Sperren",
	}, http.StatusNoContent)
	p := e.want(http.MethodGet, fmt.Sprintf("/api/members/%d/development", e.p1), e.reader, nil, http.StatusOK)["profile"].(map[string]any)
	if p["current_goal"] != "Sperren" || p["strengths"] != "Übersicht" || p["updated_by_name"] == nil {
		t.Errorf("Profil: %v", p)
	}
}

// TestMemberDevelopment_ProfilOhnePositionen: Positionen und Wurfhand stehen
// nicht mehr im Entwicklungsprofil, sondern im Sportprofil des Mitglieds
// (Change spielerentwicklung-integriert); die Antwort trägt weder Profilfelder
// noch den alten Katalog.
func TestMemberDevelopment_ProfilOhnePositionen(t *testing.T) {
	e := newEnv(t)
	out := e.want(http.MethodGet, fmt.Sprintf("/api/members/%d/development", e.p1), e.tokA, nil, http.StatusOK)
	p := out["profile"].(map[string]any)
	if _, ok := p["positions"]; ok {
		t.Errorf("profile.positions noch vorhanden: %v", p)
	}
	if _, ok := p["throwing_hand"]; ok {
		t.Errorf("profile.throwing_hand noch vorhanden: %v", p)
	}
	if _, ok := out["positions"]; ok {
		t.Error("Katalog positions noch in der Antwort")
	}
}

func TestDevProfile_Fehler(t *testing.T) {
	e := newEnv(t)
	path := fmt.Sprintf("/api/members/%d/development-profile", e.p1)
	for _, body := range []map[string]any{
		// Positionen und Wurfhand laufen über das Sportprofil.
		{"positions": []string{"Mittelfeld"}},
		{"positions": []string{"Kreisläufer"}},
		{"throwing_hand": "links"},
		{"current_goal": strings.Repeat("x", 2001)},
	} {
		e.want(http.MethodPut, path, e.tokA, body, http.StatusBadRequest)
	}
	e.want(http.MethodPut, path, e.reader, map[string]any{}, http.StatusForbidden)
	e.want(http.MethodPut, path, e.tokB, map[string]any{}, http.StatusNotFound)
}
