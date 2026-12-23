package scheduler

import (
	"slices"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// TestMatchReportReviewers_NeueFunktion: eine neu angelegte Funktion mit
// spielberichte: write erhält die Erinnerung an wartende Spielberichte
// (Spec funktionsrechte, „Neue Freigabe-Funktion“).
func TestMatchReportReviewers_NeueFunktion(t *testing.T) {
	db := testutil.NewDB(t)
	res, err := db.Exec(`INSERT INTO club_functions (key, label, scope) VALUES ('presse', 'Presse', 'verein')`)
	if err != nil {
		t.Fatal(err)
	}
	fid, _ := res.LastInsertId()
	db.Exec(`INSERT INTO club_function_permissions (function_id, block, level) VALUES (?, 'spielberichte', 'write')`, fid)
	presse := testutil.CreateUser(t, db, "standard")
	testutil.AddClubFunction(t, db, testutil.CreateMember(t, db, presse), "presse")

	if got := New(db, testutil.TestConfig(), nil).matchReportReviewers(); !slices.Contains(got, presse) {
		t.Errorf("Presse erhält keine Freigabe-Erinnerung: %v", got)
	}
}

// TestBoardOverviewRecipients_VereinsweitDiensteWrite: die Dienst-Übersicht
// geht an vereinsweites dienste: write — vorstand und seit
// vereinsfunktionen-rechte auch sportliche_leitung (seed-mapping.md Δ9),
// nicht an Trainer (mannschaftsgebunden).
func TestBoardOverviewRecipients_VereinsweitDiensteWrite(t *testing.T) {
	db := testutil.NewDB(t)
	user := func(fn string) int {
		uid := testutil.CreateUser(t, db, "standard")
		testutil.AddClubFunction(t, db, testutil.CreateMember(t, db, uid), fn)
		return uid
	}
	v, sl, tr := user("vorstand"), user("sportliche_leitung"), user("trainer")
	var got []int
	for _, u := range New(db, testutil.TestConfig(), nil).boardOverviewRecipients() {
		got = append(got, u.id)
	}
	if !slices.Contains(got, v) || !slices.Contains(got, sl) || slices.Contains(got, tr) {
		t.Errorf("Empfänger = %v, erwartet vorstand %d und sL %d, nicht trainer %d", got, v, sl, tr)
	}
}
