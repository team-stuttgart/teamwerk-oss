package members_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/mailer"
	"github.com/team-stuttgart/teamwerk-oss/internal/members"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
	"github.com/team-stuttgart/teamwerk-oss/internal/settings"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

type welcomeSetup struct {
	db       *sql.DB
	filesDir string
	outbox   *mailer.Outbox
	post     func(memberID int) *http.Response
	postAs   func(memberID int, token string, body any) *http.Response
	get      func(memberID int) *http.Response
	vorstand string
}

func newWelcomeSetup(t *testing.T) welcomeSetup {
	t.Helper()
	db := testutil.NewDB(t)
	cfg := testutil.TestConfig()
	cfg.ClubName = "SV Musterstadt"
	cfg.FilesDir = t.TempDir()
	m, outbox := mailer.NewRecorder("http://localhost", cfg.ClubName)
	h := members.NewWelcomeEmailHandler(db, m, cfg)
	srv := testutil.NewServer(t, func(r chi.Router) {
		g := r.With(auth.RequireClubPermission(rights.Mitglieder, rights.Write))
		g.Post("/api/members/{id}/welcome-email", h.Send)
		g.Get("/api/members/{id}/welcome-email/recipients", h.Recipients)
	})
	vorstand := testutil.Token(t, testutil.CreateUser(t, db, "standard"), "standard", []string{"vorstand"})
	url := func(memberID int) string { return "/api/members/" + strconv.Itoa(memberID) + "/welcome-email" }
	return welcomeSetup{db: db, filesDir: cfg.FilesDir, outbox: outbox, vorstand: vorstand,
		post: func(memberID int) *http.Response {
			return testutil.Post(t, srv, url(memberID), vorstand, nil)
		},
		postAs: func(memberID int, token string, body any) *http.Response {
			return testutil.Post(t, srv, url(memberID), token, body)
		},
		get: func(memberID int) *http.Response {
			return testutil.Get(t, srv, url(memberID)+"/recipients", vorstand)
		}}
}

// newMemberWithAccount legt ein Mitglied mit verknüpftem Nutzerkonto an.
func newMemberWithAccount(t *testing.T, db *sql.DB) int {
	t.Helper()
	uid := testutil.CreateUser(t, db, "standard")
	mid := testutil.CreateMember(t, db, uid)
	if _, err := db.Exec(`UPDATE members SET first_name='Erika', gender='f', member_number='M-17',
		join_date='2026-08-01' WHERE id=?`, mid); err != nil {
		t.Fatal(err)
	}
	return mid
}

// markFile legt eine Datei im Dokumentenspeicher an und markiert sie optional
// als Begrüßungs-Anhang.
func markFile(t *testing.T, s welcomeSetup, name, content string, welcome bool) {
	t.Helper()
	uid := testutil.CreateUser(t, s.db, "standard")
	var folderID int
	if err := s.db.QueryRow(`INSERT INTO file_folders (name, created_by) VALUES ('Unterlagen', ?) RETURNING id`, uid).
		Scan(&folderID); err != nil {
		t.Fatal(err)
	}
	disk := name + ".bin"
	if err := os.WriteFile(filepath.Join(s.filesDir, disk), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`INSERT INTO files (folder_id, original_name, disk_name, size, mime_type, uploaded_by, welcome_attachment)
		VALUES (?,?,?,?,?,?,?)`, folderID, name, disk, len(content), "application/pdf", uid, welcome); err != nil {
		t.Fatal(err)
	}
}

func TestWelcomeEmail_UsesConfiguredClubName(t *testing.T) {
	s := newWelcomeSetup(t)
	res := s.post(newMemberWithAccount(t, s.db))
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("erwartet 200, bekam %d", res.StatusCode)
	}
	msgs := s.outbox.Messages()
	if len(msgs) != 1 {
		t.Fatalf("erwartet 1 Mail, bekam %d", len(msgs))
	}
	got := msgs[0]
	for _, want := range []string{"Liebe Erika", "SV Musterstadt", "01.08.2026", "M-17"} {
		if !strings.Contains(got.Subject+got.Body, want) {
			t.Errorf("Mail ohne %q: %q / %q", want, got.Subject, got.Body)
		}
	}
	if strings.Contains(strings.ToLower(got.Subject+got.Body), "beispielverein") || strings.Contains(got.Body, "{{") {
		t.Errorf("fest eingebauter Vereinsbezug oder offener Platzhalter: %q", got.Body)
	}
}

func TestWelcomeEmail_UsesMaintainedText(t *testing.T) {
	s := newWelcomeSetup(t)
	if err := settings.SetWelcomeMail(context.Background(), s.db,
		"Willkommen, {{Vorname}}!", "Hallo {{Vorname}} {{Nachname}}, schön dass Du da bist.", 0); err != nil {
		t.Fatal(err)
	}
	mid := newMemberWithAccount(t, s.db)
	res := s.post(mid)
	res.Body.Close()
	msgs := s.outbox.Messages()
	if len(msgs) != 1 || msgs[0].Subject != "Willkommen, Erika!" || !strings.HasPrefix(msgs[0].Body, "Hallo Erika ") {
		t.Fatalf("gepflegter Text nicht verwendet: %+v", msgs)
	}
}

func TestWelcomeEmail_AttachesSelectedDocuments(t *testing.T) {
	s := newWelcomeSetup(t)
	markFile(t, s, "Satzung.pdf", "%PDF Satzung", true)
	markFile(t, s, "Protokoll.pdf", "%PDF intern", false)
	res := s.post(newMemberWithAccount(t, s.db))
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("erwartet 200, bekam %d", res.StatusCode)
	}
	att := s.outbox.Messages()[0].Attachments
	if len(att) != 1 || att[0].Filename != "Satzung.pdf" || string(att[0].Data) != "%PDF Satzung" {
		t.Errorf("Anhänge = %+v, erwartet genau Satzung.pdf", att)
	}
}

func TestWelcomeEmail_NoSelectionNoAttachments(t *testing.T) {
	s := newWelcomeSetup(t)
	markFile(t, s, "Protokoll.pdf", "%PDF intern", false)
	res := s.post(newMemberWithAccount(t, s.db))
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("erwartet 200, bekam %d", res.StatusCode)
	}
	if att := s.outbox.Messages()[0].Attachments; len(att) != 0 {
		t.Errorf("erwartet keine Anhänge, bekam %d", len(att))
	}
}

// newChild legt ein Mitglied ohne eigenes Konto an; die Eltern hängen über
// family_links daran. Rückgabe: Mitglied und Konten der Eltern.
func newChild(t *testing.T, db *sql.DB, parents int) (int, []int) {
	t.Helper()
	mid := testutil.CreateMember(t, db, 0)
	if _, err := db.Exec(`UPDATE members SET user_id = NULL, first_name='Max', gender='m', join_date='2026-08-01' WHERE id=?`, mid); err != nil {
		t.Fatal(err)
	}
	var ids []int
	for i := 0; i < parents; i++ {
		uid := testutil.CreateUser(t, db, "standard")
		if _, err := db.Exec(`INSERT INTO family_links (parent_user_id, member_id) VALUES (?,?)`, uid, mid); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, uid)
	}
	return mid, ids
}

func emailOf(t *testing.T, db *sql.DB, uid int) string {
	t.Helper()
	var e string
	if err := db.QueryRow(`SELECT email FROM users WHERE id=?`, uid).Scan(&e); err != nil {
		t.Fatal(err)
	}
	return e
}

func recipientsOf(t *testing.T, s welcomeSetup, mid int) (list []members.WelcomeRecipient, sentAt string) {
	t.Helper()
	res := s.get(mid)
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("Empfänger: erwartet 200, bekam %d", res.StatusCode)
	}
	var body struct {
		Recipients []members.WelcomeRecipient `json:"recipients"`
		SentAt     string                     `json:"sent_at"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	return body.Recipients, body.SentAt
}

func TestWelcomeEmail_GoesToMemberAndParents(t *testing.T) {
	s := newWelcomeSetup(t)
	mid := newMemberWithAccount(t, s.db)
	var memberUID int
	s.db.QueryRow(`SELECT user_id FROM members WHERE id=?`, mid).Scan(&memberUID)
	parent := testutil.CreateUser(t, s.db, "standard")
	s.db.Exec(`INSERT INTO family_links (parent_user_id, member_id) VALUES (?,?)`, parent, mid)

	res := s.post(mid)
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("erwartet 200, bekam %d", res.StatusCode)
	}
	got := map[string]bool{}
	for _, m := range s.outbox.Messages() {
		got[m.To] = true
	}
	if len(got) != 2 || !got[emailOf(t, s.db, memberUID)] || !got[emailOf(t, s.db, parent)] {
		t.Errorf("Empfänger = %v, erwartet Mitglied und Elternteil", got)
	}
}

func TestWelcomeEmail_ChildWithoutAccountGoesToParents(t *testing.T) {
	s := newWelcomeSetup(t)
	mid, parents := newChild(t, s.db, 2)
	res := s.post(mid)
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("erwartet 200, bekam %d", res.StatusCode)
	}
	msgs := s.outbox.Messages()
	if len(msgs) != 2 {
		t.Fatalf("erwartet 2 Mails, bekam %d", len(msgs))
	}
	for _, m := range msgs {
		if m.To != emailOf(t, s.db, parents[0]) && m.To != emailOf(t, s.db, parents[1]) {
			t.Errorf("Mail an Fremden: %q", m.To)
		}
		if !strings.Contains(m.Body, "Lieber Max") {
			t.Errorf("Anrede fehlt: %q", m.Body)
		}
	}
	if _, sentAt := recipientsOf(t, s, mid); sentAt == "" {
		t.Error("welcome_email_sent_at nicht gesetzt")
	}
}

func TestWelcomeEmail_SelectionNarrowsRecipients(t *testing.T) {
	s := newWelcomeSetup(t)
	mid, parents := newChild(t, s.db, 2)
	res := s.postAs(mid, s.vorstand, map[string]any{"recipient_user_ids": []int{parents[1]}})
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("erwartet 200, bekam %d", res.StatusCode)
	}
	msgs := s.outbox.Messages()
	if len(msgs) != 1 || msgs[0].To != emailOf(t, s.db, parents[1]) {
		t.Fatalf("Mails = %+v, erwartet nur an Elternteil 2", msgs)
	}
}

func TestWelcomeEmail_ForeignRecipientRejected(t *testing.T) {
	s := newWelcomeSetup(t)
	mid, _ := newChild(t, s.db, 1)
	fremd := testutil.CreateUser(t, s.db, "standard")
	res := s.postAs(mid, s.vorstand, map[string]any{"recipient_user_ids": []int{fremd}})
	res.Body.Close()
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("erwartet 400, bekam %d", res.StatusCode)
	}
	if n := len(s.outbox.Messages()); n != 0 {
		t.Errorf("trotz Ablehnung %d Mails versandt", n)
	}
}

func TestWelcomeEmail_NoRecipientAtAll(t *testing.T) {
	s := newWelcomeSetup(t)
	mid, _ := newChild(t, s.db, 0)
	res := s.post(mid)
	res.Body.Close()
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("erwartet 400, bekam %d", res.StatusCode)
	}
}

func TestWelcomeEmail_SecondSendConflicts(t *testing.T) {
	s := newWelcomeSetup(t)
	mid, _ := newChild(t, s.db, 1)
	r1 := s.post(mid)
	r1.Body.Close()
	r2 := s.post(mid)
	r2.Body.Close()
	if r1.StatusCode != http.StatusOK || r2.StatusCode != http.StatusConflict {
		t.Fatalf("erwartet 200 dann 409, bekam %d und %d", r1.StatusCode, r2.StatusCode)
	}
	if n := len(s.outbox.Messages()); n != 1 {
		t.Errorf("erwartet 1 Mail, bekam %d", n)
	}
}

func TestWelcomeEmail_UnknownMember404AndNonVorstand403(t *testing.T) {
	s := newWelcomeSetup(t)
	res := s.post(999999)
	res.Body.Close()
	if res.StatusCode != http.StatusNotFound {
		t.Errorf("Senden: erwartet 404, bekam %d", res.StatusCode)
	}
	g := s.get(999999)
	g.Body.Close()
	if g.StatusCode != http.StatusNotFound {
		t.Errorf("Empfänger: erwartet 404, bekam %d", g.StatusCode)
	}
	mid, _ := newChild(t, s.db, 1)
	nobody := testutil.Token(t, testutil.CreateUser(t, s.db, "standard"), "standard", []string{"spieler"})
	r := s.postAs(mid, nobody, nil)
	r.Body.Close()
	if r.StatusCode != http.StatusForbidden {
		t.Errorf("ohne Recht: erwartet 403, bekam %d", r.StatusCode)
	}
}

func TestWelcomeEmail_RecipientsListsMemberFirstThenParents(t *testing.T) {
	s := newWelcomeSetup(t)
	mid := newMemberWithAccount(t, s.db)
	parent := testutil.CreateUser(t, s.db, "standard")
	s.db.Exec(`INSERT INTO family_links (parent_user_id, member_id) VALUES (?,?)`, parent, mid)
	list, _ := recipientsOf(t, s, mid)
	if len(list) != 2 || list[0].Relation != "member" || list[1].Relation != "parent" || list[1].UserID != parent {
		t.Fatalf("Empfänger = %+v", list)
	}
}
