package testutil

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	appconfig "github.com/team-stuttgart/teamwerk-oss/internal/config"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
)

const TestJWTSecret = "test-secret-not-for-production"

// TestConfig returns a minimal config suitable for handler tests.
// SMTP and VAPID fields are empty; push notifications will fail silently.
func TestConfig() *appconfig.Config {
	// BwhvOrgID muss gesetzt sein, damit die Staffel-Routen im Testrouter
	// dieselben Auth-Tiers durchlaufen wie in Produktion. Das Ablageverzeichnis
	// zeigt ins Nirgendwo — die Matrix-Tests rufen nie wirklich ab.
	return &appconfig.Config{
		JWTSecret:     TestJWTSecret,
		BwhvOrgID:     216,
		BwhvReportDir: "./storage/bwhv-reports",
	}
}

// NewServer starts a test HTTP server with auth.Middleware applied.
// routeFn registers the routes under test onto the router.
// The server is closed automatically when the test ends.
func NewServer(t *testing.T, routeFn func(r chi.Router)) *httptest.Server {
	t.Helper()
	r := chi.NewRouter()
	r.Use(auth.Middleware(TestJWTSecret))
	routeFn(r)
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv
}

// Token returns a signed Bearer token for the given user identity (isParent=false).
func Token(t *testing.T, userID int, role string, clubFunctions []string) string {
	t.Helper()
	return TokenWithIsParent(t, userID, role, clubFunctions, false)
}

// TokenWithIsParent returns a signed Bearer token including the isParent flag.
func TokenWithIsParent(t *testing.T, userID int, role string, clubFunctions []string, isParent bool) string {
	t.Helper()
	if clubFunctions == nil {
		clubFunctions = []string{}
	}
	tok, err := auth.IssueAccessToken(TestJWTSecret, userID, "test@test.local", role, clubFunctions, isParent)
	if err != nil {
		t.Fatalf("testutil.TokenWithIsParent: %v", err)
	}
	return "Bearer " + tok
}

// Do sends an HTTP request to the test server and returns the response.
func Do(t *testing.T, srv *httptest.Server, method, path, token string, body any) *http.Response {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("testutil.Do encode body: %v", err)
		}
	}
	req, err := http.NewRequest(method, srv.URL+path, &buf)
	if err != nil {
		t.Fatalf("testutil.Do new request: %v", err)
	}
	if token != "" {
		req.Header.Set("Authorization", token)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("testutil.Do: %v", err)
	}
	return res
}

// Get sends a GET request to the test server.
func Get(t *testing.T, srv *httptest.Server, path, token string) *http.Response {
	return Do(t, srv, http.MethodGet, path, token, nil)
}

// Post sends a POST request with a JSON body to the test server.
func Post(t *testing.T, srv *httptest.Server, path, token string, body any) *http.Response {
	return Do(t, srv, http.MethodPost, path, token, body)
}

// Put sends a PUT request with a JSON body to the test server.
func Put(t *testing.T, srv *httptest.Server, path, token string, body any) *http.Response {
	return Do(t, srv, http.MethodPut, path, token, body)
}

// Delete sends a DELETE request to the test server.
func Delete(t *testing.T, srv *httptest.Server, path, token string) *http.Response {
	return Do(t, srv, http.MethodDelete, path, token, nil)
}

// PostMultipart sends a multipart/form-data POST with a single file field to
// the test server. It sets the Authorization Bearer header (if token != "")
// and the multipart Content-Type with the generated boundary. Consistent with
// Do/Post, the returned response body is NOT closed by this helper.
func PostMultipart(t *testing.T, srv *httptest.Server, path, token, fieldName, filename string, content []byte) *http.Response {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile(fieldName, filename)
	if err != nil {
		t.Fatalf("testutil.PostMultipart create form file: %v", err)
	}
	if _, err := fw.Write(content); err != nil {
		t.Fatalf("testutil.PostMultipart write content: %v", err)
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("testutil.PostMultipart close writer: %v", err)
	}
	req, err := http.NewRequest(http.MethodPost, srv.URL+path, &buf)
	if err != nil {
		t.Fatalf("testutil.PostMultipart new request: %v", err)
	}
	if token != "" {
		req.Header.Set("Authorization", token)
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("testutil.PostMultipart: %v", err)
	}
	return res
}

// Claims liefert Claims, wie ein Token sie trüge: Rechte aus dem Seed zu den
// Funktionsschlüsseln (auth.IssueAccessToken + ParseAccessToken). Für Tests,
// die Handler-Funktionen direkt mit Claims aufrufen.
func Claims(t *testing.T, userID int, role string, clubFunctions ...string) *auth.Claims {
	t.Helper()
	tok, err := auth.IssueAccessToken(TestJWTSecret, userID, "test@test.local", role, clubFunctions, false)
	if err != nil {
		t.Fatalf("testutil.Claims: %v", err)
	}
	c, err := auth.ParseAccessToken(TestJWTSecret, tok)
	if err != nil {
		t.Fatalf("testutil.Claims parse: %v", err)
	}
	return c
}

// DBToken liefert ein Bearer-Token mit den Rechten, die Login und Refresh
// aus der DB berechnen (rights.Effective) — für Tests mit Funktionen, die
// nicht im Seed stehen, und mit Kader-Zuordnungen je Funktion (kader_staff).
func DBToken(t *testing.T, database *sql.DB, userID int) string {
	t.Helper()
	var role string
	if err := database.QueryRow(`SELECT role FROM users WHERE id = ?`, userID).Scan(&role); err != nil {
		t.Fatalf("testutil.DBToken role: %v", err)
	}
	g, err := rights.Effective(context.Background(), database, userID)
	if err != nil {
		t.Fatalf("testutil.DBToken: %v", err)
	}
	var isParent bool
	database.QueryRow(`SELECT COUNT(*) > 0 FROM family_links WHERE parent_user_id = ?`, userID).Scan(&isParent)
	tok, err := auth.IssueTestToken(TestJWTSecret, userID, "test@test.local", role, g, isParent)
	if err != nil {
		t.Fatalf("testutil.DBToken issue: %v", err)
	}
	return "Bearer " + tok
}

// CreateTeamFunction legt eine mannschaftsgebundene Vereinsfunktion mit den
// Stufen an (z. B. {"training": "read"}).
func CreateTeamFunction(t *testing.T, database *sql.DB, key string, levels map[string]string) {
	t.Helper()
	res, err := database.Exec(`INSERT INTO club_functions (key, label, scope) VALUES (?, ?, 'mannschaft')`, key, key)
	if err != nil {
		t.Fatalf("CreateTeamFunction: %v", err)
	}
	id, _ := res.LastInsertId()
	for b, l := range levels {
		if _, err := database.Exec(`INSERT INTO club_function_permissions (function_id, block, level) VALUES (?, ?, ?)`, id, b, l); err != nil {
			t.Fatalf("CreateTeamFunction %s: %v", b, err)
		}
	}
}

// AddKaderStaff ordnet ein Mitglied in einer Mannschaftsfunktion einem Kader zu.
func AddKaderStaff(t *testing.T, database *sql.DB, kaderID, memberID int, functionKey string) {
	t.Helper()
	if _, err := database.Exec(`INSERT INTO kader_staff (kader_id, member_id, function_key) VALUES (?, ?, ?)`,
		kaderID, memberID, functionKey); err != nil {
		t.Fatalf("AddKaderStaff: %v", err)
	}
}
