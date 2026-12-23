package calendar_test

import (
	"strings"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil/prodserver"
)

// TestFeed_ZeitfensterEinJahr: der Feed reicht ein Jahr zurück (feedPastDays),
// ältere Spiele, Trainings und Dienste fehlen; künftige sind ohne Grenze dabei.
// Uhr: feedTestNow = 2026-10-01 → Stichtag 2025-10-01.
func TestFeed_ZeitfensterEinJahr(t *testing.T) {
	db := testutil.NewDB(t)
	seasonID := testutil.CreateSeason(t, db, "2025/26")
	teamID := testutil.CreateTeam(t, db, "mB1")
	userID := testutil.CreateUser(t, db, "standard")
	memberID := testutil.CreateMember(t, db, userID)
	kaderID := testutil.CreateKader(t, db, teamID, seasonID)
	if _, err := db.Exec(`INSERT INTO kader_members (kader_id, member_id) VALUES (?, ?)`, kaderID, memberID); err != nil {
		t.Fatal(err)
	}
	testutil.CreateGame(t, db, seasonID, teamID, "2024-03-10") // zu alt
	testutil.CreateGame(t, db, seasonID, teamID, "2025-11-15") // im Fenster
	testutil.CreateGame(t, db, seasonID, teamID, "2028-01-20") // Zukunft
	testutil.CreateTrainingSessionForKader(t, db, kaderID, seasonID, "2024-03-11", "Alt")
	testutil.CreateTrainingSessionForKader(t, db, kaderID, seasonID, "2025-11-16", "Neu")

	srv := prodserver.New(t, db)
	tok := postToken(t, srv, testutil.Token(t, userID, "standard", nil), allTogglesOn())
	res := testutil.Get(t, srv, "/api/calendar/feed/"+tok["token"].(string), "")
	defer res.Body.Close()
	body := unfoldICS(readBody(t, res.Body))

	for _, want := range []string{"20251115", "20280120", "20251116"} {
		if !strings.Contains(body, want) {
			t.Errorf("Termin %s fehlt im Feed", want)
		}
	}
	for _, unwanted := range []string{"20240310", "20240311"} {
		if strings.Contains(body, unwanted) {
			t.Errorf("Termin %s liegt über ein Jahr zurück und darf nicht im Feed stehen", unwanted)
		}
	}
}
