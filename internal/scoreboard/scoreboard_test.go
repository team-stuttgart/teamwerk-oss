package scoreboard_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil/prodserver"
)

// fx: ein Trainingsspiel heute mit Zeitnehmer-Dienst, Trainer, Spieler und Fremdem.
type fx struct {
	t        *testing.T
	db       *sql.DB
	srv      *httptest.Server
	gameID   int
	seasonID int
	teamID   int
	kaderID  int

	timer, trainer, player, outsider, admin      int // User-IDs
	tTimer, tTrainer, tPlayer, tOutsider, tAdmin string
}

func today() string { return time.Now().Format("2006-01-02") }

func newFX(t *testing.T, date string) *fx {
	t.Helper()
	db := testutil.NewDB(t)
	f := &fx{t: t, db: db}
	f.seasonID = testutil.CreateSeason(t, db, "2026/27")
	f.teamID = testutil.CreateTeam(t, db, "Herren 1")
	f.kaderID = testutil.CreateKader(t, db, f.teamID, f.seasonID)
	f.gameID = testutil.CreateGame(t, db, f.seasonID, f.teamID, date)
	f.exec(`UPDATE games SET is_training = 1, opponent = 'Auswahl A-Jugend' WHERE id = ?`, f.gameID)

	// Zeitnehmer: Mitglied im Kader und mit Dienst-Zuweisung am Spiel.
	f.timer = testutil.CreateUser(t, db, "standard")
	timerMember := testutil.CreateMember(t, db, f.timer)
	testutil.AddKaderMember(t, db, f.kaderID, timerMember)
	dt := testutil.CreateDutyType(t, db, "Zeitnehmer", 1.0)
	f.exec(`UPDATE duty_types SET grants_scoreboard = 1 WHERE id = ?`, dt)
	slot := testutil.CreateDutySlot(t, db, dt, f.seasonID, f.teamID, f.gameID, date)
	f.exec(`INSERT INTO duty_assignments (duty_slot_id, user_id, status) VALUES (?, ?, 'assigned')`, slot, f.timer)

	// Trainer des Kaders (ohne Dienst).
	f.trainer = testutil.CreateUser(t, db, "standard")
	trainerMember := testutil.CreateMember(t, db, f.trainer)
	testutil.AddClubFunction(t, db, trainerMember, "trainer")
	testutil.AddKaderTrainer(t, db, f.kaderID, trainerMember)

	// Spieler des Kaders: sieht, bedient nicht.
	f.player = testutil.CreateUser(t, db, "standard")
	testutil.AddKaderMember(t, db, f.kaderID, testutil.CreateMember(t, db, f.player))

	f.outsider = testutil.CreateUser(t, db, "standard")
	testutil.CreateMember(t, db, f.outsider)
	f.admin = testutil.CreateUser(t, db, "admin")

	f.srv = prodserver.New(t, db)
	f.tTimer = testutil.Token(t, f.timer, "standard", nil)
	f.tTrainer = testutil.DBToken(t, db, f.trainer)
	f.tPlayer = testutil.Token(t, f.player, "standard", nil)
	f.tOutsider = testutil.Token(t, f.outsider, "standard", nil)
	f.tAdmin = testutil.Token(t, f.admin, "admin", nil)
	return f
}

func (f *fx) exec(q string, args ...any) {
	f.t.Helper()
	if _, err := f.db.Exec(q, args...); err != nil {
		f.t.Fatalf("exec %q: %v", q, err)
	}
}

type periodView struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Minutes  *int   `json:"minutes"`
	Home     int    `json:"home"`
	Away     int    `json:"away"`
	Position int    `json:"position"`
}

type sideView struct {
	Score          int `json:"score"`
	SevenMGoals    int `json:"seven_m_goals"`
	SevenMAttempts int `json:"seven_m_attempts"`
	Yellow         int `json:"yellow"`
	TwoMin         int `json:"two_min"`
	Red            int `json:"red"`
	Blue           int `json:"blue"`
	Timeouts       int `json:"timeouts"`
}

type view struct {
	Exists          bool         `json:"exists"`
	Closed          bool         `json:"closed"`
	CanOperate      bool         `json:"can_operate"`
	CanTakeOver     bool         `json:"can_take_over"`
	HomeName        string       `json:"home_name"`
	AwayName        string       `json:"away_name"`
	Periods         []periodView `json:"periods"`
	CurrentPeriodID *int         `json:"current_period_id"`
	ClockSec        int          `json:"clock_sec"`
	ClockRunning    bool         `json:"clock_running"`
	Home            sideView     `json:"home"`
	Away            sideView     `json:"away"`
	Events          []struct {
		ID     int    `json:"id"`
		Kind   string `json:"kind"`
		Undone bool   `json:"undone"`
	} `json:"events"`
	Operator *struct {
		UserID int  `json:"user_id"`
		Mine   bool `json:"mine"`
		Active bool `json:"active"`
	} `json:"operator"`
}

func (f *fx) path(suffix string) string {
	return fmt.Sprintf("/api/games/%d/scoreboard%s", f.gameID, suffix)
}

func decode(t *testing.T, res *http.Response) view {
	t.Helper()
	defer res.Body.Close()
	var v view
	if err := json.NewDecoder(res.Body).Decode(&v); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return v
}

// expireLock lässt die Schreibsperre des Bedieners ablaufen.
func (f *fx) expireLock() {
	f.t.Helper()
	old := time.Now().UTC().Add(-11 * time.Minute).Format("2006-01-02 15:04:05")
	f.exec(`UPDATE game_scoreboards SET operator_seen_at = ? WHERE game_id = ?`, old, f.gameID)
}

func (f *fx) status(res *http.Response) int {
	res.Body.Close()
	return res.StatusCode
}

var threeThirds = map[string]any{"periods": []map[string]any{
	{"name": "Drittel 1", "minutes": 20}, {"name": "Drittel 2", "minutes": 20}, {"name": "Drittel 3", "minutes": 20},
}}

// setup richtet die Tafel als Zeitnehmer ein und liefert den Zustand.
func (f *fx) setup() view {
	f.t.Helper()
	res := testutil.Put(f.t, f.srv, f.path(""), f.tTimer, threeThirds)
	if res.StatusCode != http.StatusOK {
		f.t.Fatalf("setup: %d", res.StatusCode)
	}
	return decode(f.t, res)
}

func (f *fx) event(token, side, kind string) (int, view) {
	f.t.Helper()
	res := testutil.Post(f.t, f.srv, f.path("/events"), token, map[string]any{"side": side, "kind": kind})
	code := res.StatusCode
	if code != http.StatusCreated {
		res.Body.Close()
		return code, view{}
	}
	return code, decode(f.t, res)
}

func TestScoreboard_NurAnTrainingsspielen(t *testing.T) {
	f := newFX(t, today())
	f.exec(`UPDATE games SET is_training = 0 WHERE id = ?`, f.gameID)
	if code := f.status(testutil.Get(t, f.srv, f.path(""), f.tAdmin)); code != http.StatusNotFound {
		t.Errorf("GET an normalem Spiel: %d, erwartet 404", code)
	}
	if code := f.status(testutil.Put(t, f.srv, f.path(""), f.tAdmin, threeThirds)); code != http.StatusNotFound {
		t.Errorf("PUT an normalem Spiel: %d, erwartet 404", code)
	}
}

func TestScoreboard_EinrichtenMitVorbelegungUndAbschnitten(t *testing.T) {
	f := newFX(t, today())

	// Vor dem Einrichten: exists=false, Namen aus dem Termin (Heimspiel).
	pre := decode(t, testutil.Get(t, f.srv, f.path(""), f.tTimer))
	if pre.Exists || !pre.CanOperate || pre.HomeName == "" || pre.AwayName != "Auswahl A-Jugend" {
		t.Fatalf("vorher: %+v", pre)
	}

	v := f.setup()
	if !v.Exists || len(v.Periods) != 3 || v.Periods[0].Name != "Drittel 1" || *v.Periods[2].Minutes != 20 {
		t.Fatalf("Abschnitte: %+v", v.Periods)
	}
	if v.CurrentPeriodID == nil || *v.CurrentPeriodID != v.Periods[0].ID {
		t.Errorf("aktueller Abschnitt = %v, erwartet der erste", v.CurrentPeriodID)
	}
	if v.AwayName != "Auswahl A-Jugend" {
		t.Errorf("Gastname = %q", v.AwayName)
	}

	// Abschnitt hinzufügen (Liste mit ids + neuer), Namen ändern.
	body := map[string]any{"away_name": "Gäste", "periods": []map[string]any{
		{"id": v.Periods[0].ID, "name": "Drittel 1", "minutes": 20},
		{"id": v.Periods[1].ID, "name": "Drittel 2", "minutes": 20},
		{"id": v.Periods[2].ID, "name": "Drittel 3", "minutes": 20},
		{"name": "Verlängerung", "minutes": nil},
	}}
	v2 := decode(t, testutil.Put(t, f.srv, f.path(""), f.tTimer, body))
	if len(v2.Periods) != 4 || v2.Periods[3].Name != "Verlängerung" || v2.Periods[3].Minutes != nil || v2.AwayName != "Gäste" {
		t.Errorf("nach dem Hinzufügen: %+v", v2)
	}
}

func TestScoreboard_Validierung(t *testing.T) {
	f := newFX(t, today())
	cases := map[string]map[string]any{
		"keine Abschnitte beim Einrichten": {"home_name": "X"},
		"leere Liste":                      {"periods": []map[string]any{}},
		"negative Dauer":                   {"periods": []map[string]any{{"name": "A", "minutes": -5}}},
		"Dauer null":                       {"periods": []map[string]any{{"name": "A", "minutes": 0}}},
		"leerer Name":                      {"periods": []map[string]any{{"name": "  ", "minutes": 10}}},
		"leerer Heimname":                  {"home_name": " ", "periods": []map[string]any{{"name": "A", "minutes": 10}}},
	}
	for name, body := range cases {
		if code := f.status(testutil.Put(t, f.srv, f.path(""), f.tTimer, body)); code != http.StatusBadRequest {
			t.Errorf("%s: %d, erwartet 400", name, code)
		}
	}
	var n int
	f.db.QueryRow(`SELECT COUNT(*) FROM game_scoreboards`).Scan(&n)
	if n != 0 {
		t.Errorf("%d Tafeln nach ungültigen Eingaben, erwartet 0", n)
	}
}

func TestScoreboard_Bedienrecht(t *testing.T) {
	f := newFX(t, today())
	f.setup()

	// Zeitnehmer darf; Trainer ohne Dienst darf (Notausgang); Spieler nicht (403); Fremder sieht nichts (404).
	if code, _ := f.event(f.tTimer, "home", "goal"); code != http.StatusCreated {
		t.Errorf("Zeitnehmer: %d", code)
	}
	f.expireLock() // Sperre des Zeitnehmers läuft ab, damit der Trainer schreiben kann
	if code, _ := f.event(f.tTrainer, "home", "goal"); code != http.StatusCreated {
		t.Errorf("Trainer ohne Dienst: %d, erwartet 201", code)
	}
	if code, _ := f.event(f.tPlayer, "home", "goal"); code != http.StatusForbidden {
		t.Errorf("Spieler: %d, erwartet 403", code)
	}
	if code, _ := f.event(f.tOutsider, "home", "goal"); code != http.StatusNotFound {
		t.Errorf("Fremder: %d, erwartet 404", code)
	}
	var n int
	f.db.QueryRow(`SELECT COUNT(*) FROM scoreboard_events`).Scan(&n)
	if n != 2 {
		t.Errorf("%d Ereignisse, erwartet 2 (nur Zeitnehmer und Trainer)", n)
	}
}

func TestScoreboard_LesenOhneBedienrecht(t *testing.T) {
	f := newFX(t, today())
	f.setup()
	f.event(f.tTimer, "away", "goal")

	v := decode(t, testutil.Get(t, f.srv, f.path(""), f.tPlayer))
	if v.CanOperate || v.Away.Score != 1 || !v.Exists {
		t.Errorf("Spieler-Sicht: %+v", v)
	}
	if code := f.status(testutil.Get(t, f.srv, f.path(""), f.tOutsider)); code != http.StatusNotFound {
		t.Errorf("Fremder: %d, erwartet 404", code)
	}
	// can_operate für den Trainer ohne Dienst und den Zeitnehmer (Frontend zeigt danach die Bedienung).
	for name, tok := range map[string]string{"Trainer": f.tTrainer, "Zeitnehmer": f.tTimer, "admin": f.tAdmin} {
		if !decode(t, testutil.Get(t, f.srv, f.path(""), tok)).CanOperate {
			t.Errorf("%s: can_operate = false, erwartet true", name)
		}
	}
}

func TestScoreboard_DienstAmAnderenSpielGiltNicht(t *testing.T) {
	f := newFX(t, today())
	f.setup()
	other := testutil.CreateGame(t, f.db, f.seasonID, f.teamID, today())
	f.exec(`UPDATE games SET is_training = 1 WHERE id = ?`, other)
	res := testutil.Put(t, f.srv, fmt.Sprintf("/api/games/%d/scoreboard", other), f.tTimer, threeThirds)
	if code := f.status(res); code != http.StatusForbidden {
		t.Errorf("Zeitnehmer an Spiel ohne seinen Dienst: %d, erwartet 403", code)
	}
}

func TestScoreboard_EreignisseUndStand(t *testing.T) {
	f := newFX(t, today())
	f.setup()

	for _, e := range []struct{ side, kind string }{
		{"home", "goal"}, {"home", "seven_m_goal"}, {"home", "seven_m_miss"},
		{"away", "goal"}, {"away", "yellow"}, {"away", "two_min"}, {"home", "red"}, {"home", "blue"}, {"away", "timeout"},
	} {
		if code, _ := f.event(f.tTimer, e.side, e.kind); code != http.StatusCreated {
			t.Fatalf("%s/%s: %d", e.side, e.kind, code)
		}
	}
	v := decode(t, testutil.Get(t, f.srv, f.path(""), f.tPlayer))
	if v.Home.Score != 2 || v.Home.SevenMGoals != 1 || v.Home.SevenMAttempts != 2 {
		t.Errorf("Heim: %+v (Stand 2: Tor + 7m getroffen; 7m 1/2)", v.Home)
	}
	if v.Away.Score != 1 || v.Away.Yellow != 1 || v.Away.TwoMin != 1 || v.Away.Timeouts != 1 || v.Home.Red != 1 || v.Home.Blue != 1 {
		t.Errorf("Gast/Karten: %+v / %+v", v.Away, v.Home)
	}
	if v.Periods[0].Home != 2 || v.Periods[0].Away != 1 {
		t.Errorf("Abschnittsstand: %d:%d, erwartet 2:1", v.Periods[0].Home, v.Periods[0].Away)
	}
}

func TestScoreboard_UngueltigeEreignisse(t *testing.T) {
	f := newFX(t, today())
	f.setup()
	for _, b := range []map[string]any{
		{"side": "mitte", "kind": "goal"}, {"side": "home", "kind": "gruene_karte"},
		{"side": "home", "kind": "goal", "clock_sec": -1}, {"side": "home", "kind": "goal", "period_id": 999999},
	} {
		if code := f.status(testutil.Post(t, f.srv, f.path("/events"), f.tTimer, b)); code != http.StatusBadRequest {
			t.Errorf("%v: %d, erwartet 400", b, code)
		}
	}
	// Ohne Tafel: 409.
	g2 := testutil.CreateGame(t, f.db, f.seasonID, f.teamID, today())
	f.exec(`UPDATE games SET is_training = 1 WHERE id = ?`, g2)
	if code := f.status(testutil.Post(t, f.srv, fmt.Sprintf("/api/games/%d/scoreboard/events", g2), f.tAdmin,
		map[string]any{"side": "home", "kind": "goal"})); code != http.StatusConflict {
		t.Errorf("Ereignis ohne Tafel: %d, erwartet 409", code)
	}
}

func TestScoreboard_RueckgaengigNurDasJuengste(t *testing.T) {
	f := newFX(t, today())
	f.setup()
	f.event(f.tTimer, "home", "goal")
	_, v := f.event(f.tTimer, "home", "seven_m_goal")
	first, second := v.Events[0].ID, v.Events[1].ID

	del := func(id int) int {
		return f.status(testutil.Delete(t, f.srv, fmt.Sprintf("/api/games/%d/scoreboard/events/%d", f.gameID, id), f.tTimer))
	}
	if code := del(first); code != http.StatusConflict {
		t.Errorf("älteres Ereignis: %d, erwartet 409", code)
	}
	if code := del(second); code != http.StatusOK {
		t.Fatalf("jüngstes Ereignis: %d, erwartet 200", code)
	}
	after := decode(t, testutil.Get(t, f.srv, f.path(""), f.tPlayer))
	if after.Home.Score != 1 || after.Home.SevenMAttempts != 0 || !after.Events[1].Undone {
		t.Errorf("nach Rückgängig: %+v", after)
	}
	// Jetzt ist das erste das jüngste.
	if code := del(first); code != http.StatusOK {
		t.Errorf("nun jüngstes: %d", code)
	}
	if code := del(999999); code != http.StatusNotFound {
		t.Errorf("fremde id: %d, erwartet 404", code)
	}
}

func TestScoreboard_AbgeschlossenAmTagDanach(t *testing.T) {
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	f := newFX(t, today())
	f.setup()
	f.event(f.tTimer, "home", "goal")

	// Spiel rutscht auf gestern: jetzt abgeschlossen, auch für admin.
	f.exec(`UPDATE games SET date = ? WHERE id = ?`, yesterday, f.gameID)
	for name, tok := range map[string]string{"Zeitnehmer": f.tTimer, "admin": f.tAdmin} {
		if code, _ := f.event(tok, "home", "goal"); code != http.StatusConflict {
			t.Errorf("%s am Folgetag: %d, erwartet 409", name, code)
		}
	}
	if code := f.status(testutil.Put(t, f.srv, f.path(""), f.tAdmin, threeThirds)); code != http.StatusConflict {
		t.Errorf("PUT am Folgetag: %d, erwartet 409", code)
	}
	v := decode(t, testutil.Get(t, f.srv, f.path(""), f.tPlayer))
	if !v.Closed || v.Home.Score != 1 {
		t.Errorf("Lesesicht am Folgetag: closed=%v, Stand=%d, erwartet closed und Endstand 1", v.Closed, v.Home.Score)
	}
}

func TestScoreboard_NurEinBediener(t *testing.T) {
	f := newFX(t, today())
	f.setup() // Zeitnehmer hält die Sperre

	if code, _ := f.event(f.tTrainer, "home", "goal"); code != http.StatusConflict {
		t.Fatalf("zweiter Bediener: %d, erwartet 409", code)
	}
	v := decode(t, testutil.Get(t, f.srv, f.path(""), f.tTrainer))
	if v.Operator == nil || v.Operator.Mine || !v.Operator.Active || !v.CanTakeOver {
		t.Errorf("Sicht des Trainers: %+v takeover=%v", v.Operator, v.CanTakeOver)
	}

	// Übernahme: danach schreibt der Trainer, der bisherige Bediener bekommt 409.
	if code := f.status(testutil.Post(t, f.srv, f.path("/claim"), f.tTrainer, nil)); code != http.StatusOK {
		t.Fatalf("claim: %d", code)
	}
	if code, _ := f.event(f.tTrainer, "home", "goal"); code != http.StatusCreated {
		t.Errorf("Trainer nach Übernahme: %d", code)
	}
	if code, _ := f.event(f.tTimer, "home", "goal"); code != http.StatusConflict {
		t.Errorf("Zeitnehmer nach Übernahme: %d, erwartet 409", code)
	}
	// Spieler dürfen nicht übernehmen.
	if code := f.status(testutil.Post(t, f.srv, f.path("/claim"), f.tPlayer, nil)); code != http.StatusForbidden {
		t.Errorf("claim als Spieler: %d, erwartet 403", code)
	}
}

func TestScoreboard_SperreLaeuftAb(t *testing.T) {
	f := newFX(t, today())
	f.setup()
	f.expireLock()
	if code, _ := f.event(f.tTrainer, "home", "goal"); code != http.StatusCreated {
		t.Errorf("nach Ablauf der Sperre: %d, erwartet 201", code)
	}
	v := decode(t, testutil.Get(t, f.srv, f.path(""), f.tTimer))
	if v.Operator == nil || v.Operator.Mine {
		t.Errorf("Bediener nach Ablauf: %+v, erwartet der Trainer", v.Operator)
	}
}

func TestScoreboard_UhrUndAbschnitte(t *testing.T) {
	f := newFX(t, today())
	v := f.setup()
	clock := func(action string, sec *int) (int, view) {
		body := map[string]any{"action": action}
		if sec != nil {
			body["clock_sec"] = *sec
		}
		res := testutil.Post(t, f.srv, f.path("/clock"), f.tTimer, body)
		if res.StatusCode != http.StatusOK {
			res.Body.Close()
			return res.StatusCode, view{}
		}
		return res.StatusCode, decode(t, res)
	}
	if code, c := clock("start", nil); code != http.StatusOK || !c.ClockRunning {
		t.Fatalf("start: %d running=%v", code, c.ClockRunning)
	}
	sec := 754
	if code, c := clock("stop", &sec); code != http.StatusOK || c.ClockRunning || c.ClockSec != 754 {
		t.Fatalf("stop: %d running=%v sec=%d", code, c.ClockRunning, c.ClockSec)
	}
	code, c := clock("next", nil)
	if code != http.StatusOK || *c.CurrentPeriodID != v.Periods[1].ID || c.ClockSec != 0 {
		t.Fatalf("next: %d current=%v sec=%d", code, c.CurrentPeriodID, c.ClockSec)
	}
	// Ereignis landet im aktuellen Abschnitt.
	_, e := f.event(f.tTimer, "home", "goal")
	if e.Periods[1].Home != 1 || e.Periods[0].Home != 0 {
		t.Errorf("Tor im falschen Abschnitt: %+v", e.Periods)
	}
	clock("next", nil)
	if code, _ := clock("next", nil); code != http.StatusConflict {
		t.Errorf("next nach dem letzten Abschnitt: %d, erwartet 409", code)
	}
	if code, _ := clock("sprung", nil); code != http.StatusBadRequest {
		t.Errorf("unbekannte Aktion: %d, erwartet 400", code)
	}
}

func TestScoreboard_AbschnittMitEreignissenBleibt(t *testing.T) {
	f := newFX(t, today())
	v := f.setup()
	f.event(f.tTimer, "home", "goal") // im ersten Abschnitt

	ids := func(keep ...int) []map[string]any {
		var out []map[string]any
		for _, i := range keep {
			out = append(out, map[string]any{"id": v.Periods[i].ID, "name": v.Periods[i].Name, "minutes": 20})
		}
		return out
	}
	if code := f.status(testutil.Put(t, f.srv, f.path(""), f.tTimer, map[string]any{"periods": ids(1, 2)})); code != http.StatusConflict {
		t.Errorf("Abschnitt mit Ereignissen entfernen: %d, erwartet 409", code)
	}
	// Ohne Ereignisse darf er fallen, Reihenfolge ändern geht.
	if code := f.status(testutil.Put(t, f.srv, f.path(""), f.tTimer, map[string]any{"periods": ids(0, 2)})); code != http.StatusOK {
		t.Errorf("leeren Abschnitt entfernen: %d, erwartet 200", code)
	}
	if code := f.status(testutil.Put(t, f.srv, f.path(""), f.tTimer, map[string]any{"periods": ids(2, 0)})); code != http.StatusOK {
		t.Errorf("Reihenfolge ändern: %d, erwartet 200", code)
	}
	bad := []map[string]any{{"id": 999999, "name": "X", "minutes": 5}}
	if code := f.status(testutil.Put(t, f.srv, f.path(""), f.tTimer, map[string]any{"periods": bad})); code != http.StatusBadRequest {
		t.Errorf("fremde Abschnitts-id: %d, erwartet 400", code)
	}
}

func TestScoreboard_KeineBenachrichtigung(t *testing.T) {
	f := newFX(t, today())
	f.setup()
	f.event(f.tTimer, "home", "goal")
	f.event(f.tTimer, "away", "seven_m_goal")
	var n int
	f.db.QueryRow(`SELECT COUNT(*) FROM user_events`).Scan(&n)
	if n != 0 {
		t.Errorf("%d Event-Log-Einträge, erwartet 0 (kein Push/Chat des Stands)", n)
	}
}

func TestScoreboard_SpielLoeschenRaeumtAuf(t *testing.T) {
	f := newFX(t, today())
	f.setup()
	f.event(f.tTimer, "home", "goal")
	if code := f.status(testutil.Delete(t, f.srv, fmt.Sprintf("/api/games/%d", f.gameID), f.tAdmin)); code >= 300 {
		t.Fatalf("Spiel löschen: %d", code)
	}
	for _, table := range []string{"game_scoreboards", "scoreboard_periods", "scoreboard_events"} {
		var n int
		f.db.QueryRow(`SELECT COUNT(*) FROM ` + table).Scan(&n)
		if n != 0 {
			t.Errorf("%s: %d Zeilen nach dem Löschen des Spiels", table, n)
		}
	}
}

// Live-Sicht: die Zielgruppe der Änderungsmeldung umfasst die Spieler des Kaders
// und den Zeitnehmer, nicht aber Fremde.
func TestScoreboard_BroadcastZielgruppe(t *testing.T) {
	f := newFX(t, today())
	got := map[int]bool{}
	for _, id := range hub.NewAudience(f.db).GameAudience(context.Background(), f.gameID, f.timer) {
		got[id] = true
	}
	for name, id := range map[string]int{"Spieler": f.player, "Zeitnehmer": f.timer, "Trainer": f.trainer, "admin": f.admin} {
		if !got[id] {
			t.Errorf("%s (user %d) fehlt in der Zielgruppe %v", name, id, got)
		}
	}
	if got[f.outsider] {
		t.Errorf("Fremder in der Zielgruppe: %v", got)
	}
}

// Ein durch Geld abgelöster Dienst (cash_substitute) berechtigt nicht zur Bedienung.
func TestScoreboard_AbgeloesterDienstBedientNicht(t *testing.T) {
	f := newFX(t, today())
	f.setup()
	f.exec(`UPDATE duty_assignments SET status = 'cash_substitute' WHERE user_id = ?`, f.timer)
	f.expireLock()
	if code, _ := f.event(f.tTimer, "home", "goal"); code != http.StatusForbidden {
		t.Errorf("abgelöster Dienst: %d, erwartet 403", code)
	}
	if decode(t, testutil.Get(t, f.srv, f.path(""), f.tTimer)).CanOperate {
		t.Error("can_operate = true trotz abgelöstem Dienst")
	}
	f.exec(`UPDATE duty_assignments SET status = 'fulfilled' WHERE user_id = ?`, f.timer)
	if code, _ := f.event(f.tTimer, "home", "goal"); code != http.StatusCreated {
		t.Errorf("erfüllter Dienst: %d, erwartet 201", code)
	}
}

// Ohne Namen zeigt die Tafel „Zeitnehmer“, nie die E-Mail-Adresse des Bedieners.
func TestScoreboard_BedienerOhneNamenZeigtKeineEmail(t *testing.T) {
	f := newFX(t, today())
	f.exec(`UPDATE users SET first_name = '', last_name = '' WHERE id = ?`, f.timer)
	f.setup()
	res := testutil.Get(t, f.srv, f.path(""), f.tPlayer)
	defer res.Body.Close()
	var raw map[string]any
	json.NewDecoder(res.Body).Decode(&raw)
	op, _ := raw["operator"].(map[string]any)
	if op == nil || op["name"] != "Zeitnehmer" {
		t.Errorf("operator = %v, erwartet Name „Zeitnehmer“", op)
	}
	var email string
	f.db.QueryRow(`SELECT email FROM users WHERE id = ?`, f.timer).Scan(&email)
	if b, _ := json.Marshal(raw); email != "" && strings.Contains(string(b), email) {
		t.Errorf("Antwort enthält die E-Mail-Adresse %q", email)
	}
}
