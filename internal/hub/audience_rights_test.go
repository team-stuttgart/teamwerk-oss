package hub_test

import (
	"context"
	"slices"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// TestFinanceGroup_AusBloeckenUndLeitung: die Live-Update-Finanzgruppe sind
// Admins, Träger von finanzen/mitglieder lesen und die Leitungsgruppe
// (seed-mapping.md Δ14) — Spieler und Trainer nicht.
func TestFinanceGroup_AusBloeckenUndLeitung(t *testing.T) {
	db := testutil.NewDB(t)
	user := func(fn string) int {
		uid := testutil.CreateUser(t, db, "standard")
		testutil.AddClubFunction(t, db, testutil.CreateMember(t, db, uid), fn)
		return uid
	}
	kassierer, beisitzer, vorstand := user("kassierer"), user("vorstand_beisitzer"), user("vorstand")
	trainer, spieler := user("trainer"), user("spieler")
	admin := testutil.CreateUser(t, db, "admin")

	got := hub.NewAudience(db).FinanceGroup(context.Background())
	for _, want := range []int{kassierer, beisitzer, vorstand, admin} {
		if !slices.Contains(got, want) {
			t.Errorf("FinanceGroup fehlt %d: %v", want, got)
		}
	}
	for _, not := range []int{trainer, spieler} {
		if slices.Contains(got, not) {
			t.Errorf("FinanceGroup enthält %d: %v", not, got)
		}
	}
}
