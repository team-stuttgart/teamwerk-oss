package childprotection_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	cp "github.com/team-stuttgart/teamwerk-oss/internal/childprotection"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

type env struct {
	t        *testing.T
	db       *sql.DB
	srv      *httptest.Server
	vorstand string // kinderschutz: write (Seed)
	trainer  string // kein kinderschutz
}

// newEnv baut die Routen wie im Router (Tier-Gates) und stellt die Uhr auf
// den 14.11.2026.
func newEnv(t *testing.T) *env {
	t.Helper()
	t.Cleanup(cp.SetClockForTest(time.Date(2026, 11, 14, 10, 0, 0, 0, time.UTC)))
	db := testutil.NewDB(t)
	h := cp.NewHandler(db, nil)
	srv := testutil.NewServer(t, func(r chi.Router) {
		r.Get("/api/me/child-protection", h.Me)
		r.Get("/api/members/{id}/child-protection", h.Member)
		r.Group(func(r chi.Router) {
			r.Use(auth.RequireClubPermission(rights.Kinderschutz, rights.Read))
			r.Get("/api/child-protection", h.List)
			r.Get("/api/settings/child-protection", h.GetSettings)
		})
		r.Group(func(r chi.Router) {
			r.Use(auth.RequireClubPermission(rights.Kinderschutz, rights.Write))
			r.Post("/api/members/{id}/child-protection", h.Create)
			r.Delete("/api/child-protection/records/{id}", h.DeleteRecord)
			r.Put("/api/settings/child-protection", h.PutSettings)
		})
	})
	vu := testutil.CreateUser(t, db, "standard")
	tu := testutil.CreateUser(t, db, "standard")
	return &env{t: t, db: db, srv: srv,
		vorstand: testutil.Token(t, vu, "standard", []string{"vorstand"}),
		trainer:  testutil.Token(t, tu, "standard", []string{"trainer"}),
	}
}

func (e *env) do(method, path, tok string, body any) (int, map[string]any) {
	e.t.Helper()
	resp := testutil.Do(e.t, e.srv, method, path, tok, body)
	defer resp.Body.Close()
	out := map[string]any{}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

// trainerMember legt ein aktives Mitglied mit Funktion trainer an.
func (e *env) trainerMember(userID int) int {
	m := testutil.CreateMember(e.t, e.db, userID)
	testutil.AddClubFunction(e.t, e.db, m, "trainer")
	return m
}

func (e *env) record(memberID int, kind cp.Kind, doneOn, issuedOn string) {
	e.t.Helper()
	var issued any
	if issuedOn != "" {
		issued = issuedOn
	}
	if _, err := e.db.Exec(`INSERT INTO child_protection_records (member_id, kind, done_on, issued_on, no_relevant_entry)
		VALUES (?, ?, ?, ?, ?)`, memberID, string(kind), doneOn, issued, issuedOn != ""); err != nil {
		e.t.Fatal(err)
	}
}

func itemsOf(t *testing.T, raw any) map[string]map[string]any {
	t.Helper()
	out := map[string]map[string]any{}
	for _, x := range raw.([]any) {
		it := x.(map[string]any)
		out[it["kind"].(string)] = it
	}
	return out
}

func TestPflicht(t *testing.T) {
	e := newEnv(t)
	trainer := e.trainerMember(0)
	ausgetreten := e.trainerMember(0)
	e.db.Exec(`UPDATE members SET status = 'ausgetreten' WHERE id = ?`, ausgetreten)
	spieler := testutil.CreateMember(t, e.db, 0)
	testutil.AddClubFunction(t, e.db, spieler, "spieler")
	foerder := e.trainerMember(0)
	e.db.Exec(`UPDATE members SET status = 'foerderkind' WHERE id = ?`, foerder)
	// Archivierte Funktion mit Pflicht macht nicht pflichtig.
	e.db.Exec(`INSERT INTO club_functions (key, label, scope, child_protection_required, archived_at)
		VALUES ('alt', 'Alt', 'verein', 1, CURRENT_TIMESTAMP)`)
	archiviert := testutil.CreateMember(t, e.db, 0)
	testutil.AddClubFunction(t, e.db, archiviert, "alt")

	people, err := cp.RequiredPeople(context.Background(), e.db)
	if err != nil {
		t.Fatal(err)
	}
	got := map[int]bool{}
	for _, p := range people {
		got[p.MemberID] = true
	}
	for name, c := range map[string]struct {
		id   int
		want bool
	}{
		"trainer": {trainer, true}, "ausgetreten": {ausgetreten, false}, "spieler": {spieler, false},
		"förderkind bleibt pflichtig": {foerder, true}, "archivierte Funktion": {archiviert, false},
	} {
		if got[c.id] != c.want {
			t.Errorf("%s: pflichtig=%v, erwartet %v", name, got[c.id], c.want)
		}
	}
}

func TestList(t *testing.T) {
	e := newEnv(t)
	offen := e.trainerMember(0)
	fertig := e.trainerMember(0)
	for _, k := range []cp.Kind{cp.Ehrenkodex, cp.Selbstverpflichtung, cp.Schulung} {
		e.record(fertig, k, "2026-01-10", "")
	}
	e.record(fertig, cp.Fuehrungszeugnis, "2026-01-10", "2025-12-20")

	code, body := e.do(http.MethodGet, "/api/child-protection", e.vorstand, nil)
	if code != http.StatusOK {
		t.Fatalf("Übersicht: %d", code)
	}
	ids := map[int]map[string]any{}
	for _, x := range body["items"].([]any) {
		row := x.(map[string]any)
		ids[int(row["member_id"].(float64))] = row
	}
	if len(ids[offen]) == 0 || len(ids[fertig]) == 0 {
		t.Fatalf("beide Trainer müssen erscheinen: %v", body)
	}
	if st := itemsOf(t, ids[offen]["items"]); len(st) != 4 || st["schulung"]["status"] != cp.StatusMissing {
		t.Errorf("offen: %v", st)
	}
	if fns := ids[fertig]["functions"].([]any); len(fns) != 1 || fns[0] != "Trainer" {
		t.Errorf("Funktionen: %v", fns)
	}
	if st := itemsOf(t, ids[fertig]["items"]); st["fuehrungszeugnis"]["valid_until"] != "2030-12-20" {
		t.Errorf("Führungszeugnis zählt ab Ausstellung: %v", st["fuehrungszeugnis"])
	}

	_, body = e.do(http.MethodGet, "/api/child-protection?open=1", e.vorstand, nil)
	for _, x := range body["items"].([]any) {
		if int(x.(map[string]any)["member_id"].(float64)) == fertig {
			t.Error("open=1 darf vollständig gültige Personen nicht liefern")
		}
	}
	if code, _ := e.do(http.MethodGet, "/api/child-protection", e.trainer, nil); code != http.StatusForbidden {
		t.Errorf("Trainer ohne Recht: %d, erwartet 403", code)
	}
}

func TestCreate(t *testing.T) {
	e := newEnv(t)
	m := e.trainerMember(0)
	path := fmt.Sprintf("/api/members/%d/child-protection", m)

	code, _ := e.do(http.MethodPost, path, e.vorstand, map[string]any{"kind": "schulung", "done_on": "2026-10"})
	if code != http.StatusCreated {
		t.Fatalf("Schulung: %d", code)
	}
	var recordedBy sql.NullInt64
	var recordedAt, doneOn string
	if err := e.db.QueryRow(`SELECT recorded_by, recorded_at, done_on FROM child_protection_records WHERE member_id = ? AND kind = 'schulung'`, m).
		Scan(&recordedBy, &recordedAt, &doneOn); err != nil || !recordedBy.Valid || recordedAt == "" {
		t.Errorf("erfasst von/am fehlt: %v %q %v", recordedBy, recordedAt, err)
	}
	if doneOn != "2026-10-01" {
		t.Errorf("Schulung muss auf den Monatsersten normalisiert werden: %q", doneOn)
	}

	// Ehrenkodex und Selbstverpflichtung: nur „vorgelegt“, kein Datum nötig.
	for _, k := range []string{"ehrenkodex", "selbstverpflichtung"} {
		if code, _ := e.do(http.MethodPost, path, e.vorstand, map[string]any{"kind": k}); code != http.StatusCreated {
			t.Errorf("%s ohne Datum: %d", k, code)
		}
	}
	var kodexDay string
	e.db.QueryRow(`SELECT done_on FROM child_protection_records WHERE member_id = ? AND kind = 'ehrenkodex'`, m).Scan(&kodexDay)
	if kodexDay != "2026-11-14" {
		t.Errorf("Erfassungsdatum erwartet 2026-11-14, ist %q", kodexDay)
	}

	// Führungszeugnis: nur Ausstellungsmonat, kein Datum der Einsichtnahme.
	if code, _ := e.do(http.MethodPost, path, e.vorstand, map[string]any{
		"kind": "fuehrungszeugnis", "issued_on": "2026-09", "done_on": "2026-10-15", "no_relevant_entry": true,
	}); code != http.StatusCreated {
		t.Errorf("Führungszeugnis: %d", code)
	}
	var fzDone, fzIssued string
	e.db.QueryRow(`SELECT done_on, issued_on FROM child_protection_records WHERE member_id = ? AND kind = 'fuehrungszeugnis'`, m).Scan(&fzDone, &fzIssued)
	if fzDone != "2026-09-01" || fzIssued != "2026-09-01" {
		t.Errorf("Führungszeugnis darf keinen Einsichtnahme-Tag speichern: done_on=%q issued_on=%q", fzDone, fzIssued)
	}

	for name, body := range map[string]map[string]any{
		"FZ ohne Ausstellung":  {"kind": "fuehrungszeugnis", "no_relevant_entry": true},
		"FZ ohne kein Eintrag": {"kind": "fuehrungszeugnis", "issued_on": "2026-09"},
		"FZ Zukunftsmonat":     {"kind": "fuehrungszeugnis", "issued_on": "2026-12", "no_relevant_entry": true},
		"Schulung Zukunft":     {"kind": "schulung", "done_on": "2026-12"},
		"Schulung ohne Monat":  {"kind": "schulung"},
		"unbekannte Art":       {"kind": "erste_hilfe", "done_on": "2026-10"},
		"kaputtes Datum":       {"kind": "schulung", "done_on": "1.10.2026"},
	} {
		if code, _ := e.do(http.MethodPost, path, e.vorstand, body); code != http.StatusBadRequest {
			t.Errorf("%s: %d, erwartet 400", name, code)
		}
	}
	// Der laufende Monat ist erlaubt.
	if code, _ := e.do(http.MethodPost, path, e.vorstand, map[string]any{"kind": "schulung", "done_on": "2026-11"}); code != http.StatusCreated {
		t.Errorf("laufender Monat: %d", code)
	}
	if code, _ := e.do(http.MethodPost, path, e.trainer, map[string]any{"kind": "schulung", "done_on": "2026-10"}); code != http.StatusForbidden {
		t.Errorf("ohne Schreibrecht: %d, erwartet 403", code)
	}
	if code, _ := e.do(http.MethodPost, "/api/members/999999/child-protection", e.vorstand,
		map[string]any{"kind": "schulung", "done_on": "2026-10"}); code != http.StatusNotFound {
		t.Errorf("unbekanntes Mitglied: %d, erwartet 404", code)
	}
}

func TestDeleteRecord(t *testing.T) {
	e := newEnv(t)
	m := e.trainerMember(0)
	e.record(m, cp.Schulung, "2020-01-01", "")
	e.record(m, cp.Schulung, "2026-01-01", "")
	var newest int
	e.db.QueryRow(`SELECT id FROM child_protection_records WHERE member_id = ? AND done_on = '2026-01-01'`, m).Scan(&newest)

	if code, _ := e.do(http.MethodDelete, fmt.Sprintf("/api/child-protection/records/%d", newest), e.trainer, nil); code != http.StatusForbidden {
		t.Errorf("ohne Schreibrecht: %d", code)
	}
	if code, _ := e.do(http.MethodDelete, fmt.Sprintf("/api/child-protection/records/%d", newest), e.vorstand, nil); code != http.StatusNoContent {
		t.Fatalf("löschen: %d", code)
	}
	_, body := e.do(http.MethodGet, fmt.Sprintf("/api/members/%d/child-protection", m), e.vorstand, nil)
	if st := itemsOf(t, body["items"])["schulung"]; st["status"] != cp.StatusExpired || st["base_date"] != "2020-01-01" {
		t.Errorf("Status muss aus dem verbleibenden Eintrag kommen: %v", st)
	}
	if code, _ := e.do(http.MethodDelete, fmt.Sprintf("/api/child-protection/records/%d", newest), e.vorstand, nil); code != http.StatusNotFound {
		t.Errorf("schon gelöscht: %d, erwartet 404", code)
	}
}

func TestMember(t *testing.T) {
	e := newEnv(t)
	m := e.trainerMember(0)
	e.record(m, cp.Ehrenkodex, "2026-02-01", "")
	code, body := e.do(http.MethodGet, fmt.Sprintf("/api/members/%d/child-protection", m), e.vorstand, nil)
	if code != http.StatusOK || body["required"] != true || len(body["records"].([]any)) != 1 {
		t.Fatalf("Verlauf: %d %v", code, body)
	}
	if code, _ := e.do(http.MethodGet, fmt.Sprintf("/api/members/%d/child-protection", m), e.trainer, nil); code != http.StatusNotFound {
		t.Errorf("fremder Verlauf ohne Recht: %d, erwartet 404", code)
	}
	if code, _ := e.do(http.MethodGet, "/api/members/999999/child-protection", e.vorstand, nil); code != http.StatusNotFound {
		t.Errorf("unbekanntes Mitglied: %d", code)
	}
}

func TestMe(t *testing.T) {
	e := newEnv(t)
	tu := testutil.CreateUser(t, e.db, "standard")
	m := e.trainerMember(tu)
	e.record(m, cp.Schulung, "2026-03-01", "")
	tok := testutil.Token(t, tu, "standard", []string{"trainer"})
	code, body := e.do(http.MethodGet, "/api/me/child-protection", tok, nil)
	if code != http.StatusOK || body["required"] != true {
		t.Fatalf("Trainer: %d %v", code, body)
	}
	items := itemsOf(t, body["items"])
	if len(items) != 4 || items["schulung"]["status"] != cp.StatusValid {
		t.Errorf("eigener Stand: %v", items)
	}
	if _, ok := body["records"]; ok {
		t.Error("eigener Stand darf keinen Verlauf mit erfassender Person liefern")
	}

	su := testutil.CreateUser(t, e.db, "standard")
	sm := testutil.CreateMember(t, e.db, su)
	testutil.AddClubFunction(t, e.db, sm, "spieler")
	for name, tk := range map[string]string{
		"Spieler":       testutil.Token(t, su, "standard", []string{"spieler"}),
		"ohne Mitglied": testutil.Token(t, testutil.CreateUser(t, e.db, "standard"), "standard", nil),
	} {
		code, body := e.do(http.MethodGet, "/api/me/child-protection", tk, nil)
		if code != http.StatusOK || body["required"] != false || len(body["items"].([]any)) != 0 {
			t.Errorf("%s: %d %v", name, code, body)
		}
	}
}

func TestSettings(t *testing.T) {
	e := newEnv(t)
	code, body := e.do(http.MethodGet, "/api/settings/child-protection", e.vorstand, nil)
	if code != http.StatusOK || body["fuehrungszeugnis"] != float64(60) || body["schulung"] != float64(48) || body["ehrenkodex"] != float64(0) {
		t.Fatalf("Vorgaben: %d %v", code, body)
	}
	set := map[string]any{"ehrenkodex": 0, "selbstverpflichtung": 0, "fuehrungszeugnis": 60, "schulung": 24}
	if code, _ := e.do(http.MethodPut, "/api/settings/child-protection", e.vorstand, set); code != http.StatusNoContent {
		t.Fatalf("PUT: %d", code)
	}
	if _, body := e.do(http.MethodGet, "/api/settings/child-protection", e.vorstand, nil); body["schulung"] != float64(24) {
		t.Errorf("gespeichert: %v", body)
	}
	for name, v := range map[string]any{"negativ": -1, "zu groß": 121} {
		bad := map[string]any{"ehrenkodex": 0, "selbstverpflichtung": 0, "fuehrungszeugnis": 60, "schulung": v}
		if code, _ := e.do(http.MethodPut, "/api/settings/child-protection", e.vorstand, bad); code != http.StatusBadRequest {
			t.Errorf("%s: %d, erwartet 400", name, code)
		}
	}
	if code, _ := e.do(http.MethodPut, "/api/settings/child-protection", e.vorstand, map[string]any{"schulung": 12}); code != http.StatusBadRequest {
		t.Errorf("unvollständig: %d, erwartet 400", code)
	}
	if code, _ := e.do(http.MethodPut, "/api/settings/child-protection", e.trainer, set); code != http.StatusForbidden {
		t.Errorf("ohne Recht: %d", code)
	}
	if code, _ := e.do(http.MethodGet, "/api/settings/child-protection", e.trainer, nil); code != http.StatusForbidden {
		t.Errorf("lesen ohne Recht: %d", code)
	}
}
