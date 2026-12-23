package attendance_test

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// Trainingsspiele (games.is_training) zählen in keiner Anwesenheits-Auswertung
// (Change trainingsspiel-scoreboard): weder in der Mannschafts- noch in der
// Mitgliedsstatistik, und sie stehen nicht in der Liste offener Erfassungen.

func markTraining(t *testing.T, db *sql.DB, gameID int) {
	t.Helper()
	if _, err := db.Exec(`UPDATE games SET is_training = 1 WHERE id = ?`, gameID); err != nil {
		t.Fatalf("is_training: %v", err)
	}
}

func TestStats_TrainingsspielZaehltNicht(t *testing.T) {
	db := testutil.NewDB(t)
	seasonID := testutil.CreateSeason(t, db, "2025/26")
	teamID := testutil.CreateTeam(t, db, "Team A")
	trainerUserID, kaderID := makeTrainer(t, db, teamID, seasonID)
	user := testutil.CreateUser(t, db, "standard")
	player := testutil.CreateMember(t, db, user)
	addKaderMember(t, db, kaderID, player)

	regular := testutil.CreateGame(t, db, seasonID, teamID, pastDate1)
	recordGameAttendance(t, db, regular, player, 1)
	training := testutil.CreateGame(t, db, seasonID, teamID, pastDate2)
	recordGameAttendance(t, db, training, player, 1)
	markTraining(t, db, training)

	srv := testServer(t, db)

	teamTok := testutil.Token(t, trainerUserID, "standard", []string{clubFnTrainr})
	res := testutil.Get(t, srv, fmt.Sprintf("/api/teams/%d/attendance-stats", teamID), teamTok)
	defer res.Body.Close()
	var team map[string]any
	json.NewDecoder(res.Body).Decode(&team)
	m := team["regular_members"].([]any)[0].(map[string]any)
	if got := int(m["game_present"].(float64)); got != 1 {
		t.Errorf("Mannschaftsstatistik game_present = %d, erwartet 1 (Trainingsspiel zählt nicht)", got)
	}

	memTok := testutil.Token(t, user, "standard", []string{"spieler"})
	mres := testutil.Get(t, srv, fmt.Sprintf("/api/members/%d/attendance-stats", player), memTok)
	defer mres.Body.Close()
	if mres.StatusCode != http.StatusOK {
		t.Fatalf("member stats: %d", mres.StatusCode)
	}
	var member map[string]any
	json.NewDecoder(mres.Body).Decode(&member)
	if got := int(member["counts"].(map[string]any)["game_present"].(float64)); got != 1 {
		t.Errorf("Mitgliedsstatistik game_present = %d, erwartet 1", got)
	}
	for _, e := range member["events"].([]any) {
		if ev := e.(map[string]any); int(ev["event_id"].(float64)) == training && ev["event_type"] == "game" {
			t.Errorf("Trainingsspiel steht in der Ereignisliste: %v", ev)
		}
	}
}

func TestGetTeamOpen_TrainingsspielNichtOffen(t *testing.T) {
	db := testutil.NewDB(t)
	seasonID := testutil.CreateSeason(t, db, "2025/26")
	teamID := testutil.CreateTeam(t, db, "Team A")
	trainerUserID, _ := makeTrainer(t, db, teamID, seasonID)
	regular := testutil.CreateGame(t, db, seasonID, teamID, pastDate1)
	training := testutil.CreateGame(t, db, seasonID, teamID, pastDate2)
	markTraining(t, db, training)

	srv := testServer(t, db)
	token := testutil.Token(t, trainerUserID, "standard", []string{clubFnTrainr})
	res := testutil.Get(t, srv, fmt.Sprintf("/api/teams/%d/attendance-open", teamID), token)
	defer res.Body.Close()
	var resp struct {
		Open []struct {
			EventID   int    `json:"event_id"`
			EventType string `json:"event_type"`
		} `json:"open"`
	}
	json.NewDecoder(res.Body).Decode(&resp)
	for _, it := range resp.Open {
		if it.EventType == "game" && it.EventID == training {
			t.Errorf("Trainingsspiel %d steht als offene Erfassung", training)
		}
	}
	found := false
	for _, it := range resp.Open {
		if it.EventType == "game" && it.EventID == regular {
			found = true
		}
	}
	if !found {
		t.Errorf("reguläres Spiel %d fehlt in den offenen Erfassungen: %+v", regular, resp.Open)
	}
}
