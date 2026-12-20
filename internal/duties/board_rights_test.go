package duties_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/duties"
	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// TestBoard_SportlicheLeitungSeesAllTeams: vereinsweites dienste: read sieht
// alle Slots der Saison — seit vereinsfunktionen-rechte auch die sportliche
// Leitung (seed-mapping.md Δ9, als Bereinigung beschlossen).
func TestBoard_SportlicheLeitungSeesAllTeams(t *testing.T) {
	db := testutil.NewDB(t)
	seasonID := testutil.CreateSeason(t, db, "2025/26")
	dtID := createDutyType(t, db, "Kasse", 1.0)
	for i, name := range []string{"Team A", "Team B"} {
		team := testutil.CreateTeam(t, db, name)
		createDutySlot(t, db, dtID, seasonID, team, 0, []string{"2026-06-14", "2026-06-15"}[i])
	}
	uid := testutil.CreateUser(t, db, "standard")
	srv := testServer(t, duties.NewHandler(db, testutil.TestConfig(), hub.NewHub()))

	res := testutil.Get(t, srv, "/api/duty-board", testutil.Token(t, uid, "standard", []string{"sportliche_leitung"}))
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", res.StatusCode)
	}
	var groups []map[string]any
	json.NewDecoder(res.Body).Decode(&groups)
	total := 0
	for _, g := range groups {
		if slots, ok := g["slots"].([]any); ok {
			total += len(slots)
		}
	}
	if total != 2 {
		t.Errorf("sportliche_leitung: %d Slots, erwartet 2 (Δ9)", total)
	}
}

// TestDutyBoard_BeisitzerSeesAllAudiences: der Vorstands-Beisitzer hat keine
// Blöcke, umgeht den Zielgruppenfilter aber wie bisher — über die Eigenschaft
// „Leitungsgruppe“ (seed-mapping.md Δ8, exakt).
func TestDutyBoard_BeisitzerSeesAllAudiences(t *testing.T) {
	db := testutil.NewDB(t)
	seasonID := testutil.CreateSeason(t, db, "2025/26")
	teamID := testutil.CreateTeam(t, db, "Team A")
	kaderID := testutil.CreateKader(t, db, teamID, seasonID)
	dtID := createDutyType(t, db, "Dienst", 1.0)
	a := createDutySlot(t, db, dtID, seasonID, teamID, 0, "2026-06-14")
	b := createDutySlot(t, db, dtID, seasonID, teamID, 0, "2026-06-14")
	db.Exec(`UPDATE duty_slots SET audiences='["vorstand"]' WHERE id=?`, a)
	db.Exec(`UPDATE duty_slots SET audiences='["kassierer"]' WHERE id=?`, b)

	uid := testutil.CreateUser(t, db, "standard")
	mid := testutil.CreateMember(t, db, uid)
	testutil.AddKaderMember(t, db, kaderID, mid)
	testutil.AddClubFunction(t, db, mid, "vorstand_beisitzer")
	srv := testServer(t, duties.NewHandler(db, testutil.TestConfig(), hub.NewHub()))

	token := testutil.Token(t, uid, "standard", []string{"vorstand_beisitzer"})
	if n := boardSlotCount(t, srv, "", token); n != 2 {
		t.Errorf("vorstand_beisitzer: %d Slots, erwartet 2 (Zielgruppenfilter umgangen)", n)
	}
	// Gegenprobe: ein Mitglied ohne Leitungsgruppe sieht keinen der beiden.
	uid2 := testutil.CreateUser(t, db, "standard")
	mid2 := testutil.CreateMember(t, db, uid2)
	testutil.AddKaderMember(t, db, kaderID, mid2)
	if n := boardSlotCount(t, srv, "", testutil.Token(t, uid2, "standard", []string{"spieler"})); n != 0 {
		t.Errorf("spieler: %d Slots, erwartet 0", n)
	}
}
