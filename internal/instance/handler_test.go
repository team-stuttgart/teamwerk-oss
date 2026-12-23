package instance_test

import (
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/config"
	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
	"github.com/team-stuttgart/teamwerk-oss/internal/instance"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// server mountet die Routen wie internal/app/router.go: GET /api/instance und
// GET /api/privacy öffentlich, die Pflege im Vorstand-Tier.
func server(t *testing.T, cfg *config.Config) (*httptest.Server, *sql.DB, *hub.EventHub) {
	t.Helper()
	db := testutil.NewDB(t)
	evHub := hub.NewHub()
	h := instance.NewHandler(db, evHub, cfg)
	r := chi.NewRouter()
	r.Get("/api/instance", h.GetInstance)
	r.Get("/api/privacy", h.GetPrivacy)
	r.Group(func(r chi.Router) {
		r.Use(auth.Middleware(testutil.TestJWTSecret))
		r.Use(auth.RequireClubPermission(rights.Vereinsdaten, rights.Write))
		r.Get("/api/settings/privacy", h.GetPrivacySettings)
		r.Put("/api/settings/privacy", h.SetPrivacy)
	})
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv, db, evHub
}

type privacyResp struct {
	Markdown   string `json:"markdown"`
	Configured bool   `json:"configured"`
}

func getPrivacy(t *testing.T, srv *httptest.Server) privacyResp {
	t.Helper()
	res := testutil.Get(t, srv, "/api/privacy", "")
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/privacy: %d", res.StatusCode)
	}
	var p privacyResp
	if err := json.NewDecoder(res.Body).Decode(&p); err != nil {
		t.Fatal(err)
	}
	return p
}

func vorstand(t *testing.T, db *sql.DB) string {
	t.Helper()
	return testutil.Token(t, testutil.CreateUser(t, db, "standard"), "standard", []string{"vorstand"})
}

func TestPrivacy_OhnePflegeNeutraleVorlage(t *testing.T) {
	srv, _, _ := server(t, &config.Config{})
	p := getPrivacy(t, srv)
	if p.Configured {
		t.Error("configured=true ohne Pflege")
	}
	if !strings.Contains(p.Markdown, "vom Verein noch nicht ausgefüllt") {
		t.Error("Vorlage ohne Hinweis auf fehlende Pflege")
	}
	if strings.Contains(strings.ToLower(p.Markdown), "beispielverein") {
		t.Error("Vorlage nennt einen konkreten Verein")
	}
	// Ohne Analytics entfällt der Abschnitt samt Markern.
	if strings.Contains(p.Markdown, "Matomo") || strings.Contains(p.Markdown, "abschnitt:") {
		t.Error("Analytics-Abschnitt trotz fehlender Konfiguration")
	}
}

func TestPrivacy_AnalyticsAbschnittNurMitKonfiguration(t *testing.T) {
	srv, _, _ := server(t, &config.Config{AnalyticsURL: "https://analytics.example.org/", AnalyticsSiteID: 3})
	p := getPrivacy(t, srv)
	if !strings.Contains(p.Markdown, "Matomo") {
		t.Error("Analytics-Abschnitt fehlt trotz Konfiguration")
	}
	if strings.Contains(p.Markdown, "abschnitt:") {
		t.Error("Abschnitts-Marker nicht entfernt")
	}
}

func TestPrivacy_LiefertGepflegtenText(t *testing.T) {
	srv, db, evHub := server(t, &config.Config{})
	sub := evHub.Subscribe()
	defer evHub.Unsubscribe(sub)

	const text = "## Verantwortlicher\n\nBeispielverein e. V."
	res := testutil.Put(t, srv, "/api/settings/privacy", vorstand(t, db), map[string]string{"markdown": text})
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("PUT: %d", res.StatusCode)
	}
	select {
	case ev := <-sub:
		if ev != "settings-changed" {
			t.Errorf("Broadcast %q", ev)
		}
	case <-time.After(200 * time.Millisecond):
		t.Error("kein Broadcast settings-changed")
	}

	p := getPrivacy(t, srv)
	if !p.Configured || strings.TrimSpace(p.Markdown) != text {
		t.Errorf("gepflegter Text nicht ausgeliefert: %+v", p)
	}

	// Leerer Text setzt auf die Vorlage zurück.
	res = testutil.Put(t, srv, "/api/settings/privacy", vorstand(t, db), map[string]string{"markdown": "  "})
	res.Body.Close()
	if p := getPrivacy(t, srv); p.Configured {
		t.Error("leerer Text sollte auf die Vorlage zurücksetzen")
	}
}

func TestPrivacy_NurVorstand(t *testing.T) {
	srv, db, _ := server(t, &config.Config{})
	token := testutil.Token(t, testutil.CreateUser(t, db, "standard"), "standard", []string{"trainer"})
	for _, method := range []string{http.MethodGet, http.MethodPut} {
		var res *http.Response
		if method == http.MethodGet {
			res = testutil.Get(t, srv, "/api/settings/privacy", token)
		} else {
			res = testutil.Put(t, srv, "/api/settings/privacy", token, map[string]string{"markdown": "x"})
		}
		res.Body.Close()
		if res.StatusCode != http.StatusForbidden {
			t.Errorf("%s als Trainer: erwartet 403, bekam %d", method, res.StatusCode)
		}
	}
	if p := getPrivacy(t, srv); p.Configured {
		t.Error("Text nach 403 gespeichert")
	}
}

func TestPrivacy_ZuLang_400(t *testing.T) {
	srv, db, _ := server(t, &config.Config{})
	res := testutil.Put(t, srv, "/api/settings/privacy", vorstand(t, db),
		map[string]string{"markdown": strings.Repeat("x", 100_001)})
	defer res.Body.Close()
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("erwartet 400, bekam %d", res.StatusCode)
	}
}

func TestInstance_AnalyticsNurBeiKonfiguration(t *testing.T) {
	cases := []struct {
		name string
		cfg  config.Config
		want bool
	}{
		{"ohne", config.Config{}, false},
		{"nur URL", config.Config{AnalyticsURL: "https://analytics.example.org"}, false},
		{"vollständig", config.Config{AnalyticsURL: "https://analytics.example.org", AnalyticsSiteID: 7}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := tc.cfg
			srv, _, _ := server(t, &cfg)
			res := testutil.Get(t, srv, "/api/instance", "")
			defer res.Body.Close()
			var body struct {
				Analytics *struct {
					URL    string `json:"url"`
					SiteID int    `json:"site_id"`
				} `json:"analytics"`
			}
			if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if (body.Analytics != nil) != tc.want {
				t.Fatalf("analytics = %+v, erwartet gesetzt=%v", body.Analytics, tc.want)
			}
			if tc.want && (body.Analytics.URL != cfg.AnalyticsURL || body.Analytics.SiteID != 7) {
				t.Errorf("analytics = %+v", body.Analytics)
			}
		})
	}
}

// Die Instanz-Identität ist öffentlich und enthält nur Anzeigewerte, keine
// internen Konfigurationswerte (Secrets, Pfade, SMTP).
func TestInstance_LiefertIdentitaet(t *testing.T) {
	cfg := &config.Config{
		ClubName: "SV Musterstadt e. V.", ClubShort: "SV Musterstadt", ClubHomepageURL: "https://www.example.org",
		SourceURL: "https://git.example.org/teamwerk",
		JWTSecret: "geheim-geheim-geheim-geheim-geheim", SMTP: config.SMTPConfig{Password: "smtp-geheim"},
		DBPath: "/var/lib/teamwerk/teamwerk.db",
	}
	srv, _, _ := server(t, cfg)
	res := testutil.Get(t, srv, "/api/instance", "")
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("erwartet 200, bekam %d", res.StatusCode)
	}
	raw := new(strings.Builder)
	var body map[string]any
	if err := json.NewDecoder(io.TeeReader(res.Body, raw)).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body["name"] != "SV Musterstadt e. V." || body["short_name"] != "SV Musterstadt" ||
		body["homepage_url"] != "https://www.example.org" || body["logo_url"] == "" ||
		body["source_url"] != "https://git.example.org/teamwerk" {
		t.Errorf("Identität unvollständig: %v", body)
	}
	for _, leak := range []string{"geheim", "/var/lib", "smtp"} {
		if strings.Contains(raw.String(), leak) {
			t.Errorf("Antwort enthält internen Wert %q: %s", leak, raw.String())
		}
	}
}
