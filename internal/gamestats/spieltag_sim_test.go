package gamestats

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/team-stuttgart/teamwerk-oss/internal/background"
	"github.com/team-stuttgart/teamwerk-oss/internal/bwhv"
	appconfig "github.com/team-stuttgart/teamwerk-oss/internal/config"
	"github.com/team-stuttgart/teamwerk-oss/internal/dashboard"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
	"github.com/team-stuttgart/teamwerk-oss/internal/timez"
)

// Simulation eines Spieltags im Minutentakt des Cron-Schedulers: ein eigenes
// Heimspiel (Anwurf 16:00), wie Handball4All es im Betrieb ausliefert.
//
// Spielplan (cmd=ps): gToken und Stand nur während der Halbzeiten, in der Pause
// beides leer; nach dem Abpfiff der Endstand, das Token einige Minuten später
// zurückgenommen; der Spielbericht (sGID) erst Stunden später.
// Ticker (if_ticker_data.php): die Meldungen bis zur simulierten Minute, mit
// „Spielstand … 1. Halbzeit“ als Pause und „Spielstand … 2. Halbzeit“ als Ende.
//
// Geprüft wird der ganze Weg, den ein Spieltag im Betrieb nimmt:
// runPollTick (Fälligkeit, Spielplan, Ticker, Versand) → result_announcements
// → user_events des Spielers → GET /api/dashboard (Karte Live-Ticker und
// Ereignisse).
type spieltag struct {
	day      string
	kickoff  time.Time
	mu       sync.Mutex
	now      time.Time
	schedule []byte // Fixture-Hülle des Spielplans
	// throttleFrom: ab dieser Spielminute antwortet if_g_json.php (Katalog,
	// Spielplan) mit HTTP 429, der Ticker nicht — so am 25.10.2026 ab Minute 24.
	// noThrottle schaltet das ab.
	throttleFrom int
	gRequests    int // Anfragen an if_g_json.php im laufenden Tick
}

const noThrottle = 1 << 20

// Ablauf in Minuten nach Anwurf.
const (
	simHalfEnd     = 30  // Pfiff zur Halbzeit
	simSecondStart = 40  // Wiederanpfiff
	simFinal       = 72  // Abpfiff (Nachspielzeit, Auszeiten)
	simTokenGone   = 80  // Handball4All nimmt das Token zurück
	simReport      = 150 // Spielbericht freigegeben (sGID)
)

func (s *spieltag) minute() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return int(s.now.Sub(s.kickoff).Minutes())
}

// score liefert den Stand zur Spielminute m (ein Heimtor alle 2, ein Gasttor
// alle 2,5 Spielminuten), Halbzeit 15:12, Endstand 28:24.
func simScore(m int) (int, int) {
	switch {
	case m < 0:
		return 0, 0
	case m >= simFinal:
		return 28, 24
	case m >= simSecondStart:
		played := m - simSecondStart
		return 15 + played*13/(simFinal-simSecondStart), 12 + played*12/(simFinal-simSecondStart)
	case m >= simHalfEnd:
		return 15, 12
	default:
		return m * 15 / simHalfEnd, m * 12 / simHalfEnd
	}
}

func (s *spieltag) game() map[string]any {
	m := s.minute()
	g := map[string]any{
		"gNo": "910001", "sGID": 0, "live": false, "gToken": "",
		"gDate": s.kickoff.Format("02.01.06"), "gTime": "16:00",
		"gGymnasiumNo": "4007", "gGymnasiumName": "Halle", "gGymnasiumTown": "Musterstadt",
		"gHomeTeam": "Wir 2", "gGuestTeam": "TV Musterbach",
		"gHomeGoals": " ", "gGuestGoals": " ", "gHomeGoals_1": " ", "gGuestGoals_1": " ",
	}
	running := (m >= 0 && m < simHalfEnd) || (m >= simSecondStart && m < simTokenGone)
	if running {
		g["gToken"], g["live"] = "simtok", true
	}
	if running || m >= simTokenGone {
		h, gg := simScore(m)
		g["gHomeGoals"], g["gGuestGoals"] = fmt.Sprint(h), fmt.Sprint(gg)
	}
	if m >= simSecondStart {
		g["gHomeGoals_1"], g["gGuestGoals_1"] = "15", "12"
	}
	if m >= simReport {
		g["sGID"] = "3509999"
	}
	return g
}

func (s *spieltag) ticker() []map[string]any {
	m := s.minute()
	var out []map[string]any
	lastH, lastG := 0, 0
	add := func(sec int, msg string, h, g int) {
		out = append(out, map[string]any{"game_time": sec, "message": msg, "home_score": h, "guest_score": g})
	}
	for min := 0; min <= m && min < simFinal; min++ {
		if min >= simHalfEnd && min < simSecondStart {
			continue
		}
		h, g := simScore(min)
		if h != lastH || g != lastG {
			add(min*60, fmt.Sprintf("Tor %d:%d", h, g), h, g)
			lastH, lastG = h, g
		}
		if min == simHalfEnd-1 {
			add(simHalfEnd*60, "Spielstand 15:12 1. Halbzeit", 15, 12)
		}
	}
	if m >= simFinal {
		add(simFinal*60, "Spielstand 28:24 2. Halbzeit", 28, 24)
		add(simFinal*60, "Spielzeit gestoppt", 28, 24)
	}
	return out
}

// throttled zählt eine Anfrage an if_g_json.php und meldet, ob sie gedrosselt wird.
func (s *spieltag) throttled() bool {
	m := s.minute()
	s.mu.Lock()
	s.gRequests++
	s.mu.Unlock()
	return m >= s.throttleFrom
}

func (s *spieltag) server(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "if_ticker_data.php"):
			if r.URL.Query().Get("token") != "simtok" || s.minute() >= simTokenGone {
				_, _ = w.Write([]byte("[]"))
				return
			}
			_ = json.NewEncoder(w).Encode(s.ticker())
		case strings.HasSuffix(r.URL.Path, "if_g_json.php") && s.throttled():
			http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
		case r.URL.Query().Get("cmd") == "ps":
			var env []map[string]any
			if err := json.Unmarshal(s.schedule, &env); err != nil {
				t.Errorf("Fixture: %v", err)
				return
			}
			content := env[0]["content"].(map[string]any)
			content["futureGames"] = map[string]any{"games": []any{s.game()}}
			_ = json.NewEncoder(w).Encode(env)
		default:
			name := "catalog_bw.json"
			if r.URL.Query().Get("o") == "251" {
				name = "catalog_srm.json"
			}
			b, err := os.ReadFile(filepath.Join("..", "bwhv", "testdata", name))
			if err != nil {
				t.Errorf("Fixture: %v", err)
				return
			}
			_, _ = w.Write(b)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

// simLog ist der beobachtete Zustand nach einem Tick.
type simLog struct {
	minute       int
	live         int    // Spiele in der Karte Live-Ticker
	liveURL      string // Link des ersten Spiels
	announced    bool   // result_announcements angelegt
	notified     bool   // versandt
	ereignis     string // Titel der Ergebnis-Meldung in den Ereignissen des Spielers
	resultEvents int
	gRequests    int // Anfragen an if_g_json.php in diesem Tick
}

func runSpieltag(t *testing.T, day string, throttleFrom int) []simLog {
	t.Helper()
	db, _, seasonID, _ := newStaffel(t)
	if _, err := db.Exec(`UPDATE seasons SET is_active = 1 WHERE id = ?`, seasonID); err != nil {
		t.Fatal(err)
	}
	teamID := testutil.CreateTeam(t, db, "Männer 2")
	kaderID := testutil.CreateKader(t, db, teamID, seasonID)
	if _, err := db.Exec(`UPDATE kader SET staffel = 'mB-RL-BW' WHERE id = ?`, kaderID); err != nil {
		t.Fatal(err)
	}
	player := testutil.CreateUser(t, db, "standard")
	testutil.AddKaderMember(t, db, kaderID, testutil.CreateMember(t, db, player))
	ownGame(t, db, seasonID, teamID, day, "910001", true)
	if _, err := db.Exec(`UPDATE games SET time = '16:00' WHERE external_id = '910001'`); err != nil {
		t.Fatal(err)
	}
	fixture, err := os.ReadFile(filepath.Join("..", "bwhv", "testdata", "schedule_mb_rl_bw.json"))
	if err != nil {
		t.Fatal(err)
	}
	sim := &spieltag{day: day, kickoff: timez.ParseDT(day, "16:00", timez.Berlin()), schedule: fixture,
		throttleFrom: throttleFrom}
	srv := sim.server(t)
	client := bwhv.NewClientWithBase(srv.URL)
	cfg := &appconfig.Config{BwhvReportDir: t.TempDir(), BwhvOrgID: 216}

	dash := dashboard.NewHandler(db)
	dash.SetLiveTicker("https://verein.example")
	dashSrv := testutil.NewServer(t, func(r chi.Router) { r.Get("/api/dashboard", dash.Get) })
	token := testutil.Token(t, player, "standard", []string{"spieler"})

	old := clock
	t.Cleanup(func() { clock = old })

	// 06:00: Katalog- und Spielplan-Lauf legt die Begegnung in bwhv_games;
	// erst daraus leitet sich das Ticker-Fenster ab.
	morning := timez.ParseDT(day, "06:00", timez.Berlin())
	clock = func() time.Time { return morning }
	sim.mu.Lock()
	sim.now = morning
	sim.mu.Unlock()
	runPollTick(db, cfg, client, morning)

	var out []simLog
	for now := sim.kickoff.Add(-10 * time.Minute); !now.After(sim.kickoff.Add(4 * time.Hour)); now = now.Add(time.Minute) {
		sim.mu.Lock()
		sim.now = now
		sim.gRequests = 0
		sim.mu.Unlock()
		tick := now
		clock = func() time.Time { return tick }
		dash.SetNow(func() time.Time { return tick })

		runPollTick(db, cfg, client, now)
		background.Wait()

		sim.mu.Lock()
		l := simLog{minute: int(now.Sub(sim.kickoff).Minutes()), gRequests: sim.gRequests}
		sim.mu.Unlock()
		var notified *string
		if err := db.QueryRow(`SELECT notified_at FROM result_announcements WHERE kind = 'result'`).Scan(&notified); err == nil {
			l.announced, l.notified = true, notified != nil
		}

		res := testutil.Get(t, dashSrv, "/api/dashboard", token)
		var body struct {
			LiveGames []struct {
				URL string `json:"url"`
			} `json:"liveGames"`
			Events []struct {
				Category string `json:"category"`
				Title    string `json:"title"`
			} `json:"events"`
		}
		if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		l.live = len(body.LiveGames)
		if l.live > 0 {
			l.liveURL = body.LiveGames[0].URL
		}
		for _, e := range body.Events {
			if e.Category == CategoryOwn {
				l.resultEvents++
				l.ereignis = e.Title
			}
		}
		out = append(out, l)
	}
	return out
}

func firstMinute(log []simLog, pred func(simLog) bool) int {
	for _, l := range log {
		if pred(l) {
			return l.minute
		}
	}
	return -999
}

func TestSpieltagSimulation(t *testing.T) {
	// Die Dashboard-Abfrage filtert grob gegen das echte Datum (DATE('now')),
	// deshalb spielt die Simulation am echten heutigen Tag.
	day := time.Now().In(timez.Berlin()).Format("2006-01-02")
	log := runSpieltag(t, day, noThrottle)
	checkMeldung(t, log)
	checkLiveKarte(t, log)
	checkLast(t, log)
}

// Nachbau des 25.10.2026 (Spiel 907134, Prod-Log): ab Minute 24 drosselt
// Handball4All Katalog und Spielplan mit HTTP 429, der Ticker läuft weiter.
// Vorher brach jeder Tick am leeren Katalog ab, bevor der Ticker gefragt wurde,
// und hielt die Drosselung mit rund zwölf Anfragen pro Minute selbst aufrecht;
// der eine durchgekommene Tick fand Ticker 45:26 gegen gespeichert 16:7 und
// meldete nicht. Jetzt: Meldung beim Abpfiff mit dem Ticker-Endstand.
func TestSpieltagSimulation_Drosselung(t *testing.T) {
	day := time.Now().In(timez.Berlin()).Format("2006-01-02")
	log := runSpieltag(t, day, 24)
	checkMeldung(t, log)
	checkLiveKarte(t, log)
	checkLast(t, log)
}

// checkLast: höchstens eine Anfrage je Tick an if_g_json.php, solange die
// Klassen-ID gespeichert ist — kein Katalog im Minutentakt.
func checkLast(t *testing.T, log []simLog) {
	t.Helper()
	for _, l := range log {
		if l.gRequests > 1 {
			t.Errorf("Minute %d: %d Anfragen an if_g_json.php, want höchstens 1", l.minute, l.gRequests)
		}
	}
}

func checkLiveKarte(t *testing.T, log []simLog) {
	t.Helper()

	// Karte Live-Ticker: Link nur während des Spiels, also ab Anwurf bis zum
	// erkannten Spielende (Ergebnis-Meldung), auch in der Halbzeitpause.
	for _, l := range log {
		wantLive := l.minute >= 0 && !l.announced
		if (l.live > 0) != wantLive {
			t.Errorf("Minute %d: %d laufende Spiele im Dashboard, want live=%v (Meldung angelegt: %v)",
				l.minute, l.live, wantLive, l.announced)
		}
		if l.live > 0 && l.liveURL != "https://verein.example/liveticker?token=simtok" {
			t.Errorf("Minute %d: Link %q", l.minute, l.liveURL)
		}
	}
}

// Am Tag der Zeitumstellung (25.10.2026, 03:00 → 02:00) liegen Datum und
// Anwurf in einer anderen UTC-Verschiebung als der Vortag. Die Meldung muss
// trotzdem mit dem Abpfiff kommen (die Karte hängt am echten Datum und wird
// hier nicht geprüft).
func TestSpieltagSimulation_Zeitumstellung(t *testing.T) {
	checkMeldung(t, runSpieltag(t, "2026-10-25", noThrottle))
}

func checkMeldung(t *testing.T, log []simLog) {
	t.Helper()
	announced := firstMinute(log, func(l simLog) bool { return l.announced })
	notified := firstMinute(log, func(l simLog) bool { return l.notified })
	ereignis := firstMinute(log, func(l simLog) bool { return l.resultEvents > 0 })
	t.Logf("Meldung angelegt: Minute %d, versandt: %d, in den Ereignissen: %d", announced, notified, ereignis)

	// Das Spielende kommt über den Ticker, nicht erst mit dem Spielbericht.
	if announced < simFinal || announced > simFinal+3 {
		t.Errorf("Ergebnis-Meldung in Minute %d angelegt, want kurz nach dem Abpfiff (%d)", announced, simFinal)
	}
	if notified != announced {
		t.Errorf("Meldung in Minute %d versandt, angelegt in %d — Versand im selben Tick erwartet", notified, announced)
	}
	if ereignis != announced {
		t.Errorf("Ereignis im Dashboard ab Minute %d, want %d", ereignis, announced)
	}
	last := log[len(log)-1]
	if last.resultEvents != 1 || !strings.HasSuffix(last.ereignis, "28:24") {
		t.Errorf("Ereignisse am Ende: %d, Titel %q, want genau eine Meldung mit 28:24", last.resultEvents, last.ereignis)
	}
}
