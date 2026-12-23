package matchreports

import (
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
)

// maxImageBytes ist das Upload-Limit pro Bild — 8 MB matcht typische
// Handy-JPGs nach Client-Downscale.
const maxImageBytes int64 = 8 << 20

// maxOriginalBytes ist das Limit für die unveränderte Originaldatei, die für
// die Ablage unter Dokumente mitgeschickt wird.
const maxOriginalBytes int64 = 25 << 20

// imagesDir liefert das Verzeichnis, in dem Bilder eines Berichts liegen.
func (h *Handler) imagesDir(reportID int) string {
	return filepath.Join(h.cfg.MatchReportImageDir, fmt.Sprintf("%d", reportID))
}

// UploadImage nimmt ein Bild (multipart) am Draft entgegen.
//
//	POST /api/match-reports/{id}/images
//	multipart: file (JPG/PNG), caption (Text, optional)
func (h *Handler) UploadImage(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	if claims == nil {
		writeErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	reportID, ok := parsePathID(r, "id")
	if !ok {
		writeErr(w, http.StatusBadRequest, "bad_id")
		return
	}

	var authorID int
	var state string
	err := h.db.QueryRow(
		`SELECT author_user_id, state FROM match_reports WHERE id=?`, reportID,
	).Scan(&authorID, &state)
	if errors.Is(err, sql.ErrNoRows) {
		writeErr(w, http.StatusNotFound, "not_found")
		return
	}
	if err != nil {
		logErr("matchreports.UploadImage select", err, "id", reportID)
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}

	if code, status := guardMutation(claims, authorID, state); code != "" {
		writeErr(w, status, code)
		return
	}

	limit := maxImageBytes + maxOriginalBytes + 1<<20
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	if err := r.ParseMultipartForm(limit); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_multipart")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeErr(w, http.StatusBadRequest, "missing_file")
		return
	}
	defer file.Close()

	if header.Size > maxImageBytes {
		writeErr(w, http.StatusBadRequest, "image_too_large")
		return
	}

	// Typ aus dem Inhalt, nicht aus Content-Type/Endung des Clients: die Datei
	// geht über den Publisher auf die öffentliche Vereinsseite.
	head := make([]byte, 512)
	n, _ := io.ReadFull(file, head)
	ext, ok := sniffedImageExt(head[:n])
	if !ok {
		writeErr(w, http.StatusBadRequest, "unsupported_mime")
		return
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}

	// Positions-Limit prüfen (max 10).
	var count int
	if err := h.db.QueryRow(
		`SELECT COUNT(*) FROM match_report_images WHERE report_id=?`, reportID,
	).Scan(&count); err != nil {
		logErr("matchreports.UploadImage count", err, "id", reportID)
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}
	if count >= MaxImages {
		writeErr(w, http.StatusBadRequest, "too_many_images")
		return
	}

	// Datei ins Bericht-Verzeichnis schreiben.
	dir := h.imagesDir(reportID)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		logErr("matchreports.UploadImage mkdir", err, "dir", dir)
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}

	// Position hinter dem bisherigen Maximum, Dateiname zufällig: count+1 als
	// Name überschrieb nach dem Löschen eines früheren Bildes eine bestehende
	// Datei, auf die dann zwei Zeilen zeigten.
	var maxPos int
	h.db.QueryRow(`SELECT COALESCE(MAX(position), 0) FROM match_report_images WHERE report_id=?`, reportID).Scan(&maxPos)
	position := maxPos + 1
	filename := fmt.Sprintf("%s.%s", uuid.New().String(), ext)
	storagePath := filepath.Join(dir, filename)

	dst, err := os.Create(storagePath)
	if err != nil {
		logErr("matchreports.UploadImage create", err, "path", storagePath)
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}
	if _, err := io.Copy(dst, file); err != nil {
		dst.Close()
		os.Remove(storagePath)
		logErr("matchreports.UploadImage copy", err, "path", storagePath)
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}
	dst.Close()

	// Optionales Original (unverkleinert) für die Ablage unter Dokumente.
	// Unlesbare oder zu große Originale werden still verworfen: das
	// verkleinerte Bild trägt den Bericht.
	originalPath := h.storeOriginal(r, dir, filename)

	caption := r.FormValue("caption")
	res, err := h.db.Exec(
		`INSERT INTO match_report_images (report_id, position, caption, storage_path, original_path)
		 VALUES (?, ?, ?, ?, ?)`,
		reportID, position, caption, storagePath, nullStr(originalPath),
	)
	if err != nil {
		os.Remove(storagePath)
		if originalPath != "" {
			os.Remove(originalPath)
		}
		logErr("matchreports.UploadImage insert", err, "id", reportID)
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}
	id, _ := res.LastInsertId()

	h.broadcast()
	writeJSON(w, http.StatusCreated, Image{
		ID:       int(id),
		Position: position,
		Caption:  caption,
		URL:      fmt.Sprintf("/match-reports/%d/images/%d/blob", reportID, id),
	})
}

// DeleteImage entfernt ein Bild vom Draft (nicht nach Publish).
//
//	DELETE /api/match-reports/{id}/images/{imgId}
func (h *Handler) DeleteImage(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	if claims == nil {
		writeErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	reportID, ok := parsePathID(r, "id")
	if !ok {
		writeErr(w, http.StatusBadRequest, "bad_id")
		return
	}
	imageID, ok := parsePathID(r, "imgId")
	if !ok {
		writeErr(w, http.StatusBadRequest, "bad_image_id")
		return
	}

	var authorID int
	var state, storagePath string
	var originalPath sql.NullString
	err := h.db.QueryRow(
		`SELECT r.author_user_id, r.state, i.storage_path, i.original_path
		 FROM match_reports r
		 JOIN match_report_images i ON i.report_id = r.id
		 WHERE r.id=? AND i.id=?`,
		reportID, imageID,
	).Scan(&authorID, &state, &storagePath, &originalPath)
	if errors.Is(err, sql.ErrNoRows) {
		writeErr(w, http.StatusNotFound, "not_found")
		return
	}
	if err != nil {
		logErr("matchreports.DeleteImage select", err, "id", imageID)
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}

	if code, status := guardMutation(claims, authorID, state); code != "" {
		writeErr(w, status, code)
		return
	}

	if _, err := h.db.Exec(`DELETE FROM match_report_images WHERE id=?`, imageID); err != nil {
		logErr("matchreports.DeleteImage db", err, "id", imageID)
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}
	// Datei-Löschen absichtlich nach DB-Löschen — falls die Datei schon weg
	// ist (Halbfehler), bleibt keine Zombie-Zeile hängen.
	if err := os.Remove(storagePath); err != nil && !errors.Is(err, os.ErrNotExist) {
		// Nur loggen, DB ist konsistent.
		logErr("matchreports.DeleteImage remove file", err, "path", storagePath)
	}
	if originalPath.Valid {
		_ = os.Remove(originalPath.String)
	}

	h.broadcast()
	w.WriteHeader(http.StatusNoContent)
}

// ServeImage streamt eine Bild-Datei (nur für den Autor oder Admin, im
// Draft/publish_failed-State — nach `published` sind die Bilder ohnehin weg).
//
//	GET /api/match-reports/{id}/images/{imgId}/blob
func (h *Handler) ServeImage(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	if claims == nil {
		writeErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	reportID, ok := parsePathID(r, "id")
	if !ok {
		writeErr(w, http.StatusBadRequest, "bad_id")
		return
	}
	imageID, ok := parsePathID(r, "imgId")
	if !ok {
		writeErr(w, http.StatusBadRequest, "bad_image_id")
		return
	}

	var authorID int
	var storagePath string
	err := h.db.QueryRow(
		`SELECT r.author_user_id, i.storage_path
		 FROM match_reports r
		 JOIN match_report_images i ON i.report_id = r.id
		 WHERE r.id=? AND i.id=?`,
		reportID, imageID,
	).Scan(&authorID, &storagePath)
	if errors.Is(err, sql.ErrNoRows) {
		writeErr(w, http.StatusNotFound, "not_found")
		return
	}
	if err != nil {
		logErr("matchreports.ServeImage select", err, "id", imageID)
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}

	// Autor darf sein eigenes Bild sehen. Freigeber (medien/vorstand/admin)
	// dürfen jedes Bild sehen — sie müssen den Bericht ja prüfen.
	if authorID != claims.UserID && !isReviewer(claims) {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}

	http.ServeFile(w, r, storagePath)
}

// removeAllImageFiles löscht das gesamte Bilder-Verzeichnis eines Berichts.
// Wird vom Delete-Handler (Draft) und Publish-Cleanup aufgerufen.
func (h *Handler) removeAllImageFiles(reportID int) {
	dir := h.imagesDir(reportID)
	if err := os.RemoveAll(dir); err != nil && !errors.Is(err, os.ErrNotExist) {
		logErr("matchreports.removeAllImageFiles", err, "dir", dir)
	}
}

// listImages liefert alle Bilder eines Berichts, sortiert nach position.
func (h *Handler) listImages(reportID int) ([]Image, error) {
	rows, err := h.db.Query(
		`SELECT id, position, caption FROM match_report_images
		 WHERE report_id=? ORDER BY position ASC`, reportID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Image
	for rows.Next() {
		var img Image
		if err := rows.Scan(&img.ID, &img.Position, &img.Caption); err != nil {
			return nil, err
		}
		img.URL = fmt.Sprintf("/match-reports/%d/images/%d/blob", reportID, img.ID)
		out = append(out, img)
	}
	return out, rows.Err()
}

// sniffedImageExt erkennt JPEG/PNG am Inhalt (nicht an Content-Type oder
// Endung des Clients).
func sniffedImageExt(head []byte) (string, bool) {
	switch http.DetectContentType(head) {
	case "image/jpeg":
		return "jpg", true
	case "image/png":
		return "png", true
	}
	return "", false
}

func nullStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// storeOriginal legt das optionale Formularfeld "original" neben dem
// verkleinerten Bild ab und liefert den Pfad, sonst "". Typ aus dem Inhalt
// (JPEG/PNG), Name zufällig.
func (h *Handler) storeOriginal(r *http.Request, dir, baseName string) string {
	f, hdr, err := r.FormFile("original")
	if err != nil {
		return ""
	}
	defer f.Close()
	if hdr.Size > maxOriginalBytes {
		return ""
	}
	head := make([]byte, 512)
	n, _ := io.ReadFull(f, head)
	ext, ok := sniffedImageExt(head[:n])
	if !ok {
		return ""
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return ""
	}
	path := filepath.Join(dir, "orig-"+strings.TrimSuffix(baseName, filepath.Ext(baseName))+"."+ext)
	dst, err := os.Create(path)
	if err != nil {
		logErr("matchreports.storeOriginal create", err, "path", path)
		return ""
	}
	if _, err := io.Copy(dst, f); err != nil {
		dst.Close()
		os.Remove(path)
		return ""
	}
	dst.Close()
	return path
}
