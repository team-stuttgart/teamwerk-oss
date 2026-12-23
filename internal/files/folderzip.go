package files

import (
	"archive/zip"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
)

// maxZipEntries deckelt die Zahl der Dateien eines Ordner-Downloads.
const maxZipEntries = 5000

// DownloadFolder liefert einen Ordner samt Unterordnern als ZIP ohne Kompression.
// Aufgenommen wird nur, was der Aufrufer lesen darf: jeder Unterordner wird
// einzeln geprüft (nächster Vorfahr mit Rechten gilt).
//
// GET /api/folders/{id}/download
func (h *Handler) DownloadFolder(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	cr, _, err := folderAccess(h.db, claims, id)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if !cr {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	var name string
	if err := h.db.QueryRowContext(r.Context(), `SELECT name FROM file_folders WHERE id = ?`, id).Scan(&name); err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+sanitizeFilename(zipSegment(name))+`.zip"`)
	w.Header().Set("X-Content-Type-Options", "nosniff")

	zw := zip.NewWriter(w)
	defer zw.Close()
	count := 0
	h.zipFolder(r, zw, claims, id, zipSegment(name), &count)
}

// zipFolder schreibt die Dateien des Ordners und rekursiv seiner lesbaren
// Unterordner. Fehler einzelner Dateien (fehlt auf der Platte) überspringen
// die Datei, damit ein Defekt nicht den ganzen Download abbricht.
func (h *Handler) zipFolder(r *http.Request, zw *zip.Writer, claims *auth.Claims, folderID int, prefix string, count *int) {
	rows, err := h.db.QueryContext(r.Context(),
		`SELECT original_name, disk_name FROM files WHERE folder_id = ? ORDER BY original_name`, folderID)
	if err != nil {
		return
	}
	type entry struct{ name, disk string }
	var entries []entry
	for rows.Next() {
		var e entry
		if rows.Scan(&e.name, &e.disk) == nil {
			entries = append(entries, e)
		}
	}
	rows.Close()

	used := map[string]bool{}
	for _, e := range entries {
		if *count >= maxZipEntries {
			return
		}
		f, err := os.Open(filepath.Join(h.filesDir, e.disk))
		if err != nil {
			continue
		}
		// Gleiche Namen im selben Ordner bekommen ein Suffix statt zu kollidieren.
		fname := zipSegment(e.name)
		for n := 2; used[fname]; n++ {
			ext := filepath.Ext(fname)
			fname = strings.TrimSuffix(zipSegment(e.name), ext) + " (" + strconv.Itoa(n) + ")" + ext
		}
		used[fname] = true
		// Store: unkomprimiert (Bilder/PDFs sind es ohnehin schon).
		fw, err := zw.CreateHeader(&zip.FileHeader{Name: prefix + "/" + fname, Method: zip.Store})
		if err == nil {
			_, _ = io.Copy(fw, f)
			*count++
		}
		f.Close()
	}

	sub, err := h.db.QueryContext(r.Context(),
		`SELECT id, name FROM file_folders WHERE parent_id = ? ORDER BY name`, folderID)
	if err != nil {
		return
	}
	type child struct {
		id   int
		name string
	}
	var kids []child
	for sub.Next() {
		var c child
		if sub.Scan(&c.id, &c.name) == nil {
			kids = append(kids, c)
		}
	}
	sub.Close()
	for _, c := range kids {
		if cr, _, err := folderAccess(h.db, claims, c.id); err != nil || !cr {
			continue
		}
		h.zipFolder(r, zw, claims, c.id, prefix+"/"+zipSegment(c.name), count)
	}
}

// zipSegment macht aus einem Datei- oder Ordnernamen ein sicheres ZIP-Pfadsegment:
// keine Trenner, kein "..", nie leer.
func zipSegment(s string) string {
	s = strings.NewReplacer("/", "-", `\`, "-", "\x00", "").Replace(strings.TrimSpace(s))
	if s == "" || s == "." || s == ".." {
		return "_"
	}
	return s
}
