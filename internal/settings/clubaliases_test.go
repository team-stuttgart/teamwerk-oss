package settings_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
	"github.com/team-stuttgart/teamwerk-oss/internal/settings"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// clubAliasesServerSetup mountet die beiden Routen im Vorstand-Tier wie in
// internal/app/router.go.
func clubAliasesServerSetup(t *testing.T) (*testHTTPServer, *sql.DB, *hub.EventHub) {
	t.Helper()
	database := testutil.NewDB(t)
	evHub := hub.NewHub()
	handler := settings.NewHandler(database, settings.NewStoreForTest(database, 0), evHub)
	srv := newTestHTTPServer(t, func(r chi.Router) {
		r.Group(func(r chi.Router) {
			r.Use(auth.Middleware(testutil.TestJWTSecret))
			r.Use(auth.RequireClubPermission(rights.SpielplanImport, rights.Write))
			r.Get("/api/settings/club-aliases", handler.GetClubAliases)
			r.Put("/api/settings/club-aliases", handler.SetClubAliases)
		})
	})
	return srv, database, evHub
}

func TestClubAliases_NurVorstand(t *testing.T) {
	srv, db, _ := clubAliasesServerSetup(t)
	uid := testutil.CreateUser(t, db, "standard")
	token := testutil.Token(t, uid, "standard", []string{"trainer"})

	res := testutil.Put(t, srv.raw, "/api/settings/club-aliases", token,
		map[string]any{"aliases": []string{"Beispielverein"}})
	defer res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("erwartet 403, bekam %d", res.StatusCode)
	}
	got, err := settings.GetClubAliases(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("Liste nach 403 verändert: %v", got)
	}
}

func TestClubAliases_Persistiert(t *testing.T) {
	srv, db, evHub := clubAliasesServerSetup(t)
	sub := evHub.Subscribe()
	defer evHub.Unsubscribe(sub)
	uid := testutil.CreateUser(t, db, "standard")
	token := testutil.Token(t, uid, "standard", []string{"vorstand"})

	// Ohne Pflege: leere Liste, kein Fehler.
	res := testutil.Get(t, srv.raw, "/api/settings/club-aliases", token)
	var body struct {
		Aliases []string `json:"aliases"`
	}
	_ = json.NewDecoder(res.Body).Decode(&body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK || body.Aliases == nil || len(body.Aliases) != 0 {
		t.Fatalf("GET ohne Pflege: status %d, aliases %v", res.StatusCode, body.Aliases)
	}

	// Trimmen, Leereinträge und Dubletten (Groß-/Kleinschreibung) entfernen.
	res = testutil.Put(t, srv.raw, "/api/settings/club-aliases", token,
		map[string]any{"aliases": []string{" Beispielverein ", "", "Beispielverein 2", "beispielverein"}})
	_ = json.NewDecoder(res.Body).Decode(&body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("PUT: erwartet 200, bekam %d", res.StatusCode)
	}
	want := []string{"Beispielverein", "Beispielverein 2"}
	if !reflect.DeepEqual(body.Aliases, want) {
		t.Errorf("Antwort %v, erwartet %v", body.Aliases, want)
	}
	got, err := settings.GetClubAliases(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("gespeichert %v, erwartet %v", got, want)
	}
	select {
	case ev := <-sub:
		if ev != "settings-changed" {
			t.Errorf("Broadcast %q, erwartet settings-changed", ev)
		}
	case <-time.After(200 * time.Millisecond):
		t.Error("kein Broadcast settings-changed")
	}
}

func TestClubAliases_ZuLangerEintrag_400(t *testing.T) {
	srv, db, _ := clubAliasesServerSetup(t)
	uid := testutil.CreateUser(t, db, "standard")
	token := testutil.Token(t, uid, "standard", []string{"vorstand"})

	res := testutil.Put(t, srv.raw, "/api/settings/club-aliases", token,
		map[string]any{"aliases": []string{strings.Repeat("x", 101)}})
	defer res.Body.Close()
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("erwartet 400, bekam %d", res.StatusCode)
	}
}

func welcomeMailServer(t *testing.T) (*testHTTPServer, *sql.DB) {
	t.Helper()
	database := testutil.NewDB(t)
	handler := settings.NewHandler(database, settings.NewStoreForTest(database, 0), hub.NewHub())
	srv := newTestHTTPServer(t, func(r chi.Router) {
		r.Group(func(r chi.Router) {
			r.Use(auth.Middleware(testutil.TestJWTSecret))
			r.Use(auth.RequireClubPermission(rights.SpielplanImport, rights.Write))
			r.Get("/api/settings/welcome-mail", handler.GetWelcomeMail)
			r.Put("/api/settings/welcome-mail", handler.SetWelcomeMail)
		})
	})
	return srv, database
}

func TestWelcomeMail_DefaultUndPflege(t *testing.T) {
	srv, db := welcomeMailServer(t)
	token := testutil.Token(t, testutil.CreateUser(t, db, "standard"), "standard", []string{"vorstand"})

	var body struct {
		Subject    string `json:"subject"`
		Body       string `json:"body"`
		Configured bool   `json:"configured"`
	}
	res := testutil.Get(t, srv.raw, "/api/settings/welcome-mail", token)
	_ = json.NewDecoder(res.Body).Decode(&body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK || body.Configured || body.Subject != settings.DefaultWelcomeSubject {
		t.Fatalf("Standard erwartet: %d %+v", res.StatusCode, body)
	}

	res = testutil.Put(t, srv.raw, "/api/settings/welcome-mail", token,
		map[string]string{"subject": "Hallo {{Vorname}}", "body": "Willkommen bei {{Verein}}."})
	_ = json.NewDecoder(res.Body).Decode(&body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK || !body.Configured || body.Subject != "Hallo {{Vorname}}" {
		t.Fatalf("Pflege nicht übernommen: %d %+v", res.StatusCode, body)
	}

	// Betreff mit Zeilenumbruch wäre Header-Injection → 400.
	res = testutil.Put(t, srv.raw, "/api/settings/welcome-mail", token,
		map[string]string{"subject": "Hallo\r\nBcc: x@example.org", "body": "x"})
	res.Body.Close()
	if res.StatusCode != http.StatusBadRequest {
		t.Errorf("Betreff mit Zeilenumbruch: erwartet 400, bekam %d", res.StatusCode)
	}
}

func TestWelcomeMail_NurVorstand(t *testing.T) {
	srv, db := welcomeMailServer(t)
	token := testutil.Token(t, testutil.CreateUser(t, db, "standard"), "standard", []string{"kassierer"})
	res := testutil.Put(t, srv.raw, "/api/settings/welcome-mail", token,
		map[string]string{"subject": "x", "body": "y"})
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("erwartet 403, bekam %d", res.StatusCode)
	}
}
