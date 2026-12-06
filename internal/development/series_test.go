package development_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/UlrichFrank/teamwerk-oss/internal/testutil"
)

// seriesFixture: Runde 1 (abgeschlossen) mit Trainer A (c0=5, c1=6) und
// Trainer A2 (c0=4), Runde 2 (offen) nur Trainer A (c0=7).
func seriesFixture(t *testing.T) (e *env, r1, r2 int, c0, c1 string) {
	t.Helper()
	e = newEnv(t)
	ids := e.competencyIDs()
	c0, c1 = fmt.Sprint(ids[0]), fmt.Sprint(ids[1])
	r1 = e.round(e.kaderA, e.tokA)
	e.want(http.MethodPut, assessPath(r1, e.p1), e.tokA, map[string]any{"scores": map[string]int{c0: 5, c1: 6}}, http.StatusNoContent)
	e.want(http.MethodPut, assessPath(r1, e.p1), e.trainerA2, map[string]any{"scores": map[string]int{c0: 4}}, http.StatusNoContent)
	e.want(http.MethodPut, fmt.Sprintf("/api/development-rounds/%d", r1), e.tokA, map[string]any{"status": "closed"}, http.StatusNoContent)
	r2 = e.round(e.kaderA, e.tokA)
	e.want(http.MethodPut, assessPath(r2, e.p1), e.tokA, map[string]any{"scores": map[string]int{c0: 7}}, http.StatusNoContent)
	return e, r1, r2, c0, c1
}

// competency sucht die Reihe einer Kompetenz in competency_series.
func competency(t *testing.T, out map[string]any, id string) map[string]any {
	t.Helper()
	for _, raw := range out["competency_series"].([]any) {
		c := raw.(map[string]any)
		if fmt.Sprint(int(c["competency_id"].(float64))) == id {
			return c
		}
	}
	return nil
}

func points(c map[string]any) []map[string]any {
	out := []map[string]any{}
	for _, raw := range c["points"].([]any) {
		out = append(out, raw.(map[string]any))
	}
	return out
}

func TestMemberDevelopment_KompetenzverlaufJeBewertendem(t *testing.T) {
	e, r1, r2, c0, _ := seriesFixture(t)
	out := e.want(http.MethodGet, fmt.Sprintf("/api/members/%d/development", e.p1), e.tokA, nil, http.StatusOK)

	rounds := out["rounds"].([]any)
	if len(rounds) != 2 || int(rounds[0].(map[string]any)["round_id"].(float64)) != r1 ||
		int(rounds[1].(map[string]any)["round_id"].(float64)) != r2 || rounds[1].(map[string]any)["status"] != "open" {
		t.Fatalf("rounds: %v", rounds)
	}

	ps := points(competency(t, out, c0))
	if len(ps) != 2 {
		t.Fatalf("Punkte c0: %v", ps)
	}
	a, a2 := fmt.Sprint(e.trainerAUser), fmt.Sprint(e.trainerA2User)
	s1 := ps[0]["scores"].(map[string]any)
	if int(ps[0]["round_id"].(float64)) != r1 || s1[a] != 5.0 || s1[a2] != 4.0 || ps[0]["average"] != 4.5 {
		t.Errorf("Runde 1: %v", ps[0])
	}
	if int(ps[1]["round_id"].(float64)) != r2 || ps[1]["average"] != 7.0 {
		t.Errorf("Runde 2: %v", ps[1])
	}

	// Invariante: derselbe Durchschnitt wie in der Matrix und im Kompetenzprofil.
	m := e.want(http.MethodGet, fmt.Sprintf("/api/development-rounds/%d/players/%d", r1, e.p1), e.tokA, nil, http.StatusOK)
	if m["averages"].(map[string]any)[c0] != ps[0]["average"] {
		t.Errorf("Matrix %v ≠ Verlauf %v", m["averages"], ps[0]["average"])
	}
	for _, raw := range out["latest_profile"].(map[string]any)["items"].([]any) {
		it := raw.(map[string]any)
		if fmt.Sprint(int(it["competency_id"].(float64))) == c0 && it["average"] != ps[0]["average"] {
			t.Errorf("Kompetenzprofil %v ≠ Verlauf %v", it["average"], ps[0]["average"])
		}
	}
}

func TestMemberDevelopment_KompetenzverlaufLueckeStattNull(t *testing.T) {
	e, r1, r2, c0, c1 := seriesFixture(t)
	out := e.want(http.MethodGet, fmt.Sprintf("/api/members/%d/development", e.p1), e.tokA, nil, http.StatusOK)

	// A2 hat in Runde 2 nichts abgegeben: kein Schlüssel, Schnitt nur über A.
	ps := points(competency(t, out, c0))
	s2 := ps[1]["scores"].(map[string]any)
	if _, ok := s2[fmt.Sprint(e.trainerA2User)]; ok || len(s2) != 1 || ps[1]["average"] != 7.0 {
		t.Errorf("Runde 2 c0: %v", ps[1])
	}
	// c1 hat in Runde 2 keinen Wert: kein Punkt statt 0.
	p1 := points(competency(t, out, c1))
	if len(p1) != 1 || int(p1[0]["round_id"].(float64)) != r1 || p1[0]["average"] != 6.0 {
		t.Errorf("c1: %v (Runde 2 = %d)", p1, r2)
	}
	// Archivierte Kompetenz bleibt mit Werten sichtbar, zuletzt.
	e.want(http.MethodPut, "/api/competencies/"+c0, e.sl, map[string]any{"archived": true}, http.StatusNoContent)
	out = e.want(http.MethodGet, fmt.Sprintf("/api/members/%d/development", e.p1), e.tokA, nil, http.StatusOK)
	cs := out["competency_series"].([]any)
	last := cs[len(cs)-1].(map[string]any)
	if fmt.Sprint(int(last["competency_id"].(float64))) != c0 || last["archived"] != true {
		t.Errorf("archivierte Kompetenz: %v", cs)
	}
}

func TestMemberDevelopment_RaterSeriesGleichFilter(t *testing.T) {
	e, _, _, _, _ := seriesFixture(t)
	path := fmt.Sprintf("/api/members/%d/development", e.p1)
	out := e.want(http.MethodGet, path, e.tokA, nil, http.StatusOK)
	rs := out["rater_series"].([]any)
	if len(rs) != 2 {
		t.Fatalf("rater_series: %v", rs)
	}
	for _, raw := range rs {
		s := raw.(map[string]any)
		uid := int(s["user_id"].(float64))
		filtered := e.want(http.MethodGet, fmt.Sprintf("%s?rater=%d", path, uid), e.tokA, nil, http.StatusOK)["series"].([]any)
		pts := s["points"].([]any)
		if len(pts) != len(filtered) {
			t.Fatalf("Bewertender %d: %v ≠ %v", uid, pts, filtered)
		}
		for i := range pts {
			p, f := pts[i].(map[string]any), filtered[i].(map[string]any)
			if p["round_id"] != f["round_id"] || p["average"] != f["average"] {
				t.Errorf("Bewertender %d Runde %d: %v ≠ %v", uid, i, p, f)
			}
		}
		if uid == e.trainerAUser && (len(pts) != 2 || pts[0].(map[string]any)["average"] != 5.5 || pts[1].(map[string]any)["average"] != 7.0) {
			t.Errorf("Trainer A: %v", pts)
		}
	}
}

func TestMemberDevelopment_ZurueckgezogeneBewertungFehlt(t *testing.T) {
	e := newEnv(t)
	ids := e.competencyIDs()
	c0 := fmt.Sprint(ids[0])
	r := e.round(e.kaderA, e.tokA)
	e.want(http.MethodPut, assessPath(r, e.p1), e.tokA, map[string]any{"scores": map[string]int{c0: 6}}, http.StatusNoContent)
	e.want(http.MethodPut, assessPath(r, e.p1), e.trainerA2, map[string]any{"scores": map[string]int{c0: 2}}, http.StatusNoContent)
	e.want(http.MethodPut, assessPath(r, e.p1), e.trainerA2, map[string]any{}, http.StatusNoContent)

	out := e.want(http.MethodGet, fmt.Sprintf("/api/members/%d/development", e.p1), e.tokA, nil, http.StatusOK)
	ps := points(competency(t, out, c0))
	if len(ps) != 1 || len(ps[0]["scores"].(map[string]any)) != 1 || ps[0]["average"] != 6.0 {
		t.Errorf("Kompetenzverlauf nach Rückzug: %v", ps)
	}
	for _, raw := range out["rater_series"].([]any) {
		if int(raw.(map[string]any)["user_id"].(float64)) == e.trainerA2User {
			t.Errorf("zurückgezogener Bewertender in rater_series: %v", raw)
		}
	}

	// Ganz ohne Bewertung: leere Reihen statt null.
	out = e.want(http.MethodGet, fmt.Sprintf("/api/members/%d/development", e.p2), e.tokA, nil, http.StatusOK)
	if cs, ok := out["competency_series"].([]any); !ok || len(cs) != 0 {
		t.Errorf("competency_series ohne Bewertung: %v", out["competency_series"])
	}
	if rs, ok := out["rater_series"].([]any); !ok || len(rs) != 0 {
		t.Errorf("rater_series ohne Bewertung: %v", out["rater_series"])
	}
	if rr, ok := out["rounds"].([]any); !ok || len(rr) != 0 {
		t.Errorf("rounds ohne Bewertung: %v", out["rounds"])
	}
}

func TestMemberDevelopment_KompetenzverlaufFremdSpielerEltern(t *testing.T) {
	e, _, _, _, _ := seriesFixture(t)
	path := fmt.Sprintf("/api/members/%d/development", e.p1)

	// Trainer eines fremden Kaders.
	e.want(http.MethodGet, path, e.tokB, nil, http.StatusNotFound)

	// Der Spieler selbst (Konto mit eigenem Mitglied im Kader).
	pu := testutil.CreateUser(t, e.db, "standard")
	pm := testutil.CreateMember(t, e.db, pu)
	testutil.AddClubFunction(t, e.db, pm, "spieler")
	testutil.AddKaderMember(t, e.db, e.kaderA, pm)
	r := e.round(e.kaderA, e.tokA)
	e.want(http.MethodPut, assessPath(r, pm), e.tokA, map[string]any{"scores": map[string]int{fmt.Sprint(e.competencyIDs()[0]): 5}}, http.StatusNoContent)
	e.want(http.MethodGet, fmt.Sprintf("/api/members/%d/development", pm), testutil.DBToken(t, e.db, pu), nil, http.StatusNotFound)

	// Elternteil des Spielers.
	parent := testutil.CreateUser(t, e.db, "standard")
	testutil.AddFamilyLink(t, e.db, parent, e.p1)
	e.want(http.MethodGet, path, testutil.TokenWithIsParent(t, parent, "standard", nil, true), nil, http.StatusNotFound)
	e.want(http.MethodGet, path, testutil.DBToken(t, e.db, parent), nil, http.StatusNotFound)
}
