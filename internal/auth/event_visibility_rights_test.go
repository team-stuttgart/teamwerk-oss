package auth_test

import (
	"context"
	"testing"

	"github.com/UlrichFrank/teamwerk-oss/internal/auth"
	"github.com/UlrichFrank/teamwerk-oss/internal/testutil"
)

// TestGameIDsVisibleToUser_BypassUeberTrainingLesen: uneingeschränkte
// Termin-Sicht hat, wer training: read trägt (Seed: trainer,
// sportliche_leitung, vorstand) — auch über eine neu angelegte Funktion;
// kassierer nicht.
func TestGameIDsVisibleToUser_BypassUeberTrainingLesen(t *testing.T) {
	db := testutil.NewDB(t)
	season := testutil.CreateSeason(t, db, "2025/26")
	res, err := db.Exec(`INSERT INTO club_functions (key, label, scope) VALUES ('jugendleitung', 'Jugendleitung', 'verein')`)
	if err != nil {
		t.Fatal(err)
	}
	fid, _ := res.LastInsertId()
	db.Exec(`INSERT INTO club_function_permissions (function_id, block, level) VALUES (?, 'training', 'read')`, fid)
	user := func(fn string) int {
		uid := testutil.CreateUser(t, db, "standard")
		testutil.AddClubFunction(t, db, testutil.CreateMember(t, db, uid), fn)
		return uid
	}
	for fn, want := range map[string]bool{"jugendleitung": true, "trainer": true, "vorstand": true, "kassierer": false} {
		_, unrestricted, err := auth.GameIDsVisibleToUser(context.Background(), db, user(fn), season)
		if err != nil {
			t.Fatal(err)
		}
		if unrestricted != want {
			t.Errorf("%s: uneingeschränkt = %v, erwartet %v", fn, unrestricted, want)
		}
	}
}
