package dutynudge

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

func (w *world) server() *httptest.Server {
	w.t.Helper()
	h := NewHandler(w.db, hub.NewHub())
	return testutil.NewServer(w.t, func(r chi.Router) {
		r.Group(func(r chi.Router) {
			r.Get("/api/duty-nudges/pending", h.Pending)
			r.Post("/api/duty-nudges/{id}/respond", h.Respond)
		})
		r.Group(func(r chi.Router) {
			r.Use(auth.RequireClubPermission(rights.DiensteVerwaltung, rights.Write))
			r.Get("/api/settings/duty-nudges", h.GetSettings)
			r.Put("/api/settings/duty-nudges", h.PutSettings)
		})
	})
}

func (w *world) nudge(userID int, kind string, gameID, slotID int, day string) int {
	w.t.Helper()
	res, err := w.db.Exec(`INSERT INTO duty_nudges (user_id, kind, team_id, game_id, slot_id, day, dedup_key)
		VALUES (?, ?, ?, NULLIF(?, 0), NULLIF(?, 0), NULLIF(?, ''), ?)`,
		userID, kind, w.team, gameID, slotID, day, kind+":"+day)
	if err != nil {
		w.t.Fatalf("nudge: %v", err)
	}
	id, _ := res.LastInsertId()
	return int(id)
}

func decodePending(t *testing.T, res *http.Response) pendingResponse {
	t.Helper()
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", res.StatusCode)
	}
	var p pendingResponse
	if err := json.NewDecoder(res.Body).Decode(&p); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return p
}

func TestPending_EigeneEinladung(t *testing.T) {
	w := newWorld(t)
	game, slot := w.homeGame(4)
	w.nudge(w.parent, KindEinladung, game, slot, offset(4))
	srv := w.server()

	p := decodePending(t, testutil.Get(t, srv, "/api/duty-nudges/pending", testutil.Token(t, w.parent, "standard", nil)))
	if len(p.Items) != 1 {
		t.Fatalf("items = %d, want 1", len(p.Items))
	}
	it := p.Items[0]
	if it.Kind != KindEinladung || it.Game == nil || it.Game.ID != game || len(it.Slots) != 1 || it.Slots[0].ID != slot {
		t.Errorf("item = %+v", it)
	}
	if it.Slots[0].Type != "Kuchenverkauf" || it.Slots[0].Free != 2 {
		t.Errorf("slot = %+v", it.Slots[0])
	}
	if !p.ThanksEnabled {
		t.Error("thanks_enabled = false, want Default an")
	}

	// Ein anderer Nutzer sieht die Einladung nicht.
	stranger := testutil.CreateUser(t, w.db, "standard")
	if p := decodePending(t, testutil.Get(t, srv, "/api/duty-nudges/pending", testutil.Token(t, stranger, "standard", nil))); len(p.Items) != 0 {
		t.Errorf("fremder Nutzer sieht %d Einladungen", len(p.Items))
	}
}

func TestPending_OhneToken(t *testing.T) {
	w := newWorld(t)
	res := testutil.Get(t, w.server(), "/api/duty-nudges/pending", "")
	res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", res.StatusCode)
	}
}

func TestPending_AnzeigeAus(t *testing.T) {
	w := newWorld(t)
	game, slot := w.homeGame(4)
	w.nudge(w.parent, KindEinladung, game, slot, offset(4))
	w.exec(`INSERT INTO notification_preferences (user_id, category, push_enabled, display_enabled) VALUES (?, ?, 1, 0)`, w.parent, Category)

	p := decodePending(t, testutil.Get(t, w.server(), "/api/duty-nudges/pending", testutil.Token(t, w.parent, "standard", nil)))
	if len(p.Items) != 0 {
		t.Errorf("items = %d, want 0", len(p.Items))
	}
}

func TestPending_OhneFreienDienstFaelltWeg(t *testing.T) {
	w := newWorld(t)
	game, slot := w.homeGame(4)
	w.nudge(w.parent, KindEinladung, game, slot, offset(4))
	w.exec(`UPDATE duty_slots SET slots_filled = slots_total WHERE id = ?`, slot)

	p := decodePending(t, testutil.Get(t, w.server(), "/api/duty-nudges/pending", testutil.Token(t, w.parent, "standard", nil)))
	if len(p.Items) != 0 {
		t.Errorf("items = %d, want 0 (Dienst inzwischen besetzt)", len(p.Items))
	}
}

func TestPending_TeamzielUndCountdownMitFortschritt(t *testing.T) {
	w := newWorld(t)
	w.homeGame(2)
	w.nudge(w.parent, KindTeamziel, 0, 0, "")
	w.nudge(w.parent, KindCountdown, 0, 0, offset(2))

	p := decodePending(t, testutil.Get(t, w.server(), "/api/duty-nudges/pending", testutil.Token(t, w.parent, "standard", nil)))
	if len(p.Items) != 2 {
		t.Fatalf("items = %d, want 2", len(p.Items))
	}
	for _, it := range p.Items {
		if it.Progress == nil || it.Progress.Total != 2 || it.Progress.Filled != 0 {
			t.Errorf("%s progress = %+v, want 0/2", it.Kind, it.Progress)
		}
	}
}

func TestRespond_Ablehnen(t *testing.T) {
	w := newWorld(t)
	game, slot := w.homeGame(4)
	id := w.nudge(w.parent, KindEinladung, game, slot, offset(4))
	srv := w.server()
	tok := testutil.Token(t, w.parent, "standard", nil)

	res := testutil.Post(t, srv, "/api/duty-nudges/"+itoa(id)+"/respond", tok, map[string]string{"response": "declined"})
	res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", res.StatusCode)
	}
	var response string
	w.db.QueryRow(`SELECT COALESCE(response, '') FROM duty_nudges WHERE id = ?`, id).Scan(&response)
	if response != "declined" {
		t.Errorf("response = %q, want declined", response)
	}
	if p := decodePending(t, testutil.Get(t, srv, "/api/duty-nudges/pending", tok)); len(p.Items) != 0 {
		t.Errorf("abgelehnte Einladung noch im Feed")
	}
	// „seen“ überschreibt eine Antwort nicht.
	res = testutil.Post(t, srv, "/api/duty-nudges/"+itoa(id)+"/respond", tok, map[string]string{"response": "seen"})
	res.Body.Close()
	w.db.QueryRow(`SELECT COALESCE(response, '') FROM duty_nudges WHERE id = ?`, id).Scan(&response)
	if response != "declined" {
		t.Errorf("response nach seen = %q, want declined", response)
	}
}

func TestRespond_FremdeEinladung(t *testing.T) {
	w := newWorld(t)
	id := w.nudge(w.parent, KindTeamziel, 0, 0, "")
	stranger := testutil.CreateUser(t, w.db, "standard")

	res := testutil.Post(t, w.server(), "/api/duty-nudges/"+itoa(id)+"/respond",
		testutil.Token(t, stranger, "standard", nil), map[string]string{"response": "unsinn"})
	res.Body.Close()
	if res.StatusCode != http.StatusNotFound {
		t.Errorf("status = %d, want 404 (auch vor der Body-Prüfung)", res.StatusCode)
	}
}

func TestRespond_UngueltigeAntwort(t *testing.T) {
	w := newWorld(t)
	id := w.nudge(w.parent, KindTeamziel, 0, 0, "")

	res := testutil.Post(t, w.server(), "/api/duty-nudges/"+itoa(id)+"/respond",
		testutil.Token(t, w.parent, "standard", nil), map[string]string{"response": "vielleicht"})
	res.Body.Close()
	if res.StatusCode != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", res.StatusCode)
	}
}

func TestSettings_Lesen(t *testing.T) {
	w := newWorld(t)
	w.homeGame(4)
	admin := testutil.CreateUser(t, w.db, "admin")

	res := testutil.Get(t, w.server(), "/api/settings/duty-nudges", testutil.Token(t, admin, "admin", nil))
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", res.StatusCode)
	}
	var got settingsResponse
	json.NewDecoder(res.Body).Decode(&got)
	if !got.Enabled || got.Mode != ModeTargeted || got.ThresholdPct != 60 || got.IntervalDays != 14 || len(got.Variants) != 3 {
		t.Errorf("settings = %+v", got.Settings)
	}
	if len(got.Functions) == 0 || len(got.ExemptFunctions) == 0 {
		t.Errorf("Funktionen = %d, Ausnahmen = %v", len(got.Functions), got.ExemptFunctions)
	}
	if got.Candidates != 1 {
		t.Errorf("candidates = %d, want 1 (das Elternteil)", got.Candidates)
	}
}

func TestSettings_Speichern(t *testing.T) {
	w := newWorld(t)
	admin := testutil.CreateUser(t, w.db, "admin")
	tok := testutil.Token(t, admin, "admin", nil)
	srv := w.server()

	body := Settings{Enabled: false, Variants: []string{KindTeamziel, KindEinladung}, Mode: ModeRandom,
		ThresholdPct: 50, IntervalDays: 21, Thanks: false, ExemptFunctions: []string{"trainer"}}
	res := testutil.Put(t, srv, "/api/settings/duty-nudges", tok, body)
	res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", res.StatusCode)
	}
	st, err := LoadSettings(t.Context(), w.db)
	if err != nil {
		t.Fatal(err)
	}
	if st.Enabled || st.Mode != ModeRandom || st.ThresholdPct != 50 || st.IntervalDays != 21 || st.Thanks ||
		len(st.ExemptFunctions) != 1 || st.ExemptFunctions[0] != "trainer" {
		t.Errorf("gespeichert = %+v", st)
	}
	// Reihenfolge der Varianten folgt der Priorität, nicht der Eingabe.
	if len(st.Variants) != 2 || st.Variants[0] != KindEinladung || st.Variants[1] != KindTeamziel {
		t.Errorf("varianten = %v", st.Variants)
	}
}

func TestSettings_UnbekannteFunktion(t *testing.T) {
	w := newWorld(t)
	admin := testutil.CreateUser(t, w.db, "admin")
	for name, body := range map[string]Settings{
		"funktion": {Mode: ModeTargeted, ThresholdPct: 60, IntervalDays: 14, ExemptFunctions: []string{"gibtsnicht"}},
		"variante": {Mode: ModeTargeted, ThresholdPct: 60, IntervalDays: 14, Variants: []string{"rueckblick"}},
		"schwelle": {Mode: ModeTargeted, ThresholdPct: 5, IntervalDays: 14},
		"abstand":  {Mode: ModeTargeted, ThresholdPct: 60, IntervalDays: 3},
		"modus":    {Mode: "immer", ThresholdPct: 60, IntervalDays: 14},
	} {
		res := testutil.Put(t, w.server(), "/api/settings/duty-nudges", testutil.Token(t, admin, "admin", nil), body)
		res.Body.Close()
		if res.StatusCode != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", name, res.StatusCode)
		}
	}
}

func TestSettings_OhneRecht(t *testing.T) {
	w := newWorld(t)
	res := testutil.Put(t, w.server(), "/api/settings/duty-nudges", testutil.Token(t, w.parent, "standard", nil), Defaults())
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Errorf("status = %d, want 403", res.StatusCode)
	}
}

func itoa(n int) string { return strconv.Itoa(n) }
