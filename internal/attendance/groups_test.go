package attendance_test

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// groupWorld: eine Mannschaft und eine Übungsgruppe in derselben Saison, ein
// Spieler in beiden, je ein vergangener erfasster Termin mit Anwesenheit.
type groupWorld struct {
	db             *sql.DB
	seasonID       int
	teamID         int
	groupID        int
	playerMemberID int
	groupTrainerID int // user_id
	teamTrainerID  int // user_id
}

func newGroupWorld(t *testing.T) groupWorld {
	t.Helper()
	db := testutil.NewDB(t)
	w := groupWorld{db: db}
	w.seasonID = testutil.CreateSeason(t, db, "2025/26")
	w.teamID = testutil.CreateTeam(t, db, "Team A")

	var teamKaderID int
	w.teamTrainerID, teamKaderID = makeTrainer(t, db, w.teamID, w.seasonID)

	w.playerMemberID = testutil.CreateMember(t, db, testutil.CreateUser(t, db, "standard"))
	testutil.AddKaderMember(t, db, teamKaderID, w.playerMemberID)

	w.groupID = testutil.CreatePracticeGroup(t, db, w.seasonID, "Torwarttraining")
	testutil.AddKaderMember(t, db, w.groupID, w.playerMemberID)
	w.groupTrainerID = testutil.CreateUser(t, db, "standard")
	gtMember := testutil.CreateMember(t, db, w.groupTrainerID)
	if _, err := db.Exec(`INSERT INTO member_club_functions (member_id, function) VALUES (?, ?)`,
		gtMember, clubFnTrainr); err != nil {
		t.Fatalf("club function: %v", err)
	}
	testutil.AddKaderTrainer(t, db, w.groupID, gtMember)

	teamSession := testutil.CreateTrainingSession(t, db, w.teamID, w.seasonID, pastDate1)
	markTracked(t, db, teamSession)
	markPresent(t, db, teamSession, w.playerMemberID)

	groupSession := testutil.CreateTrainingSessionForKader(t, db, w.groupID, w.seasonID, pastDate2, "Torwarttraining")
	markTracked(t, db, groupSession)
	markPresent(t, db, groupSession, w.playerMemberID)
	return w
}

type groupStatsBody struct {
	GroupID   int    `json:"group_id"`
	GroupName string `json:"group_name"`
	Members   []struct {
		MemberID        int `json:"member_id"`
		TrainingPresent int `json:"training_present"`
		TrainingMissed  int `json:"training_missed"`
		GamePresent     int `json:"game_present"`
	} `json:"members"`
}

// TestGetGroupStats_ZaehltNurGruppentrainings: die Gruppen-Statistik zählt den
// Gruppentermin und nicht den Mannschaftstermin desselben Mitglieds — das
// Spiegelbild zu TestAttendanceStats_UebungsgruppeTauchtNichtAuf.
func TestGetGroupStats_ZaehltNurGruppentrainings(t *testing.T) {
	w := newGroupWorld(t)
	srv := testServer(t, w.db)
	token := testutil.Token(t, w.groupTrainerID, "standard", []string{clubFnTrainr})

	res := testutil.Get(t, srv, fmt.Sprintf("/api/practice-groups/%d/attendance-stats", w.groupID), token)
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("erwartet 200, bekommen %d", res.StatusCode)
	}
	var body groupStatsBody
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.GroupID != w.groupID || body.GroupName != "Torwarttraining" {
		t.Errorf("Kopf = %d/%q, erwartet %d/Torwarttraining", body.GroupID, body.GroupName, w.groupID)
	}
	if len(body.Members) != 1 || body.Members[0].MemberID != w.playerMemberID {
		t.Fatalf("erwartet genau das Gruppenmitglied, bekommen %+v", body.Members)
	}
	if m := body.Members[0]; m.TrainingPresent != 1 || m.TrainingMissed != 0 || m.GamePresent != 0 {
		t.Errorf("Zähler = %+v, erwartet nur den einen Gruppentermin als anwesend", m)
	}
}

func TestGetGroupStats_SportlicheLeitung_OK(t *testing.T) {
	w := newGroupWorld(t)
	srv := testServer(t, w.db)
	uid := testutil.CreateUser(t, w.db, "standard")
	token := testutil.Token(t, uid, "standard", []string{clubFnSL})

	res := testutil.Get(t, srv, fmt.Sprintf("/api/practice-groups/%d/attendance-stats", w.groupID), token)
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("erwartet 200, bekommen %d", res.StatusCode)
	}
}

// TestGetGroupStats_FremderTrainer_403: der Trainer der Mannschaft trainiert
// die Gruppe nicht und sieht ihre Statistik deshalb nicht, obwohl ein
// Mitglied in beiden ist.
func TestGetGroupStats_FremderTrainer_403(t *testing.T) {
	w := newGroupWorld(t)
	srv := testServer(t, w.db)
	token := testutil.Token(t, w.teamTrainerID, "standard", []string{clubFnTrainr})

	for _, p := range []string{"attendance-stats", "attendance-open"} {
		res := testutil.Get(t, srv, fmt.Sprintf("/api/practice-groups/%d/%s", w.groupID, p), token)
		res.Body.Close()
		if res.StatusCode != http.StatusForbidden {
			t.Errorf("%s: erwartet 403, bekommen %d", p, res.StatusCode)
		}
	}
}

// TestGetGroupStats_MannschaftskaderIst404: die Gruppen-Route löst nur
// kind='practice' auf — ein Mannschaftskader ist über sie nicht erreichbar.
func TestGetGroupStats_MannschaftskaderIst404(t *testing.T) {
	w := newGroupWorld(t)
	srv := testServer(t, w.db)
	adminID := testutil.CreateUser(t, w.db, "admin")
	token := testutil.Token(t, adminID, "admin", nil)

	var teamKaderID int
	if err := w.db.QueryRow(`SELECT id FROM kader WHERE team_id = ?`, w.teamID).Scan(&teamKaderID); err != nil {
		t.Fatalf("Mannschaftskader: %v", err)
	}
	for _, id := range []int{teamKaderID, 99999} {
		for _, p := range []string{"attendance-stats", "attendance-open"} {
			res := testutil.Get(t, srv, fmt.Sprintf("/api/practice-groups/%d/%s", id, p), token)
			res.Body.Close()
			if res.StatusCode != http.StatusNotFound {
				t.Errorf("id %d %s: erwartet 404, bekommen %d", id, p, res.StatusCode)
			}
		}
	}
}

func TestGetGroupStats_Unauthenticated(t *testing.T) {
	w := newGroupWorld(t)
	srv := testServer(t, w.db)
	res := testutil.Get(t, srv, fmt.Sprintf("/api/practice-groups/%d/attendance-stats", w.groupID), "")
	res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("erwartet 401, bekommen %d", res.StatusCode)
	}
}

// TestGetGroupOpen_NurGruppentermine: offene und ausgeschlossene Erfassungen
// der Gruppe, ohne Mannschaftstermine.
func TestGetGroupOpen_NurGruppentermine(t *testing.T) {
	w := newGroupWorld(t)
	open := testutil.CreateTrainingSessionForKader(t, w.db, w.groupID, w.seasonID, "2026-05-21", "Offen")
	excluded := testutil.CreateTrainingSessionForKader(t, w.db, w.groupID, w.seasonID, "2026-05-22", "Ausgeschlossen")
	if _, err := w.db.Exec(`UPDATE training_sessions SET attendance_excluded = 1 WHERE id = ?`, excluded); err != nil {
		t.Fatalf("exclude: %v", err)
	}
	testutil.CreateTrainingSession(t, w.db, w.teamID, w.seasonID, "2026-05-23") // Mannschaft, offen

	srv := testServer(t, w.db)
	token := testutil.Token(t, w.groupTrainerID, "standard", []string{clubFnTrainr})
	res := testutil.Get(t, srv, fmt.Sprintf("/api/practice-groups/%d/attendance-open", w.groupID), token)
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("erwartet 200, bekommen %d", res.StatusCode)
	}
	var body struct {
		Open []struct {
			EventID int `json:"event_id"`
		} `json:"open"`
		Excluded []struct {
			EventID int `json:"event_id"`
		} `json:"excluded"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(body.Open) != 1 || body.Open[0].EventID != open {
		t.Errorf("open = %+v, erwartet nur Termin %d", body.Open, open)
	}
	if len(body.Excluded) != 1 || body.Excluded[0].EventID != excluded {
		t.Errorf("excluded = %+v, erwartet nur Termin %d", body.Excluded, excluded)
	}
}
