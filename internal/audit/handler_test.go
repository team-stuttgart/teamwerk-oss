package audit_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/audit"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil/prodserver"
)

type listResponse struct {
	Items []audit.Entry `json:"items"`
	Total int           `json:"total"`
}

func list(t *testing.T, srv *httptest.Server, token, query string) (int, listResponse) {
	t.Helper()
	res := testutil.Get(t, srv, audit.Route+query, token)
	defer res.Body.Close()
	var body listResponse
	if res.StatusCode == http.StatusOK {
		if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
			t.Fatalf("decode: %v", err)
		}
	}
	return res.StatusCode, body
}

// Über den Prod-Router: eine Mutation erscheint im Protokoll mit Namen des
// Nutzers; der Statusfilter greift.
func TestAuditLog_AdminSiehtMutation(t *testing.T) {
	database := testutil.NewDB(t)
	adminID := testutil.CreateUser(t, database, "admin")
	userID := testutil.CreateUser(t, database, "standard")
	database.Exec(`UPDATE users SET first_name='Max', last_name='Mustermann' WHERE id=?`, userID) //nolint:errcheck
	srv := prodserver.New(t, database)

	res := testutil.Do(t, srv, http.MethodPut, "/api/profile/me", testutil.Token(t, userID, "standard", nil),
		map[string]string{"maps_provider": "apple"})
	res.Body.Close()

	status, body := list(t, srv, testutil.Token(t, adminID, "admin", nil), "?status=2xx&method=PUT")
	if status != http.StatusOK {
		t.Fatalf("Status %d", status)
	}
	if body.Total != 1 || len(body.Items) != 1 {
		t.Fatalf("Antwort = %+v, erwartet genau den PUT", body)
	}
	e := body.Items[0]
	if e.Route != "/api/profile/me" || e.Status != 204 || e.UserID == nil || *e.UserID != userID || e.UserName != "Max Mustermann" {
		t.Errorf("Eintrag = %+v", e)
	}
}

// Der Abruf des Protokolls ist selbst ein Eintrag.
func TestAuditLog_EinsichtWirdProtokolliert(t *testing.T) {
	database := testutil.NewDB(t)
	adminID := testutil.CreateUser(t, database, "admin")
	srv := prodserver.New(t, database)
	tok := testutil.Token(t, adminID, "admin", nil)

	list(t, srv, tok, "")
	_, body := list(t, srv, tok, "?route=audit-log")
	if body.Total < 1 {
		t.Fatalf("Einsicht nicht protokolliert: %+v", body)
	}
	e := body.Items[len(body.Items)-1]
	if e.Method != "GET" || e.Route != audit.Route || e.UserID == nil || *e.UserID != adminID {
		t.Errorf("Eintrag = %+v", e)
	}
}

func TestAuditLog_Zugriff(t *testing.T) {
	database := testutil.NewDB(t)
	vorstandID := testutil.CreateUser(t, database, "standard")
	srv := prodserver.New(t, database)

	if status, _ := list(t, srv, testutil.Token(t, vorstandID, "standard", []string{"vorstand"}), ""); status != http.StatusForbidden {
		t.Errorf("Vorstand ohne Admin-Rolle: %d, erwartet 403", status)
	}
	if status, _ := list(t, srv, "", ""); status != http.StatusUnauthorized {
		t.Errorf("ohne Token: %d, erwartet 401", status)
	}
}

func TestAuditLog_UngueltigeFilter400(t *testing.T) {
	database := testutil.NewDB(t)
	adminID := testutil.CreateUser(t, database, "admin")
	srv := prodserver.New(t, database)
	tok := testutil.Token(t, adminID, "admin", nil)

	for _, q := range []string{"?status=7xx", "?from=16.10.2026", "?to=gestern", "?method=TRACE", "?user_id=abc"} {
		if status, _ := list(t, srv, tok, q); status != http.StatusBadRequest {
			t.Errorf("%s: %d, erwartet 400", q, status)
		}
	}
}

// Suche nach Request-ID liefert genau den zugehörigen Eintrag.
func TestAuditLog_FilterRequestID(t *testing.T) {
	database := testutil.NewDB(t)
	adminID := testutil.CreateUser(t, database, "admin")
	userID := testutil.CreateUser(t, database, "standard")
	srv := prodserver.New(t, database)
	userTok := testutil.Token(t, userID, "standard", nil)

	res := testutil.Do(t, srv, http.MethodPut, "/api/profile/me", userTok, map[string]string{"maps_provider": "google"})
	res.Body.Close()
	id := res.Header.Get("X-Request-ID")
	res = testutil.Do(t, srv, http.MethodPut, "/api/profile/me", userTok, map[string]string{"maps_provider": "apple"})
	res.Body.Close()

	_, body := list(t, srv, testutil.Token(t, adminID, "admin", nil), "?request_id="+id)
	if body.Total != 1 || body.Items[0].RequestID != id {
		t.Fatalf("Antwort = %+v, erwartet genau Request %s", body, id)
	}
}
