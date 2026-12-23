package trainings_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil/prodserver"
)

// TestDeleteSession_TrainerInAZeugwartInB: Trainer in Kader A, in Kader B nur
// in einer Mannschaftsfunktion ohne Rechte — das Router-Gate (training: write)
// lässt durch, der Kader-Zuschnitt verlangt training: write in genau dem
// Kader (vereinsfunktionen-rechte, Task 6.3).
func TestDeleteSession_TrainerInAZeugwartInB(t *testing.T) {
	db := testutil.NewDB(t)
	season := testutil.CreateSeason(t, db, "2025/26")
	kaderA := testutil.CreateKader(t, db, testutil.CreateTeam(t, db, "Team A"), season)
	kaderB := testutil.CreateKader(t, db, testutil.CreateTeam(t, db, "Team B"), season)
	testutil.CreateTeamFunction(t, db, "zeugwart", nil)

	uid := testutil.CreateUser(t, db, "standard")
	mid := testutil.CreateMember(t, db, uid)
	testutil.AddClubFunction(t, db, mid, "trainer")
	testutil.AddClubFunction(t, db, mid, "zeugwart")
	testutil.AddKaderTrainer(t, db, kaderA, mid)
	testutil.AddKaderStaff(t, db, kaderB, mid, "zeugwart")
	tok := testutil.DBToken(t, db, uid)
	srv := prodserver.New(t, db)

	inA := testutil.CreateTrainingSessionForKader(t, db, kaderA, season, "2026-03-10", "Training A")
	inB := testutil.CreateTrainingSessionForKader(t, db, kaderB, season, "2026-03-10", "Training B")
	for id, want := range map[int]int{inB: http.StatusForbidden, inA: http.StatusNoContent} {
		res := testutil.Do(t, srv, http.MethodDelete, fmt.Sprintf("/api/training-sessions/%d", id), tok, nil)
		res.Body.Close()
		if res.StatusCode != want {
			t.Errorf("Training %d: Status %d, erwartet %d", id, res.StatusCode, want)
		}
	}
}

// TestGetSession_ReasonsNurFuerTrainerDiesesKaders: ein Trainer von Kader A,
// der als Elternteil einen Termin von Kader B sieht, bekommt dort nur den
// Absagegrund seines Kindes, nicht die der anderen (Absagegründe je Kader,
// vereinsfunktionen-rechte Task 6.3; Spec rsvp-reason-visibility).
func TestGetSession_ReasonsNurFuerTrainerDiesesKaders(t *testing.T) {
	db := testutil.NewDB(t)
	season := testutil.CreateSeason(t, db, "2025/26")
	kaderA := testutil.CreateKader(t, db, testutil.CreateTeam(t, db, "Team A"), season)
	kaderB := testutil.CreateKader(t, db, testutil.CreateTeam(t, db, "Team B"), season)

	uid := testutil.CreateUser(t, db, "standard")
	mid := testutil.CreateMember(t, db, uid)
	testutil.AddClubFunction(t, db, mid, "trainer")
	testutil.AddKaderTrainer(t, db, kaderA, mid)
	child := testutil.CreateMember(t, db, 0)
	testutil.AddFamilyLink(t, db, uid, child)
	testutil.AddKaderMember(t, db, kaderB, child)
	other := testutil.CreateMember(t, db, 0)
	testutil.AddKaderMember(t, db, kaderB, other)

	session := testutil.CreateTrainingSessionForKader(t, db, kaderB, season, "2026-03-10", "Training B")
	for _, m := range []int{child, other} {
		db.Exec(`INSERT INTO training_responses (training_id, member_id, responded_by, status, reason, responded_at)
			VALUES (?, ?, 1, 'declined', 'Grund', CURRENT_TIMESTAMP)`, session, m)
	}
	srv := prodserver.New(t, db)
	res := testutil.Get(t, srv, fmt.Sprintf("/api/training-sessions/%d", session), testutil.DBToken(t, db, uid))
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", res.StatusCode)
	}
	var body struct {
		Responses []struct {
			MemberID int     `json:"member_id"`
			Reason   *string `json:"reason"`
		} `json:"responses"`
	}
	json.NewDecoder(res.Body).Decode(&body)
	for _, r := range body.Responses {
		switch r.MemberID {
		case child:
			if r.Reason == nil {
				t.Error("Grund des eigenen Kindes fehlt")
			}
		case other:
			if r.Reason != nil {
				t.Error("Trainer eines anderen Kaders sieht fremden Absagegrund")
			}
		}
	}
}

// TestGetSession_EintragungOhneFunktionSiehtKeineGruende: im Kader als Trainer
// eingetragen, die Funktion aber nicht (mehr) getragen — der Termin bleibt
// lesbar (Zugehörigkeit), die Absagegründe nicht. Die Gründe hängen an der
// getragenen Funktion im Token, nicht an der Eintragung (Rechte-Differenz
// gegen das Original, vereinsfunktionen-rechte).
func TestGetSession_EintragungOhneFunktionSiehtKeineGruende(t *testing.T) {
	db := testutil.NewDB(t)
	season := testutil.CreateSeason(t, db, "2025/26")
	kader := testutil.CreateKader(t, db, testutil.CreateTeam(t, db, "Team A"), season)

	uid := testutil.CreateUser(t, db, "standard")
	mid := testutil.CreateMember(t, db, uid)
	testutil.AddKaderTrainer(t, db, kader, mid)
	other := testutil.CreateMember(t, db, 0)
	testutil.AddKaderMember(t, db, kader, other)

	session := testutil.CreateTrainingSessionForKader(t, db, kader, season, "2026-03-10", "Training")
	db.Exec(`INSERT INTO training_responses (training_id, member_id, responded_by, status, reason, responded_at)
		VALUES (?, ?, 1, 'declined', 'Grund', CURRENT_TIMESTAMP)`, session, other)
	srv := prodserver.New(t, db)
	res := testutil.Get(t, srv, fmt.Sprintf("/api/training-sessions/%d", session), testutil.DBToken(t, db, uid))
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", res.StatusCode)
	}
	var body struct {
		Responses []struct {
			Reason *string `json:"reason"`
		} `json:"responses"`
	}
	json.NewDecoder(res.Body).Decode(&body)
	if len(body.Responses) != 1 {
		t.Fatalf("erwartet 1 Rückmeldung, got %d", len(body.Responses))
	}
	if body.Responses[0].Reason != nil {
		t.Errorf("Grund sichtbar ohne getragene Funktion: %q", *body.Responses[0].Reason)
	}
}

// TestRespond_FuerAndere_NurImEigenenKader: ein Trainer von Kader A antwortet
// nicht für ein Mitglied auf einem Termin von Kader B; der Vorstand
// (vereinsweit training: read) weiterhin (seed-mapping.md Δ18).
func TestRespond_FuerAndere_NurImEigenenKader(t *testing.T) {
	db := testutil.NewDB(t)
	season := testutil.CreateSeason(t, db, "2025/26")
	kaderA := testutil.CreateKader(t, db, testutil.CreateTeam(t, db, "Team A"), season)
	kaderB := testutil.CreateKader(t, db, testutil.CreateTeam(t, db, "Team B"), season)
	sessionA := testutil.CreateTrainingSessionForKader(t, db, kaderA, season, "2027-03-10", "Training A")
	sessionB := testutil.CreateTrainingSessionForKader(t, db, kaderB, season, "2027-03-10", "Training B")
	playerA, playerB := testutil.CreateMember(t, db, 0), testutil.CreateMember(t, db, 0)
	testutil.AddKaderMember(t, db, kaderA, playerA)
	testutil.AddKaderMember(t, db, kaderB, playerB)

	trainer := testutil.CreateUser(t, db, "standard")
	tm := testutil.CreateMember(t, db, trainer)
	testutil.AddClubFunction(t, db, tm, "trainer")
	testutil.AddKaderTrainer(t, db, kaderA, tm)
	vorstand := testutil.CreateUser(t, db, "standard")
	testutil.AddClubFunction(t, db, testutil.CreateMember(t, db, vorstand), "vorstand")
	srv := prodserver.New(t, db)

	cases := []struct {
		name            string
		user            int
		session, member int
		want            int
	}{
		{"Trainer A für Spieler A", trainer, sessionA, playerA, http.StatusNoContent},
		{"Trainer A für Spieler B", trainer, sessionB, playerB, http.StatusForbidden},
		{"Vorstand für Spieler B", vorstand, sessionB, playerB, http.StatusNoContent},
	}
	for _, c := range cases {
		res := testutil.Post(t, srv, fmt.Sprintf("/api/training-sessions/%d/respond", c.session), testutil.DBToken(t, db, c.user),
			map[string]any{"status": "declined", "reason": "Grund", "member_id": c.member})
		res.Body.Close()
		if res.StatusCode != c.want {
			t.Errorf("%s: Status %d, erwartet %d", c.name, res.StatusCode, c.want)
		}
	}
}
