package kader_test

import (
	"net/http"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
	"github.com/team-stuttgart/teamwerk-oss/internal/kader"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// Ein Trainer hat kader:write nur in seinem Kader. Massen-Zuordnung in fremde
// Kader und das Anlegen des Standard-Kadersatzes brauchen vereinsweites Recht.
func TestKaderBulk_TrainerNurEigenerKader(t *testing.T) {
	db := testutil.NewDB(t)
	h := kader.NewHandler(db, hub.NewHub())
	seasonID := testutil.CreateSeason(t, db, "2025/26")
	ownKader := testutil.CreateKader(t, db, testutil.CreateTeam(t, db, "A-Jugend"), seasonID)
	foreignKader := testutil.CreateKader(t, db, testutil.CreateTeam(t, db, "B-Jugend"), seasonID)

	trainerUser := testutil.CreateUser(t, db, "standard")
	trainerMember := testutil.CreateMember(t, db, trainerUser)
	if _, err := db.Exec(`INSERT INTO member_club_functions (member_id, function) VALUES (?, 'trainer')`, trainerMember); err != nil {
		t.Fatal(err)
	}
	testutil.AddKaderTrainer(t, db, ownKader, trainerMember)
	tok := testutil.DBToken(t, db, trainerUser)

	srv := testutil.NewServer(t, func(r chi.Router) {
		r.Post("/api/kader/auto-assign", h.AutoAssign)
		r.Post("/api/kader", h.InitializeKader)
	})

	cases := []struct {
		name, path string
		body       map[string]any
		want       int
	}{
		{"auto-assign fremder Kader", "/api/kader/auto-assign", map[string]any{"kader_ids": []int{ownKader, foreignKader}}, http.StatusForbidden},
		{"auto-assign eigener Kader", "/api/kader/auto-assign", map[string]any{"kader_ids": []int{ownKader}}, http.StatusOK},
		{"Standard-Kadersatz", "/api/kader", map[string]any{"season_id": seasonID}, http.StatusForbidden},
	}
	for _, c := range cases {
		res := testutil.Post(t, srv, c.path, tok, c.body)
		res.Body.Close()
		if res.StatusCode != c.want {
			t.Errorf("%s: erwartet %d, bekam %d", c.name, c.want, res.StatusCode)
		}
	}
}
