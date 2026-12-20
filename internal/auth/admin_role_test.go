package auth_test

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// Change admin-rolle-auf-zeit: Anmeldung als Standard, Admin-Rolle nur auf
// Zeit und nur in der Sitzung, in der sie angenommen wurde.

// claimsOf liest die Claims eines ausgestellten Access-Tokens.
func claimsOf(t *testing.T, token string) *auth.Claims {
	t.Helper()
	c, err := auth.ParseAccessToken(testutil.TestJWTSecret, token)
	if err != nil {
		t.Fatalf("parse token: %v", err)
	}
	return c
}

// refreshCookieOf liefert den Wert des gesetzten refresh_token-Cookies.
func refreshCookieOf(t *testing.T, res *http.Response) string {
	t.Helper()
	for _, c := range res.Cookies() {
		if c.Name == "refresh_token" && c.Value != "" {
			return c.Value
		}
	}
	t.Fatal("kein refresh_token-Cookie")
	return ""
}

// loginAs meldet ein Konto an (Passwort "test") und liefert Access-Token und
// Refresh-Cookie.
func loginAs(t *testing.T, srv *httptest.Server, db *sql.DB, userID int) (string, string) {
	t.Helper()
	res := testutil.Post(t, srv, "/api/auth/login", "",
		map[string]string{"email": emailSuffix(t, db, userID), "password": "test"})
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("login: %d", res.StatusCode)
	}
	var body map[string]string
	json.NewDecoder(res.Body).Decode(&body)
	return body["access_token"], refreshCookieOf(t, res)
}

// refreshWith erneuert eine Sitzung und liefert Token und neues Cookie.
func refreshWith(t *testing.T, srv *httptest.Server, cookie string) (string, string) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/auth/refresh", nil)
	req.AddCookie(&http.Cookie{Name: "refresh_token", Value: cookie})
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("refresh: %d", res.StatusCode)
	}
	var body map[string]string
	json.NewDecoder(res.Body).Decode(&body)
	return body["access_token"], refreshCookieOf(t, res)
}

// setAdminUntil setzt die Endzeit der Admin-Rolle an der Sitzung direkt.
func setAdminUntil(t *testing.T, db *sql.DB, cookie string, until time.Time) {
	t.Helper()
	if _, err := db.Exec(`UPDATE refresh_tokens SET admin_until = ? WHERE token_hash = ?`,
		until.UTC(), auth.HashToken(cookie)); err != nil {
		t.Fatal(err)
	}
}

func TestLogin_AdminStartetAlsStandard(t *testing.T) {
	db := testutil.NewDB(t)
	adminID := testutil.CreateUser(t, db, "admin")
	srv := newAuthServer(t, db)

	tok, _ := loginAs(t, srv, db, adminID)
	c := claimsOf(t, tok)
	if c.Role != auth.RoleStandard {
		t.Errorf("role = %q, want standard", c.Role)
	}
	if !c.CanAdmin {
		t.Error("can_admin fehlt")
	}
	if c.AdminUntil != 0 {
		t.Error("adm darf nach dem Login nicht gesetzt sein")
	}
	if c.Grant().Admin {
		t.Error("Grant.Admin nach dem Login")
	}
	// Admin-Route ohne angenommene Rolle → 403.
	res := testutil.Get(t, srv, "/api/admin/audit-log", "Bearer "+tok)
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Errorf("admin route: %d, want 403", res.StatusCode)
	}
}

func TestLogin_StandardOhneCanAdmin(t *testing.T) {
	db := testutil.NewDB(t)
	userID := testutil.CreateUser(t, db, "standard")
	srv := newAuthServer(t, db)

	tok, _ := loginAs(t, srv, db, userID)
	if c := claimsOf(t, tok); c.CanAdmin || c.Role != auth.RoleStandard {
		t.Errorf("claims = role %q can_admin %v", c.Role, c.CanAdmin)
	}
}

func TestRefresh_AdminRolleBleibtOhneVerlaengerung(t *testing.T) {
	db := testutil.NewDB(t)
	adminID := testutil.CreateUser(t, db, "admin")
	srv := newAuthServer(t, db)

	_, cookie := loginAs(t, srv, db, adminID)
	until := time.Now().Add(2 * time.Hour).Truncate(time.Second)
	setAdminUntil(t, db, cookie, until)

	tok, cookie2 := refreshWith(t, srv, cookie)
	c := claimsOf(t, tok)
	if c.Role != auth.RoleAdmin || !c.Grant().Admin {
		t.Fatalf("role = %q, want admin", c.Role)
	}
	if c.AdminUntil != until.Unix() {
		t.Errorf("adm = %d, want %d", c.AdminUntil, until.Unix())
	}
	// Die rotierte Sitzung trägt dieselbe Endzeit, nicht verlängert.
	var got time.Time
	if err := db.QueryRow(`SELECT admin_until FROM refresh_tokens WHERE token_hash = ?`,
		auth.HashToken(cookie2)).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if !got.Equal(until) {
		t.Errorf("admin_until nach Rotation = %v, want %v", got, until)
	}
}

func TestRefresh_AdminTokenLaeuftZurEndzeitAb(t *testing.T) {
	db := testutil.NewDB(t)
	adminID := testutil.CreateUser(t, db, "admin")
	srv := newAuthServer(t, db)

	_, cookie := loginAs(t, srv, db, adminID)
	until := time.Now().Add(5 * time.Minute).Truncate(time.Second)
	setAdminUntil(t, db, cookie, until)

	tok, _ := refreshWith(t, srv, cookie)
	if exp := claimsOf(t, tok).ExpiresAt.Time; !exp.Equal(until) {
		t.Errorf("exp = %v, want %v", exp, until)
	}
}

func TestRefresh_AdminRolleAbgelaufen(t *testing.T) {
	db := testutil.NewDB(t)
	adminID := testutil.CreateUser(t, db, "admin")
	srv := newAuthServer(t, db)

	_, cookie := loginAs(t, srv, db, adminID)
	setAdminUntil(t, db, cookie, time.Now().Add(-time.Minute))

	tok, cookie2 := refreshWith(t, srv, cookie)
	c := claimsOf(t, tok)
	if c.Role != auth.RoleStandard || c.Grant().Admin || c.AdminUntil != 0 {
		t.Errorf("abgelaufen: role %q adm %d", c.Role, c.AdminUntil)
	}
	if !c.CanAdmin {
		t.Error("can_admin muss bleiben")
	}
	var until sql.NullTime
	db.QueryRow(`SELECT admin_until FROM refresh_tokens WHERE token_hash = ?`, auth.HashToken(cookie2)).Scan(&until)
	if until.Valid {
		t.Error("abgelaufene Endzeit darf nicht in die rotierte Sitzung wandern")
	}
}

func TestRefresh_AdminRolleNachRollenentzug(t *testing.T) {
	db := testutil.NewDB(t)
	adminID := testutil.CreateUser(t, db, "admin")
	srv := newAuthServer(t, db)

	_, cookie := loginAs(t, srv, db, adminID)
	setAdminUntil(t, db, cookie, time.Now().Add(time.Hour))
	db.Exec(`UPDATE users SET role = 'standard' WHERE id = ?`, adminID)

	tok, _ := refreshWith(t, srv, cookie)
	if c := claimsOf(t, tok); c.Role != auth.RoleStandard || c.CanAdmin {
		t.Errorf("nach Entzug: role %q can_admin %v", c.Role, c.CanAdmin)
	}
}

func TestAdminRole_NurDieseSession(t *testing.T) {
	db := testutil.NewDB(t)
	adminID := testutil.CreateUser(t, db, "admin")
	srv := newAuthServer(t, db)

	_, cookieA := loginAs(t, srv, db, adminID)
	_, cookieB := loginAs(t, srv, db, adminID)
	setAdminUntil(t, db, cookieA, time.Now().Add(time.Hour))

	tokB, _ := refreshWith(t, srv, cookieB)
	if c := claimsOf(t, tokB); c.Role != auth.RoleStandard {
		t.Errorf("Gerät B: role %q, want standard", c.Role)
	}
	tokA, _ := refreshWith(t, srv, cookieA)
	if c := claimsOf(t, tokA); c.Role != auth.RoleAdmin {
		t.Errorf("Gerät A: role %q, want admin", c.Role)
	}
}

// SSE-Kanal (CookieMiddleware) nutzt dieselbe aktive Rolle wie das Token.
func TestCookieMiddleware_AktiveRolle(t *testing.T) {
	db := testutil.NewDB(t)
	adminID := testutil.CreateUser(t, db, "admin")
	cookie := testutil.CreateRefreshToken(t, db, adminID)

	roleOf := func() string {
		var role string
		h := auth.CookieMiddleware(db)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role = auth.ClaimsFromCtx(r.Context()).Role
		}))
		req := httptest.NewRequest(http.MethodGet, "/api/events", nil)
		req.AddCookie(&http.Cookie{Name: "refresh_token", Value: cookie})
		h.ServeHTTP(httptest.NewRecorder(), req)
		return role
	}

	if got := roleOf(); got != auth.RoleStandard {
		t.Errorf("ohne Admin-Rolle: %q, want standard", got)
	}
	setAdminUntil(t, db, cookie, time.Now().Add(time.Hour))
	if got := roleOf(); got != auth.RoleAdmin {
		t.Errorf("mit Admin-Rolle: %q, want admin", got)
	}
	setAdminUntil(t, db, cookie, time.Now().Add(-time.Second))
	if got := roleOf(); got != auth.RoleStandard {
		t.Errorf("abgelaufen: %q, want standard", got)
	}
}

// adminRoleCall ruft POST/DELETE /api/auth/admin-role mit Bearer-Token und
// Refresh-Cookie auf.
func adminRoleCall(t *testing.T, srv *httptest.Server, method, token, cookie string, body any) (*http.Response, map[string]string) {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	req, _ := http.NewRequest(method, srv.URL+"/api/auth/admin-role", &buf)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: "refresh_token", Value: cookie})
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	out := map[string]string{}
	json.NewDecoder(res.Body).Decode(&out)
	return res, out
}

func adminUntilOf(t *testing.T, db *sql.DB, cookie string) sql.NullTime {
	t.Helper()
	var until sql.NullTime
	if err := db.QueryRow(`SELECT admin_until FROM refresh_tokens WHERE token_hash = ?`,
		auth.HashToken(cookie)).Scan(&until); err != nil {
		t.Fatal(err)
	}
	return until
}

func TestAdminRole_Annehmen(t *testing.T) {
	db := testutil.NewDB(t)
	adminID := testutil.CreateUser(t, db, "admin")
	srv := newAuthServer(t, db)
	tok, cookie := loginAs(t, srv, db, adminID)

	res, body := adminRoleCall(t, srv, http.MethodPost, tok, cookie, map[string]string{"password": "test"})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
	c := claimsOf(t, body["access_token"])
	if c.Role != auth.RoleAdmin || !c.Grant().Admin {
		t.Fatalf("role %q, want admin", c.Role)
	}
	until := adminUntilOf(t, db, cookie)
	if !until.Valid {
		t.Fatal("admin_until nicht gesetzt")
	}
	if d := time.Until(until.Time); d < 11*time.Hour+59*time.Minute || d > 12*time.Hour {
		t.Errorf("Dauer %v, want ~12h", d)
	}
	if c.AdminUntil != until.Time.Unix() || body["admin_until"] == "" {
		t.Errorf("adm %d / admin_until %q passen nicht zu %v", c.AdminUntil, body["admin_until"], until.Time)
	}
	// Mit dem neuen Token geht die Admin-Route.
	r2 := testutil.Get(t, srv, "/api/admin/audit-log", "Bearer "+body["access_token"])
	r2.Body.Close()
	if r2.StatusCode != http.StatusOK {
		t.Errorf("admin route mit Rolle: %d", r2.StatusCode)
	}
	// Event-Log der Kategorie admin.
	var n int
	db.QueryRow(`SELECT COUNT(*) FROM user_events WHERE user_id = ? AND category = 'admin'`, adminID).Scan(&n)
	if n != 1 {
		t.Errorf("event log: %d Einträge, want 1", n)
	}
}

func TestAdminRole_FalschesPasswort(t *testing.T) {
	db := testutil.NewDB(t)
	adminID := testutil.CreateUser(t, db, "admin")
	srv := newAuthServer(t, db)
	tok, cookie := loginAs(t, srv, db, adminID)

	res, body := adminRoleCall(t, srv, http.MethodPost, tok, cookie, map[string]string{"password": "falsch"})
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status %d, want 401", res.StatusCode)
	}
	if body["access_token"] != "" || adminUntilOf(t, db, cookie).Valid {
		t.Error("falsches Passwort darf nichts freischalten")
	}
}

func TestAdminRole_GesperrtesKonto(t *testing.T) {
	db := testutil.NewDB(t)
	adminID := testutil.CreateUser(t, db, "admin")
	srv := newAuthServer(t, db)
	tok, cookie := loginAs(t, srv, db, adminID)
	db.Exec(`UPDATE users SET locked_until = ? WHERE id = ?`,
		time.Now().Add(10*time.Minute).Format(time.RFC3339), adminID)

	res, _ := adminRoleCall(t, srv, http.MethodPost, tok, cookie, map[string]string{"password": "test"})
	if res.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("status %d, want 429", res.StatusCode)
	}
}

func TestAdminRole_KeinAdmin(t *testing.T) {
	db := testutil.NewDB(t)
	userID := testutil.CreateUser(t, db, "standard")
	srv := newAuthServer(t, db)
	tok, cookie := loginAs(t, srv, db, userID)

	res, _ := adminRoleCall(t, srv, http.MethodPost, tok, cookie, map[string]string{"password": "test"})
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("status %d, want 403", res.StatusCode)
	}
	if adminUntilOf(t, db, cookie).Valid {
		t.Error("admin_until für Standard-Konto gesetzt")
	}
}

func TestAdminRole_OhneSession(t *testing.T) {
	db := testutil.NewDB(t)
	adminID := testutil.CreateUser(t, db, "admin")
	otherAdmin := testutil.CreateUser(t, db, "admin")
	srv := newAuthServer(t, db)
	tok, _ := loginAs(t, srv, db, adminID)
	_, foreignCookie := loginAs(t, srv, db, otherAdmin)

	if res, _ := adminRoleCall(t, srv, http.MethodPost, tok, "", map[string]string{"password": "test"}); res.StatusCode != http.StatusUnauthorized {
		t.Errorf("ohne Cookie: %d, want 401", res.StatusCode)
	}
	// Fremde Sitzung: das Cookie gehört nicht zum Konto des Tokens.
	if res, _ := adminRoleCall(t, srv, http.MethodPost, tok, foreignCookie, map[string]string{"password": "test"}); res.StatusCode != http.StatusUnauthorized {
		t.Errorf("fremdes Cookie: %d, want 401", res.StatusCode)
	}
	if adminUntilOf(t, db, foreignCookie).Valid {
		t.Error("fremde Sitzung wurde erhöht")
	}
}

func TestAdminRole_OhneToken(t *testing.T) {
	db := testutil.NewDB(t)
	srv := newAuthServer(t, db)
	res := testutil.Post(t, srv, "/api/auth/admin-role", "", map[string]string{"password": "test"})
	res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Errorf("status %d, want 401", res.StatusCode)
	}
}

func TestAdminRole_Verlassen(t *testing.T) {
	db := testutil.NewDB(t)
	adminID := testutil.CreateUser(t, db, "admin")
	srv := newAuthServer(t, db)
	tok, cookie := loginAs(t, srv, db, adminID)
	_, body := adminRoleCall(t, srv, http.MethodPost, tok, cookie, map[string]string{"password": "test"})

	res, out := adminRoleCall(t, srv, http.MethodDelete, body["access_token"], cookie, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
	if c := claimsOf(t, out["access_token"]); c.Role != auth.RoleStandard || !c.CanAdmin {
		t.Errorf("nach Verlassen: role %q can_admin %v", c.Role, c.CanAdmin)
	}
	if adminUntilOf(t, db, cookie).Valid {
		t.Error("admin_until nach Verlassen noch gesetzt")
	}
	tok2, _ := refreshWith(t, srv, cookie)
	if c := claimsOf(t, tok2); c.Role != auth.RoleStandard {
		t.Errorf("Refresh nach Verlassen: %q", c.Role)
	}
	// Ohne Cookie: 401.
	if res, _ := adminRoleCall(t, srv, http.MethodDelete, out["access_token"], "", nil); res.StatusCode != http.StatusUnauthorized {
		t.Errorf("DELETE ohne Cookie: %d, want 401", res.StatusCode)
	}
}

func TestAdminRole_ImpersonationVerboten(t *testing.T) {
	db := testutil.NewDB(t)
	adminID := testutil.CreateUser(t, db, "admin")
	srv := newAuthServer(t, db)
	_, cookie := loginAs(t, srv, db, adminID)
	imp, err := auth.IssueImpersonationToken(testutil.TestJWTSecret, adminID, "x", "standard", rights.Grant{}, false, 999)
	if err != nil {
		t.Fatal(err)
	}
	if res, _ := adminRoleCall(t, srv, http.MethodPost, imp, cookie, map[string]string{"password": "test"}); res.StatusCode != http.StatusForbidden {
		t.Errorf("status %d, want 403", res.StatusCode)
	}
}

func TestRequireRole_AdminRoleRequired(t *testing.T) {
	db := testutil.NewDB(t)
	adminID := testutil.CreateUser(t, db, "admin")
	userID := testutil.CreateUser(t, db, "standard")
	srv := newAuthServer(t, db)
	adminTok, _ := loginAs(t, srv, db, adminID)
	userTok, _ := loginAs(t, srv, db, userID)

	res := testutil.Get(t, srv, "/api/admin/audit-log", "Bearer "+adminTok)
	var body map[string]string
	json.NewDecoder(res.Body).Decode(&body)
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden || body["error"] != auth.CodeAdminRoleRequired {
		t.Errorf("Admin ohne Rolle: %d %v", res.StatusCode, body)
	}
	res = testutil.Get(t, srv, "/api/admin/audit-log", "Bearer "+userTok)
	b, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden || strings.Contains(string(b), auth.CodeAdminRoleRequired) {
		t.Errorf("Standard-Nutzer: %d %s", res.StatusCode, b)
	}
}

func TestGetMe_AdminRole(t *testing.T) {
	db := testutil.NewDB(t)
	adminID := testutil.CreateUser(t, db, "admin")
	userID := testutil.CreateUser(t, db, "standard")
	srv := newAuthServer(t, db)
	tok, cookie := loginAs(t, srv, db, adminID)
	userTok, _ := loginAs(t, srv, db, userID)

	type me struct {
		AdminRole struct {
			Available bool   `json:"available"`
			Until     string `json:"until"`
			Minutes   int    `json:"minutes"`
		} `json:"admin_role"`
	}
	getMe := func(token string) me {
		res := testutil.Get(t, srv, "/api/me", "Bearer "+token)
		defer res.Body.Close()
		var m me
		json.NewDecoder(res.Body).Decode(&m)
		return m
	}
	if m := getMe(tok); !m.AdminRole.Available || m.AdminRole.Until != "" || m.AdminRole.Minutes != 720 {
		t.Errorf("Admin ohne Rolle: %+v", m.AdminRole)
	}
	_, body := adminRoleCall(t, srv, http.MethodPost, tok, cookie, map[string]string{"password": "test"})
	if m := getMe(body["access_token"]); !m.AdminRole.Available || m.AdminRole.Until != body["admin_until"] {
		t.Errorf("Admin mit Rolle: %+v, want until %s", m.AdminRole, body["admin_until"])
	}
	if m := getMe(userTok); m.AdminRole.Available {
		t.Errorf("Standard-Nutzer: %+v", m.AdminRole)
	}
}
