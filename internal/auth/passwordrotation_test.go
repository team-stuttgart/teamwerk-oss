package auth_test

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	appconfig "github.com/team-stuttgart/teamwerk-oss/internal/config"
	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
	"github.com/team-stuttgart/teamwerk-oss/internal/mailer"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
	"golang.org/x/crypto/bcrypt"
)

// Passwort-Rotation (openspec/changes/passwort-rotation).

type rotationEnv struct {
	db     *sql.DB
	public *httptest.Server // login, refresh, reset
	authed *httptest.Server // me, profile/password, admin
}

func newRotationEnv(t *testing.T) rotationEnv {
	t.Helper()
	db := testutil.NewDB(t)
	cfg := testutil.TestConfig()
	cfg.PasswordHistory = 3
	h := auth.NewHandler(db, cfg, testutil.TestJWTSecret,
		mailer.New(appconfig.SMTPConfig{}, "http://localhost", appconfig.DefaultClubName, true), "http://localhost", hub.NewHub())

	r := chi.NewRouter()
	r.Post("/api/auth/login", h.Login)
	r.Post("/api/auth/refresh", h.Refresh)
	r.Post("/api/auth/reset-password", h.ResetPassword)
	public := httptest.NewServer(r)
	t.Cleanup(public.Close)

	authed := testutil.NewServer(t, func(r chi.Router) {
		r.Get("/api/me", h.GetMe)
		// Beliebige weitere Route — prüft das Pflichtwechsel-Gate der Middleware.
		r.Get("/api/probe", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
		r.Post("/api/profile/password", h.ChangePassword)
		r.Group(func(r chi.Router) {
			r.Use(auth.RequireRole("admin"))
			r.Get("/api/admin/password-rotation", h.GetPasswordRotationAdmin)
			r.Post("/api/admin/password-rotation", h.TriggerPasswordRotation)
			r.Put("/api/admin/password-rotation/settings", h.UpdatePasswordRotationSettings)
		})
	})
	return rotationEnv{db: db, public: public, authed: authed}
}

// setChangedAt verschiebt die letzte Passwort-Setzung in die Vergangenheit.
func setChangedAt(t *testing.T, db *sql.DB, userID int, ago time.Duration) {
	t.Helper()
	ts := time.Now().Add(-ago).UTC().Format("2006-01-02 15:04:05")
	if _, err := db.Exec(`UPDATE users SET password_changed_at = ? WHERE id = ?`, ts, userID); err != nil {
		t.Fatalf("password_changed_at setzen: %v", err)
	}
}

func setPassword(t *testing.T, db *sql.DB, userID int, pw string) {
	t.Helper()
	hash, _ := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.MinCost)
	if _, err := db.Exec(`UPDATE users SET password = ? WHERE id = ?`, string(hash), userID); err != nil {
		t.Fatalf("Passwort setzen: %v", err)
	}
}

func login(t *testing.T, env rotationEnv, userID int, pw string) (int, map[string]string) {
	t.Helper()
	res := testutil.Post(t, env.public, "/api/auth/login", "",
		map[string]string{"email": emailSuffix(t, env.db, userID), "password": pw})
	defer res.Body.Close()
	body := map[string]string{}
	json.NewDecoder(res.Body).Decode(&body) //nolint:errcheck
	return res.StatusCode, body
}

func errorCode(t *testing.T, res *http.Response) string {
	t.Helper()
	defer res.Body.Close()
	var body map[string]string
	json.NewDecoder(res.Body).Decode(&body) //nolint:errcheck
	return body["error"]
}

const strongPW = "Kraniche-ziehen-im-Herbst"

// ── Altersbedingte Rotation: Vorwarnung, dann Pflichtwechsel ────────────────

// meRotation liest password_rotation aus GET /api/me.
type meRotationBody struct {
	PasswordRotation *struct {
		WarnFrom time.Time `json:"warn_from"`
		DueAt    time.Time `json:"due_at"`
		Comment  string    `json:"comment"`
	} `json:"password_rotation"`
}

func getMe(t *testing.T, env rotationEnv, token string) (int, meRotationBody) {
	t.Helper()
	res := testutil.Get(t, env.authed, "/api/me", token)
	defer res.Body.Close()
	var body meRotationBody
	json.NewDecoder(res.Body).Decode(&body) //nolint:errcheck
	return res.StatusCode, body
}

// mustChange meldet, ob ein Login-/Refresh-Token den Pflichtwechsel verlangt.
func mustChange(t *testing.T, accessToken string) bool {
	t.Helper()
	c, err := auth.ParseAccessToken(testutil.TestJWTSecret, accessToken)
	if err != nil {
		t.Fatalf("Token nicht lesbar: %v", err)
	}
	return c.PasswordChangeRequired
}

// Vorwarnzeit (Default 7 Tage vor Fälligkeit): Hinweis, aber freie Nutzung.
func TestRotation_Vorwarnung(t *testing.T) {
	env := newRotationEnv(t)
	uid := testutil.CreateUser(t, env.db, "standard")
	setChangedAt(t, env.db, uid, 360*24*time.Hour) // fällig in 5 Tagen

	status, body := login(t, env, uid, "test")
	if status != http.StatusOK || mustChange(t, body["access_token"]) {
		t.Fatalf("Login in der Vorwarnzeit: erwartet 200 ohne Pflichtwechsel, bekommen %d", status)
	}
	_, me := getMe(t, env, testutil.Token(t, uid, "standard", nil))
	if me.PasswordRotation == nil {
		t.Fatal("GET /api/me: password_rotation fehlt in der Vorwarnzeit")
	}
	if d := time.Until(me.PasswordRotation.DueAt); d < 4*24*time.Hour || d > 6*24*time.Hour {
		t.Errorf("due_at in %v, erwartet ≈ 5 Tage", d)
	}
}

func TestRotation_VorDerVorwarnung_KeinHinweis(t *testing.T) {
	env := newRotationEnv(t)
	uid := testutil.CreateUser(t, env.db, "standard")
	setChangedAt(t, env.db, uid, 300*24*time.Hour)

	_, me := getMe(t, env, testutil.Token(t, uid, "standard", nil))
	if me.PasswordRotation != nil {
		t.Errorf("password_rotation gesetzt vor Beginn der Vorwarnung: %+v", me.PasswordRotation)
	}
}

// Ab Fälligkeit: Login gelingt, das Token erlaubt nur Passwortwechsel und
// /api/me; nach dem Wechsel ist alles wieder frei. Keine Sperre.
func TestRotation_Faellig_Pflichtwechsel(t *testing.T) {
	env := newRotationEnv(t)
	uid := testutil.CreateUser(t, env.db, "standard")
	setPassword(t, env.db, uid, strongPW)
	setChangedAt(t, env.db, uid, 400*24*time.Hour)

	status, body := login(t, env, uid, strongPW)
	if status != http.StatusOK || !mustChange(t, body["access_token"]) {
		t.Fatalf("fälliges Passwort: erwartet 200 mit Pflichtwechsel, bekommen %d %v", status, body)
	}
	token := "Bearer " + body["access_token"]

	probe := testutil.Get(t, env.authed, "/api/probe", token)
	if probe.StatusCode != http.StatusForbidden || errorCode(t, probe) != "password_change_required" {
		t.Fatalf("andere Route: erwartet 403 password_change_required, bekommen %d", probe.StatusCode)
	}
	if st, me := getMe(t, env, token); st != http.StatusOK || me.PasswordRotation == nil {
		t.Fatalf("/api/me im Pflichtwechsel: erwartet 200 mit password_rotation, bekommen %d", st)
	}

	change := testutil.Post(t, env.authed, "/api/profile/password", token,
		map[string]string{"current_password": strongPW, "new_password": "Neues-" + strongPW})
	change.Body.Close()
	if change.StatusCode != http.StatusNoContent {
		t.Fatalf("Passwortwechsel mit Pflicht-Token: erwartet 204, bekommen %d", change.StatusCode)
	}
	status, body = login(t, env, uid, "Neues-"+strongPW)
	if status != http.StatusOK || mustChange(t, body["access_token"]) {
		t.Fatalf("nach dem Wechsel: erwartet 200 ohne Pflichtwechsel, bekommen %d", status)
	}
}

// Eine laufende Sitzung bekommt beim Refresh das Pflichtwechsel-Flag.
func TestRefresh_Faellig_SetztPflichtwechsel(t *testing.T) {
	env := newRotationEnv(t)
	uid := testutil.CreateUser(t, env.db, "standard")
	plain := testutil.CreateRefreshToken(t, env.db, uid)
	setChangedAt(t, env.db, uid, 400*24*time.Hour)

	req, _ := http.NewRequest(http.MethodPost, env.public.URL+"/api/auth/refresh", nil)
	req.AddCookie(&http.Cookie{Name: "refresh_token", Value: plain})
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var body map[string]string
	json.NewDecoder(res.Body).Decode(&body) //nolint:errcheck
	if res.StatusCode != http.StatusOK || !mustChange(t, body["access_token"]) {
		t.Fatalf("Refresh: erwartet 200 mit Pflichtwechsel, bekommen %d", res.StatusCode)
	}
}

// ── Manuelle Rotation (/wartung) ────────────────────────────────────────────

func trigger(t *testing.T, env rotationEnv, adminID int, body map[string]any) int {
	t.Helper()
	res := testutil.Post(t, env.authed, "/api/admin/password-rotation",
		testutil.Token(t, adminID, "admin", nil), body)
	res.Body.Close()
	return res.StatusCode
}

// „Sofort mit Puffer" (warn): Hinweis ab sofort mit Kommentar, nach der
// Vorwarnzeit Pflichtwechsel.
func TestTriggerRotation_Warn(t *testing.T) {
	env := newRotationEnv(t)
	adminID := testutil.CreateUser(t, env.db, "admin")
	uid := testutil.CreateUser(t, env.db, "standard")
	setChangedAt(t, env.db, uid, time.Hour)

	if st := trigger(t, env, adminID, map[string]any{"comment": "Jahreswechsel", "mode": "warn"}); st != http.StatusNoContent {
		t.Fatalf("Auslösen: erwartet 204, bekommen %d", st)
	}
	status, body := login(t, env, uid, "test")
	if status != http.StatusOK || mustChange(t, body["access_token"]) {
		t.Fatalf("in der Vorwarnzeit: erwartet 200 ohne Pflichtwechsel, bekommen %d", status)
	}
	_, me := getMe(t, env, testutil.Token(t, uid, "standard", nil))
	if me.PasswordRotation == nil || me.PasswordRotation.Comment != "Jahreswechsel" {
		t.Fatalf("Hinweis mit Kommentar erwartet, bekommen %+v", me.PasswordRotation)
	}
	if d := time.Until(me.PasswordRotation.DueAt); d < 6*24*time.Hour || d > 8*24*time.Hour {
		t.Errorf("due_at in %v, erwartet ≈ 7 Tage", d)
	}

	// Vorwarnzeit verstrichen → Pflichtwechsel, keine Sperre.
	past := time.Now().Add(-time.Minute).UTC().Format("2006-01-02 15:04:05")
	if _, err := env.db.Exec(`UPDATE password_rotations SET due_at = ?`, past); err != nil {
		t.Fatal(err)
	}
	status, body = login(t, env, uid, "test")
	if status != http.StatusOK || !mustChange(t, body["access_token"]) {
		t.Fatalf("nach der Vorwarnzeit: erwartet 200 mit Pflichtwechsel, bekommen %d %v", status, body)
	}
}

// „Sofort" (lock): keine Vorwarnung, Login gesperrt mit Kommentar, laufende
// Sitzungen enden; der Reset per Mail ist der Weg zurück.
func TestTriggerRotation_Lock(t *testing.T) {
	env := newRotationEnv(t)
	adminID := testutil.CreateUser(t, env.db, "admin")
	uid := testutil.CreateUser(t, env.db, "standard")
	plain := testutil.CreateRefreshToken(t, env.db, uid)
	setChangedAt(t, env.db, uid, time.Hour)

	if st := trigger(t, env, adminID, map[string]any{"comment": "Sicherheitsvorfall", "mode": "lock"}); st != http.StatusNoContent {
		t.Fatalf("Auslösen: erwartet 204, bekommen %d", st)
	}
	// Sitzungen enden mit dem Auslösen, nicht erst beim nächsten Refresh
	// (die Cookie-Routen prüfen nur das Refresh-Token).
	if n := refreshTokenCount(t, env.db, uid); n != 0 {
		t.Fatalf("nach Lock-Rotation: erwartet 0 Refresh-Tokens, gefunden %d", n)
	}
	status, body := login(t, env, uid, "test")
	if status != http.StatusForbidden || body["error"] != "password_expired" || body["comment"] != "Sicherheitsvorfall" {
		t.Fatalf("erwartet 403 password_expired mit Kommentar, bekommen %d %v", status, body)
	}
	if status, _ := login(t, env, uid, "falsch"); status != http.StatusUnauthorized {
		t.Errorf("falsches Passwort bei Sperre: erwartet 401, bekommen %d", status)
	}

	req, _ := http.NewRequest(http.MethodPost, env.public.URL+"/api/auth/refresh", nil)
	req.AddCookie(&http.Cookie{Name: "refresh_token", Value: plain})
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized || refreshTokenCount(t, env.db, uid) != 0 {
		t.Fatalf("Refresh bei Sperre: erwartet 401 und gelöschte Tokens, bekommen %d / %d Tokens",
			res.StatusCode, refreshTokenCount(t, env.db, uid))
	}

	time.Sleep(1100 * time.Millisecond) // Sekundenauflösung: der Reset muss nach der Rotation liegen
	reset := testutil.CreatePasswordResetToken(t, env.db, uid, time.Now().Add(time.Hour))
	rr := testutil.Post(t, env.public, "/api/auth/reset-password", "",
		map[string]string{"token": reset, "password": strongPW})
	rr.Body.Close()
	if rr.StatusCode != http.StatusNoContent {
		t.Fatalf("Reset: erwartet 204, bekommen %d", rr.StatusCode)
	}
	status, body = login(t, env, uid, strongPW)
	if status != http.StatusOK || mustChange(t, body["access_token"]) {
		t.Fatalf("Login nach Reset: erwartet 200 ohne Pflichtwechsel, bekommen %d %v", status, body)
	}
}

func TestGetRotationAdmin_Status(t *testing.T) {
	env := newRotationEnv(t)
	adminID := testutil.CreateUser(t, env.db, "admin")
	testutil.CreateUser(t, env.db, "standard")
	trigger(t, env, adminID, map[string]any{"comment": "Jahreswechsel", "mode": "warn"})

	res := testutil.Get(t, env.authed, "/api/admin/password-rotation", testutil.Token(t, adminID, "admin", nil))
	defer res.Body.Close()
	var st struct {
		MaxAgeDays int `json:"max_age_days"`
		WarnDays   int `json:"warn_days"`
		Last       *struct {
			Mode         string `json:"mode"`
			Comment      string `json:"comment"`
			PendingUsers int    `json:"pending_users"`
		} `json:"last"`
	}
	json.NewDecoder(res.Body).Decode(&st) //nolint:errcheck
	if st.MaxAgeDays != 365 || st.WarnDays != 7 || st.Last == nil || st.Last.Mode != "warn" ||
		st.Last.Comment != "Jahreswechsel" || st.Last.PendingUsers != 2 {
		t.Errorf("Status = %+v (last %+v), erwartet 365/7, warn, Kommentar, 2 Konten", st, st.Last)
	}
}

func TestTriggerRotation_NurAdmin(t *testing.T) {
	env := newRotationEnv(t)
	uid := testutil.CreateUser(t, env.db, "standard")
	res := testutil.Post(t, env.authed, "/api/admin/password-rotation",
		testutil.Token(t, uid, "standard", []string{"vorstand"}), map[string]any{"mode": "lock"})
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("erwartet 403, bekommen %d", res.StatusCode)
	}
	var n int
	env.db.QueryRow(`SELECT COUNT(*) FROM password_rotations`).Scan(&n) //nolint:errcheck
	if n != 0 {
		t.Errorf("Rotation trotz 403 angelegt (%d)", n)
	}
}

func TestTriggerRotation_Validierung(t *testing.T) {
	env := newRotationEnv(t)
	adminID := testutil.CreateUser(t, env.db, "admin")
	token := testutil.Token(t, adminID, "admin", nil)
	long := strings.Repeat("x", 501)
	for _, c := range []struct {
		body map[string]any
		code string
	}{
		{map[string]any{"comment": long}, "comment_too_long"},
		{map[string]any{"mode": "irgendwann"}, "invalid_rotation_mode"},
	} {
		res := testutil.Post(t, env.authed, "/api/admin/password-rotation", token, c.body)
		if res.StatusCode != http.StatusBadRequest {
			res.Body.Close()
			t.Errorf("%v: erwartet 400, bekommen %d", c.code, res.StatusCode)
			continue
		}
		if got := errorCode(t, res); got != c.code {
			t.Errorf("Code %q, erwartet %q", got, c.code)
		}
	}
}

// ── Mindeststandards ─────────────────────────────────────────────────────────

func TestChangePassword_Richtlinie(t *testing.T) {
	env := newRotationEnv(t)
	uid := testutil.CreateUser(t, env.db, "standard")
	setPassword(t, env.db, uid, strongPW)
	if _, err := env.db.Exec(`UPDATE users SET first_name='Maximilian', last_name='Mustermann' WHERE id=?`, uid); err != nil {
		t.Fatal(err)
	}
	if _, err := env.db.Exec(`INSERT INTO clubs (name) VALUES ('Handballfreunde Musterstadt')`); err != nil {
		t.Fatal(err)
	}
	token := testutil.Token(t, uid, "standard", nil)

	cases := []struct {
		name, pw, code string
	}{
		{"zu kurz", "kurz", "password_too_short"},
		{"aktuelles Passwort", strongPW, "password_reused"},
		{"gängig", "passwordpassword", "password_common"},
		{"gängig mit Anhang", "Sommer2026!!!!", "password_common"},
		{"Nachname", "Mustermann-ist-toll", "password_personal"},
		{"Vereinsname", "Musterstadt-Siege!", "password_personal"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res := testutil.Post(t, env.authed, "/api/profile/password", token,
				map[string]string{"current_password": strongPW, "new_password": c.pw})
			if res.StatusCode != http.StatusBadRequest {
				res.Body.Close()
				t.Fatalf("erwartet 400, bekommen %d", res.StatusCode)
			}
			if got := errorCode(t, res); got != c.code {
				t.Errorf("Code = %q, erwartet %q", got, c.code)
			}
		})
	}
}

// Die letzten PASSWORD_HISTORY (=3) Passwörter sind gesperrt, das vierte
// zurückliegende ist wieder frei.
func TestChangePassword_Historie(t *testing.T) {
	env := newRotationEnv(t)
	uid := testutil.CreateUser(t, env.db, "standard")
	pws := []string{"Erstes-Kranichpasswort", "Zweites-Kranichpasswort", "Drittes-Kranichpasswort", "Viertes-Kranichpasswort"}
	setPassword(t, env.db, uid, pws[0])
	token := testutil.Token(t, uid, "standard", nil)

	change := func(cur, next string) *http.Response {
		return testutil.Post(t, env.authed, "/api/profile/password", token,
			map[string]string{"current_password": cur, "new_password": next})
	}
	for i := 1; i < len(pws); i++ {
		res := change(pws[i-1], pws[i])
		res.Body.Close()
		if res.StatusCode != http.StatusNoContent {
			t.Fatalf("Wechsel %d: erwartet 204, bekommen %d", i, res.StatusCode)
		}
	}
	// Aktuell: pws[3]; gesperrt: pws[3], pws[2], pws[1]; frei: pws[0].
	if code := errorCode(t, change(pws[3], pws[1])); code != "password_reused" {
		t.Errorf("vorletztes Passwort: Code %q, erwartet password_reused", code)
	}
	res := change(pws[3], pws[0])
	res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Errorf("viertletztes Passwort: erwartet 204, bekommen %d", res.StatusCode)
	}

	var changed sql.NullString
	env.db.QueryRow(`SELECT password_changed_at FROM users WHERE id = ?`, uid).Scan(&changed) //nolint:errcheck
	if !changed.Valid {
		t.Error("password_changed_at wurde nicht gesetzt")
	}
}

func TestReset_AltesPasswort_400(t *testing.T) {
	env := newRotationEnv(t)
	uid := testutil.CreateUser(t, env.db, "standard")
	setPassword(t, env.db, uid, strongPW)
	plain := testutil.CreatePasswordResetToken(t, env.db, uid, time.Now().Add(time.Hour))

	res := testutil.Post(t, env.public, "/api/auth/reset-password", "",
		map[string]string{"token": plain, "password": strongPW})
	if res.StatusCode != http.StatusBadRequest {
		res.Body.Close()
		t.Fatalf("erwartet 400, bekommen %d", res.StatusCode)
	}
	if code := errorCode(t, res); code != "password_reused" {
		t.Errorf("Code = %q, erwartet password_reused", code)
	}
}

// TestChangePassword_MerksatzBeispielBestehtRichtlinie: das Beispiel aus der
// Anleitung im Frontend (PasswordGuide.tsx) muss die Richtlinie bestehen —
// sonst lehrt die Anleitung ein Passwort, das der Server ablehnt.
func TestChangePassword_MerksatzBeispielBestehtRichtlinie(t *testing.T) {
	env := newRotationEnv(t)
	uid := testutil.CreateUser(t, env.db, "standard")
	setPassword(t, env.db, uid, strongPW)
	res := testutil.Post(t, env.authed, "/api/profile/password", testutil.Token(t, uid, "standard", nil),
		map[string]string{"current_password": strongPW, "new_password": "A3.M2025hwdDeg!"})
	res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("erwartet 204, bekommen %d", res.StatusCode)
	}
}

// ── Einstellungen (/wartung) ────────────────────────────────────────────────

// TestRotationSettings_WirkenSofort: eine verkürzte Fälligkeit greift ohne
// Neustart — ein 40 Tage altes Passwort ist bei 30 Tagen fällig.
func TestRotationSettings_WirkenSofort(t *testing.T) {
	env := newRotationEnv(t)
	adminID := testutil.CreateUser(t, env.db, "admin")
	adminToken := testutil.Token(t, adminID, "admin", nil)
	uid := testutil.CreateUser(t, env.db, "standard")
	setChangedAt(t, env.db, uid, 40*24*time.Hour)

	if _, body := login(t, env, uid, "test"); mustChange(t, body["access_token"]) {
		t.Fatal("vorher (365 Tage): kein Pflichtwechsel erwartet")
	}
	res := testutil.Put(t, env.authed, "/api/admin/password-rotation/settings", adminToken,
		map[string]int{"max_age_days": 30, "warn_days": 7})
	res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("Speichern: erwartet 204, bekommen %d", res.StatusCode)
	}
	if status, body := login(t, env, uid, "test"); status != http.StatusOK || !mustChange(t, body["access_token"]) {
		t.Fatalf("nachher (30 Tage): erwartet 200 mit Pflichtwechsel, bekommen %d", status)
	}

	st := testutil.Get(t, env.authed, "/api/admin/password-rotation", adminToken)
	defer st.Body.Close()
	var cfg struct {
		MaxAgeDays int `json:"max_age_days"`
		WarnDays   int `json:"warn_days"`
	}
	json.NewDecoder(st.Body).Decode(&cfg) //nolint:errcheck
	if cfg.MaxAgeDays != 30 || cfg.WarnDays != 7 {
		t.Errorf("GET liefert %+v, erwartet 30/7", cfg)
	}
}

// max_age_days 0 schaltet die altersbedingte Rotation ab.
func TestRotationSettings_Aus(t *testing.T) {
	env := newRotationEnv(t)
	adminID := testutil.CreateUser(t, env.db, "admin")
	uid := testutil.CreateUser(t, env.db, "standard")
	setChangedAt(t, env.db, uid, 1000*24*time.Hour)
	res := testutil.Put(t, env.authed, "/api/admin/password-rotation/settings",
		testutil.Token(t, adminID, "admin", nil), map[string]int{"max_age_days": 0, "warn_days": 7})
	res.Body.Close()
	if status, body := login(t, env, uid, "test"); status != http.StatusOK || mustChange(t, body["access_token"]) {
		t.Fatalf("Rotation aus: erwartet 200 ohne Pflichtwechsel, bekommen %d", status)
	}
}

func TestRotationSettings_Validierung(t *testing.T) {
	env := newRotationEnv(t)
	adminID := testutil.CreateUser(t, env.db, "admin")
	token := testutil.Token(t, adminID, "admin", nil)
	cases := []struct {
		body any
		code string
	}{
		{map[string]int{"max_age_days": -1, "warn_days": 7}, "invalid_max_age_days"},
		{map[string]int{"max_age_days": 3651, "warn_days": 7}, "invalid_max_age_days"},
		{map[string]int{"max_age_days": 365, "warn_days": 366}, "invalid_warn_days"},
		{map[string]int{"max_age_days": 30, "warn_days": 30}, "invalid_warn_days"},
		{map[string]int{"max_age_days": 365}, "invalid_body"},
	}
	for _, c := range cases {
		res := testutil.Put(t, env.authed, "/api/admin/password-rotation/settings", token, c.body)
		if res.StatusCode != http.StatusBadRequest {
			res.Body.Close()
			t.Errorf("%v: erwartet 400, bekommen %d", c.body, res.StatusCode)
			continue
		}
		if got := errorCode(t, res); got != c.code {
			t.Errorf("%v: Code %q, erwartet %q", c.body, got, c.code)
		}
	}
	var v string
	env.db.QueryRow(`SELECT value FROM system_settings WHERE key = 'password_max_age_days'`).Scan(&v) //nolint:errcheck
	if v != "365" {
		t.Errorf("ungültige Eingaben haben den Wert verändert: %q", v)
	}
}

func TestRotationSettings_NurAdmin(t *testing.T) {
	env := newRotationEnv(t)
	uid := testutil.CreateUser(t, env.db, "standard")
	res := testutil.Put(t, env.authed, "/api/admin/password-rotation/settings",
		testutil.Token(t, uid, "standard", []string{"vorstand"}), map[string]int{"max_age_days": 1, "warn_days": 0})
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("erwartet 403, bekommen %d", res.StatusCode)
	}
}
