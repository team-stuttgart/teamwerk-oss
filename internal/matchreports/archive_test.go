package matchreports_test

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	appconfig "github.com/team-stuttgart/teamwerk-oss/internal/config"
	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
	"github.com/team-stuttgart/teamwerk-oss/internal/matchreports"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// 1×1-PNG: reicht dem Content-Sniffing.
var tinyPNG = []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a, 0, 0, 0, 0x0d, 'I', 'H', 'D', 'R', 0, 0, 0, 1, 0, 0, 0, 1, 8, 6, 0, 0, 0, 0x1f, 0x15, 0xc4, 0x89}

// Beim Veröffentlichen landen die Bilder unter Dokumente:
// Bilder / YYYY-MM-DD / Kürzel / Datei; der Wurzelordner trägt Rechte für die
// Funktionen mit dem Block Spielberichte.
func TestPublish_LegtBilderUnterDokumenteAb(t *testing.T) {
	db := testutil.NewDB(t)
	seasonID, teamID, gameID := setupBasicGame(t, db) // Spiel am 2026-05-15
	testutil.CreateKader(t, db, teamID, seasonID)     // Kürzel „gE"
	authorID := testutil.CreateUser(t, db, auth.RoleStandard)
	slotID := createSlotWithAssignee(t, db, seasonID, teamID, gameID, authorID)
	reportID := testutil.CreateMatchReport(t, db, gameID, authorID, slotID)
	if _, err := db.Exec(`UPDATE match_reports SET state='pending_review', submitted_at=CURRENT_TIMESTAMP WHERE id=?`, reportID); err != nil {
		t.Fatal(err)
	}

	imgDir, filesDir := t.TempDir(), t.TempDir()
	src := filepath.Join(imgDir, "a.png")
	if err := os.WriteFile(src, tinyPNG, 0o600); err != nil {
		t.Fatal(err)
	}
	// Das Original ist größer als das verkleinerte Bild; abgelegt wird das Original.
	orig := filepath.Join(imgDir, "orig.png")
	if err := os.WriteFile(orig, append(append([]byte{}, tinyPNG...), make([]byte, 1000)...), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO match_report_images (report_id, position, storage_path, original_path) VALUES (?, 1, ?, ?)`, reportID, src, orig); err != nil {
		t.Fatal(err)
	}

	cfg := &appconfig.Config{JWTSecret: testutil.TestJWTSecret, MatchReportImageDir: imgDir, FilesDir: filesDir}
	h := matchreports.NewHandlerWithPublisher(db, hub.NewHub(), cfg, &fakePublisher{
		Result: &matchreports.PublishResult{PageUID: 1, URL: "https://example.org/x"},
	})
	srv := testServer(t, h)
	reviewerID := testutil.CreateMedienUser(t, db)
	token := testutil.Token(t, reviewerID, auth.RoleStandard, []string{"medien"})

	res := testutil.Post(t, srv, fmt.Sprintf("/api/match-reports/%d/publish", reportID), token, nil)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d — %s", res.StatusCode, readBody(t, res))
	}

	var name string
	err := db.QueryRow(`
		SELECT f.original_name FROM files f
		  JOIN file_folders team ON team.id = f.folder_id AND team.name = 'gE'
		  JOIN file_folders day  ON day.id = team.parent_id AND day.name = '2026-05-15'
		  JOIN file_folders root ON root.id = day.parent_id AND root.name = 'Bilder' AND root.parent_id IS NULL`).Scan(&name)
	if err != nil {
		t.Fatalf("Datei nicht unter Bilder/2026-05-15/gE: %v", err)
	}
	if name != "gE_2026-05-15_01.png" {
		t.Errorf("Dateiname = %q", name)
	}
	var size int
	db.QueryRow(`SELECT size FROM files WHERE original_name = 'gE_2026-05-15_01.png'`).Scan(&size)
	if want := len(tinyPNG) + 1000; size != want {
		t.Errorf("abgelegte Größe = %d, erwartet das Original mit %d Bytes", size, want)
	}
	var acl int
	db.QueryRow(`SELECT COUNT(*) FROM folder_permissions fp JOIN file_folders f ON f.id = fp.folder_id
		WHERE f.name = 'Bilder' AND fp.principal_type = 'club_function' AND fp.can_read = 1`).Scan(&acl)
	if acl == 0 {
		t.Error("Wurzelordner ohne Rechte für die Spielbericht-Funktionen")
	}
	entries, _ := os.ReadDir(filesDir)
	if len(entries) != 1 {
		t.Errorf("Dokumentenspeicher enthält %d Dateien, erwartet 1", len(entries))
	}
}
