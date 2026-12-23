package gamestats

import (
	"context"
	"database/sql"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/bwhv"
	appconfig "github.com/team-stuttgart/teamwerk-oss/internal/config"
	"github.com/team-stuttgart/teamwerk-oss/internal/notify"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

type sentMsg struct {
	users                      []int
	category, title, body, url string
}

// recorder ist ein notify.Send-Double.
type recorder struct {
	mu   sync.Mutex
	msgs []sentMsg
}

func (r *recorder) send(_ *sql.DB, _ *appconfig.Config, users []int, category, title, body, url string, _ ...notify.Option) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u := append([]int(nil), users...)
	sort.Ints(u)
	r.msgs = append(r.msgs, sentMsg{u, category, title, body, url})
}

func (r *recorder) byCategory(cat string) []sentMsg {
	var out []sentMsg
	for _, m := range r.msgs {
		if m.category == cat {
			out = append(out, m)
		}
	}
	return out
}

// club legt einen Verein mit zwei Mannschaften an: Spieler A in Männer 2
// (mit Elternteil), Spieler B in Männer 1, dazu ein Mitglied ohne Kader.
type club struct {
	db                        *sql.DB
	store                     *Store
	seasonID, staffelID       int
	team2, team1              int
	playerA, parentA, playerB int
	outsider                  int
}

func newClub(t *testing.T) *club {
	t.Helper()
	db, s, seasonID, staffelID := newStaffel(t)
	c := &club{db: db, store: s, seasonID: seasonID, staffelID: staffelID}
	c.team2 = testutil.CreateTeam(t, db, "Männer 2")
	c.team1 = testutil.CreateTeam(t, db, "Männer 1")
	k2 := testutil.CreateKader(t, db, c.team2, seasonID)
	k1 := testutil.CreateKader(t, db, c.team1, seasonID)
	c.playerA = testutil.CreateUser(t, db, "standard")
	c.parentA = testutil.CreateUser(t, db, "standard")
	c.playerB = testutil.CreateUser(t, db, "standard")
	c.outsider = testutil.CreateUser(t, db, "standard")
	mA := testutil.CreateMember(t, db, c.playerA)
	testutil.AddKaderMember(t, db, k2, mA)
	testutil.AddFamilyLink(t, db, c.parentA, mA)
	testutil.AddKaderMember(t, db, k1, testutil.CreateMember(t, db, c.playerB))
	testutil.CreateMember(t, db, c.outsider)
	return c
}

func TestSendAnnouncements_ZielgruppenUndTexte(t *testing.T) {
	fixClock(t, "2026-09-20T18:00:00+02:00")
	c := newClub(t)
	ctx := context.Background()
	ownGame(t, c.db, c.seasonID, c.team2, "2026-09-20", "1", false)
	sch := &bwhv.Schedule{Games: []bwhv.Game{{
		GameNo: "1", SGID: "91", Date: "2026-09-20", Time: "16:00", HomeTeam: "TV Musterbach", GuestTeam: "Wir 2",
		HomeGoals: intp(24), GuestGoals: intp(28), HomeGoalsHT: intp(12), GuestGoalsHT: intp(14),
	}}}
	if _, err := c.store.SaveSchedule(ctx, c.staffelID, sch); err != nil {
		t.Fatal(err)
	}

	rec := &recorder{}
	n, err := SendAnnouncements(ctx, c.db, nil, rec.send)
	if err != nil || n != 1 {
		t.Fatalf("SendAnnouncements = %d, %v; want 1", n, err)
	}
	own := rec.byCategory(CategoryOwn)
	if len(own) != 1 {
		t.Fatalf("eigene Meldungen = %d, want 1", len(own))
	}
	m := own[0]
	if !strings.HasSuffix(m.title, ": 28:24") {
		t.Errorf("Titel = %q, want Endstand aus eigener Sicht 28:24", m.title)
	}
	if m.body != "Sieg gegen TV Musterbach (Auswärts) · Halbzeit 14:12" {
		t.Errorf("Body = %q", m.body)
	}
	if !strings.HasPrefix(m.url, "/termine/spiel/") {
		t.Errorf("URL = %q", m.url)
	}
	wantOwn := []int{c.playerA, c.parentA}
	sort.Ints(wantOwn)
	if !equalInts(m.users, wantOwn) {
		t.Errorf("Meine Mannschaft = %v, want %v", m.users, wantOwn)
	}
	clubMsgs := rec.byCategory(CategoryClub)
	if len(clubMsgs) != 1 {
		t.Fatalf("Vereinsmeldungen = %d, want 1", len(clubMsgs))
	}
	for _, uid := range wantOwn {
		for _, u := range clubMsgs[0].users {
			if u == uid {
				t.Errorf("Nutzer %d in beiden Zielgruppen", uid)
			}
		}
	}
	if !strings.HasPrefix(clubMsgs[0].url, "/staffeln?staffel=") {
		t.Errorf("Vereins-URL = %q, want Staffel (den Termin sehen Vereinsfremde nicht)", clubMsgs[0].url)
	}
	if !contains(clubMsgs[0].users, c.playerB) || !contains(clubMsgs[0].users, c.outsider) {
		t.Errorf("Alle Mannschaften = %v, want playerB und outsider", clubMsgs[0].users)
	}

	// Zweiter Lauf: nichts mehr zu versenden.
	if n, _ := SendAnnouncements(ctx, c.db, nil, rec.send); n != 0 {
		t.Errorf("zweiter Lauf versandte %d", n)
	}
}

func TestSendAnnouncements_BuendeltVereinsergebnisse(t *testing.T) {
	fixClock(t, "2026-09-20T18:00:00+02:00")
	c := newClub(t)
	ctx := context.Background()
	ownGame(t, c.db, c.seasonID, c.team2, "2026-09-20", "1", true)
	ownGame(t, c.db, c.seasonID, c.team1, "2026-09-20", "2", true)
	sch := &bwhv.Schedule{Games: []bwhv.Game{
		game("1", "2026-09-20", "Wir 2", "TV A", intp(30), intp(20)),
		game("2", "2026-09-20", "Wir 1", "TV B", intp(25), intp(25)),
	}}
	if _, err := c.store.SaveSchedule(ctx, c.staffelID, sch); err != nil {
		t.Fatal(err)
	}
	rec := &recorder{}
	if _, err := SendAnnouncements(ctx, c.db, nil, rec.send); err != nil {
		t.Fatal(err)
	}
	var bundled *sentMsg
	for _, m := range rec.byCategory(CategoryClub) {
		if contains(m.users, c.outsider) {
			if bundled != nil {
				t.Fatalf("Außenstehender bekam mehrere Vereinsmeldungen")
			}
			mm := m
			bundled = &mm
		}
	}
	if bundled == nil || bundled.title != "2 neue Ergebnisse" || bundled.url != "/" {
		t.Fatalf("Sammelmeldung = %+v", bundled)
	}
	// Spieler A bekommt sein Ergebnis eigen und das der Männer 1 einzeln.
	for _, m := range rec.byCategory(CategoryClub) {
		if contains(m.users, c.playerA) && m.title == "2 neue Ergebnisse" {
			t.Errorf("Spieler A bekam das eigene Ergebnis zusätzlich im Vereinsbündel")
		}
	}
}

func TestSendAnnouncements_PlatzierungUndDoppelOptOut(t *testing.T) {
	fixClock(t, "2026-09-20T20:00:00+02:00")
	c := newClub(t)
	ctx := context.Background()
	if _, err := c.db.Exec(`INSERT INTO notification_preferences (user_id, category, push_enabled, display_enabled)
		VALUES (?, 'ergebnisse_verein', 0, 0)`, c.outsider); err != nil {
		t.Fatal(err)
	}
	ownGame(t, c.db, c.seasonID, c.team2, "2026-09-13", "1", true)
	ownGame(t, c.db, c.seasonID, c.team2, "2026-09-20", "2", false)
	table := []bwhv.TableRow{{Position: 1, TeamName: "Wir 2", PointsPlus: 30, PointsMinus: 6}, {Position: 2, TeamName: "TV A"}}
	if _, err := c.store.SaveSchedule(ctx, c.staffelID, placementSchedule(intp(25), table)); err != nil {
		t.Fatal(err)
	}
	rec := &recorder{}
	if _, err := SendAnnouncements(ctx, c.db, nil, rec.send); err != nil {
		t.Fatal(err)
	}
	var meister []sentMsg
	for _, m := range rec.msgs {
		if strings.HasPrefix(m.title, "Meister! ") {
			meister = append(meister, m)
		}
	}
	if len(meister) != 2 {
		t.Fatalf("Meister-Meldungen = %d, want 2 (eigen + Verein, nicht gebündelt)", len(meister))
	}
	if meister[0].body != "Abschlusstabelle B-Jugend RL · 30:6 Punkte" {
		t.Errorf("Body = %q", meister[0].body)
	}
	for _, m := range rec.byCategory(CategoryClub) {
		if contains(m.users, c.outsider) {
			t.Errorf("Doppel-Opt-out bekam Vereinsmeldung %q", m.title)
		}
	}
}

func TestSendAnnouncements_AlteMeldungWirdNichtVersandt(t *testing.T) {
	c := newClub(t)
	gameID := ownGame(t, c.db, c.seasonID, c.team2, "2026-09-20", "1", true)
	res, _ := c.db.Exec(`INSERT INTO bwhv_games (staffel_id, game_no, date, home_team, guest_team, game_id, home_goals, guest_goals)
		VALUES (?, '1', '2026-09-20', 'Wir 2', 'TV A', ?, 1, 0)`, c.staffelID, gameID)
	bg, _ := res.LastInsertId()
	if _, err := c.db.Exec(`INSERT INTO result_announcements (kind, bwhv_game_id, game_id, created_at)
		VALUES ('result', ?, ?, datetime('now', '-7 hours'))`, bg, gameID); err != nil {
		t.Fatal(err)
	}
	rec := &recorder{}
	if n, _ := SendAnnouncements(context.Background(), c.db, nil, rec.send); n != 0 || len(rec.msgs) != 0 {
		t.Errorf("alte Meldung versandt: %d, %v", n, rec.msgs)
	}
}

func contains(ids []int, id int) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

func equalInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Mit dem echten notify.Send (ohne VAPID, also ohne Push) landet die Meldung
// im Event-Log — für die eigene Mannschaft auch bei Doppel-Opt-out.
func TestAnnouncer_SchreibtEventLog(t *testing.T) {
	fixClock(t, "2026-09-20T18:00:00+02:00")
	c := newClub(t)
	ctx := context.Background()
	if _, err := c.db.Exec(`INSERT INTO notification_preferences (user_id, category, push_enabled, display_enabled)
		VALUES (?, 'ergebnisse_eigene', 0, 0)`, c.playerA); err != nil {
		t.Fatal(err)
	}
	ownGame(t, c.db, c.seasonID, c.team2, "2026-09-20", "1", true)
	sch := &bwhv.Schedule{Games: []bwhv.Game{game("1", "2026-09-20", "Wir 2", "TV A", intp(30), intp(20))}}
	if _, err := c.store.SaveSchedule(ctx, c.staffelID, sch); err != nil {
		t.Fatal(err)
	}
	if n := Announcer(c.db, &appconfig.Config{})(ctx); n != 1 {
		t.Fatalf("Announcer = %d, want 1", n)
	}
	var cat string
	if err := c.db.QueryRow(`SELECT category FROM user_events WHERE user_id = ?`, c.playerA).Scan(&cat); err != nil || cat != CategoryOwn {
		t.Errorf("Event-Log Spieler A = %q, %v; want %s", cat, err, CategoryOwn)
	}
	if err := c.db.QueryRow(`SELECT category FROM user_events WHERE user_id = ?`, c.outsider).Scan(&cat); err != nil || cat != CategoryClub {
		t.Errorf("Event-Log Außenstehender = %q, %v; want %s", cat, err, CategoryClub)
	}
}

// Ein Termin mit zwei eigenen Mannschaften (Vereinsderby) wird nicht gemeldet:
// welche Seite welche ist, verrät games.is_home nicht.
func TestSendAnnouncements_DerbyWirdUebergangen(t *testing.T) {
	fixClock(t, "2026-09-20T18:00:00+02:00")
	c := newClub(t)
	ctx := context.Background()
	gameID := ownGame(t, c.db, c.seasonID, c.team2, "2026-09-20", "1", true)
	if _, err := c.db.Exec(`INSERT INTO game_teams (game_id, team_id) VALUES (?, ?)`, gameID, c.team1); err != nil {
		t.Fatal(err)
	}
	sch := &bwhv.Schedule{Games: []bwhv.Game{game("1", "2026-09-20", "Wir 2", "Wir 1", intp(30), intp(20))}}
	if _, err := c.store.SaveSchedule(ctx, c.staffelID, sch); err != nil {
		t.Fatal(err)
	}
	rec := &recorder{}
	if n, err := SendAnnouncements(ctx, c.db, nil, rec.send); err != nil || n != 0 || len(rec.msgs) != 0 {
		t.Errorf("Derby gemeldet: n=%d err=%v msgs=%v", n, err, rec.msgs)
	}
}

// Platz 1–3 jubeln, ab Platz 4 nennt der Titel nur den Platz.
func TestAnnouncement_TitelPlatzierung(t *testing.T) {
	for place, want := range map[int]string{1: "Meister! Männer 2", 2: "Vizemeister! Männer 2", 3: "Platz 3! Männer 2", 7: "Platz 7: Männer 2"} {
		if got := (Announcement{Kind: "placement", Place: place, Team: "Männer 2"}).Title(); got != want {
			t.Errorf("Title(Platz %d) = %q, want %q", place, got, want)
		}
	}
}
