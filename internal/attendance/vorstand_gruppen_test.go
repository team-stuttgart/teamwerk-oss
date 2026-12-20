package attendance_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// Vorstand sieht die Anwesenheit aller Mannschaften, Übungsgruppen und
// Mitglieder (wie sportliche Leitung). Und ein Kind, das nur in einer
// Übungsgruppe steht, bekam im Profil „Statistik konnte nicht geladen werden“:
// Der Trainer-Zweig von canSeeMemberStats kannte nur Mannschaftskader (403),
// und die Mitgliedsstatistik zählte Gruppentrainings nicht.

type memberStatsBody struct {
	Counts struct {
		TrainingPresent int `json:"training_present"`
	} `json:"counts"`
	Events []struct {
		EventType string `json:"event_type"`
	} `json:"events"`
}

func getMemberStats(t *testing.T, w groupWorld, token string, memberID int) (int, memberStatsBody) {
	t.Helper()
	srv := testServer(t, w.db)
	res := testutil.Get(t, srv, fmt.Sprintf("/api/members/%d/attendance-stats?season=%d", memberID, w.seasonID), token)
	defer res.Body.Close()
	var body memberStatsBody
	if res.StatusCode == http.StatusOK {
		if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
	}
	return res.StatusCode, body
}

func TestVorstand_SiehtTeamGruppeUndMitglied(t *testing.T) {
	w := newGroupWorld(t)
	srv := testServer(t, w.db)
	vorstand := testutil.Token(t, testutil.CreateUser(t, w.db, "standard"), "standard", []string{"vorstand"})

	for _, path := range []string{
		fmt.Sprintf("/api/teams/%d/attendance-stats?season=%d", w.teamID, w.seasonID),
		fmt.Sprintf("/api/teams/%d/attendance-open", w.teamID),
		fmt.Sprintf("/api/practice-groups/%d/attendance-stats", w.groupID),
		fmt.Sprintf("/api/practice-groups/%d/attendance-open", w.groupID),
		fmt.Sprintf("/api/members/%d/attendance-stats?season=%d", w.playerMemberID, w.seasonID),
	} {
		res := testutil.Get(t, srv, path, vorstand)
		res.Body.Close()
		if res.StatusCode != http.StatusOK {
			t.Errorf("Vorstand %s: status %d, want 200", path, res.StatusCode)
		}
	}
}

func TestOhneFunktion_KeineFremdeAnwesenheit(t *testing.T) {
	w := newGroupWorld(t)
	srv := testServer(t, w.db)
	// Kassierer ist keine Lese-Funktion für Anwesenheit.
	tok := testutil.Token(t, testutil.CreateUser(t, w.db, "standard"), "standard", []string{"kassierer"})

	for _, path := range []string{
		fmt.Sprintf("/api/teams/%d/attendance-stats?season=%d", w.teamID, w.seasonID),
		fmt.Sprintf("/api/practice-groups/%d/attendance-stats", w.groupID),
		fmt.Sprintf("/api/members/%d/attendance-stats?season=%d", w.playerMemberID, w.seasonID),
	} {
		res := testutil.Get(t, srv, path, tok)
		res.Body.Close()
		if res.StatusCode != http.StatusForbidden {
			t.Errorf("Kassierer %s: status %d, want 403", path, res.StatusCode)
		}
	}
}

func TestMitgliedsstatistik_ZaehltUebungsgruppenTrainings(t *testing.T) {
	w := newGroupWorld(t)
	tok := testutil.Token(t, w.teamTrainerID, "standard", []string{clubFnTrainr})

	status, body := getMemberStats(t, w, tok, w.playerMemberID)
	if status != http.StatusOK {
		t.Fatalf("status %d, want 200", status)
	}
	// Ein Mannschafts- und ein Gruppentermin, bei beiden anwesend.
	if body.Counts.TrainingPresent != 2 {
		t.Errorf("training_present = %d, want 2 (Mannschaft + Übungsgruppe)", body.Counts.TrainingPresent)
	}
}

// Kind nur in der Übungsgruppe: der Gruppentrainer öffnet es vom Drilldown aus.
func TestMitgliedsstatistik_ReinesGruppenkindFuerGruppentrainer(t *testing.T) {
	w := newGroupWorld(t)
	child := testutil.CreateMember(t, w.db, testutil.CreateUser(t, w.db, "standard"))
	testutil.AddKaderMember(t, w.db, w.groupID, child)
	session := testutil.CreateTrainingSessionForKader(t, w.db, w.groupID, w.seasonID, pastDate1, "Torwarttraining")
	markTracked(t, w.db, session)
	markPresent(t, w.db, session, child)

	groupTrainer := testutil.Token(t, w.groupTrainerID, "standard", []string{clubFnTrainr})
	status, body := getMemberStats(t, w, groupTrainer, child)
	if status != http.StatusOK {
		t.Fatalf("Gruppentrainer: status %d, want 200", status)
	}
	if body.Counts.TrainingPresent != 1 || len(body.Events) == 0 {
		t.Errorf("Gruppentraining fehlt: present=%d events=%d", body.Counts.TrainingPresent, len(body.Events))
	}

	// Der Mannschaftstrainer trainiert das Kind nicht → weiterhin 403.
	teamTrainer := testutil.Token(t, w.teamTrainerID, "standard", []string{clubFnTrainr})
	if status, _ := getMemberStats(t, w, teamTrainer, child); status != http.StatusForbidden {
		t.Errorf("fremder Mannschaftstrainer: status %d, want 403", status)
	}
}
