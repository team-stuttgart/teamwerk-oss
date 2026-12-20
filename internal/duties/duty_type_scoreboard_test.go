package duties_test

// HTTP-Tests für das Zeitnehmer-Kennzeichen am Diensttyp
// (trainingsspiel-scoreboard, Vorbild video-download-duty-upload): `grants_scoreboard` ist wie `end_at_next_duty`
// ein reines bool-Flag ohne eigene Validierung — geprüft wird nur die Persistenz
// über Create/Update/List.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/duties"
	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

func typeGrantsScoreboard(t *testing.T, srv *httptest.Server, token string, id int) bool {
	t.Helper()
	res := testutil.Get(t, srv, "/api/duty-types", token)
	defer res.Body.Close()
	var list []struct {
		ID               int  `json:"id"`
		GrantsScoreboard bool `json:"grants_scoreboard"`
	}
	if err := json.NewDecoder(res.Body).Decode(&list); err != nil {
		t.Fatalf("decode duty-types: %v", err)
	}
	for _, dt := range list {
		if dt.ID == id {
			return dt.GrantsScoreboard
		}
	}
	t.Fatalf("Diensttyp %d nicht in der Liste", id)
	return false
}

func TestCreateType_GrantsScoreboardIsPersisted(t *testing.T) {
	db := testutil.NewDB(t)
	h := duties.NewHandler(db, testutil.TestConfig(), hub.NewHub())
	userID := testutil.CreateUser(t, db, "standard")
	token := testutil.Token(t, userID, "standard", []string{"vorstand"})
	srv := typeServer(t, h)

	res := testutil.Post(t, srv, "/api/duty-types", token, map[string]any{
		"name": "Zeitnehmer", "hours_value": 2.0, "default_anchor": "start",
		"grants_scoreboard": true,
	})
	res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("erwartet 201, bekam %d", res.StatusCode)
	}

	var id int
	var stored bool
	if err := db.QueryRow(
		`SELECT id, grants_scoreboard FROM duty_types WHERE name='Zeitnehmer'`).Scan(&id, &stored); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if !stored {
		t.Error("grants_scoreboard soll gespeichert sein")
	}
	if got := typeGrantsScoreboard(t, srv, token, id); !got {
		t.Error("ListTypes soll grants_scoreboard=true liefern")
	}
}

func TestCreateType_GrantsScoreboardDefaultsFalse(t *testing.T) {
	db := testutil.NewDB(t)
	h := duties.NewHandler(db, testutil.TestConfig(), hub.NewHub())
	userID := testutil.CreateUser(t, db, "standard")
	token := testutil.Token(t, userID, "standard", []string{"vorstand"})
	srv := typeServer(t, h)

	res := testutil.Post(t, srv, "/api/duty-types", token, map[string]any{
		"name": "Kuchen", "hours_value": 1.0, "default_anchor": "start",
	})
	res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("erwartet 201, bekam %d", res.StatusCode)
	}

	var stored bool
	if err := db.QueryRow(
		`SELECT grants_scoreboard FROM duty_types WHERE name='Kuchen'`).Scan(&stored); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if stored {
		t.Error("grants_scoreboard soll ohne explizite Angabe false bleiben")
	}
}

func TestUpdateType_GrantsScoreboardRoundtrip(t *testing.T) {
	db := testutil.NewDB(t)
	h := duties.NewHandler(db, testutil.TestConfig(), hub.NewHub())
	dtID := createDutyType(t, db, "Zeitnehmer", 2.0)
	userID := testutil.CreateUser(t, db, "standard")
	token := testutil.Token(t, userID, "standard", []string{"vorstand"})
	srv := typeServer(t, h)

	body := map[string]any{
		"name": "Zeitnehmer", "hours_value": 2.0, "default_anchor": "start",
		"grants_scoreboard": true,
	}
	res := testutil.Put(t, srv, "/api/duty-types/"+itoa(dtID), token, body)
	res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("erwartet 204, bekam %d", res.StatusCode)
	}
	if got := typeGrantsScoreboard(t, srv, token, dtID); !got {
		t.Fatal("erwartet grants_scoreboard=true nach dem Setzen")
	}

	body["grants_scoreboard"] = false
	res = testutil.Put(t, srv, "/api/duty-types/"+itoa(dtID), token, body)
	res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("erwartet 204 beim Zurücksetzen, bekam %d", res.StatusCode)
	}
	if got := typeGrantsScoreboard(t, srv, token, dtID); got {
		t.Error("erwartet grants_scoreboard=false nach dem Zurücksetzen")
	}
}

// Ohne Recht „Dienste verwalten“ lässt sich das Merkmal nicht setzen.
func TestUpdateType_GrantsScoreboardForbiddenForMember(t *testing.T) {
	db := testutil.NewDB(t)
	h := duties.NewHandler(db, testutil.TestConfig(), hub.NewHub())
	dtID := createDutyType(t, db, "Zeitnehmer", 2.0)
	userID := testutil.CreateUser(t, db, "standard")
	token := testutil.Token(t, userID, "standard", nil)
	srv := typeServer(t, h)

	res := testutil.Put(t, srv, "/api/duty-types/"+itoa(dtID), token, map[string]any{
		"name": "Zeitnehmer", "hours_value": 2.0, "default_anchor": "start", "grants_scoreboard": true,
	})
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("erwartet 403, bekam %d", res.StatusCode)
	}
	var stored bool
	db.QueryRow(`SELECT grants_scoreboard FROM duty_types WHERE id=?`, dtID).Scan(&stored)
	if stored {
		t.Error("Merkmal darf ohne Recht nicht gesetzt werden")
	}
}
