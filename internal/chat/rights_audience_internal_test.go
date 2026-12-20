package chat

import (
	"context"
	"database/sql"
	"slices"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// newFunctionHolder legt eine Vereinsfunktion an und weist sie einem neuen Nutzer zu.
func newFunctionHolder(t *testing.T, db *sql.DB, key, extraCols, extraVals string) int {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO club_functions (key, label, scope`+extraCols+`) VALUES (?, ?, 'verein'`+extraVals+`)`, key, key); err != nil {
		t.Fatal(err)
	}
	uid := testutil.CreateUser(t, db, "standard")
	testutil.AddClubFunction(t, db, testutil.CreateMember(t, db, uid), key)
	return uid
}

// TestTrainerCircle_NeueLeitungsfunktion: eine neue Funktion mit der
// Eigenschaft „Leitungsgruppe“ bringt ihren Träger in den Zugriffskreis
// (Spec vereinsfunktion, „Neue Leitungsfunktion“); ohne Eigenschaft nicht.
func TestTrainerCircle_NeueLeitungsfunktion(t *testing.T) {
	db := testutil.NewDB(t)
	h := &Handler{db: db}
	lead := newFunctionHolder(t, db, "jugendleitung", ", leadership_group", ", 1")
	plain := newFunctionHolder(t, db, "helfer", "", "")

	if ok, err := h.isInTrainerCircle(context.Background(), lead); err != nil || !ok {
		t.Errorf("jugendleitung (Leitungsgruppe) nicht im Zugriffskreis: ok=%v err=%v", ok, err)
	}
	if ok, _ := h.isInTrainerCircle(context.Background(), plain); ok {
		t.Error("helfer ohne Leitungsgruppe darf nicht im Zugriffskreis sein")
	}
}

// TestResolveTargets_SpielerUeberEigenschaft: die Zielgruppe „Spieler“ umfasst
// jede Funktion mit „zählt als Spieler“, nicht nur den Schlüssel `spieler`.
func TestResolveTargets_SpielerUeberEigenschaft(t *testing.T) {
	db := testutil.NewDB(t)
	jugend := newFunctionHolder(t, db, "jugendspieler", ", is_player", ", 1")
	helfer := newFunctionHolder(t, db, "helfer", "", "")

	ids, err := resolveTargets(context.Background(), db, []Target{{Kind: TargetSpieler}})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(ids, jugend) || slices.Contains(ids, helfer) {
		t.Errorf("Zielgruppe Spieler = %v, erwartet jugendspieler %d ohne helfer %d", ids, jugend, helfer)
	}
}
