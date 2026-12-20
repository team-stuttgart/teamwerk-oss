package matchreports

import (
	"slices"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// TestReviewerUserIDs_NeueFunktionMitSpielberichteWrite: Freigeber sind alle
// Träger von spielberichte: write — auch eine neu angelegte Funktion „Presse“
// (Spec funktionsrechte, „Fachliche Empfänger aus Blöcken“).
func TestReviewerUserIDs_NeueFunktionMitSpielberichteWrite(t *testing.T) {
	db := testutil.NewDB(t)
	res, err := db.Exec(`INSERT INTO club_functions (key, label, scope) VALUES ('presse', 'Presse', 'verein')`)
	if err != nil {
		t.Fatal(err)
	}
	fid, _ := res.LastInsertId()
	if _, err := db.Exec(`INSERT INTO club_function_permissions (function_id, block, level) VALUES (?, 'spielberichte', 'write')`, fid); err != nil {
		t.Fatal(err)
	}
	presse := testutil.CreateUser(t, db, "standard")
	testutil.AddClubFunction(t, db, testutil.CreateMember(t, db, presse), "presse")
	kassierer := testutil.CreateUser(t, db, "standard")
	testutil.AddClubFunction(t, db, testutil.CreateMember(t, db, kassierer), "kassierer")

	ids, err := reviewerUserIDs(db)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(ids, presse) {
		t.Errorf("Presse fehlt in den Freigebern: %v", ids)
	}
	if slices.Contains(ids, kassierer) {
		t.Errorf("Kassierer ist kein Freigeber: %v", ids)
	}
}
