package audit_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/team-stuttgart/teamwerk-oss/internal/audit"
	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/health"
	"github.com/team-stuttgart/teamwerk-oss/internal/httpx"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// newAuditServer baut einen Router wie in Prod (Recoverer außen, Audit
// darunter) mit ein paar Test-Routen.
func newAuditServer(t *testing.T) (*httptest.Server, *audit.Log) {
	t.Helper()
	l := audit.Open(filepath.Join(t.TempDir(), "audit.db"), nil, 90)
	t.Cleanup(func() { l.Close(2 * time.Second) })
	r := chi.NewRouter()
	r.Use(health.Recoverer)
	r.Use(audit.Middleware(l, testutil.TestJWTSecret))
	r.Put("/api/members/{id}", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	r.Post("/api/auth/login", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusUnauthorized) })
	r.Get("/api/ok", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	r.Get("/api/expired", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusUnauthorized) })
	r.Get("/api/members/{id}", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusForbidden) })
	r.Post("/api/calendar/{token}", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	r.Post("/api/chat/messages/{id}/report", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusCreated) })
	r.Get("/api/chat/messages/{id}/report-recipients", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusConflict) })
	r.Post("/api/boom", func(w http.ResponseWriter, r *http.Request) { panic("boom") })
	r.Post("/api/fail", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, errors.New("db kaputt"))
	})
	r.Get("/api/stream", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := w.(http.Flusher); !ok {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	r.Get("/app", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNotFound) })
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv, l
}

func send(t *testing.T, srv *httptest.Server, method, path, token, body string) *http.Response {
	t.Helper()
	req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	res.Body.Close()
	return res
}

func entries(t *testing.T, l *audit.Log) []audit.Entry {
	t.Helper()
	l.Flush()
	items, _, err := l.Query(context.Background(), audit.Filter{Limit: 200})
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	return items
}

func TestMiddleware_MutationWirdProtokolliert(t *testing.T) {
	srv, l := newAuditServer(t)
	res := send(t, srv, http.MethodPut, "/api/members/42", testutil.Token(t, 7, "standard", nil), `{"street":"geheim"}`)

	got := entries(t, l)
	if len(got) != 1 {
		t.Fatalf("%d Einträge, erwartet 1", len(got))
	}
	e := got[0]
	if e.UserID == nil || *e.UserID != 7 || e.Method != "PUT" || e.Route != "/api/members/{id}" ||
		e.Params != "id=42" || e.Status != 204 || e.ImpersonatedBy != nil {
		t.Errorf("Eintrag = %+v", e)
	}
	if e.RequestID == "" || res.Header.Get("X-Request-ID") != e.RequestID {
		t.Errorf("X-Request-ID %q passt nicht zu Eintrag %q", res.Header.Get("X-Request-ID"), e.RequestID)
	}
}

func TestMiddleware_LoginFehlschlagOhneNutzer(t *testing.T) {
	srv, l := newAuditServer(t)
	send(t, srv, http.MethodPost, "/api/auth/login", "", `{"password":"x"}`)
	got := entries(t, l)
	if len(got) != 1 || got[0].UserID != nil || got[0].Status != 401 {
		t.Fatalf("Einträge = %+v, erwartet einen ohne Nutzer mit 401", got)
	}
}

func TestMiddleware_LesezugriffeNurBeiFehler(t *testing.T) {
	srv, l := newAuditServer(t)
	tok := testutil.Token(t, 7, "standard", nil)
	send(t, srv, http.MethodGet, "/api/ok", tok, "")
	send(t, srv, http.MethodGet, "/api/expired", tok, "")
	send(t, srv, http.MethodGet, "/api/members/5", tok, "")
	got := entries(t, l)
	if len(got) != 1 || got[0].Status != 403 || got[0].Route != "/api/members/{id}" {
		t.Fatalf("Einträge = %+v, erwartet nur den 403", got)
	}
}

func TestMiddleware_NurApiPfade(t *testing.T) {
	srv, l := newAuditServer(t)
	res := send(t, srv, http.MethodGet, "/app", "", "")
	if res.Header.Get("X-Request-ID") != "" {
		t.Error("X-Request-ID außerhalb von /api/ gesetzt")
	}
	if got := entries(t, l); len(got) != 0 {
		t.Errorf("Einträge = %+v, erwartet keine", got)
	}
}

func TestMiddleware_TokenParameterUndInhalteNichtGespeichert(t *testing.T) {
	srv, l := newAuditServer(t)
	send(t, srv, http.MethodPost, "/api/calendar/geheimtoken123abc?q=geheimquery", "", `{"x":"geheimbody"}`)
	got := entries(t, l)
	if len(got) != 1 {
		t.Fatalf("%d Einträge, erwartet 1", len(got))
	}
	raw, _ := json.Marshal(got[0])
	for _, s := range []string{"geheimtoken", "geheimquery", "geheimbody"} {
		if strings.Contains(string(raw), s) {
			t.Errorf("Eintrag enthält %q: %s", s, raw)
		}
	}
	if got[0].Route != "/api/calendar/{token}" || got[0].Params != "" {
		t.Errorf("Eintrag = %+v", got[0])
	}
}

func TestMiddleware_Impersonation(t *testing.T) {
	srv, l := newAuditServer(t)
	tok, err := auth.IssueImpersonationToken(testutil.TestJWTSecret, 9, "b@test.local", "standard", rights.Grant{}, false, 1)
	if err != nil {
		t.Fatal(err)
	}
	send(t, srv, http.MethodPut, "/api/members/3", "Bearer "+tok, "")
	got := entries(t, l)
	if len(got) != 1 || got[0].UserID == nil || *got[0].UserID != 9 || got[0].ImpersonatedBy == nil || *got[0].ImpersonatedBy != 1 {
		t.Fatalf("Einträge = %+v, erwartet Nutzer 9 impersoniert von 1", got)
	}
}

func TestMiddleware_PanicWirdAls500Protokolliert(t *testing.T) {
	srv, l := newAuditServer(t)
	res := send(t, srv, http.MethodPost, "/api/boom", "", "")
	if res.StatusCode != 500 {
		t.Fatalf("Status %d, erwartet 500", res.StatusCode)
	}
	got := entries(t, l)
	if len(got) != 1 || got[0].Status != 500 {
		t.Fatalf("Einträge = %+v, erwartet einen mit 500", got)
	}
}

// 5xx-Log-Zeile, Antwort-Header und Protokolleintrag tragen dieselbe Request-ID.
func TestMiddleware_RequestIDInLogZeile(t *testing.T) {
	buf := &bytes.Buffer{}
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	srv, l := newAuditServer(t)
	res := send(t, srv, http.MethodPost, "/api/fail", "", "")
	id := res.Header.Get("X-Request-ID")
	if id == "" || !strings.Contains(buf.String(), "request_id="+id) {
		t.Errorf("Log-Zeile ohne request_id=%s: %s", id, buf.String())
	}
	if got := entries(t, l); len(got) != 1 || got[0].RequestID != id {
		t.Errorf("Einträge = %+v, erwartet Request-ID %s", got, id)
	}
}

// SSE braucht http.Flusher — der Status-Wrapper muss ihn durchreichen.
func TestMiddleware_FlusherBleibtErhalten(t *testing.T) {
	srv, _ := newAuditServer(t)
	if res := send(t, srv, http.MethodGet, "/api/stream", "", ""); res.StatusCode != 200 {
		t.Fatalf("Handler sieht keinen http.Flusher (Status %d)", res.StatusCode)
	}
}

// Der Drop-Zähler ist unter /api/metrics sichtbar (health.RegisterCounter).
func TestMetrics_AuditDropZaehlerAngemeldet(t *testing.T) {
	database := testutil.NewDB(t)
	r := chi.NewRouter()
	r.Get("/api/metrics", health.NewHandler(database, "", "s3cret").Metrics)
	srv := httptest.NewServer(r)
	defer srv.Close()
	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/metrics", nil)
	req.Header.Set("Authorization", "Bearer s3cret")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	buf := new(bytes.Buffer)
	buf.ReadFrom(res.Body) //nolint:errcheck
	if !strings.Contains(buf.String(), "teamwerk_audit_dropped_total") {
		t.Errorf("Metrik fehlt:\n%s", buf.String())
	}
}

// Ein gemeldeter Admin liest das Protokoll: Chat-Meldungen stehen nicht darin.
func TestMiddleware_ChatMeldungNieProtokolliert(t *testing.T) {
	srv, l := newAuditServer(t)
	tok := testutil.Token(t, 7, "standard", nil)
	send(t, srv, http.MethodPost, "/api/chat/messages/5/report", tok, "")
	send(t, srv, http.MethodGet, "/api/chat/messages/5/report-recipients", tok, "")
	if got := entries(t, l); len(got) != 0 {
		t.Errorf("protokolliert: %+v", got)
	}
}
