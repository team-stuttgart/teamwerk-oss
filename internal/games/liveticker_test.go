package games

import (
	"context"
	"strings"
	"testing"
	"time"

	appconfig "github.com/team-stuttgart/teamwerk-oss/internal/config"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
	"github.com/team-stuttgart/teamwerk-oss/internal/timez"
)

func TestLiveTickerURL(t *testing.T) {
	db := testutil.NewDB(t)
	seasonID := testutil.CreateSeason(t, db, "26/27")
	teamID := testutil.CreateTeam(t, db, "Männer 2")
	gameID := testutil.CreateGame(t, db, seasonID, teamID, "2026-10-25") // Anwurf 18:00
	staffel, err := db.Exec(`INSERT INTO bwhv_staffeln (season_id, code, org_id) VALUES (?, 'X', 216)`, seasonID)
	if err != nil {
		t.Fatal(err)
	}
	sid, _ := staffel.LastInsertId()
	setToken := func(tok string) {
		t.Helper()
		if _, err := db.Exec(`DELETE FROM bwhv_games`); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO bwhv_games (staffel_id, game_no, game_id, date, ticker_token)
			VALUES (?, '1', ?, '2026-10-25', ?)`, sid, gameID, tok); err != nil {
			t.Fatal(err)
		}
	}
	at := func(clock string) time.Time { return timez.ParseDT("2026-10-25", clock, timez.Berlin()) }
	handler := func(homepage, clock string) *Handler {
		return &Handler{db: db, cfg: &appconfig.Config{ClubHomepageURL: homepage}, now: func() time.Time { return at(clock) }}
	}
	get := func(h *Handler) string {
		return h.liveTickerURL(context.Background(), gameID, "2026-10-25T00:00:00Z", "18:00")
	}

	setToken("abc 123")
	if got := get(handler("https://example.org/", "18:30")); got != "https://example.org/liveticker?token=abc+123" {
		t.Errorf("laufendes Spiel: %q", got)
	}
	for name, h := range map[string]*Handler{
		"vor Anwurf":        handler("https://example.org", "17:59"),
		"sechs Stunden her": handler("https://example.org", "00:30"),
		"ohne Homepage":     handler("", "18:30"),
	} {
		if name == "sechs Stunden her" {
			h.now = func() time.Time { return at("18:00").Add(6*time.Hour + time.Minute) }
		}
		if got := get(h); got != "" {
			t.Errorf("%s: %q, want leer", name, got)
		}
	}
	if got := (&Handler{db: db, now: func() time.Time { return at("18:30") }}).liveTickerURL(context.Background(), gameID, "2026-10-25", "18:00"); got != "" {
		t.Errorf("ohne Konfiguration: %q, want leer", got)
	}

	setToken("")
	if got := get(handler("https://example.org", "18:30")); got != "" {
		t.Errorf("ohne Token: %q, want leer", got)
	}
	if got := get(handler("https://example.org", "18:30")); strings.Contains(got, "token=") {
		t.Errorf("Link ohne Token: %q", got)
	}
}
