package gamestats

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/team-stuttgart/teamwerk-oss/internal/bwhv"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// fixClock stellt die Uhr der Ergebnis-Meldung auf einen festen Zeitpunkt.
func fixClock(t *testing.T, at string) {
	t.Helper()
	ts, err := time.Parse(time.RFC3339, at)
	if err != nil {
		t.Fatal(err)
	}
	old := clock
	clock = func() time.Time { return ts }
	t.Cleanup(func() { clock = old })
}

// ownGame legt ein Vereinsspiel an, das über external_id mit der
// BWHV-Spielnummer verknüpft wird.
func ownGame(t *testing.T, db *sql.DB, seasonID, teamID int, date, gameNo string, isHome bool) int {
	t.Helper()
	id := testutil.CreateGame(t, db, seasonID, teamID, date)
	home := 0
	if isHome {
		home = 1
	}
	if _, err := db.Exec(`UPDATE games SET external_id = ?, is_home = ? WHERE id = ?`, gameNo, home, id); err != nil {
		t.Fatal(err)
	}
	return id
}

func game(no, date, home, guest string, hg, gg *int) bwhv.Game {
	g := bwhv.Game{GameNo: no, Date: date, Time: "16:00", HomeTeam: home, GuestTeam: guest, HomeGoals: hg, GuestGoals: gg}
	if hg != nil && gg != nil {
		g.SGID = "9" + no // Spielbericht freigegeben = Spiel zu Ende
	}
	return g
}

func announcements(t *testing.T, db *sql.DB, kind string) int {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM result_announcements WHERE kind = ?`, kind).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestSaveSchedule_ErsterEndstandWirdEinmalGemeldet(t *testing.T) {
	fixClock(t, "2026-09-20T18:00:00+02:00")
	db, s, seasonID, staffelID := newStaffel(t)
	ctx := context.Background()
	teamID := testutil.CreateTeam(t, db, "Männer 2")
	ownGame(t, db, seasonID, teamID, "2026-09-20", "1", true)

	open := &bwhv.Schedule{Games: []bwhv.Game{game("1", "2026-09-20", "Wir 2", "TV Musterbach", nil, nil)}}
	if _, err := s.SaveSchedule(ctx, staffelID, open); err != nil {
		t.Fatal(err)
	}
	if n := announcements(t, db, "result"); n != 0 {
		t.Fatalf("ohne Endstand %d Meldungen, want 0", n)
	}

	// Zwischenstand während der Partie: Stand da, Spielbericht noch nicht.
	live := game("1", "2026-09-20", "Wir 2", "TV Musterbach", intp(14), intp(12))
	live.SGID = ""
	if _, err := s.SaveSchedule(ctx, staffelID, &bwhv.Schedule{Games: []bwhv.Game{live}}); err != nil {
		t.Fatal(err)
	}
	if n := announcements(t, db, "result"); n != 0 {
		t.Fatalf("Zwischenstand ohne Spielbericht %d Meldungen, want 0", n)
	}

	played := &bwhv.Schedule{Games: []bwhv.Game{game("1", "2026-09-20", "Wir 2", "TV Musterbach", intp(28), intp(24))}}
	for range 2 { // gleicher Endstand zweimal: weiter genau eine Meldung
		if _, err := s.SaveSchedule(ctx, staffelID, played); err != nil {
			t.Fatal(err)
		}
	}
	if n := announcements(t, db, "result"); n != 1 {
		t.Fatalf("nach erstem Endstand %d Meldungen, want 1", n)
	}

	corrected := &bwhv.Schedule{Games: []bwhv.Game{game("1", "2026-09-20", "Wir 2", "TV Musterbach", intp(28), intp(23))}}
	if _, err := s.SaveSchedule(ctx, staffelID, corrected); err != nil {
		t.Fatal(err)
	}
	if n := announcements(t, db, "result"); n != 1 {
		t.Errorf("Korrektur erzeugte weitere Meldung: %d", n)
	}
}

func TestSaveSchedule_AlteUndFremdeEndstaendeWerdenNichtGemeldet(t *testing.T) {
	fixClock(t, "2026-09-20T18:00:00+02:00")
	db, s, seasonID, staffelID := newStaffel(t)
	teamID := testutil.CreateTeam(t, db, "Männer 2")
	ownGame(t, db, seasonID, teamID, "2026-09-18", "1", true)  // vorgestern
	ownGame(t, db, seasonID, teamID, "2026-09-19", "2", false) // gestern

	sch := &bwhv.Schedule{Games: []bwhv.Game{
		game("1", "2026-09-18", "Wir 2", "TV A", intp(20), intp(20)),
		game("2", "2026-09-19", "TV B", "Wir 2", intp(21), intp(25)),
		game("3", "2026-09-20", "TV C", "TV D", intp(30), intp(29)), // fremd
	}}
	if _, err := s.SaveSchedule(context.Background(), staffelID, sch); err != nil {
		t.Fatal(err)
	}
	var gameNo string
	if err := db.QueryRow(`SELECT bg.game_no FROM result_announcements ra JOIN bwhv_games bg ON bg.id = ra.bwhv_game_id`).Scan(&gameNo); err != nil {
		t.Fatalf("Meldung für gestern fehlt: %v", err)
	}
	if gameNo != "2" || announcements(t, db, "result") != 1 {
		t.Errorf("gemeldet: %q (%d Meldungen), want nur Spiel 2", gameNo, announcements(t, db, "result"))
	}
}

func placementSchedule(lastGoals *int, table []bwhv.TableRow) *bwhv.Schedule {
	return &bwhv.Schedule{
		Games: []bwhv.Game{
			game("1", "2026-09-13", "Wir 2", "TV A", intp(30), intp(20)),
			game("2", "2026-09-20", "TV B", "Wir 2", intp(20), lastGoals),
		},
		Table: table,
	}
}

func TestSaveSchedule_Platzierung(t *testing.T) {
	meister := []bwhv.TableRow{{Position: 1, TeamName: "Wir 2"}, {Position: 2, TeamName: "TV A"}, {Position: 3, TeamName: "TV B"}}
	vierter := []bwhv.TableRow{{Position: 1, TeamName: "TV A"}, {Position: 2, TeamName: "TV B"}, {Position: 3, TeamName: "TV C"}, {Position: 4, TeamName: "Wir 2"}}

	cases := []struct {
		name      string
		now       string
		lastGoals *int
		table     []bwhv.TableRow
		want      int
		wantPlace int
	}{
		{"Meister", "2026-09-20T20:00:00+02:00", intp(25), meister, 1, 1},
		{"Platz 4", "2026-09-20T20:00:00+02:00", intp(25), vierter, 1, 4},
		{"Staffel offen", "2026-09-20T20:00:00+02:00", nil, meister, 0, 0},
		{"Saisonende vor zwei Wochen", "2026-10-04T20:00:00+02:00", intp(25), meister, 0, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fixClock(t, c.now)
			db, s, seasonID, staffelID := newStaffel(t)
			teamID := testutil.CreateTeam(t, db, "Männer 2")
			ownGame(t, db, seasonID, teamID, "2026-09-13", "1", true)
			ownGame(t, db, seasonID, teamID, "2026-09-20", "2", false)
			for range 2 { // zweiter Lauf darf nichts hinzufügen
				if _, err := s.SaveSchedule(context.Background(), staffelID, placementSchedule(c.lastGoals, c.table)); err != nil {
					t.Fatal(err)
				}
			}
			if n := announcements(t, db, "placement"); n != c.want {
				t.Fatalf("Platzierungs-Meldungen = %d, want %d", n, c.want)
			}
			if c.want == 1 {
				var place, tid int
				var name string
				db.QueryRow(`SELECT place, team_id, team_name FROM result_announcements WHERE kind = 'placement'`).Scan(&place, &tid, &name)
				if place != c.wantPlace || tid != teamID || name != "Wir 2" {
					t.Errorf("Platzierung = (%d, %d, %q), want (%d, %d, Wir 2)", place, tid, name, c.wantPlace, teamID)
				}
			}
		})
	}
}

// Eine abgesetzte Begegnung ohne Endstand, die länger als CatchUpDays
// zurückliegt, hält die Staffel nicht offen; eine von gestern schon.
func TestSaveSchedule_PlatzierungTrotzAbgesetzterBegegnung(t *testing.T) {
	meister := []bwhv.TableRow{{Position: 1, TeamName: "Wir 2"}}
	for _, c := range []struct {
		name, abgesetzt string
		want            int
	}{
		{"abgesetzt vor einem Monat", "2026-08-20", 1},
		{"offen von gestern", "2026-09-19", 0},
		{"Urteil steht seit zehn Tagen aus", "2026-09-10", 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			fixClock(t, "2026-09-20T20:00:00+02:00")
			db, s, seasonID, staffelID := newStaffel(t)
			teamID := testutil.CreateTeam(t, db, "Männer 2")
			ownGame(t, db, seasonID, teamID, "2026-09-13", "1", true)
			ownGame(t, db, seasonID, teamID, "2026-09-20", "2", false)
			sch := placementSchedule(intp(25), meister)
			sch.Games = append(sch.Games, game("9", c.abgesetzt, "TV X", "TV Y", nil, nil))
			if _, err := s.SaveSchedule(context.Background(), staffelID, sch); err != nil {
				t.Fatal(err)
			}
			if n := announcements(t, db, "placement"); n != c.want {
				t.Errorf("Platzierungen = %d, want %d", n, c.want)
			}
		})
	}
}
