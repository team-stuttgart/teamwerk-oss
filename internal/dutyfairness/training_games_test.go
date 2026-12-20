package dutyfairness_test

import (
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// Dienste an Trainingsspielen (games.is_training) fließen weder in die
// Gesamtsumme noch in die Zählung der Zuweisungen ein (Change
// trainingsspiel-scoreboard, Dienst-Bilanz und Fairness).
func TestCompute_DienstAmTrainingsspielZaehltNicht(t *testing.T) {
	f := newFixture(t)
	teamID, kaderID := f.team("Damen 1")
	userID := testutil.CreateUser(t, f.db, "standard")
	memberID := f.player(kaderID, userID)

	regular := f.gameSlot(teamID, day(-3), 1)
	f.assign(regular, userID, "fulfilled")
	training := f.gameSlot(teamID, day(-2), 1)
	f.assign(training, userID, "fulfilled")
	f.exec(`UPDATE games SET is_training = 1
	        WHERE id = (SELECT game_id FROM duty_slots WHERE id = ?)`, training)

	team := f.compute().Teams[teamID]
	m := member(t, team, memberID)
	if m.Geleistet != 1 {
		t.Errorf("geleistet = %v, erwartet 1 (Trainingsspiel-Dienst zählt nicht)", m.Geleistet)
	}
	if team.Total != 1 {
		t.Errorf("Total = %v, erwartet 1", team.Total)
	}
}
