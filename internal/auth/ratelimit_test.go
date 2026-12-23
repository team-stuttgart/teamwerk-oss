package auth_test

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	appconfig "github.com/team-stuttgart/teamwerk-oss/internal/config"
	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
	"github.com/team-stuttgart/teamwerk-oss/internal/mailer"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil/prodserver"
)

// authServerWithConfig mounts the unauthenticated auth routes onto a chi router
// backed by an auth.Handler with the given config (no IP rate limiter — that is
// wired in app.BuildRouter and tested separately).
func authServerWithConfig(t *testing.T, db *sql.DB, cfg *appconfig.Config) *httptest.Server {
	t.Helper()
	m := mailer.New(appconfig.SMTPConfig{}, "http://localhost", appconfig.DefaultClubName, true) // disabled
	h := auth.NewHandler(db, cfg, testutil.TestJWTSecret, m, "http://localhost", hub.NewHub())
	r := chi.NewRouter()
	r.Post("/api/auth/login", h.Login)
	r.Post("/api/auth/forgot-password", h.ForgotPassword)
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv
}

// B-2: IP-Rate-Limiting drosselt die Auth-Routen ab dem konfigurierten Limit.
func TestAuthRateLimit_IPThrottle(t *testing.T) {
	db := testutil.NewDB(t)
	testutil.CreateUser(t, db, "standard")
	srv := prodserver.NewWithAuthRateLimit(t, db, 3) // 3 Anfragen/Minute/IP

	body := map[string]string{"email": "nobody@test.local", "password": "x"}
	// Die ersten 3 Anfragen passieren das Limit (401 bei unbekannter Mail).
	for i := 0; i < 3; i++ {
		res := testutil.Post(t, srv, "/api/auth/login", "", body)
		res.Body.Close()
		if res.StatusCode == http.StatusTooManyRequests {
			t.Fatalf("Anfrage %d unerwartet gedrosselt (429)", i+1)
		}
	}
	// Die nächste Anfrage überschreitet das Limit → 429.
	res := testutil.Post(t, srv, "/api/auth/login", "", body)
	res.Body.Close()
	if res.StatusCode != http.StatusTooManyRequests {
		t.Errorf("nach Limitüberschreitung: erwartet 429, bekam %d", res.StatusCode)
	}
}

// B-2: deaktiviertes Limit (0) drosselt nicht — Bestandsverhalten bleibt erhalten.
func TestAuthRateLimit_DisabledByDefault(t *testing.T) {
	db := testutil.NewDB(t)
	testutil.CreateUser(t, db, "standard")
	srv := prodserver.New(t, db) // AuthRateLimitPerMin = 0

	body := map[string]string{"email": "nobody@test.local", "password": "x"}
	for i := 0; i < 8; i++ {
		res := testutil.Post(t, srv, "/api/auth/login", "", body)
		res.Body.Close()
		if res.StatusCode == http.StatusTooManyRequests {
			t.Fatalf("ohne Limit unerwartet gedrosselt bei Anfrage %d", i+1)
		}
	}
}

// B-2: Account-Lockout sperrt nach N Fehlversuchen und antwortet ohne bcrypt.
func TestLogin_AccountLockout(t *testing.T) {
	db := testutil.NewDB(t)
	userID := testutil.CreateUser(t, db, "standard")
	email := emailSuffix(t, db, userID)
	cfg := &appconfig.Config{JWTSecret: testutil.TestJWTSecret, LoginMaxFailures: 3, LoginLockMinutes: 15}
	srv := authServerWithConfig(t, db, cfg)

	// 3 Fehlversuche → Konto wird gesperrt.
	for i := 0; i < 3; i++ {
		res := testutil.Post(t, srv, "/api/auth/login", "",
			map[string]string{"email": email, "password": "wrong"})
		res.Body.Close()
		if res.StatusCode != http.StatusUnauthorized {
			t.Fatalf("Fehlversuch %d: erwartet 401, bekam %d", i+1, res.StatusCode)
		}
	}

	// locked_until ist gesetzt.
	var lockedUntil sql.NullString
	db.QueryRow(`SELECT locked_until FROM users WHERE id=?`, userID).Scan(&lockedUntil)
	if !lockedUntil.Valid || lockedUntil.String == "" {
		t.Fatal("locked_until sollte nach 3 Fehlversuchen gesetzt sein")
	}

	// Trotz KORREKTEM Passwort: gesperrtes Konto → 429 (kein bcrypt, kein Login).
	res := testutil.Post(t, srv, "/api/auth/login", "",
		map[string]string{"email": email, "password": "test"})
	res.Body.Close()
	if res.StatusCode != http.StatusTooManyRequests {
		t.Errorf("gesperrtes Konto mit korrektem PW: erwartet 429, bekam %d", res.StatusCode)
	}
}

// B-2: erfolgreicher Login setzt den Fehlversuchszähler zurück.
func TestLogin_SuccessResetsFailureCounter(t *testing.T) {
	db := testutil.NewDB(t)
	userID := testutil.CreateUser(t, db, "standard")
	email := emailSuffix(t, db, userID)
	cfg := &appconfig.Config{JWTSecret: testutil.TestJWTSecret, LoginMaxFailures: 5, LoginLockMinutes: 15}
	srv := authServerWithConfig(t, db, cfg)

	// 2 Fehlversuche (unter der Schwelle).
	for i := 0; i < 2; i++ {
		res := testutil.Post(t, srv, "/api/auth/login", "",
			map[string]string{"email": email, "password": "wrong"})
		res.Body.Close()
	}
	var count int
	db.QueryRow(`SELECT failed_login_count FROM users WHERE id=?`, userID).Scan(&count)
	if count != 2 {
		t.Fatalf("erwartet failed_login_count=2, bekam %d", count)
	}

	// Erfolgreicher Login.
	res := testutil.Post(t, srv, "/api/auth/login", "",
		map[string]string{"email": email, "password": "test"})
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("korrekter Login: erwartet 200, bekam %d", res.StatusCode)
	}
	db.QueryRow(`SELECT failed_login_count FROM users WHERE id=?`, userID).Scan(&count)
	if count != 0 {
		t.Errorf("nach Erfolg: erwartet failed_login_count=0, bekam %d", count)
	}
}

// B-2: forgot-password-Drosselung verhindert eine zweite Reset-Mail/Token im Cooldown.
func TestForgotPassword_PerAccountThrottle(t *testing.T) {
	db := testutil.NewDB(t)
	userID := testutil.CreateUser(t, db, "standard")
	email := emailSuffix(t, db, userID)
	cfg := &appconfig.Config{JWTSecret: testutil.TestJWTSecret, ForgotPasswordCooldownSec: 60}
	srv := authServerWithConfig(t, db, cfg)

	// Erste Anfrage: 204, Token erzeugt.
	res := testutil.Post(t, srv, "/api/auth/forgot-password", "", map[string]string{"email": email})
	res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("erste forgot-password: erwartet 204, bekam %d", res.StatusCode)
	}
	if n := resetTokenCount(t, db, userID); n != 1 {
		t.Fatalf("nach erster Anfrage: erwartet 1 Reset-Token, bekam %d", n)
	}

	// Zweite Anfrage im Cooldown: weiterhin 204 (keine Enumeration), aber kein neuer Token.
	res = testutil.Post(t, srv, "/api/auth/forgot-password", "", map[string]string{"email": email})
	res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Errorf("zweite forgot-password: erwartet 204, bekam %d", res.StatusCode)
	}
	if n := resetTokenCount(t, db, userID); n != 1 {
		t.Errorf("im Cooldown: erwartet weiterhin 1 Reset-Token, bekam %d", n)
	}
}

// Parallele Fehlversuche müssen alle zählen. Vorher las jeder Request den
// Zähler, rechnete +1 und schrieb den Absolutwert zurück: k gleichzeitige
// Versuche zählten als einer, die Sperre ließ sich so umgehen.
func TestLogin_ParalleleFehlversucheZaehlenAlle(t *testing.T) {
	db := testutil.NewDB(t)
	userID := testutil.CreateUser(t, db, "standard")
	email := emailSuffix(t, db, userID)
	cfg := &appconfig.Config{JWTSecret: testutil.TestJWTSecret, LoginMaxFailures: 1000, LoginLockMinutes: 15}
	srv := authServerWithConfig(t, db, cfg)

	const n = 12
	done := make(chan struct{}, n)
	for i := 0; i < n; i++ {
		go func() {
			defer func() { done <- struct{}{} }()
			res := testutil.Post(t, srv, "/api/auth/login", "", map[string]string{"email": email, "password": "wrong"})
			res.Body.Close()
		}()
	}
	for i := 0; i < n; i++ {
		<-done
	}
	var count int
	db.QueryRow(`SELECT failed_login_count FROM users WHERE id=?`, userID).Scan(&count)
	if count != n {
		t.Errorf("failed_login_count = %d, want %d", count, n)
	}
}

// Ein neu gesetztes Passwort (Reset) hebt die Login-Sperre auf.
func TestResetPassword_HebtSperreAuf(t *testing.T) {
	db := testutil.NewDB(t)
	userID := testutil.CreateUser(t, db, "standard")
	if _, err := db.Exec(`UPDATE users SET failed_login_count = 3, locked_until = datetime('now', '+1 hour') WHERE id = ?`, userID); err != nil {
		t.Fatal(err)
	}
	token := testutil.CreatePasswordResetToken(t, db, userID, time.Now().Add(time.Hour))
	m := mailer.New(appconfig.SMTPConfig{}, "http://localhost", appconfig.DefaultClubName, true)
	h := auth.NewHandler(db, &appconfig.Config{JWTSecret: testutil.TestJWTSecret}, testutil.TestJWTSecret, m, "http://localhost", hub.NewHub())
	r := chi.NewRouter()
	r.Post("/api/auth/reset-password", h.ResetPassword)
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)

	res := testutil.Post(t, srv, "/api/auth/reset-password", "", map[string]string{"token": token, "password": "Ein-neues-langes-Passwort-42"})
	res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("reset: expected 204, got %d", res.StatusCode)
	}
	var locked sql.NullString
	var count int
	db.QueryRow(`SELECT locked_until, failed_login_count FROM users WHERE id=?`, userID).Scan(&locked, &count)
	if locked.Valid || count != 0 {
		t.Errorf("Sperre nach Reset nicht aufgehoben: locked_until=%v count=%d", locked, count)
	}
}

// Ein schon rotiertes Refresh-Token taucht nach der Karenz wieder auf: jemand hat
// es kopiert. Alle Sitzungen des Kontos enden, auch die mit dem neuen Token.
func TestRefresh_ReuseBeendetAlleSitzungen(t *testing.T) {
	db := testutil.NewDB(t)
	userID := testutil.CreateUser(t, db, "standard")
	stolen := testutil.CreateRefreshToken(t, db, userID)
	m := mailer.New(appconfig.SMTPConfig{}, "http://localhost", appconfig.DefaultClubName, true)
	h := auth.NewHandler(db, &appconfig.Config{JWTSecret: testutil.TestJWTSecret}, testutil.TestJWTSecret, m, "http://localhost", hub.NewHub())
	r := chi.NewRouter()
	r.Post("/api/auth/refresh", h.Refresh)
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)

	refresh := func(tok string) *http.Response {
		req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/auth/refresh", nil)
		req.AddCookie(&http.Cookie{Name: "refresh_token", Value: tok})
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res
	}
	// Angreifer rotiert zuerst.
	if res := refresh(stolen); res.StatusCode != http.StatusOK {
		t.Fatalf("erster Refresh: status %d", res.StatusCode)
	}
	var n int
	db.QueryRow(`SELECT COUNT(*) FROM refresh_tokens WHERE user_id = ?`, userID).Scan(&n)
	if n != 1 {
		t.Fatalf("nach Rotation erwartet 1 Token, gefunden %d", n)
	}
	// Karenz ablaufen lassen, dann legt das Opfer das alte Token vor.
	db.Exec(`UPDATE refresh_token_reuse SET used_at = datetime('now', '-5 minutes')`)
	if res := refresh(stolen); res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("Reuse: status %d, want 401", res.StatusCode)
	}
	db.QueryRow(`SELECT COUNT(*) FROM refresh_tokens WHERE user_id = ?`, userID).Scan(&n)
	if n != 0 {
		t.Errorf("nach Reuse müssen alle Sitzungen enden, übrig: %d", n)
	}
}

// Ein unbekannter Login-Name „sperrt“ nach derselben Zahl Fehlversuche wie ein
// echtes Konto: die 429 verrät nicht mehr, ob es das Konto gibt.
func TestLogin_UnbekanntesKontoSperrtGenauso(t *testing.T) {
	db := testutil.NewDB(t)
	userID := testutil.CreateUser(t, db, "standard")
	email := emailSuffix(t, db, userID)
	cfg := &appconfig.Config{JWTSecret: testutil.TestJWTSecret, LoginMaxFailures: 3, LoginLockMinutes: 15}
	srv := authServerWithConfig(t, db, cfg)

	statuses := func(name string) []int {
		var out []int
		for i := 0; i < 4; i++ {
			res := testutil.Post(t, srv, "/api/auth/login", "", map[string]string{"email": name, "password": "falsch"})
			res.Body.Close()
			out = append(out, res.StatusCode)
		}
		return out
	}
	real, ghost := statuses(email), statuses("niemand@example.org")
	for i := range real {
		if real[i] != ghost[i] {
			t.Fatalf("Antworten unterscheiden sich: echt %v, unbekannt %v", real, ghost)
		}
	}
	if real[3] != http.StatusTooManyRequests {
		t.Errorf("vierter Versuch: %d, want 429", real[3])
	}
}
