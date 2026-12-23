package gamestats

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/team-stuttgart/teamwerk-oss/internal/bwhv"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

const (
	tickerHalf = `{"game_time":1500,"message":"Spielstand 14:12 1. Halbzeit","home_score":14,"guest_score":12}`
	tickerEnd  = `{"game_time":3000,"message":"Spielstand 28:24 2. Halbzeit","home_score":28,"guest_score":24}`
)

// tickerServer liefert die Meldungen, die der Test vorgibt (oder einen Fehler).
func tickerServer(t *testing.T, body *atomic.Value, status *atomic.Int32) *bwhv.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if st := int(status.Load()); st != 0 && st != 200 {
			http.Error(w, "weg", st)
			return
		}
		_, _ = w.Write([]byte(body.Load().(string)))
	}))
	t.Cleanup(srv.Close)
	return bwhv.NewClientWithBase(srv.URL)
}

func TestTickerStep(t *testing.T) {
	fixClock(t, "2026-09-19T18:00:00+02:00")
	setup := func(t *testing.T, token string, home, guest *int) (*Store, *atomic.Value, *atomic.Int32, *bwhv.Client, int) {
		t.Helper()
		db, s, seasonID, staffelID := newStaffel(t)
		teamID := testutil.CreateTeam(t, db, "Männer 2")
		ownGame(t, db, seasonID, teamID, "2026-09-19", "1", true)
		g := bwhv.Game{GameNo: "1", Date: "2026-09-19", Time: "16:00", HomeTeam: "Wir 2", GuestTeam: "TV A",
			HomeGoals: home, GuestGoals: guest, Token: token}
		if _, err := s.SaveSchedule(context.Background(), staffelID, &bwhv.Schedule{Games: []bwhv.Game{g}}); err != nil {
			t.Fatal(err)
		}
		var body atomic.Value
		var status atomic.Int32
		body.Store("[" + tickerHalf + "," + tickerEnd + "]")
		return s, &body, &status, tickerServer(t, &body, &status), staffelID
	}
	count := func(s *Store) int {
		var n int
		if err := s.db.QueryRow(`SELECT COUNT(*) FROM result_announcements WHERE kind = 'result'`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	now := at(t, "2026-09-19", "17:30")

	t.Run("Spielende nach Halbzeit meldet ohne Spielbericht", func(t *testing.T) {
		s, _, _, c, _ := setup(t, "tok", intp(28), intp(24))
		if n := s.TickerStep(context.Background(), c, now); n != 1 || count(s) != 1 {
			t.Fatalf("Meldungen = %d (%d in der DB), want 1", n, count(s))
		}
		if n := s.TickerStep(context.Background(), c, now); n != 0 || count(s) != 1 {
			t.Errorf("zweiter Tick: %d neue, %d gesamt, want 0 und 1", n, count(s))
		}
	})
	t.Run("später folgender Spielbericht meldet nicht doppelt", func(t *testing.T) {
		s, _, _, c, staffelID := setup(t, "tok", intp(28), intp(24))
		s.TickerStep(context.Background(), c, now)
		g := bwhv.Game{GameNo: "1", SGID: "77", Date: "2026-09-19", Time: "16:00", HomeTeam: "Wir 2", GuestTeam: "TV A",
			HomeGoals: intp(28), GuestGoals: intp(24)}
		if _, err := s.SaveSchedule(context.Background(), staffelID, &bwhv.Schedule{Games: []bwhv.Game{g}}); err != nil {
			t.Fatal(err)
		}
		if count(s) != 1 {
			t.Errorf("Meldungen = %d, want 1", count(s))
		}
	})
	t.Run("nur Halbzeit meldet nicht", func(t *testing.T) {
		s, body, _, c, _ := setup(t, "tok", intp(14), intp(12))
		body.Store("[" + tickerHalf + "]")
		if n := s.TickerStep(context.Background(), c, now); n != 0 || count(s) != 0 {
			t.Errorf("Meldungen = %d, want 0", n)
		}
	})
	// Der Spielplan hinkt hinterher oder ist gedrosselt (25.10.2026: gespeichert
	// 16:7, Ticker-Ende 45:26): der Ticker gilt, sein Endstand wird übernommen.
	t.Run("veralteter Stand: Ticker-Endstand gilt", func(t *testing.T) {
		s, _, _, c, _ := setup(t, "tok", intp(16), intp(7))
		if n := s.TickerStep(context.Background(), c, now); n != 1 || count(s) != 1 {
			t.Fatalf("Meldungen = %d, want 1", n)
		}
		var h, g int
		if err := s.db.QueryRow(`SELECT home_goals, guest_goals FROM bwhv_games`).Scan(&h, &g); err != nil {
			t.Fatal(err)
		}
		if h != 28 || g != 24 {
			t.Errorf("gespeicherter Stand = %d:%d, want 28:24 aus dem Ticker", h, g)
		}
	})
	t.Run("Ticker-Fehler ist kein Spielende", func(t *testing.T) {
		s, _, status, c, _ := setup(t, "tok", intp(28), intp(24))
		status.Store(502)
		if n := s.TickerStep(context.Background(), c, now); n != 0 || count(s) != 0 {
			t.Errorf("Meldungen = %d, want 0", n)
		}
	})
	t.Run("ohne Token kein Abruf", func(t *testing.T) {
		s, _, _, c, _ := setup(t, "", intp(28), intp(24))
		if n := s.TickerStep(context.Background(), c, now); n != 0 || count(s) != 0 {
			t.Errorf("Meldungen = %d, want 0", n)
		}
	})
	t.Run("vor Anwurf kein Abruf", func(t *testing.T) {
		s, _, _, c, _ := setup(t, "tok", intp(28), intp(24))
		if n := s.TickerStep(context.Background(), c, at(t, "2026-09-19", "15:50")); n != 0 {
			t.Errorf("Meldungen = %d, want 0", n)
		}
	})
}

func TestTickerStep_Diagnose(t *testing.T) {
	fixClock(t, "2026-09-19T18:00:00+02:00")
	db, s, seasonID, staffelID := newStaffel(t)
	teamID := testutil.CreateTeam(t, db, "Männer 2")
	ownGame(t, db, seasonID, teamID, "2026-09-19", "1", true)
	save := func(token string, h, g *int) {
		t.Helper()
		game := bwhv.Game{GameNo: "1", Date: "2026-09-19", Time: "16:00", HomeTeam: "Wir 2", GuestTeam: "TV A",
			HomeGoals: h, GuestGoals: g, Token: token}
		if _, err := s.SaveSchedule(context.Background(), staffelID, &bwhv.Schedule{Games: []bwhv.Game{game}}); err != nil {
			t.Fatal(err)
		}
	}
	save("tok", intp(14), intp(12))
	dir := t.TempDir()
	s.SetTickerDiagDir(dir)

	var body atomic.Value
	var status atomic.Int32
	body.Store("[" + tickerHalf + "]")
	c := tickerServer(t, &body, &status)
	now := at(t, "2026-09-19", "17:00")

	lines := func() []diagLine {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(dir, "2026-09-19_1.jsonl"))
		if err != nil {
			t.Fatalf("keine Aufzeichnung: %v", err)
		}
		var out []diagLine
		for _, raw := range strings.Split(strings.TrimSpace(string(b)), "\n") {
			var l diagLine
			if err := json.Unmarshal([]byte(raw), &l); err != nil {
				t.Fatal(err)
			}
			out = append(out, l)
		}
		return out
	}

	s.TickerStep(context.Background(), c, now)
	s.TickerStep(context.Background(), c, now.Add(time.Minute)) // unverändert: keine zweite Zeile
	if got := lines(); len(got) != 1 || got[0].Decision != decNotFinished || got[0].Count != 1 || got[0].Tail[0].Message == "" {
		t.Fatalf("Aufzeichnung = %+v, want eine Zeile kein_ende mit Meldung", got)
	}

	body.Store("[" + tickerHalf + "," + tickerEnd + "]")
	save("tok", intp(28), intp(24))
	s.TickerStep(context.Background(), c, now.Add(2*time.Minute))
	got := lines()
	if len(got) != 2 || got[1].Decision != decAnnounced || got[1].Ticker == nil || *got[1].Ticker != [2]int{28, 24} ||
		got[1].Stored == nil || *got[1].Stored != [2]int{28, 24} {
		t.Fatalf("Aufzeichnung = %+v, want zweite Zeile ende_gemeldet mit Ticker- und gespeichertem Stand", got)
	}
}
