package auth_test

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/UlrichFrank/teamwerk-oss/internal/auth"
	"github.com/UlrichFrank/teamwerk-oss/internal/testutil"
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
