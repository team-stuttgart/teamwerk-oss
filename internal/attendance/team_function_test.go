package attendance_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil/prodserver"
)

// TestTeamStats_NeueMannschaftsfunktionNurEigenerKader: eine neu angelegte
// Mannschaftsfunktion „Teammanager“ mit training: read sieht die Anwesenheit
// genau des Kaders, dem die Person in dieser Funktion zugeordnet ist — nicht den
// eines Kaders, dem sie nur in einer Funktion ohne Rechte angehört
// (vereinsfunktionen-rechte, Task 6.3).
func TestTeamStats_NeueMannschaftsfunktionNurEigenerKader(t *testing.T) {
	db := testutil.NewDB(t)
	season := testutil.CreateSeason(t, db, "2025/26")
	teamA := testutil.CreateTeam(t, db, "Team A")
	teamB := testutil.CreateTeam(t, db, "Team B")
	kaderA := testutil.CreateKader(t, db, teamA, season)
	kaderB := testutil.CreateKader(t, db, teamB, season)
	testutil.CreateTeamFunction(t, db, "teammanager", map[string]string{"training": "read"})
	testutil.CreateTeamFunction(t, db, "zeugwart", nil)

	uid := testutil.CreateUser(t, db, "standard")
	mid := testutil.CreateMember(t, db, uid)
	testutil.AddClubFunction(t, db, mid, "teammanager")
	testutil.AddKaderStaff(t, db, kaderA, mid, "teammanager")
	// In B nur als Zeugwart ohne Rechte: Zugehörigkeit allein öffnet nichts.
	testutil.AddClubFunction(t, db, mid, "zeugwart")
	testutil.AddKaderStaff(t, db, kaderB, mid, "zeugwart")
	tok := testutil.DBToken(t, db, uid)
	srv := prodserver.New(t, db)

	for team, want := range map[int]int{teamA: http.StatusOK, teamB: http.StatusForbidden} {
		res := testutil.Get(t, srv, fmt.Sprintf("/api/teams/%d/attendance-stats", team), tok)
		res.Body.Close()
		if res.StatusCode != want {
			t.Errorf("Team %d: Status %d, erwartet %d", team, res.StatusCode, want)
		}
	}
}
