package dutynudge

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	appconfig "github.com/team-stuttgart/teamwerk-oss/internal/config"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
	"github.com/team-stuttgart/teamwerk-oss/internal/timez"
)

// world ist ein Verein mit einer Mannschaft (zwei Kinder im Kader), einem
// Elternteil des ersten Kindes und einem Heimspiel samt freiem Dienst.
type world struct {
	t        *testing.T
	db       *sql.DB
	season   int
	team     int
	kader    int
	dutyType int
	parent   int
	kid      int
	other    int
}

func offset(n int) string {
	return time.Now().In(timez.Berlin()).AddDate(0, 0, n).Format("2006-01-02")
}

func newWorld(t *testing.T) *world {
	t.Helper()
	db := testutil.NewDB(t)
	w := &world{t: t, db: db}
	w.season = testutil.CreateSeason(t, db, "2026/27")
	w.team = testutil.CreateTeam(t, db, "mD1")
	w.kader = testutil.CreateKader(t, db, w.team, w.season)
	w.dutyType = testutil.CreateDutyType(t, db, "Kuchenverkauf", 2)
	w.parent = testutil.CreateUser(t, db, "standard")
	w.kid = testutil.CreateMember(t, db, 0)
	testutil.AddKaderMember(t, db, w.kader, w.kid)
	testutil.AddFamilyLink(t, db, w.parent, w.kid)
	w.other = testutil.CreateMember(t, db, 0)
	testutil.AddKaderMember(t, db, w.kader, w.other)
	w.exec(`UPDATE system_settings SET value = '1' WHERE key = 'dienst_motivation_aktiv'`)
	return w
}

func (w *world) exec(q string, args ...any) {
	w.t.Helper()
	if _, err := w.db.Exec(q, args...); err != nil {
		w.t.Fatalf("exec %q: %v", q, err)
	}
}

// homeGame legt ein Heimspiel in n Tagen mit einem freien Dienst (2 Plätze) an.
func (w *world) homeGame(days int) (gameID, slotID int) {
	w.t.Helper()
	gameID = testutil.CreateGame(w.t, w.db, w.season, w.team, offset(days))
	slotID = testutil.CreateDutySlot(w.t, w.db, w.dutyType, w.season, w.team, gameID, offset(days))
	w.exec(`UPDATE duty_slots SET team_id = NULL WHERE id = ?`, slotID)
	return gameID, slotID
}

func (w *world) run() int {
	w.t.Helper()
	n, err := Run(context.Background(), w.db, &appconfig.Config{}, time.Now())
	if err != nil {
		w.t.Fatalf("Run: %v", err)
	}
	return n
}

func (w *world) nudgeKinds(userID int) []string {
	w.t.Helper()
	rows, err := w.db.Query(`SELECT kind FROM duty_nudges WHERE user_id = ? ORDER BY id`, userID)
	if err != nil {
		w.t.Fatalf("nudges: %v", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var k string
		rows.Scan(&k)
		out = append(out, k)
	}
	return out
}

func TestRun_ElternteilUnterSchwelleWirdEingeladen(t *testing.T) {
	w := newWorld(t)
	w.homeGame(4)

	if n := w.run(); n != 1 {
		t.Fatalf("Run = %d, want 1", n)
	}
	if got := w.nudgeKinds(w.parent); len(got) != 1 || got[0] != KindEinladung {
		t.Errorf("Einladungen = %v, want [einladung]", got)
	}
	var title, body string
	if err := w.db.QueryRow(`SELECT title, body FROM user_events WHERE user_id = ? AND category = ?`, w.parent, Category).
		Scan(&title, &body); err != nil {
		t.Fatalf("kein Event-Log-Eintrag: %v", err)
	}
	if !strings.Contains(body, "Kuchenverkauf") || !strings.HasPrefix(title, "Hilfst du am ") {
		t.Errorf("Text = %q / %q", title, body)
	}
}

func TestRun_UeberDerSchwelleKeineEinladung(t *testing.T) {
	w := newWorld(t)
	_, slot := w.homeGame(4)
	// Soll 1 je Kind (2 Plätze / 2 Kinder); ein Eintrag des Elternteils reicht.
	w.exec(`INSERT INTO duty_assignments (duty_slot_id, user_id) VALUES (?, ?)`, slot, w.parent)
	w.exec(`UPDATE duty_slots SET slots_filled = 1 WHERE id = ?`, slot)

	if n := w.run(); n != 0 {
		t.Errorf("Run = %d, want 0", n)
	}
}

func TestRun_AusgenommeneFunktion(t *testing.T) {
	w := newWorld(t)
	w.homeGame(4)
	own := testutil.CreateMember(t, w.db, w.parent)
	testutil.AddClubFunction(t, w.db, own, "trainer")

	if n := w.run(); n != 0 {
		t.Errorf("Run = %d, want 0 (Trainer ausgenommen)", n)
	}
}

func TestRun_ErwachsenerSpielerAusgenommen(t *testing.T) {
	w := newWorld(t)
	w.homeGame(4)
	player := testutil.CreateUser(t, w.db, "standard")
	own := testutil.CreateMember(t, w.db, player)
	testutil.AddKaderMember(t, w.db, w.kader, own)
	testutil.AddClubFunction(t, w.db, own, "spieler")

	w.run()
	if got := w.nudgeKinds(player); len(got) != 0 {
		t.Errorf("Spieler eingeladen: %v", got)
	}
	if got := w.nudgeKinds(w.parent); len(got) != 1 {
		t.Errorf("Elternteil nicht eingeladen: %v", got)
	}
}

func TestRun_Mindestabstand(t *testing.T) {
	w := newWorld(t)
	w.homeGame(4)
	w.exec(`INSERT INTO duty_nudges (user_id, kind, dedup_key, created_at)
		VALUES (?, 'teamziel', 'alt', datetime('now', '-5 days'))`, w.parent)

	if n := w.run(); n != 0 {
		t.Errorf("Run = %d, want 0 (letzte Einladung vor 5 Tagen)", n)
	}
	w.exec(`UPDATE duty_nudges SET created_at = datetime('now', '-15 days')`)
	if n := w.run(); n != 1 {
		t.Errorf("Run nach Abstand = %d, want 1", n)
	}
}

func TestRun_KeinFreierDienst(t *testing.T) {
	w := newWorld(t)
	_, slot := w.homeGame(4)
	a, b := testutil.CreateUser(t, w.db, "standard"), testutil.CreateUser(t, w.db, "standard")
	w.exec(`INSERT INTO duty_assignments (duty_slot_id, user_id) VALUES (?, ?), (?, ?)`, slot, a, slot, b)
	w.exec(`UPDATE duty_slots SET slots_filled = slots_total WHERE id = ?`, slot)

	if n := w.run(); n != 0 {
		t.Errorf("Run = %d, want 0 (alles besetzt)", n)
	}
}

func TestRun_ZielgruppeOhneElternZaehltNicht(t *testing.T) {
	w := newWorld(t)
	_, slot := w.homeGame(4)
	w.exec(`UPDATE duty_slots SET audiences = '["trainer"]' WHERE id = ?`, slot)

	if n := w.run(); n != 0 {
		t.Errorf("Run = %d, want 0 (Dienst nur für eine Funktion)", n)
	}
}

func TestRun_GezieltBevorzugtEinladung(t *testing.T) {
	w := newWorld(t)
	w.homeGame(4)
	// Teamziel anwendbar machen: viele vergebene Plätze in der Saison.
	_, past := w.homeGame(-10)
	w.exec(`UPDATE duty_slots SET slots_total = 10, slots_filled = 10 WHERE id = ?`, past)

	w.run()
	if got := w.nudgeKinds(w.parent); len(got) != 1 || got[0] != KindEinladung {
		t.Errorf("Einladungen = %v, want [einladung]", got)
	}
}

func TestRun_NurTeamzielAktiviert(t *testing.T) {
	w := newWorld(t)
	w.homeGame(4)
	_, past := w.homeGame(-10)
	w.exec(`UPDATE duty_slots SET slots_total = 10, slots_filled = 10 WHERE id = ?`, past)
	w.exec(`UPDATE system_settings SET value = 'teamziel' WHERE key = 'dienst_motivation_varianten'`)

	w.run()
	if got := w.nudgeKinds(w.parent); len(got) != 1 || got[0] != KindTeamziel {
		t.Errorf("Einladungen = %v, want [teamziel]", got)
	}
	var body string
	w.db.QueryRow(`SELECT body FROM user_events WHERE user_id = ?`, w.parent).Scan(&body)
	if !strings.Contains(body, "Schon 10 von 12 Diensten") {
		t.Errorf("Teamziel-Text = %q", body)
	}
}

func TestRun_CountdownImFensterVorDemSpieltag(t *testing.T) {
	w := newWorld(t)
	w.homeGame(2)
	w.exec(`UPDATE system_settings SET value = 'countdown,teamziel' WHERE key = 'dienst_motivation_varianten'`)

	w.run()
	if got := w.nudgeKinds(w.parent); len(got) != 1 || got[0] != KindCountdown {
		t.Errorf("Einladungen = %v, want [countdown]", got)
	}
	var day string
	w.db.QueryRow(`SELECT day FROM duty_nudges WHERE user_id = ?`, w.parent).Scan(&day)
	if day != offset(2) {
		t.Errorf("day = %q, want %q", day, offset(2))
	}
}

func TestRun_ZufallWaehltUnterAnwendbaren(t *testing.T) {
	w := newWorld(t)
	w.homeGame(3) // Einladung und Countdown anwendbar
	w.exec(`UPDATE system_settings SET value = 'zufall' WHERE key = 'dienst_motivation_modus'`)
	orig := randIntN
	t.Cleanup(func() { randIntN = orig })
	var seen int
	randIntN = func(n int) int { seen = n; return n - 1 }

	w.run()
	if seen != 2 {
		t.Errorf("Auswahl unter %d Varianten, want 2", seen)
	}
	if got := w.nudgeKinds(w.parent); len(got) != 1 || got[0] != KindCountdown {
		t.Errorf("Einladungen = %v, want [countdown]", got)
	}
}

func TestRun_GeschlossenesKontoNicht(t *testing.T) {
	w := newWorld(t)
	w.homeGame(4)
	w.exec(`UPDATE users SET closed_at = CURRENT_TIMESTAMP, can_login = 0 WHERE id = ?`, w.parent)

	if n := w.run(); n != 0 {
		t.Errorf("Run = %d, want 0", n)
	}
}

func TestRunIfDue_SchalterFensterUndTagesmarker(t *testing.T) {
	w := newWorld(t)
	w.homeGame(4)
	cfg := &appconfig.Config{}
	ctx := context.Background()
	loc := timez.Berlin()
	now := time.Now().In(loc)
	at := func(h int) time.Time { return time.Date(now.Year(), now.Month(), now.Day(), h, 30, 0, 0, loc) }

	if n, _ := RunIfDue(ctx, w.db, cfg, at(9)); n != -1 {
		t.Errorf("09:30 = %d, want -1 (außerhalb des Fensters)", n)
	}
	w.exec(`UPDATE system_settings SET value = '0' WHERE key = 'dienst_motivation_aktiv'`)
	if n, _ := RunIfDue(ctx, w.db, cfg, at(17)); n != -1 {
		t.Errorf("ausgeschaltet = %d, want -1", n)
	}
	w.exec(`UPDATE system_settings SET value = '1' WHERE key = 'dienst_motivation_aktiv'`)
	if n, err := RunIfDue(ctx, w.db, cfg, at(17)); n != 1 || err != nil {
		t.Errorf("17:30 = %d (%v), want 1", n, err)
	}
	if n, _ := RunIfDue(ctx, w.db, cfg, at(18)); n != -1 {
		t.Errorf("zweiter Lauf am Tag = %d, want -1", n)
	}
}

func TestInsertNudge_Idempotent(t *testing.T) {
	w := newWorld(t)
	p := plan{Kind: KindTeamziel, TeamID: w.team, DedupKey: "teamziel:1:2026-W49"}
	first, err := insertNudge(context.Background(), w.db, w.parent, p)
	if err != nil || !first {
		t.Fatalf("erste Einladung: %v %v", first, err)
	}
	if again, _ := insertNudge(context.Background(), w.db, w.parent, p); again {
		t.Error("gleicher Anlass zweimal angelegt")
	}
}

// Kein Text nennt eine persönliche Bilanz oder einen Vergleich.
func TestTexte_OhnePersoenlicheZahl(t *testing.T) {
	cases := []plan{
		{Kind: KindEinladung, Slot: openSlot{Date: "2026-12-05", Time: "14:00", Type: "Kuchenverkauf"}},
		{Kind: KindCountdown, Day: "2026-12-05", Progress: progress{Filled: 12, Total: 15}},
		{Kind: KindCountdown, Day: "2026-12-05", Progress: progress{Filled: 2, Total: 15}},
		{Kind: KindTeamziel, Progress: progress{Filled: 41, Total: 48}},
	}
	for _, c := range cases {
		title, body := texts(c, "D-Jugend männlich 1")
		for _, bad := range []string{"du hast", "Du hast", "erst ", "Rangliste", "weniger als"} {
			if strings.Contains(title+body, bad) {
				t.Errorf("%s: %q / %q enthält %q", c.Kind, title, body, bad)
			}
		}
	}
	if _, body := texts(cases[0], "x"); !strings.Contains(body, "um 14:00 Uhr") {
		t.Errorf("Einladung ohne Uhrzeit: %q", body)
	}
	if title, _ := texts(cases[3], "D-Jugend männlich 1"); title != "D-Jugend männlich 1: Fast geschafft" {
		t.Errorf("Teamziel-Titel = %q", title)
	}
}
