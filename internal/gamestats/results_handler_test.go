package gamestats

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/team-stuttgart/teamwerk-oss/internal/bwhv"
	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// resultsServer: Verein aus newClub, ein gemeldetes Ergebnis der Männer 2
// (eigen für Spieler A, fremd für Spieler B) und eine Meisterschaft.
func resultsServer(t *testing.T) (*httptest.Server, *club) {
	t.Helper()
	fixClock(t, "2026-09-20T20:00:00+02:00")
	c := newClub(t)
	ownGame(t, c.db, c.seasonID, c.team2, "2026-09-13", "1", true)
	ownGame(t, c.db, c.seasonID, c.team2, "2026-09-20", "2", false)
	table := []bwhv.TableRow{{Position: 1, TeamName: "Wir 2", PointsPlus: 30, PointsMinus: 6}}
	if _, err := c.store.SaveSchedule(context.Background(), c.staffelID, placementSchedule(intp(25), table)); err != nil {
		t.Fatal(err)
	}
	h := NewHandler(c.db, hub.NewHub(), bwhv.NewClient(), NewReportStore(t.TempDir()), 216)
	srv := testutil.NewServer(t, func(r chi.Router) {
		r.Get("/api/game-results/pending", h.PendingResults)
		r.Post("/api/game-results/ack", h.AckResults)
	})
	return srv, c
}

func pending(t *testing.T, srv *httptest.Server, tok string) pendingResponse {
	t.Helper()
	res := testutil.Get(t, srv, "/api/game-results/pending", tok)
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("pending: status %d", res.StatusCode)
	}
	var p pendingResponse
	if err := json.NewDecoder(res.Body).Decode(&p); err != nil {
		t.Fatal(err)
	}
	return p
}

func ack(t *testing.T, srv *httptest.Server, tok string, body any) int {
	t.Helper()
	res := testutil.Do(t, srv, http.MethodPost, "/api/game-results/ack", tok, body)
	res.Body.Close()
	return res.StatusCode
}

func TestPendingResults_EigeneZuerstUndBestaetigen(t *testing.T) {
	srv, c := resultsServer(t)
	tokA := testutil.Token(t, c.playerA, "standard", []string{"spieler"})

	p := pending(t, srv, tokA)
	// Der Abschluss (Spiel 2 vom 20.09.) ist ein Ergebnis UND die Meisterschaft;
	// Spiel 1 vom 13.09. ist zu alt für eine Ergebnis-Meldung.
	if len(p.Items) != 2 {
		t.Fatalf("Items = %d, want 2 (Meisterschaft + Ergebnis): %+v", len(p.Items), p.Items)
	}
	if p.Items[0].Kind != "placement" || p.Items[0].Place != 1 || p.Items[0].Scope != "own" {
		t.Errorf("erstes Item = %+v, want eigene Meisterschaft", p.Items[0])
	}
	r := p.Items[1]
	if !strings.HasPrefix(r.URL, "/termine/spiel/") {
		t.Errorf("eigenes Ergebnis verlinkt %q, want Termin", r.URL)
	}
	if r.Kind != "result" || r.Outcome != "win" || *r.GoalsFor != 25 || *r.GoalsAgnst != 20 || r.IsHome {
		t.Errorf("Ergebnis = %+v, want Auswärtssieg 25:20", r)
	}

	if code := ack(t, srv, tokA, map[string]int64{"up_to_id": p.LatestID}); code != http.StatusNoContent {
		t.Fatalf("ack: status %d", code)
	}
	if p2 := pending(t, srv, tokA); len(p2.Items) != 0 {
		t.Errorf("nach Bestätigung noch %d Items", len(p2.Items))
	}
	// Rückwärts setzt nichts zurück.
	if code := ack(t, srv, tokA, map[string]int64{"up_to_id": 1}); code != http.StatusNoContent {
		t.Fatalf("ack rückwärts: status %d", code)
	}
	if p3 := pending(t, srv, tokA); len(p3.Items) != 0 {
		t.Errorf("Bestätigung wurde zurückgesetzt")
	}
}

func TestPendingResults_AnzeigeSchalterUndFremdeSicht(t *testing.T) {
	srv, c := resultsServer(t)
	tokB := testutil.Token(t, c.playerB, "standard", []string{"spieler"})
	p := pending(t, srv, tokB)
	if len(p.Items) != 2 || p.Items[0].Scope != "club" {
		t.Fatalf("Spieler B: %+v, want 2 Vereins-Items", p.Items)
	}
	for _, it := range p.Items {
		if !strings.HasPrefix(it.URL, "/staffeln?staffel=") {
			t.Errorf("Vereins-Item %s verlinkt %q, want Staffel", it.Kind, it.URL)
		}
	}
	if _, err := c.db.Exec(`INSERT INTO notification_preferences (user_id, category, display_enabled) VALUES (?, 'ergebnisse_verein', 0)`, c.playerB); err != nil {
		t.Fatal(err)
	}
	if p := pending(t, srv, tokB); len(p.Items) != 0 || p.LatestID == 0 {
		t.Errorf("Anzeige aus: Items = %d, LatestID = %d; want 0 Items, LatestID gesetzt", len(p.Items), p.LatestID)
	}
}

func TestPendingResults_AeltereVerfallen(t *testing.T) {
	srv, c := resultsServer(t)
	if _, err := c.db.Exec(`UPDATE result_announcements SET created_at = datetime('now', '-49 hours')`); err != nil {
		t.Fatal(err)
	}
	tokA := testutil.Token(t, c.playerA, "standard", []string{"spieler"})
	if p := pending(t, srv, tokA); len(p.Items) != 0 {
		t.Errorf("Items = %d, want 0 (älter als 48 h)", len(p.Items))
	}
}

func TestAckResults_Fehlerfaelle(t *testing.T) {
	srv, c := resultsServer(t)
	tokA := testutil.Token(t, c.playerA, "standard", []string{"spieler"})
	for _, body := range []any{map[string]int64{"up_to_id": 0}, map[string]int64{"up_to_id": -3}, "kaputt"} {
		if code := ack(t, srv, tokA, body); code != http.StatusBadRequest {
			t.Errorf("ack(%v) = %d, want 400", body, code)
		}
	}
	if code := ack(t, srv, "", map[string]int64{"up_to_id": 1}); code != http.StatusUnauthorized {
		t.Errorf("ack ohne Token = %d, want 401", code)
	}
	res := testutil.Get(t, srv, "/api/game-results/pending", "")
	res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Errorf("pending ohne Token = %d, want 401", res.StatusCode)
	}
	// Eine ID jenseits aller Meldungen wird gekappt: künftige bleiben offen.
	if code := ack(t, srv, tokA, map[string]int64{"up_to_id": 1 << 40}); code != http.StatusNoContent {
		t.Fatalf("ack groß: %d", code)
	}
	var last int64
	c.db.QueryRow(`SELECT last_id FROM game_result_acks WHERE user_id = ?`, c.playerA).Scan(&last)
	var maxID int64
	c.db.QueryRow(`SELECT MAX(id) FROM result_announcements`).Scan(&maxID)
	if last != maxID {
		t.Errorf("last_id = %d, want gekappt auf %d", last, maxID)
	}
}
