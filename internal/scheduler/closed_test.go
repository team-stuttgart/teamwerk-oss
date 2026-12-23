package scheduler

import (
	"database/sql"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// Dienst-Erinnerungen (Mail und Push) erreichen kein geschlossenes Konto: die
// Empfängerauflösung nimmt es gar nicht erst auf.
func TestEligibleUsers_GeschlossenesKontoAusgeschlossen(t *testing.T) {
	db := testutil.NewDB(t)
	seasonID := testutil.CreateSeason(t, db, "2025/26")
	team := testutil.CreateTeam(t, db, "A-Jugend")
	open := addPlayerToTeam(t, db, seasonID, team)
	closed := addPlayerToTeam(t, db, seasonID, team)
	if _, err := db.Exec(`UPDATE users SET closed_at = CURRENT_TIMESTAMP WHERE id = ?`, closed); err != nil {
		t.Fatal(err)
	}
	dt := createDutyTypeWithTarget(t, db, "Hallendienst", "spieler")
	slot := testutil.CreateDutySlot(t, db, dt, seasonID, team, 0, "2026-07-01")

	s := New(db, testutil.TestConfig(), nil)
	users, err := s.eligibleUsers(openSlot{id: slot, targetRole: "spieler", teamID: sql.NullInt64{Int64: int64(team), Valid: true}})
	if err != nil {
		t.Fatal(err)
	}
	if !containsUserID(users, open) {
		t.Errorf("offener Spieler fehlt: %+v", users)
	}
	if containsUserID(users, closed) {
		t.Errorf("geschlossenes Konto darf keine Erinnerung bekommen: %+v", users)
	}
}
