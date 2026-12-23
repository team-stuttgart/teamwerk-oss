package matchreports

import (
	"database/sql"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/team-stuttgart/teamwerk-oss/internal/db"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
)

// archiveRootFolder ist der Ordner auf oberster Ebene unter Dokumente.
const archiveRootFolder = "Bilder"

// archiveImages legt die Bilder eines veröffentlichten Berichts unter
// Dokumente ab: Bilder / YYYY-MM-DD (Spieltag) / Mannschaftskürzel / Datei.
//
// Best-Effort: der Bericht steht zu diesem Zeitpunkt schon online, ein Fehler
// hier wird nur geloggt. Die Ordner gehören dem Freigebenden (Eigentümer-
// Vorrang); der Wurzelordner bekommt beim Anlegen Rechte für alle Funktionen
// mit dem Block Spielberichte (write), sonst sehen ihn nur admin und Eigentümer.
// Muss vor dem Löschen der Bilddateien laufen (finalizePublished).
func (h *Handler) archiveImages(reportID, reviewerUserID int) {
	if h.cfg == nil || h.cfg.FilesDir == "" {
		return
	}
	if err := h.copyImagesToDocuments(reportID, reviewerUserID); err != nil {
		slog.Error("matchreports: Bilder nicht unter Dokumente abgelegt", "id", reportID, "err", err)
	}
}

func (h *Handler) copyImagesToDocuments(reportID, reviewerUserID int) error {
	rows, err := h.db.Query(
		`SELECT COALESCE(original_path, storage_path) FROM match_report_images WHERE report_id=? ORDER BY position ASC`, reportID)
	if err != nil {
		return err
	}
	var paths []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			rows.Close()
			return err
		}
		paths = append(paths, p)
	}
	rows.Close()
	if len(paths) == 0 {
		return nil
	}

	var date string
	var short sql.NullString
	err = h.db.QueryRow(`SELECT g.date, `+db.TeamDisplayShort("t")+`
		FROM match_reports r
		JOIN games g ON g.id = r.game_id
		LEFT JOIN game_teams gt ON gt.game_id = g.id
		LEFT JOIN teams t ON t.id = gt.team_id
		WHERE r.id = ? ORDER BY t.id LIMIT 1`, reportID).Scan(&date, &short)
	if err != nil {
		return fmt.Errorf("spieldaten: %w", err)
	}
	if len(date) >= 10 {
		date = date[:10] // DATE kommt als ISO-Timestamp
	}
	team := strings.TrimSpace(short.String)
	if team == "" {
		team = "ohne Mannschaft"
	}

	root, err := h.ensureFolder(archiveRootFolder, nil, reviewerUserID, true)
	if err != nil {
		return err
	}
	day, err := h.ensureFolder(date, &root, reviewerUserID, false)
	if err != nil {
		return err
	}
	teamFolder, err := h.ensureFolder(team, &day, reviewerUserID, false)
	if err != nil {
		return err
	}

	for i, src := range paths {
		if err := h.copyOne(src, teamFolder, reviewerUserID, fmt.Sprintf("%s_%s_%02d%s", team, date, i+1, filepath.Ext(src))); err != nil {
			return fmt.Errorf("bild %d: %w", i+1, err)
		}
	}
	return nil
}

// ensureFolder liefert den Ordner mit diesem Namen unter parent, legt ihn bei
// Bedarf an. withACL: Rechte für die Spielbericht-Funktionen setzen (nur beim
// Anlegen des Wurzelordners).
func (h *Handler) ensureFolder(name string, parent *int, userID int, withACL bool) (int, error) {
	var id int
	var err error
	if parent == nil {
		err = h.db.QueryRow(`SELECT id FROM file_folders WHERE name=? AND parent_id IS NULL`, name).Scan(&id)
	} else {
		err = h.db.QueryRow(`SELECT id FROM file_folders WHERE name=? AND parent_id=?`, name, *parent).Scan(&id)
	}
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, err
	}
	var parentVal any
	if parent != nil {
		parentVal = *parent
	}
	res, err := h.db.Exec(`INSERT INTO file_folders (name, parent_id, created_by) VALUES (?, ?, ?)`, name, parentVal, userID)
	if err != nil {
		return 0, err
	}
	n, _ := res.LastInsertId()
	id = int(n)
	if withACL {
		if _, err := h.db.Exec(`
			INSERT INTO folder_permissions (folder_id, principal_type, principal_ref, can_read, can_write)
			SELECT ?, 'club_function', cf.key, 1, 1
			  FROM club_functions cf
			  JOIN club_function_permissions p ON p.function_id = cf.id
			 WHERE cf.archived_at IS NULL AND p.block = ? AND p.level = ?`,
			id, string(rights.Spielberichte), rights.Write.String()); err != nil {
			return id, fmt.Errorf("ordnerrechte: %w", err)
		}
	}
	return id, nil
}

// copyOne kopiert eine Bilddatei in den Dokumentenspeicher und legt die
// files-Zeile an (ohne Kontingentprüfung: Systemablage, kein Nutzer-Upload).
func (h *Handler) copyOne(srcPath string, folderID, userID int, displayName string) error {
	in, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer in.Close()
	head := make([]byte, 512)
	n, _ := io.ReadFull(in, head)
	ext, ok := sniffedImageExt(head[:n])
	if !ok {
		return fmt.Errorf("kein Bild: %s", srcPath)
	}
	if _, err := in.Seek(0, io.SeekStart); err != nil {
		return err
	}
	mime := "image/jpeg"
	if ext == "png" {
		mime = "image/png"
	}
	displayName = strings.TrimSuffix(displayName, filepath.Ext(displayName)) + "." + ext
	diskName := uuid.New().String() + "." + ext
	dst := filepath.Join(h.cfg.FilesDir, diskName)
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	size, err := io.Copy(out, in)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(dst)
		return err
	}
	if _, err := h.db.Exec(
		`INSERT INTO files (folder_id, original_name, disk_name, size, mime_type, uploaded_by) VALUES (?, ?, ?, ?, ?, ?)`,
		folderID, displayName, diskName, size, mime, userID); err != nil {
		os.Remove(dst)
		return err
	}
	return nil
}
