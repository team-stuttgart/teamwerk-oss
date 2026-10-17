package members_test

import (
	"context"
	"database/sql"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/UlrichFrank/teamwerk-oss/internal/auth"
	"github.com/UlrichFrank/teamwerk-oss/internal/mailer"
	"github.com/UlrichFrank/teamwerk-oss/internal/members"
	"github.com/UlrichFrank/teamwerk-oss/internal/rights"
	"github.com/UlrichFrank/teamwerk-oss/internal/settings"
	"github.com/UlrichFrank/teamwerk-oss/internal/testutil"
)

type welcomeSetup struct {
	db       *sql.DB
	filesDir string
	outbox   *mailer.Outbox
	post     func(memberID int) *http.Response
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
		r.With(auth.RequireClubPermission(rights.Mitglieder, rights.Write)).Post("/api/members/{id}/welcome-email", h.Send)
	})
	vorstand := testutil.Token(t, testutil.CreateUser(t, db, "standard"), "standard", []string{"vorstand"})
	return welcomeSetup{db: db, filesDir: cfg.FilesDir, outbox: outbox, post: func(memberID int) *http.Response {
		return testutil.Post(t, srv, "/api/members/"+strconv.Itoa(memberID)+"/welcome-email", vorstand, nil)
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
