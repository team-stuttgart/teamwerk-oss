package duties_test

import (
	"net/http"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/duties"
	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// Ein Trainer hat dienste:write nur in seinem Kader. Das Router-Gate (CanAny)
// lässt ihn durch; der Handler muss den Slot auf eigene Mannschaften begrenzen,
// sonst legt er Dienste in fremden Teams oder vereinsweit an (Push an alle).
func TestCreateSlot_TrainerNurImEigenenKader(t *testing.T) {
	db := testutil.NewDB(t)
	seasonID := testutil.CreateSeason(t, db, "2025/26")
	own := testutil.CreateTeam(t, db, "A-Jugend")
	foreign := testutil.CreateTeam(t, db, "B-Jugend")
	ownKader := testutil.CreateKader(t, db, own, seasonID)
	testutil.CreateKader(t, db, foreign, seasonID)
	foreignGame := testutil.CreateGame(t, db, seasonID, foreign, "2026-06-14")
	ownGame := testutil.CreateGame(t, db, seasonID, own, "2026-06-15")
	dtID := createDutyType(t, db, "Kasse", 2.0)

	trainerUser := testutil.CreateUser(t, db, "standard")
	trainerMember := testutil.CreateMember(t, db, trainerUser)
	if _, err := db.Exec(`INSERT INTO member_club_functions (member_id, function) VALUES (?, 'trainer')`, trainerMember); err != nil {
		t.Fatal(err)
	}
	testutil.AddKaderTrainer(t, db, ownKader, trainerMember)
	tok := testutil.DBToken(t, db, trainerUser)
	srv := testServer(t, duties.NewHandler(db, testutil.TestConfig(), hub.NewHub()))

	body := func(extra map[string]any) map[string]any {
		b := map[string]any{"event_name": "Kasse", "event_date": "2026-06-14", "duty_type_id": dtID, "slots_total": 1, "season_id": seasonID}
		for k, v := range extra {
			b[k] = v
		}
		return b
	}
	cases := []struct {
		name string
		body map[string]any
		want int
	}{
		{"vereinsweit ohne Team", body(nil), http.StatusForbidden},
		{"fremdes Team", body(map[string]any{"team_id": foreign}), http.StatusForbidden},
		{"fremdes Spiel", body(map[string]any{"game_id": foreignGame}), http.StatusForbidden},
		{"eigenes Team", body(map[string]any{"team_id": own}), http.StatusCreated},
		{"eigenes Spiel", body(map[string]any{"game_id": ownGame}), http.StatusCreated},
	}
	for _, c := range cases {
		res := testutil.Post(t, srv, "/api/duty-slots", tok, c.body)
		res.Body.Close()
		if res.StatusCode != c.want {
			t.Errorf("%s: erwartet %d, bekam %d", c.name, c.want, res.StatusCode)
		}
	}
	var n int
	db.QueryRow(`SELECT COUNT(*) FROM duty_slots`).Scan(&n)
	if n != 2 {
		t.Errorf("erwartet 2 angelegte Slots, gefunden %d", n)
	}
}
