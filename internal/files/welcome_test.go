package files

import (
	"context"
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
	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// mkFile legt eine Datei im Ordner an (DB-Zeile + Inhalt auf Platte).
func mkFile(t *testing.T, db *sql.DB, dir string, folderID, uploadedBy int, name, content string) int {
	t.Helper()
	disk := name + ".bin"
	if err := os.WriteFile(filepath.Join(dir, disk), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := db.Exec(
		`INSERT INTO files (folder_id, original_name, disk_name, size, mime_type, uploaded_by) VALUES (?,?,?,?,?,?)`,
		folderID, name, disk, len(content), "application/pdf", uploadedBy)
	if err != nil {
		t.Fatalf("mkFile: %v", err)
	}
	id, _ := res.LastInsertId()
	return int(id)
}

func welcomeServer(t *testing.T, h *Handler) *httptest.Server {
	t.Helper()
	return testutil.NewServer(t, func(r chi.Router) {
		r.With(auth.RequireClubPermission(rights.Mitglieder, rights.Write)).Put("/api/files/{id}/welcome-attachment", h.SetWelcomeAttachment)
	})
}

func TestSetWelcomeAttachment_VorstandMarkiertUndBroadcastet(t *testing.T) {
	db := testutil.NewDB(t)
	dir := t.TempDir()
	evHub := hub.NewHub()
	h := NewHandler(db, dir, "test-secret").WithHub(evHub)
	sub := evHub.Subscribe()
	defer evHub.Unsubscribe(sub)

	vorstandID := testutil.CreateUser(t, db, "standard")
	folder := mkFolder(t, db, "Vereinsunterlagen", nil, vorstandID)
	mkPerm(t, db, folder, "club_function", "vorstand", 1, 1)
	fileID := mkFile(t, db, dir, folder, vorstandID, "Satzung.pdf", "%PDF-1.4 Satzung")

	srv := welcomeServer(t, h)
	res := testutil.Put(t, srv, "/api/files/"+itoa(fileID)+"/welcome-attachment",
		testutil.Token(t, vorstandID, "standard", []string{"vorstand"}), map[string]bool{"enabled": true})
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("erwartet 200, bekam %d", res.StatusCode)
	}
	var flag int
	db.QueryRow(`SELECT welcome_attachment FROM files WHERE id = ?`, fileID).Scan(&flag)
	if flag != 1 {
		t.Error("Markierung nicht gespeichert")
	}
	select {
	case ev := <-sub:
		if ev != "files" {
			t.Errorf("Broadcast %q, erwartet files", ev)
		}
	case <-time.After(200 * time.Millisecond):
		t.Error("kein Broadcast files")
	}
}

func TestSetWelcomeAttachment_NichtVorstand403(t *testing.T) {
	db := testutil.NewDB(t)
	dir := t.TempDir()
	h := NewHandler(db, dir, "test-secret")
	userID := testutil.CreateUser(t, db, "standard")
	folder := mkFolder(t, db, "Öffentlich", nil, userID)
	mkPerm(t, db, folder, "everyone", "", 1, 0)
	fileID := mkFile(t, db, dir, folder, userID, "Info.pdf", "x")

	srv := welcomeServer(t, h)
	res := testutil.Put(t, srv, "/api/files/"+itoa(fileID)+"/welcome-attachment",
		testutil.Token(t, userID, "standard", []string{"trainer"}), map[string]bool{"enabled": true})
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("erwartet 403, bekam %d", res.StatusCode)
	}
}

// Ein Vorstand ohne Leserecht auf den Ordner darf eine Datei daraus nicht als
// Anhang markieren — sonst verschickte die Begrüßungsmail, was er nicht sieht.
func TestSetWelcomeAttachment_FremderOrdner404(t *testing.T) {
	db := testutil.NewDB(t)
	dir := t.TempDir()
	h := NewHandler(db, dir, "test-secret")
	ownerID := testutil.CreateUser(t, db, "standard")
	vorstandID := testutil.CreateUser(t, db, "standard")
	folder := mkFolder(t, db, "Privat", nil, ownerID)
	mkPerm(t, db, folder, "user", itoa(ownerID), 1, 1)
	fileID := mkFile(t, db, dir, folder, ownerID, "Privat.pdf", "x")

	srv := welcomeServer(t, h)
	res := testutil.Put(t, srv, "/api/files/"+itoa(fileID)+"/welcome-attachment",
		testutil.Token(t, vorstandID, "standard", []string{"vorstand"}), map[string]bool{"enabled": true})
	res.Body.Close()
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("erwartet 404, bekam %d", res.StatusCode)
	}
	var flag int
	db.QueryRow(`SELECT welcome_attachment FROM files WHERE id = ?`, fileID).Scan(&flag)
	if flag != 0 {
		t.Error("Markierung trotz fehlendem Leserecht gesetzt")
	}
}

func TestWelcomeAttachments_NurMarkierteAlphabetisch(t *testing.T) {
	db := testutil.NewDB(t)
	dir := t.TempDir()
	uid := testutil.CreateUser(t, db, "standard")
	folder := mkFolder(t, db, "Unterlagen", nil, uid)
	b := mkFile(t, db, dir, folder, uid, "Satzung.pdf", "S")
	a := mkFile(t, db, dir, folder, uid, "Beitragsordnung.pdf", "B")
	mkFile(t, db, dir, folder, uid, "Protokoll.pdf", "P")
	db.Exec(`UPDATE files SET welcome_attachment = 1 WHERE id IN (?, ?)`, a, b)

	got, err := WelcomeAttachments(context.Background(), db, dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, att := range got {
		names = append(names, att.Filename+"="+string(att.Data))
	}
	if strings.Join(names, ",") != "Beitragsordnung.pdf=B,Satzung.pdf=S" {
		t.Errorf("Anhänge = %v", names)
	}

	db.Exec(`UPDATE files SET welcome_attachment = 0`)
	got, err = WelcomeAttachments(context.Background(), db, dir)
	if err != nil || len(got) != 0 {
		t.Errorf("ohne Markierung: %v, %v", got, err)
	}
}

func TestWelcomeAttachments_ZuGross(t *testing.T) {
	db := testutil.NewDB(t)
	dir := t.TempDir()
	uid := testutil.CreateUser(t, db, "standard")
	folder := mkFolder(t, db, "Unterlagen", nil, uid)
	id := mkFile(t, db, dir, folder, uid, "Gross.pdf", "x")
	db.Exec(`UPDATE files SET welcome_attachment = 1, size = ? WHERE id = ?`, MaxWelcomeAttachmentBytes+1, id)
	if _, err := WelcomeAttachments(context.Background(), db, dir); err != ErrWelcomeAttachmentsTooLarge {
		t.Errorf("err = %v, erwartet ErrWelcomeAttachmentsTooLarge", err)
	}
}
