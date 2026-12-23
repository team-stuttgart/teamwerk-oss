package files

import (
	"archive/zip"
	"bytes"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

func zipRequest(t *testing.T, h *Handler, userID int, folderID string) (int, []byte) {
	t.Helper()
	srv := testutil.NewServer(t, func(r chi.Router) {
		r.Get("/api/folders/{id}/download", h.DownloadFolder)
	})
	tok := testutil.Token(t, userID, "standard", nil)
	res := testutil.Get(t, srv, "/api/folders/"+folderID+"/download", tok)
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	return res.StatusCode, body
}

// Ordner samt lesbarem Unterordner als ZIP, unkomprimiert (Store); ein
// Unterordner ohne Leserecht fehlt.
func TestDownloadFolder_ZipUnkomprimiertMitUnterordnern(t *testing.T) {
	db := testutil.NewDB(t)
	dir := t.TempDir()
	h := NewHandler(db, dir, "secret")
	owner := testutil.CreateUser(t, db, "standard")
	reader := testutil.CreateUser(t, db, "standard")

	root := mkFolder(t, db, "Bilder", nil, owner)
	mkPerm(t, db, root, "user", strconv.Itoa(reader), 1, 0)
	sub := mkFolder(t, db, "2026-05-15", &root, owner)
	secret := mkFolder(t, db, "Intern", &root, owner)
	mkPerm(t, db, secret, "user", strconv.Itoa(owner), 1, 0) // schneidet die Vererbung ab

	for i, f := range []struct {
		folder int
		name   string
	}{{root, "a.png"}, {sub, "b.png"}, {secret, "c.png"}} {
		disk := "d" + strconv.Itoa(i)
		if err := os.WriteFile(filepath.Join(dir, disk), bytes.Repeat([]byte("x"), 100), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO files (folder_id, original_name, disk_name, size, mime_type, uploaded_by) VALUES (?, ?, ?, 100, 'image/png', ?)`,
			f.folder, f.name, disk, owner); err != nil {
			t.Fatal(err)
		}
	}

	code, body := zipRequest(t, h, reader, strconv.Itoa(root))
	if code != http.StatusOK {
		t.Fatalf("Status = %d", code)
	}
	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		t.Fatalf("ZIP nicht lesbar: %v", err)
	}
	got := map[string]uint16{}
	for _, f := range zr.File {
		got[f.Name] = f.Method
	}
	for _, want := range []string{"Bilder/a.png", "Bilder/2026-05-15/b.png"} {
		m, ok := got[want]
		if !ok {
			t.Errorf("%s fehlt im ZIP: %v", want, got)
		} else if m != zip.Store {
			t.Errorf("%s ist komprimiert (Methode %d)", want, m)
		}
	}
	if _, ok := got["Bilder/Intern/c.png"]; ok {
		t.Error("Unterordner ohne Leserecht darf nicht im ZIP stehen")
	}
}

func TestDownloadFolder_Fehlerfaelle(t *testing.T) {
	db := testutil.NewDB(t)
	h := NewHandler(db, t.TempDir(), "secret")
	owner := testutil.CreateUser(t, db, "standard")
	other := testutil.CreateUser(t, db, "standard")
	folder := mkFolder(t, db, "Privat", nil, owner)

	if code, _ := zipRequest(t, h, other, strconv.Itoa(folder)); code != http.StatusForbidden {
		t.Errorf("ohne Leserecht: Status = %d, erwartet 403", code)
	}
	if code, _ := zipRequest(t, h, owner, "abc"); code != http.StatusBadRequest {
		t.Errorf("ungültige ID: Status = %d, erwartet 400", code)
	}
}
