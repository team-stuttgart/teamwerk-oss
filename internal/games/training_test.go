package games_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

func trainingBody(teamID, seasonID int, eventType string, training bool) map[string]any {
	return map[string]any{
		"date": "2026-06-15", "time": "18:00", "opponent": "Auswahl A-Jugend",
		"team_ids": []int{teamID}, "event_type": eventType, "season_id": seasonID,
		"is_training": training,
	}
}

func getGame(t *testing.T, srv *httptest.Server, gameID int, token string) map[string]any {
	t.Helper()
	res := testutil.Get(t, srv, fmt.Sprintf("/api/games/%d", gameID), token)
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET game: %d", res.StatusCode)
	}
	var out struct {
		Game map[string]any `json:"game"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return out.Game
}

// TestCreateGame_Trainingsspiel: ein Heimspiel mit is_training wird als
// Trainingsspiel gespeichert und in Detail und Liste ausgegeben; es bleibt
// ein Heimspiel (event_type unverändert).
func TestCreateGame_Trainingsspiel(t *testing.T) {
	db := testutil.NewDB(t)
	seasonID := testutil.CreateSeason(t, db, "2025/26")
	teamID := testutil.CreateTeam(t, db, "Team A")
	adminID := testutil.CreateUser(t, db, "admin")
	srv := testServer(t, db)
	token := testutil.Token(t, adminID, "admin", nil)

	res := testutil.Post(t, srv, "/api/games", token, trainingBody(teamID, seasonID, "heim", true))
	var created struct {
		ID int `json:"id"`
	}
	json.NewDecoder(res.Body).Decode(&created)
	res.Body.Close()
	if res.StatusCode != http.StatusCreated || created.ID == 0 {
		t.Fatalf("create: %d id=%d", res.StatusCode, created.ID)
	}

	var stored int
	db.QueryRow(`SELECT is_training FROM games WHERE id=?`, created.ID).Scan(&stored)
	if stored != 1 {
		t.Errorf("is_training gespeichert = %d, erwartet 1", stored)
	}
	detail := getGame(t, srv, created.ID, token)
	if detail["is_training"] != true {
		t.Errorf("Detail is_training = %v, erwartet true", detail["is_training"])
	}
	if detail["event_type"] != "heim" {
		t.Errorf("event_type = %v, Trainingsspiel bleibt ein Heimspiel", detail["event_type"])
	}

	lres := testutil.Get(t, srv, "/api/games?from=2026-06-01&to=2026-06-30", token)
	defer lres.Body.Close()
	var list struct {
		Items []struct {
			ID         int  `json:"id"`
			IsTraining bool `json:"is_training"`
		} `json:"items"`
	}
	json.NewDecoder(lres.Body).Decode(&list)
	found := false
	for _, g := range list.Items {
		if g.ID == created.ID {
			found = true
			if !g.IsTraining {
				t.Error("Liste: is_training fehlt")
			}
		}
	}
	if !found {
		t.Errorf("Spiel fehlt in der Liste (%d Einträge, Status %d)", len(list.Items), lres.StatusCode)
	}
}

// TestCreateGame_TrainingsspielNichtFuerGenerisch: Sonstiges ist kein Spiel.
func TestCreateGame_TrainingsspielNichtFuerGenerisch(t *testing.T) {
	db := testutil.NewDB(t)
	seasonID := testutil.CreateSeason(t, db, "2025/26")
	teamID := testutil.CreateTeam(t, db, "Team A")
	adminID := testutil.CreateUser(t, db, "admin")
	srv := testServer(t, db)
	token := testutil.Token(t, adminID, "admin", nil)

	res := testutil.Post(t, srv, "/api/games", token, trainingBody(teamID, seasonID, "generisch", true))
	res.Body.Close()
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", res.StatusCode)
	}
	var n int
	db.QueryRow(`SELECT COUNT(*) FROM games`).Scan(&n)
	if n != 0 {
		t.Errorf("%d Spiele gespeichert, erwartet 0", n)
	}
}

// TestUpdateGame_TrainingsspielUmschalten: nachträglich setzen und lösen; ein
// zu „Sonstiges“ umgestellter Termin verliert das Kennzeichen.
func TestUpdateGame_TrainingsspielUmschalten(t *testing.T) {
	db := testutil.NewDB(t)
	seasonID := testutil.CreateSeason(t, db, "2025/26")
	teamID := testutil.CreateTeam(t, db, "Team A")
	gameID := testutil.CreateGame(t, db, seasonID, teamID, "2026-06-14")
	adminID := testutil.CreateUser(t, db, "admin")
	srv := testServer(t, db)
	token := testutil.Token(t, adminID, "admin", nil)

	put := func(body map[string]any) int {
		res := testutil.Put(t, srv, fmt.Sprintf("/api/games/%d", gameID), token, body)
		res.Body.Close()
		return res.StatusCode
	}
	base := func() map[string]any {
		return map[string]any{"date": "2026-06-14", "time": "18:00", "opponent": "Gegner"}
	}
	is := func() int {
		var v int
		db.QueryRow(`SELECT is_training FROM games WHERE id=?`, gameID).Scan(&v)
		return v
	}

	b := base()
	b["is_training"] = true
	if code := put(b); code != http.StatusOK || is() != 1 {
		t.Fatalf("setzen: Status %d, is_training %d", code, is())
	}
	if code := put(base()); code != http.StatusOK || is() != 1 {
		t.Errorf("ohne Feld muss unverändert bleiben: Status %d, is_training %d", code, is())
	}
	b = base()
	b["is_training"] = false
	if code := put(b); code != http.StatusOK || is() != 0 {
		t.Errorf("lösen: Status %d, is_training %d", code, is())
	}

	b = base()
	b["is_training"] = true
	put(b)
	b = base()
	b["event_type"] = "generisch"
	if code := put(b); code != http.StatusOK || is() != 0 {
		t.Errorf("Umstellung auf Sonstiges: Status %d, is_training %d, erwartet 0", code, is())
	}
	b = base()
	b["event_type"] = "generisch"
	b["is_training"] = true
	if code := put(b); code != http.StatusBadRequest {
		t.Errorf("generisch + Kennzeichen: Status %d, erwartet 400", code)
	}
}

// TestListMyGames_Trainingsspiel: auch „Meine Spiele“ (Terminliste) liefert das Kennzeichen.
func TestListMyGames_Trainingsspiel(t *testing.T) {
	db := testutil.NewDB(t)
	seasonID := testutil.CreateSeason(t, db, "2025/26")
	teamID := testutil.CreateTeam(t, db, "Team A")
	adminID := testutil.CreateUser(t, db, "admin")
	training := testutil.CreateGame(t, db, seasonID, teamID, "2026-06-15")
	regular := testutil.CreateGame(t, db, seasonID, teamID, "2026-06-16")
	if _, err := db.Exec(`UPDATE games SET is_training = 1 WHERE id = ?`, training); err != nil {
		t.Fatal(err)
	}
	srv := testServer(t, db)
	token := testutil.Token(t, adminID, "admin", nil)

	res := testutil.Get(t, srv, "/api/games/my?from=2026-06-01&to=2026-06-30", token)
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", res.StatusCode)
	}
	var list []struct {
		ID         int  `json:"id"`
		IsTraining bool `json:"is_training"`
	}
	if err := json.NewDecoder(res.Body).Decode(&list); err != nil {
		t.Fatalf("decode: %v", err)
	}
	got := map[int]bool{}
	for _, g := range list {
		got[g.ID] = g.IsTraining
	}
	if v, ok := got[training]; !ok || !v {
		t.Errorf("Trainingsspiel %d: is_training = %v (vorhanden: %v), erwartet true", training, v, ok)
	}
	if v, ok := got[regular]; !ok || v {
		t.Errorf("reguläres Spiel %d: is_training = %v (vorhanden: %v), erwartet false", regular, v, ok)
	}
}
