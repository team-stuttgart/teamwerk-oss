package development_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/UlrichFrank/teamwerk-oss/internal/testutil"
)

func contextPath(round, member int) string {
	return fmt.Sprintf("/api/development-rounds/%d/players/%d/context", round, member)
}

// roundOn legt eine Runde mit Datum an und bewertet p1 mit einem Wert.
func (e *env) roundOn(heldOn string, value int, close bool) int {
	e.t.Helper()
	out := e.want(http.MethodPost, fmt.Sprintf("/api/kader/%d/development-rounds", e.kaderA), e.tokA,
		map[string]any{"title": "R " + heldOn, "held_on": heldOn}, http.StatusCreated)
	id := int(out["id"].(float64))
	comp := e.competencyIDs()[0]
	e.want(http.MethodPut, assessPath(id, e.p1), e.tokA,
		map[string]any{"scores": map[string]int{fmt.Sprint(comp): value}}, http.StatusNoContent)
	if close {
		e.want(http.MethodPut, fmt.Sprintf("/api/development-rounds/%d", id), e.tokA, map[string]any{"status": "closed"}, http.StatusNoContent)
	}
	return id
}

func (e *env) training(date string, present bool) {
	e.t.Helper()
	ts := testutil.CreateTrainingSessionForKader(e.t, e.db, e.kaderA, e.season, date, "")
	if _, err := e.db.Exec(`UPDATE training_sessions SET attendance_tracked = 1 WHERE id = ?`, ts); err != nil {
		e.t.Fatal(err)
	}
	p := 0
	if present {
		p = 1
	}
	if _, err := e.db.Exec(`INSERT INTO training_attendances (training_id, member_id, present) VALUES (?, ?, ?)`, ts, e.p1, p); err != nil {
		e.t.Fatal(err)
	}
}

func TestContext_TrainerDesKaders(t *testing.T) {
	e := newEnv(t)
	e.roundOn("2026-09-01", 5, true)
	open := e.roundOn("2026-10-01", 7, false)

	e.training("2026-08-20", true) // vor der letzten Runde: zählt nicht
	e.training("2026-09-10", true)
	e.training("2026-09-17", false)
	e.training("2026-09-24", true)
	testutil.CreateTrainingDiaryEntry(t, e.db, e.p1, e.season, "2026-09-12", 45, 5)
	testutil.CreateTrainingDiaryEntry(t, e.db, e.p1, e.season, "2026-08-12", 60, 5)
	e.note(e.p1, e.tokA, map[string]any{"text": "neu"})
	if _, err := e.db.Exec(`INSERT INTO development_notes (member_id, kader_id, noted_on, text) VALUES (?, ?, '2026-08-01', 'alt')`, e.p1, e.kaderA); err != nil {
		t.Fatal(err)
	}

	out := e.want(http.MethodGet, contextPath(open, e.p1), e.reader, nil, http.StatusOK)
	if out["since"] != "2026-09-01" {
		t.Errorf("since %v, erwartet 2026-09-01", out["since"])
	}
	tr := out["trainings"].(map[string]any)
	if tr["attended"].(float64) != 2 || tr["total"].(float64) != 3 {
		t.Errorf("Trainings %v, erwartet 2 von 3", tr)
	}
	if out["games"] != nil {
		t.Errorf("ohne Spielbericht-Zuordnung games=null erwartet, %v", out["games"])
	}
	d := out["diary"].(map[string]any)
	if d["sessions"].(float64) != 1 || d["minutes"].(float64) != 45 {
		t.Errorf("Eigentraining %v, erwartet 1 Einheit / 45 min", d)
	}
	notes := out["notes"].([]any)
	if len(notes) != 1 || notes[0].(map[string]any)["text"] != "neu" {
		t.Errorf("Notizen seit der Runde: %v", notes)
	}
}

func TestContext_Fehler(t *testing.T) {
	e := newEnv(t)
	rd := e.round(e.kaderA, e.tokA)
	e.want(http.MethodGet, contextPath(rd, e.p1), e.tokB, nil, http.StatusNotFound)
	e.want(http.MethodGet, contextPath(rd, e.p3), e.tokA, nil, http.StatusNotFound)
	e.want(http.MethodGet, contextPath(rd, e.p1), e.player, nil, http.StatusForbidden)
	// Ohne abgeschlossene Runde: ab Saisonbeginn.
	out := e.want(http.MethodGet, contextPath(rd, e.p1), e.tokA, nil, http.StatusOK)
	var start string
	if err := e.db.QueryRow(`SELECT start_date FROM seasons WHERE id = ?`, e.season).Scan(&start); err != nil {
		t.Fatal(err)
	}
	if out["since"] != start[:10] {
		t.Errorf("since %v, erwartet Saisonbeginn %s", out["since"], start[:10])
	}
}

func TestRoundsList_TrendUndZiel(t *testing.T) {
	e := newEnv(t)
	e.roundOn("2026-09-01", 5, true)
	e.roundOn("2026-10-01", 8, false)
	e.want(http.MethodPut, fmt.Sprintf("/api/members/%d/development-profile", e.p1), e.tokA,
		map[string]any{"positions": []string{"Kreis"}, "throwing_hand": "rechts", "current_goal": "Sperren"}, http.StatusNoContent)

	out := e.want(http.MethodGet, fmt.Sprintf("/api/kader/%d/development-rounds", e.kaderA), e.tokA, nil, http.StatusOK)
	for _, it := range out["players"].([]any) {
		p := it.(map[string]any)
		if int(p["member_id"].(float64)) != e.p1 {
			continue
		}
		if p["average"].(float64) != 8 || p["previous_average"].(float64) != 5 || p["current_goal"] != "Sperren" || p["own_assessed"] != true {
			t.Errorf("p1: %v", p)
		}
		return
	}
	t.Fatal("p1 fehlt")
}

func TestGoals_TrainerSiehtZiele(t *testing.T) {
	e := newEnv(t)
	for _, m := range []int{e.p1, e.p2} {
		e.want(http.MethodPut, fmt.Sprintf("/api/members/%d/development-profile", m), e.tokA,
			map[string]any{"positions": []string{}, "throwing_hand": "rechts", "current_goal": fmt.Sprintf("Ziel %d", m)}, http.StatusNoContent)
	}
	ts := testutil.CreateTrainingSessionForKader(t, e.db, e.kaderA, e.season, "2026-10-05", "")
	pu := testutil.CreateUser(t, e.db, "standard")
	if _, err := e.db.Exec(`INSERT INTO training_responses (training_id, member_id, responded_by, status) VALUES (?, ?, ?, 'confirmed'), (?, ?, ?, 'declined')`,
		ts, e.p1, pu, ts, e.p2, pu); err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/api/training-sessions/%d/development-goals", ts)
	items := e.want(http.MethodGet, path, e.reader, nil, http.StatusOK)["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["goal"] != fmt.Sprintf("Ziel %d", e.p1) {
		t.Errorf("nur zugesagter Spieler mit Ziel erwartet: %v", items)
	}
	// Mit erfasster Anwesenheit zählt die Anwesenheit, nicht die Zusage.
	if _, err := e.db.Exec(`UPDATE training_sessions SET attendance_tracked = 1 WHERE id = ?`, ts); err != nil {
		t.Fatal(err)
	}
	if _, err := e.db.Exec(`INSERT INTO training_attendances (training_id, member_id, present) VALUES (?, ?, 1)`, ts, e.p2); err != nil {
		t.Fatal(err)
	}
	items = e.want(http.MethodGet, path, e.tokA, nil, http.StatusOK)["items"].([]any)
	if len(items) != 1 || int(items[0].(map[string]any)["member_id"].(float64)) != e.p2 {
		t.Errorf("nur anwesender Spieler erwartet: %v", items)
	}
}

func TestGoals_SpielerUndFremdeSehenNichts(t *testing.T) {
	e := newEnv(t)
	ts := testutil.CreateTrainingSessionForKader(t, e.db, e.kaderA, e.season, "2026-10-05", "")
	path := fmt.Sprintf("/api/training-sessions/%d/development-goals", ts)
	e.want(http.MethodGet, path, e.player, nil, http.StatusForbidden) // Tier: ohne Block
	e.want(http.MethodGet, path, e.tokB, nil, http.StatusNotFound)
	e.want(http.MethodGet, "/api/training-sessions/999999/development-goals", e.tokA, nil, http.StatusNotFound)
}
