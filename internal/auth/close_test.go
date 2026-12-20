package auth_test

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/background"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// newCloseServer mountet nur die beiden Routen mit einem Handler, dessen Config
// Upload- und Medienverzeichnis kennt (der Produktions-Testserver hat keins).
// Das Recht prüft der Router-Test; hier geht es um die Wirkung.
func newCloseServer(t *testing.T, db *sql.DB, mediaDir string) *httptest.Server {
	t.Helper()
	cfg := testutil.TestConfig()
	cfg.MediaDir, cfg.UploadDir = mediaDir, mediaDir
	h := auth.NewHandler(db, cfg, testutil.TestJWTSecret, nil, "http://localhost", nil)
	return testutil.NewServer(t, func(r chi.Router) {
		r.Post("/api/users/{id}/close", h.CloseUser)
		r.Post("/api/users/{id}/anonymize", h.AnonymizeUser)
	})
}

func closeURL(id int) string     { return "/api/users/" + itoa(id) + "/close" }
func anonymizeURL(id int) string { return "/api/users/" + itoa(id) + "/anonymize" }

func mustExecT(t *testing.T, db *sql.DB, q string, args ...any) int64 {
	t.Helper()
	res, err := db.Exec(q, args...)
	if err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	id, _ := res.LastInsertId()
	return id
}

func countT(t *testing.T, db *sql.DB, q string, args ...any) int {
	t.Helper()
	var n int
	if err := db.QueryRow(q, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	return n
}

// seedAccount legt ein Konto mit Sitzung, Push, Kalender, Reset-Token und
// künftiger sowie vergangener Dienst-Zuteilung an.
func seedAccount(t *testing.T, db *sql.DB) (uid int, future, past int64) {
	t.Helper()
	uid = testutil.CreateUser(t, db, "standard")
	mustExecT(t, db, `UPDATE users SET first_name='Max', last_name='Mustermann', street='Musterweg 1', zip='12345',
		city='Musterstadt', date_of_birth='2001-02-03', recovery_email='max.privat@test.local', login_name='max.mustermann.'||id WHERE id=?`, uid)
	testutil.CreateRefreshToken(t, db, uid)
	testutil.CreatePasswordResetToken(t, db, uid, time.Now().Add(time.Hour))
	mustExecT(t, db, `INSERT INTO push_subscriptions (user_id, endpoint, p256dh, auth) VALUES (?, 'https://push.test/'||?, 'k', 'a')`, uid, uid)
	mustExecT(t, db, `INSERT INTO calendar_tokens (user_id, token) VALUES (?, 'caltoken-'||?)`, uid, uid)
	mustExecT(t, db, `INSERT INTO user_phones (user_id, label, number) VALUES (?, 'Handy', '0123 456')`, uid)
	mustExecT(t, db, `INSERT INTO user_visibility (user_id, phones_visible) VALUES (?, 1)`, uid)
	mustExecT(t, db, `INSERT INTO vehicle_info (user_id, seats) VALUES (?, 3)`, uid)
	mustExecT(t, db, `INSERT INTO notification_preferences (user_id, category) VALUES (?, 'games')`, uid)
	mustExecT(t, db, `INSERT INTO password_history (user_id, hash) VALUES (?, 'h')`, uid)
	return uid, 0, 0
}

func TestCloseUser_OK(t *testing.T) {
	db := testutil.NewDB(t)
	actor := testutil.CreateUser(t, db, "standard")
	uid, _, _ := seedAccount(t, db)
	mid := testutil.CreateMember(t, db, uid)
	srv := newAuthServer(t, db)

	res := testutil.Do(t, srv, http.MethodPost, closeURL(uid), testutil.Token(t, actor, "standard", []string{"vorstand"}), map[string]string{"anonymization": "none"})
	res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("erwartet 204, bekommen %d", res.StatusCode)
	}
	var closedBy sql.NullInt64
	var canLogin int
	var level string
	db.QueryRow(`SELECT closed_by, can_login, anonymization FROM users WHERE id=? AND closed_at IS NOT NULL`, uid).Scan(&closedBy, &canLogin, &level)
	if !closedBy.Valid || int(closedBy.Int64) != actor || canLogin != 0 || level != "none" {
		t.Errorf("Konto nicht korrekt geschlossen: by=%v can_login=%d level=%s", closedBy, canLogin, level)
	}
	for _, q := range []string{
		`SELECT COUNT(*) FROM refresh_tokens WHERE user_id=?`,
		`SELECT COUNT(*) FROM password_reset_tokens WHERE user_id=?`,
		`SELECT COUNT(*) FROM push_subscriptions WHERE user_id=?`,
		`SELECT COUNT(*) FROM calendar_tokens WHERE user_id=?`,
	} {
		if n := countT(t, db, q, uid); n != 0 {
			t.Errorf("%s: %d Zeilen übrig", q, n)
		}
	}
	// Alle Daten bleiben bei „none“.
	if n := countT(t, db, `SELECT COUNT(*) FROM users WHERE id=? AND first_name='Max' AND street='Musterweg 1'`, uid); n != 1 {
		t.Error("Stufe none darf keine Daten entfernen")
	}
	if n := countT(t, db, `SELECT COUNT(*) FROM members WHERE id=? AND user_id=?`, mid, uid); n != 1 {
		t.Error("Mitglied muss verknüpft bleiben")
	}
}

func TestCloseUser_ErrorCases(t *testing.T) {
	db := testutil.NewDB(t)
	actor := testutil.CreateUser(t, db, "standard")
	adminTarget := testutil.CreateUser(t, db, "admin")
	target := testutil.CreateUser(t, db, "standard")
	trainer := testutil.CreateUser(t, db, "standard")
	srv := newAuthServer(t, db)
	vorstand := testutil.Token(t, actor, "standard", []string{"vorstand"})

	do := func(tok, path string, body any) int {
		res := testutil.Do(t, srv, http.MethodPost, path, tok, body)
		res.Body.Close()
		return res.StatusCode
	}
	if c := do(testutil.Token(t, trainer, "standard", []string{"trainer"}), closeURL(target), map[string]string{}); c != http.StatusForbidden {
		t.Errorf("ohne Block: erwartet 403, bekommen %d", c)
	}
	if c := do("", closeURL(target), nil); c != http.StatusUnauthorized {
		t.Errorf("ohne Token: erwartet 401, bekommen %d", c)
	}
	if c := do(vorstand, closeURL(99999), map[string]string{}); c != http.StatusNotFound {
		t.Errorf("unbekannt: erwartet 404, bekommen %d", c)
	}
	if c := do(vorstand, closeURL(actor), map[string]string{}); c != http.StatusBadRequest {
		t.Errorf("selbst: erwartet 400, bekommen %d", c)
	}
	if c := do(vorstand, closeURL(adminTarget), map[string]string{}); c != http.StatusForbidden {
		t.Errorf("Admin-Ziel durch Nicht-Admin: erwartet 403, bekommen %d", c)
	}
	if c := do(vorstand, closeURL(target), map[string]string{"anonymization": "bogus"}); c != http.StatusBadRequest {
		t.Errorf("ungültige Stufe: erwartet 400, bekommen %d", c)
	}
	if n := countT(t, db, `SELECT COUNT(*) FROM users WHERE closed_at IS NOT NULL`); n != 0 {
		t.Errorf("kein Fehlerfall darf ein Konto schließen, %d geschlossen", n)
	}
	if c := do(vorstand, closeURL(target), map[string]string{}); c != http.StatusNoContent {
		t.Fatalf("erwartet 204, bekommen %d", c)
	}
	if c := do(vorstand, closeURL(target), map[string]string{}); c != http.StatusConflict {
		t.Errorf("zweites Schließen: erwartet 409, bekommen %d", c)
	}
	// Ein Admin darf ein Admin-Konto schließen.
	admin := testutil.CreateUser(t, db, "admin")
	if c := do(testutil.Token(t, admin, "admin", nil), closeURL(adminTarget), map[string]string{}); c != http.StatusNoContent {
		t.Errorf("Admin schließt Admin: erwartet 204, bekommen %d", c)
	}
}

func TestCloseUser_Zugang_gesperrt(t *testing.T) {
	db := testutil.NewDB(t)
	actor := testutil.CreateUser(t, db, "standard")
	uid := testutil.CreateUser(t, db, "standard")
	email := emailSuffix(t, db, uid)
	refresh := testutil.CreateRefreshToken(t, db, uid)
	srv := newAuthServer(t, db)

	res := testutil.Do(t, srv, http.MethodPost, closeURL(uid), testutil.Token(t, actor, "standard", []string{"vorstand"}), map[string]string{})
	res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("close: %d", res.StatusCode)
	}

	login := testutil.Post(t, srv, "/api/auth/login", "", map[string]string{"email": email, "password": "test"})
	login.Body.Close()
	if login.StatusCode != http.StatusUnauthorized {
		t.Errorf("Login nach Schließen: erwartet 401, bekommen %d", login.StatusCode)
	}

	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/auth/refresh", nil)
	req.AddCookie(&http.Cookie{Name: "refresh_token", Value: refresh})
	rr, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	rr.Body.Close()
	if rr.StatusCode != http.StatusUnauthorized {
		t.Errorf("Refresh mit altem Cookie: erwartet 401, bekommen %d", rr.StatusCode)
	}

	fp := testutil.Post(t, srv, "/api/auth/forgot-password", "", map[string]string{"email": email})
	fp.Body.Close()
	if fp.StatusCode != http.StatusNoContent {
		t.Errorf("forgot-password: Antwort muss identisch bleiben (204), bekommen %d", fp.StatusCode)
	}
	background.Wait()
	if n := countT(t, db, `SELECT COUNT(*) FROM password_reset_tokens WHERE user_id=?`, uid); n != 0 {
		t.Errorf("für ein geschlossenes Konto darf kein Reset-Token entstehen, %d", n)
	}

	// Ein alter Reset-Link (vor dem Schließen erzeugt) darf nichts mehr tun.
	tok := testutil.CreatePasswordResetToken(t, db, uid, time.Now().Add(time.Hour))
	rp := testutil.Post(t, srv, "/api/auth/reset-password", "", map[string]string{"token": tok, "password": "Ein-sehr-langes-Passwort-93!"})
	rp.Body.Close()
	if rp.StatusCode != http.StatusBadRequest {
		t.Errorf("Reset-Einlösung: erwartet 400, bekommen %d", rp.StatusCode)
	}
	if n := countT(t, db, `SELECT COUNT(*) FROM users WHERE id=? AND can_login=1`, uid); n != 0 {
		t.Error("Konto darf nicht wieder anmeldbar werden")
	}

	// Aktivierung über PUT /api/users/{id}: 409.
	up := testutil.Do(t, srv, http.MethodPut, "/api/users/"+itoa(uid), testutil.Token(t, actor, "standard", []string{"vorstand"}),
		map[string]any{"can_login": 1, "email": "neu@test.local"})
	up.Body.Close()
	if up.StatusCode != http.StatusConflict {
		t.Errorf("Aktivierung eines geschlossenen Kontos: erwartet 409, bekommen %d", up.StatusCode)
	}

	// Die E-Mail-Adresse ist frei: ein neues Konto mit derselben Adresse geht.
	if _, err := db.Exec(`INSERT INTO users (email, password, role) VALUES (?, 'x', 'standard')`, email); err != nil {
		t.Errorf("neues Konto mit gleicher E-Mail: %v", err)
	}
}

func TestCloseUser_DienstZuteilungen(t *testing.T) {
	db := testutil.NewDB(t)
	actor := testutil.CreateUser(t, db, "standard")
	uid := testutil.CreateUser(t, db, "standard")
	season := testutil.CreateSeason(t, db, "2026/27")
	team := testutil.CreateTeam(t, db, "Herren 1")
	dt := testutil.CreateDutyType(t, db, "Kasse", 1)
	futureSlot := testutil.CreateDutySlot(t, db, dt, season, team, 0, time.Now().AddDate(0, 0, 10).Format("2006-01-02"))
	pastSlot := testutil.CreateDutySlot(t, db, dt, season, team, 0, time.Now().AddDate(0, 0, -10).Format("2006-01-02"))
	mustExecT(t, db, `INSERT INTO duty_assignments (duty_slot_id, user_id) VALUES (?, ?), (?, ?)`, futureSlot, uid, pastSlot, uid)
	srv := newAuthServer(t, db)

	res := testutil.Do(t, srv, http.MethodPost, closeURL(uid), testutil.Token(t, actor, "standard", []string{"vorstand"}), map[string]string{})
	res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("close: %d", res.StatusCode)
	}
	if n := countT(t, db, `SELECT COUNT(*) FROM duty_assignments WHERE duty_slot_id=?`, futureSlot); n != 0 {
		t.Error("künftige Zuteilung muss frei werden")
	}
	if n := countT(t, db, `SELECT COUNT(*) FROM duty_assignments WHERE duty_slot_id=?`, pastSlot); n != 1 {
		t.Error("vergangene Zuteilung muss bleiben")
	}
}

// chatFixture: Konversation mit dem Ziel und einem anderen Nutzer.
func chatFixture(t *testing.T, db *sql.DB, target, other int) (conv, own, reply, last int64) {
	t.Helper()
	conv = mustExecT(t, db, `INSERT INTO conversations (type, name, created_by) VALUES ('group', 'Team', ?)`, other)
	mustExecT(t, db, `INSERT INTO conversation_members (conversation_id, user_id) VALUES (?, ?), (?, ?)`, conv, other, conv, target)
	own = mustExecT(t, db, `INSERT INTO messages (conversation_id, sender_id, body) VALUES (?, ?, 'Geheimwort Hallo')`, conv, target)
	reply = mustExecT(t, db, `INSERT INTO messages (conversation_id, sender_id, body, reply_to_id) VALUES (?, ?, 'Antwort der anderen', ?)`, conv, other, own)
	last = mustExecT(t, db, `INSERT INTO messages (conversation_id, sender_id, body, deleted_at) VALUES (?, ?, 'Geheimwort schon gelöscht', CURRENT_TIMESTAMP)`, conv, target)
	mustExecT(t, db, `UPDATE conversation_members SET last_read_message_id = ? WHERE conversation_id = ? AND user_id = ?`, last, conv, other)
	return
}

func TestCloseUser_Pseudonym(t *testing.T) {
	db := testutil.NewDB(t)
	actor := testutil.CreateUser(t, db, "standard")
	other := testutil.CreateUser(t, db, "standard")
	uid, _, _ := seedAccount(t, db)
	uid2, _, _ := seedAccount(t, db)
	mid := testutil.CreateMember(t, db, uid)
	conv, own, reply, last := chatFixture(t, db, uid, other)

	// Chat-Bild und Umfrage am Konto
	dir := t.TempDir()
	imgPath := filepath.Join(dir, "bild.png")
	os.WriteFile(imgPath, []byte("png"), 0o600)
	mediaID := mustExecT(t, db, `INSERT INTO media (disk_name, mime_type, size, uploaded_by) VALUES ('bild.png','image/png',3,?)`, uid)
	mustExecT(t, db, `INSERT INTO message_media (message_id, media_id, position) VALUES (?, ?, 0)`, own, mediaID)
	pollMsg := mustExecT(t, db, `INSERT INTO messages (conversation_id, sender_id, body) VALUES (?, ?, 'Frage nach Geheimwort?')`, conv, uid)
	mustExecT(t, db, `INSERT INTO chat_polls (message_id) VALUES (?)`, pollMsg)
	mustExecT(t, db, `INSERT INTO chat_poll_options (message_id, position, label) VALUES (?, 0, 'Geheimwort Ja'), (?, 1, 'Nein')`, pollMsg, pollMsg)

	srv := newCloseServer(t, db, dir)
	tok := testutil.Token(t, actor, "standard", []string{"vorstand"})
	for _, id := range []int{uid, uid2} {
		res := testutil.Do(t, srv, http.MethodPost, closeURL(id), tok, map[string]string{"anonymization": "pseudonym"})
		res.Body.Close()
		if res.StatusCode != http.StatusNoContent {
			t.Fatalf("close pseudonym: %d", res.StatusCode)
		}
	}
	background.Wait()

	var first, last2, pseudo, email, street, login, recovery, dob, level sql.NullString
	var pw string
	db.QueryRow(`SELECT first_name, last_name, pseudonym, email, street, login_name, recovery_email, date_of_birth, anonymization, password FROM users WHERE id=?`, uid).
		Scan(&first, &last2, &pseudo, &email, &street, &login, &recovery, &dob, &level, &pw)
	if first.String != "Ehemaliges Mitglied" || !strings.HasPrefix(last2.String, "#") || len(pseudo.String) != 4 || last2.String != "#"+pseudo.String {
		t.Errorf("Name/Kürzel falsch: %q %q %q", first.String, last2.String, pseudo.String)
	}
	if email.Valid || street.Valid || login.Valid || recovery.Valid || dob.Valid || pw != "" || level.String != "pseudonym" {
		t.Errorf("Personendaten nicht entfernt: email=%v street=%v login=%v rec=%v dob=%v pw=%q level=%s", email, street, login, recovery, dob, pw, level.String)
	}
	var pseudo2 string
	db.QueryRow(`SELECT pseudonym FROM users WHERE id=?`, uid2).Scan(&pseudo2)
	if pseudo2 == "" || pseudo2 == pseudo.String {
		t.Errorf("zwei Konten brauchen verschiedene Kürzel: %q %q", pseudo.String, pseudo2)
	}
	for _, q := range []string{
		`SELECT COUNT(*) FROM user_phones WHERE user_id=?`, `SELECT COUNT(*) FROM user_visibility WHERE user_id=?`,
		`SELECT COUNT(*) FROM vehicle_info WHERE user_id=?`, `SELECT COUNT(*) FROM notification_preferences WHERE user_id=?`,
		`SELECT COUNT(*) FROM password_history WHERE user_id=?`,
	} {
		if n := countT(t, db, q, uid); n != 0 {
			t.Errorf("%s: %d übrig", q, n)
		}
	}
	// Verknüpfung zum Mitglied bleibt bei pseudonym.
	if n := countT(t, db, `SELECT COUNT(*) FROM members WHERE id=? AND user_id=?`, mid, uid); n != 1 {
		t.Error("pseudonym: Mitglied muss verknüpft bleiben")
	}
	// Chat: kein Originaltext mehr, auch nicht bei vorher gelöschten.
	if n := countT(t, db, `SELECT COUNT(*) FROM messages WHERE sender_id=? AND (body <> '-' OR deleted_at IS NULL OR media_id IS NOT NULL)`, uid); n != 0 {
		t.Errorf("%d Nachrichten nicht geschwärzt", n)
	}
	if n := countT(t, db, `SELECT COUNT(*) FROM messages WHERE body LIKE '%Geheimwort%'`); n != 0 {
		t.Error("Originaltext noch in messages")
	}
	if n := countT(t, db, `SELECT COUNT(*) FROM chat_poll_options WHERE label LIKE '%Geheimwort%'`); n != 0 {
		t.Error("Umfrage-Label noch da")
	}
	var replyBody string
	var replyTo sql.NullInt64
	db.QueryRow(`SELECT body, reply_to_id FROM messages WHERE id=?`, reply).Scan(&replyBody, &replyTo)
	if replyBody != "Antwort der anderen" || !replyTo.Valid || replyTo.Int64 != own {
		t.Errorf("Antwort eines anderen muss unverändert bleiben: %q %v", replyBody, replyTo)
	}
	var wm int64
	db.QueryRow(`SELECT last_read_message_id FROM conversation_members WHERE conversation_id=? AND user_id=?`, conv, other).Scan(&wm)
	if wm != last {
		t.Errorf("Lesestand des anderen muss unverändert bleiben (%d), ist %d", last, wm)
	}
	// Bilddatei und media-Zeile sind weg.
	if n := countT(t, db, `SELECT COUNT(*) FROM media WHERE id=?`, mediaID); n != 0 {
		t.Error("media-Zeile noch da")
	}
	if _, err := os.Stat(imgPath); err == nil {
		t.Error("Bilddatei noch da")
	}
}

func TestAnonymizeUser(t *testing.T) {
	db := testutil.NewDB(t)
	actor := testutil.CreateUser(t, db, "standard")
	uid, _, _ := seedAccount(t, db)
	child := testutil.CreateUser(t, db, "standard")
	mid := testutil.CreateMember(t, db, uid)
	childMember := testutil.CreateMember(t, db, child)
	mustExecT(t, db, `INSERT INTO family_links (parent_user_id, member_id) VALUES (?, ?)`, uid, childMember)
	srv := newAuthServer(t, db)
	tok := testutil.Token(t, actor, "standard", []string{"vorstand"})
	post := func(path string, body any, token string) int {
		res := testutil.Do(t, srv, http.MethodPost, path, token, body)
		res.Body.Close()
		return res.StatusCode
	}

	if c := post(anonymizeURL(uid), map[string]string{"anonymization": "pseudonym"}, tok); c != http.StatusConflict {
		t.Errorf("offenes Konto: erwartet 409, bekommen %d", c)
	}
	if c := post(anonymizeURL(uid), map[string]string{"anonymization": "pseudonym"}, testutil.Token(t, actor, "standard", []string{"trainer"})); c != http.StatusForbidden {
		t.Errorf("ohne Block: erwartet 403, bekommen %d", c)
	}
	if c := post(anonymizeURL(99999), map[string]string{"anonymization": "pseudonym"}, tok); c != http.StatusNotFound {
		t.Errorf("unbekannt: erwartet 404, bekommen %d", c)
	}
	if c := post(closeURL(uid), map[string]string{"anonymization": "none"}, tok); c != http.StatusNoContent {
		t.Fatalf("close: %d", c)
	}
	if c := post(anonymizeURL(uid), map[string]string{"anonymization": "none"}, tok); c != http.StatusBadRequest {
		t.Errorf("ungültige Stufe: erwartet 400, bekommen %d", c)
	}
	if c := post(anonymizeURL(uid), map[string]string{"anonymization": "pseudonym"}, tok); c != http.StatusNoContent {
		t.Fatalf("none→pseudonym: %d", c)
	}
	if c := post(anonymizeURL(uid), map[string]string{"anonymization": "pseudonym"}, tok); c != http.StatusConflict {
		t.Errorf("Gleichstand: erwartet 409, bekommen %d", c)
	}
	if c := post(anonymizeURL(uid), map[string]string{"anonymization": "anonym"}, tok); c != http.StatusNoContent {
		t.Fatalf("pseudonym→anonym: %d", c)
	}
	if c := post(anonymizeURL(uid), map[string]string{"anonymization": "pseudonym"}, tok); c != http.StatusConflict {
		t.Errorf("Senkung: erwartet 409, bekommen %d", c)
	}
	var first, last string
	var pseudo sql.NullString
	db.QueryRow(`SELECT first_name, last_name, pseudonym FROM users WHERE id=?`, uid).Scan(&first, &last, &pseudo)
	if first != "Ehemaliges" || last != "Mitglied" || pseudo.Valid {
		t.Errorf("anonym: Name %q %q Kürzel %v", first, last, pseudo)
	}
	if n := countT(t, db, `SELECT COUNT(*) FROM members WHERE id=? AND user_id IS NULL`, mid); n != 1 {
		t.Error("anonym: Mitglied muss vom Konto getrennt sein")
	}
	if n := countT(t, db, `SELECT COUNT(*) FROM family_links WHERE parent_user_id=?`, uid); n != 0 {
		t.Error("anonym: Eltern-Verknüpfung muss weg")
	}
	if n := countT(t, db, `SELECT COUNT(*) FROM members WHERE id=?`, childMember); n != 1 {
		t.Error("das Kind-Mitglied muss unverändert bleiben")
	}
	// Direkt anonym beim Schließen.
	uid3, _, _ := seedAccount(t, db)
	if c := post(closeURL(uid3), map[string]string{"anonymization": "anonym"}, tok); c != http.StatusNoContent {
		t.Fatalf("close anonym: %d", c)
	}
	if n := countT(t, db, `SELECT COUNT(*) FROM users WHERE id=? AND anonymization='anonym' AND pseudonym IS NULL`, uid3); n != 1 {
		t.Error("direkt anonym: Stufe nicht gesetzt")
	}
}

// Ein geschlossenes Konto lässt sich weder über „Testen als“ betreten noch mit
// neuen Kontaktdaten (Recovery-E-Mail) versehen.
func TestClosedAccount_KeineImpersonationKeineRecoveryEmail(t *testing.T) {
	db := testutil.NewDB(t)
	actor := testutil.CreateUser(t, db, "standard")
	admin := testutil.CreateUser(t, db, "admin")
	uid := testutil.CreateUser(t, db, "standard")
	srv := newAuthServer(t, db)
	vorstand := testutil.Token(t, actor, "standard", []string{"vorstand"})
	adminTok := testutil.Token(t, admin, "admin", nil)

	res := testutil.Do(t, srv, http.MethodPost, closeURL(uid), vorstand, map[string]string{"anonymization": "pseudonym"})
	res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("close: %d", res.StatusCode)
	}
	imp := testutil.Do(t, srv, http.MethodPost, "/api/impersonate/"+itoa(uid), adminTok, nil)
	imp.Body.Close()
	if imp.StatusCode != http.StatusConflict {
		t.Errorf("Impersonation: erwartet 409, bekommen %d", imp.StatusCode)
	}
	rec := testutil.Do(t, srv, http.MethodPut, "/api/users/"+itoa(uid)+"/recovery-email", vorstand, map[string]string{"recovery_email": "neu@test.local"})
	rec.Body.Close()
	if rec.StatusCode != http.StatusConflict {
		t.Errorf("Recovery-E-Mail: erwartet 409, bekommen %d", rec.StatusCode)
	}
	var rcv sql.NullString
	db.QueryRow(`SELECT recovery_email FROM users WHERE id=?`, uid).Scan(&rcv)
	if rcv.Valid {
		t.Errorf("Recovery-E-Mail darf nicht gesetzt sein: %q", rcv.String)
	}
}
