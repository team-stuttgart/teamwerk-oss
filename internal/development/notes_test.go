package development_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/development"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

func notesPath(member int) string { return fmt.Sprintf("/api/members/%d/development-notes", member) }

func (e *env) teamOf(kader int) int {
	e.t.Helper()
	var team int
	if err := e.db.QueryRow(`SELECT team_id FROM kader WHERE id = ?`, kader).Scan(&team); err != nil {
		e.t.Fatal(err)
	}
	return team
}

func (e *env) note(member int, tok string, body map[string]any) int {
	e.t.Helper()
	out := e.want(http.MethodPost, notesPath(member), tok, body, http.StatusCreated)
	return int(out["id"].(float64))
}

func TestNotes_CreateMitTermin_ListTrainer(t *testing.T) {
	e := newEnv(t)
	comp := e.competencyIDs()[0]
	ts := testutil.CreateTrainingSessionForKader(t, e.db, e.kaderA, e.season, "2026-10-05", "")
	game := testutil.CreateGame(t, e.db, e.season, e.teamOf(e.kaderA), "2026-10-10")

	e.note(e.p1, e.tokA, map[string]any{"text": "Sperre sauber", "training_session_id": ts, "competency_id": comp})
	e.note(e.p1, e.tokA, map[string]any{"text": "Gute Abschlüsse", "game_id": game})
	e.note(e.p2, e.tokA, map[string]any{"text": "  Ohne Termin  "})

	out := e.want(http.MethodGet, notesPath(e.p1), e.trainerA2, nil, http.StatusOK)
	items := out["items"].([]any)
	if len(items) != 2 {
		t.Fatalf("%d Notizen, erwartet 2", len(items))
	}
	first := items[0].(map[string]any)
	if first["text"] != "Gute Abschlüsse" || first["noted_on"] != "2026-10-10" || first["own"] != false {
		t.Errorf("neueste zuerst mit Spieldatum, nicht eigene: %v", first)
	}
	second := items[1].(map[string]any)
	if second["noted_on"] != "2026-10-05" || second["competency"] == "" || int(second["kader_id"].(float64)) != e.kaderA {
		t.Errorf("Trainingsnotiz: %v", second)
	}
	// Leser (Mannschaftsfunktion mit read) und sportliche Leitung lesen.
	e.want(http.MethodGet, notesPath(e.p1), e.reader, nil, http.StatusOK)
	e.want(http.MethodGet, notesPath(e.p1), e.sl, nil, http.StatusOK)
	own := e.want(http.MethodGet, notesPath(e.p2), e.tokA, nil, http.StatusOK)["items"].([]any)
	if len(own) != 1 || own[0].(map[string]any)["text"] != "Ohne Termin" || own[0].(map[string]any)["own"] != true {
		t.Errorf("Notiz ohne Termin: %v", own)
	}
}

func TestNotes_SpielerUndElternSehenNichts(t *testing.T) {
	e := newEnv(t)
	e.note(e.p1, e.tokA, map[string]any{"text": "intern"})

	// Spieler selbst (Konto am Mitglied p1).
	pu := testutil.CreateUser(t, e.db, "standard")
	if _, err := e.db.Exec(`UPDATE members SET user_id = ? WHERE id = ?`, pu, e.p1); err != nil {
		t.Fatal(err)
	}
	testutil.AddClubFunction(t, e.db, e.p1, "spieler")
	e.want(http.MethodGet, notesPath(e.p1), testutil.DBToken(t, e.db, pu), nil, http.StatusNotFound)

	parent := testutil.CreateUser(t, e.db, "standard")
	testutil.AddFamilyLink(t, e.db, parent, e.p1)
	e.want(http.MethodGet, notesPath(e.p1), testutil.DBToken(t, e.db, parent), nil, http.StatusNotFound)

	// Trainer eines anderen Kaders.
	e.want(http.MethodGet, notesPath(e.p1), e.tokB, nil, http.StatusNotFound)
}

func TestNotes_Fehler(t *testing.T) {
	e := newEnv(t)
	comps := e.competencyIDs()
	e.want(http.MethodPut, fmt.Sprintf("/api/competencies/%d", comps[1]), e.sl, map[string]any{"archived": true}, http.StatusNoContent)
	tsB := testutil.CreateTrainingSessionForKader(t, e.db, e.kaderB, e.season, "2026-10-05", "")
	tsA := testutil.CreateTrainingSessionForKader(t, e.db, e.kaderA, e.season, "2026-10-05", "")
	gameA := testutil.CreateGame(t, e.db, e.season, e.teamOf(e.kaderA), "2026-10-10")

	for name, c := range map[string]struct {
		tok    string
		member int
		body   map[string]any
		want   int
	}{
		"nur lesend":             {e.reader, e.p1, map[string]any{"text": "x"}, http.StatusForbidden},
		"Spieler ohne Recht":     {e.player, e.p1, map[string]any{"text": "x"}, http.StatusForbidden},
		"fremder Kader":          {e.tokB, e.p1, map[string]any{"text": "x"}, http.StatusNotFound},
		"leerer Text":            {e.tokA, e.p1, map[string]any{"text": "   "}, http.StatusBadRequest},
		"zu lang":                {e.tokA, e.p1, map[string]any{"text": string(make([]rune, 501))}, http.StatusBadRequest},
		"Kompetenz archiviert":   {e.tokA, e.p1, map[string]any{"text": "x", "competency_id": comps[1]}, http.StatusBadRequest},
		"Training fremder Kader": {e.tokA, e.p1, map[string]any{"text": "x", "training_session_id": tsB}, http.StatusBadRequest},
		"Training und Spiel":     {e.tokA, e.p1, map[string]any{"text": "x", "training_session_id": tsA, "game_id": gameA}, http.StatusBadRequest},
		"Kader nicht der eigene": {e.tokA, e.p1, map[string]any{"text": "x", "kader_id": e.kaderB}, http.StatusBadRequest},
	} {
		if code, out := e.do(http.MethodPost, notesPath(c.member), c.tok, c.body); code != c.want {
			t.Errorf("%s: %d, erwartet %d (%v)", name, code, c.want, out)
		}
	}
}

func TestNotes_NurEigeneAendern(t *testing.T) {
	e := newEnv(t)
	id := e.note(e.p1, e.tokA, map[string]any{"text": "erste"})
	path := fmt.Sprintf("/api/development-notes/%d", id)

	e.want(http.MethodPut, path, e.trainerA2, map[string]any{"text": "fremd"}, http.StatusForbidden)
	e.want(http.MethodDelete, path, e.trainerA2, nil, http.StatusForbidden)
	e.want(http.MethodPut, path, e.tokB, map[string]any{"text": "fremd"}, http.StatusNotFound)
	e.want(http.MethodPut, path, e.tokA, map[string]any{"text": ""}, http.StatusBadRequest)

	e.want(http.MethodPut, path, e.tokA, map[string]any{"text": "geändert"}, http.StatusNoContent)
	items := e.want(http.MethodGet, notesPath(e.p1), e.tokA, nil, http.StatusOK)["items"].([]any)
	if items[0].(map[string]any)["text"] != "geändert" || items[0].(map[string]any)["updated_at"] == nil {
		t.Errorf("nach Änderung: %v", items[0])
	}
	e.want(http.MethodDelete, path, e.tokA, nil, http.StatusNoContent)
	e.want(http.MethodDelete, path, e.tokA, nil, http.StatusNotFound)
}

func TestNotes_KompetenzMitNotizNichtLoeschbar(t *testing.T) {
	e := newEnv(t)
	out := e.want(http.MethodPost, "/api/competencies", e.sl, map[string]any{"label": "Antizipation"}, http.StatusCreated)
	comp := int(out["id"].(float64))
	e.note(e.p1, e.tokA, map[string]any{"text": "liest das Spiel", "competency_id": comp})
	e.want(http.MethodDelete, fmt.Sprintf("/api/competencies/%d", comp), e.sl, nil, http.StatusConflict)
}

func TestNotes_Loeschfrist(t *testing.T) {
	e := newEnv(t)
	for _, d := range []string{"date('now', '-13 months')", "date('now', '-11 months')", "date('now')"} {
		if _, err := e.db.Exec(`INSERT INTO development_notes (member_id, kader_id, noted_on, text) VALUES (?, ?, `+d+`, 'x')`, e.p1, e.kaderA); err != nil {
			t.Fatal(err)
		}
	}
	n, err := development.PurgeExpiredNotes(context.Background(), e.db)
	if err != nil || n != 1 {
		t.Fatalf("gelöscht %d (%v), erwartet 1", n, err)
	}
	var left int
	if err := e.db.QueryRow(`SELECT COUNT(*) FROM development_notes`).Scan(&left); err != nil || left != 2 {
		t.Errorf("übrig %d, erwartet 2", left)
	}
}
