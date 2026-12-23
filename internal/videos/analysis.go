package videos

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/httpx"
)

// Analysen aus SpielWERK am Video (Change spielwerk-analyse). Eine Analyse je
// Video als geprüftes ZIP unter cfg.VideoAnalysisDir/<video_id>.zip, Metadaten
// in video_analyses. Sichtbar exakt wie das Video (CanViewVideo), hochladen
// darf, wer für dieses Video hochladen darf, löschen der Videoverwalter des
// Teams oder wer hochgeladen hat.

// analysisMeta ist die Antwort von GET /api/videos/{id}/analysis.
type analysisMeta struct {
	VideoID          int     `json:"video_id"`
	SizeBytes        int64   `json:"size_bytes"`
	UnpackedBytes    int64   `json:"unpacked_bytes"`
	FormatVersion    int     `json:"format_version"`
	SpielwerkVersion string  `json:"spielwerk_version"`
	SHA256           string  `json:"sha256"`
	UploadedBy       *int    `json:"uploaded_by"`
	UploadedByName   *string `json:"uploaded_by_name"`
	UploadedAt       string  `json:"uploaded_at"`
	CanDelete        bool    `json:"can_delete"`
	// Parts: bei einem Spiel aus mehreren Videos alle Videos in Reihenfolge
	// (das erste ist VideoID); fehlt bei einem Video.
	Parts []int `json:"parts,omitempty"`
}

// analysisVideo sind die Felder eines Videos, die die Analyse-Routen brauchen.
type analysisVideo struct {
	Video
	GameID sql.NullInt64
	Status string
}

func analysisPath(dir string, videoID int) string {
	return filepath.Join(dir, strconv.Itoa(videoID)+".zip")
}

// loadAnalysisVideo lädt das Video und prüft die Sichtbarkeit. Ein fremdes
// oder fehlendes Video beantwortet es selbst mit 404 und liefert nil.
func (h *Handler) loadAnalysisVideo(w http.ResponseWriter, r *http.Request) (*auth.Claims, *analysisVideo) {
	claims, v := h.loadAnalysisVideoRaw(w, r)
	if v == nil {
		return nil, nil
	}
	visible, err := h.CanViewVideo(claims, &v.Video)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return nil, nil
	}
	if !visible {
		// Existenz nicht preisgeben.
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
		return nil, nil
	}
	return claims, v
}

// loadAnalysisVideoRaw lädt das Video ohne Sichtbarkeitsprüfung (fehlend → 404).
func (h *Handler) loadAnalysisVideoRaw(w http.ResponseWriter, r *http.Request) (*auth.Claims, *analysisVideo) {
	id, ok := httpx.PathID(r, "id")
	if !ok {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, nil)
		return nil, nil
	}
	claims := auth.ClaimsFromCtx(r.Context())
	if claims == nil {
		httpx.WriteError(w, r, http.StatusUnauthorized, "unauthorized", nil)
		return nil, nil
	}
	v := &analysisVideo{Video: Video{ID: id}}
	var dur sql.NullInt64
	err := h.db.QueryRow(`SELECT team_id, game_id, status, duration_sec FROM videos WHERE id = ?`, id).
		Scan(&v.TeamID, &v.GameID, &v.Status, &dur)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
		return nil, nil
	}
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return nil, nil
	}
	v.DurationSec = dur.Int64
	return claims, v
}

// canUploadAnalysis: wer für dieses Video hochladen darf (Rolle oder Dienst).
func (h *Handler) canUploadAnalysis(claims *auth.Claims, v *analysisVideo) (bool, error) {
	ok, err := h.CanUploadToTeam(claims, v.TeamID)
	if err != nil || ok {
		return ok, err
	}
	if v.GameID.Valid {
		return h.CanUploadForGameViaDuty(claims, int(v.GameID.Int64))
	}
	return false, nil
}

// canDeleteAnalysis: Videoverwalter des Teams oder wer hochgeladen hat.
func (h *Handler) canDeleteAnalysis(claims *auth.Claims, teamID int, uploadedBy sql.NullInt64) (bool, error) {
	if uploadedBy.Valid && int(uploadedBy.Int64) == claims.UserID {
		return true, nil
	}
	return h.CanManageTeamVideos(claims, teamID)
}

// analysisOwner liefert das Video, an dem die Analyse eines Videos liegt: bei
// einem Teil eines Spiels aus mehreren Videos das erste, sonst das Video selbst.
func (h *Handler) analysisOwner(videoID int) (int, error) {
	var owner int
	err := h.db.QueryRow(`SELECT analysis_video_id FROM video_analysis_parts WHERE video_id = ?`, videoID).Scan(&owner)
	if errors.Is(err, sql.ErrNoRows) {
		return videoID, nil
	}
	return owner, err
}

// partError ist ein abgelehnter Teil eines Spiels aus mehreren Videos.
type partError struct {
	status int
	code   string
}

// checkAnalysisParts prüft die Teile aus dem Manifest gegen ihre Videos: das
// erste ist dieses Video, jedes weitere gehört zum selben Team, ist fertig,
// hat die Länge seines Teils, darf vom Hochladenden beschickt werden und
// gehört zu keiner anderen Analyse.
func (h *Handler) checkAnalysisParts(claims *auth.Claims, v *analysisVideo, m analysisManifest) (*partError, error) {
	if m.Parts[0].VideoID != v.ID {
		return &partError{http.StatusBadRequest, "parts_mismatch"}, nil
	}
	for _, p := range m.Parts[1:] {
		pv := &analysisVideo{Video: Video{ID: p.VideoID}}
		var dur sql.NullInt64
		err := h.db.QueryRow(`SELECT team_id, game_id, status, duration_sec FROM videos WHERE id = ?`, p.VideoID).
			Scan(&pv.TeamID, &pv.GameID, &pv.Status, &dur)
		if errors.Is(err, sql.ErrNoRows) {
			return &partError{http.StatusBadRequest, "parts_mismatch"}, nil
		}
		if err != nil {
			return nil, err
		}
		if pv.TeamID != v.TeamID {
			return &partError{http.StatusBadRequest, "parts_mismatch"}, nil
		}
		ok, err := h.canUploadAnalysis(claims, pv)
		if err != nil {
			return nil, err
		}
		if !ok {
			return &partError{http.StatusForbidden, httpx.CodeForbidden}, nil
		}
		if pv.Status != "ready" {
			return &partError{http.StatusConflict, "video_not_ready"}, nil
		}
		if !partLengthOK(p.VideoFrames, m.FPS, dur.Int64) {
			return &partError{http.StatusBadRequest, "video_mismatch"}, nil
		}
		var taken int
		err = h.db.QueryRow(`
			SELECT 1 FROM video_analyses WHERE video_id = ?
			UNION ALL
			SELECT 1 FROM video_analysis_parts WHERE video_id = ? AND analysis_video_id <> ?`,
			p.VideoID, p.VideoID, v.ID).Scan(&taken)
		if err == nil {
			return &partError{http.StatusConflict, "part_has_analysis"}, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
	}
	return nil, nil
}

// readAnalysisMeta liest die Metadaten; nil, wenn keine Analyse existiert.
func (h *Handler) readAnalysisMeta(videoID int) (*analysisMeta, sql.NullInt64, error) {
	m := &analysisMeta{VideoID: videoID}
	var by sql.NullInt64
	var byName sql.NullString
	err := h.db.QueryRow(`
		SELECT a.size_bytes, a.unpacked_bytes, a.format_version, a.spielwerk_version, a.sha256,
		       a.uploaded_by, CASE WHEN u.id IS NULL THEN NULL ELSE TRIM(u.first_name || ' ' || u.last_name) END,
		       a.uploaded_at
		FROM video_analyses a
		LEFT JOIN users u ON u.id = a.uploaded_by
		WHERE a.video_id = ?`, videoID).
		Scan(&m.SizeBytes, &m.UnpackedBytes, &m.FormatVersion, &m.SpielwerkVersion, &m.SHA256,
			&by, &byName, &m.UploadedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, by, nil
	}
	if err != nil {
		return nil, by, err
	}
	if by.Valid {
		id := int(by.Int64)
		m.UploadedBy = &id
	}
	if byName.Valid && byName.String != "" {
		m.UploadedByName = &byName.String
	}
	rows, err := h.db.Query(`SELECT video_id FROM video_analysis_parts WHERE analysis_video_id = ? ORDER BY position`, videoID)
	if err != nil {
		return nil, by, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, by, err
		}
		if m.Parts == nil {
			m.Parts = []int{videoID}
		}
		m.Parts = append(m.Parts, id)
	}
	return m, by, rows.Err()
}

// AnalysisMeta liefert die Metadaten der Analyse eines Videos.
// GET /api/videos/{id}/analysis (Authenticated-Tier, sichtbar wie das Video).
func (h *Handler) AnalysisMeta(w http.ResponseWriter, r *http.Request) {
	claims, v := h.loadAnalysisVideo(w, r)
	if v == nil {
		return
	}
	owner, err := h.analysisOwner(v.ID)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	m, by, err := h.readAnalysisMeta(owner)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if m == nil {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
		return
	}
	if m.CanDelete, err = h.canDeleteAnalysis(claims, v.TeamID, by); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, m)
}

// AnalysisFile liefert das Archiv.
// GET /api/videos/{id}/analysis/file (Authenticated-Tier, sichtbar wie das Video).
func (h *Handler) AnalysisFile(w http.ResponseWriter, r *http.Request) {
	_, v := h.loadAnalysisVideo(w, r)
	if v == nil {
		return
	}
	owner, err := h.analysisOwner(v.ID)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	f, err := os.Open(analysisPath(h.cfg.VideoAnalysisDir, owner))
	if errors.Is(err, os.ErrNotExist) {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
		return
	}
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="analyse-`+strconv.Itoa(owner)+`.zip"`)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-store")
	http.ServeContent(w, r, "", st.ModTime(), f)
}

// PutAnalysis legt die Analyse ab oder ersetzt sie. Body: das ZIP-Archiv.
// PUT /api/videos/{id}/analysis (Authenticated-Tier; Upload-Recht am Objekt).
// Das Upload-Recht setzt die Sichtbarkeit nicht voraus: wer nur über den
// Video-Dienst filmt, darf hochladen, ohne das Video ansehen zu dürfen
// (domains/video.md, Upload-Berechtigung über Dienst).
func (h *Handler) PutAnalysis(w http.ResponseWriter, r *http.Request) {
	claims, v := h.loadAnalysisVideoRaw(w, r)
	if v == nil {
		return
	}
	ok, err := h.canUploadAnalysis(claims, v)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if !ok {
		visible, err := h.CanViewVideo(claims, &v.Video)
		if err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
			return
		}
		if !visible {
			httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
			return
		}
		httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden, nil)
		return
	}
	if v.Status != "ready" {
		httpx.WriteError(w, r, http.StatusConflict, "video_not_ready", nil)
		return
	}
	// Ein Teil eines Spiels aus mehreren Videos bekommt keine eigene Analyse:
	// sie liegt am ersten Video.
	if owner, err := h.analysisOwner(v.ID); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	} else if owner != v.ID {
		httpx.WriteError(w, r, http.StatusConflict, "part_of_analysis", nil)
		return
	}
	if _, busy := h.analysisUploads.LoadOrStore(v.ID, struct{}{}); busy {
		httpx.WriteError(w, r, http.StatusConflict, "upload_in_progress", nil)
		return
	}
	defer h.analysisUploads.Delete(v.ID)

	dir := h.cfg.VideoAnalysisDir
	if err := os.MkdirAll(dir, 0o750); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	tmp, err := os.CreateTemp(dir, ".upload-"+strconv.Itoa(v.ID)+"-*.part")
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	tmpName := tmp.Name()
	defer func() {
		tmp.Close()
		_ = os.Remove(tmpName) // nach dem Rename ein No-op
	}()

	hash := sha256.New()
	body := http.MaxBytesReader(w, r.Body, analysisMaxArchive)
	size, err := io.Copy(io.MultiWriter(tmp, hash), body)
	if err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			httpx.WriteError(w, r, http.StatusRequestEntityTooLarge, "too_large", nil)
			return
		}
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidBody, err)
		return
	}
	info, err := checkAnalysisArchive(tmp, size, v.DurationSec)
	if err != nil {
		if ae, ok := asArchiveError(err); ok {
			httpx.WriteError(w, r, ae.status, ae.code, err)
			return
		}
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if len(info.Manifest.Parts) > 0 {
		pe, err := h.checkAnalysisParts(claims, v, info.Manifest)
		if err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
			return
		}
		if pe != nil {
			httpx.WriteError(w, r, pe.status, pe.code, nil)
			return
		}
	}
	if err := tmp.Sync(); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if err := os.Rename(tmpName, analysisPath(dir, v.ID)); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}

	var existed bool
	_ = h.db.QueryRow(`SELECT 1 FROM video_analyses WHERE video_id = ?`, v.ID).Scan(&existed)
	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	tx, err := h.db.Begin()
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	defer func() { _ = tx.Rollback() }() // nach Commit ein No-op
	if _, err := tx.Exec(`
		INSERT INTO video_analyses (video_id, size_bytes, unpacked_bytes, format_version, spielwerk_version, sha256, uploaded_by, uploaded_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(video_id) DO UPDATE SET
			size_bytes = excluded.size_bytes, unpacked_bytes = excluded.unpacked_bytes,
			format_version = excluded.format_version, spielwerk_version = excluded.spielwerk_version,
			sha256 = excluded.sha256, uploaded_by = excluded.uploaded_by, uploaded_at = excluded.uploaded_at`,
		v.ID, size, info.Unpacked, info.Manifest.FormatVersion, strings.TrimSpace(info.Manifest.SpielwerkVersion),
		hex.EncodeToString(hash.Sum(nil)), claims.UserID, now); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	// Teile: die Liste der neuen Analyse ersetzt die der alten.
	if _, err := tx.Exec(`DELETE FROM video_analysis_parts WHERE analysis_video_id = ?`, v.ID); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	for i, p := range info.Manifest.Parts {
		if i == 0 {
			continue
		}
		if _, err := tx.Exec(`INSERT INTO video_analysis_parts (video_id, analysis_video_id, position) VALUES (?, ?, ?)`,
			p.VideoID, v.ID, i); err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	h.hub.Broadcast("video-updated")

	m, by, err := h.readAnalysisMeta(v.ID)
	if err != nil || m == nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	m.CanDelete, _ = h.canDeleteAnalysis(claims, v.TeamID, by)
	status := http.StatusCreated
	if existed {
		status = http.StatusOK
	}
	httpx.WriteJSON(w, status, m)
}

// DeleteAnalysis entfernt die Analyse eines Videos.
// DELETE /api/videos/{id}/analysis (Authenticated-Tier; Verwalter oder Hochladender).
// Wer hochgeladen hat, darf löschen, auch ohne das Video zu sehen (Dienst-Pfad,
// wie beim Ersetzen); alle anderen brauchen Sichtbarkeit (sonst 404) und das
// Verwaltungsrecht (sonst 403).
func (h *Handler) DeleteAnalysis(w http.ResponseWriter, r *http.Request) {
	claims, v := h.loadAnalysisVideoRaw(w, r)
	if v == nil {
		return
	}
	// an einem Teil eines Spiels aus mehreren Videos: die Analyse des ganzen Spiels
	owner, err := h.analysisOwner(v.ID)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	var by sql.NullInt64
	err = h.db.QueryRow(`SELECT uploaded_by FROM video_analyses WHERE video_id = ?`, owner).Scan(&by)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	exists := err == nil
	own := exists && by.Valid && int(by.Int64) == claims.UserID
	if !own {
		visible, err := h.CanViewVideo(claims, &v.Video)
		if err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
			return
		}
		if !visible || !exists {
			httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
			return
		}
		ok, err := h.CanManageTeamVideos(claims, v.TeamID)
		if err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
			return
		}
		if !ok {
			httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden, nil)
			return
		}
	}
	res, err := h.db.Exec(`DELETE FROM video_analyses WHERE video_id = ?`, owner)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
		return
	}
	_ = os.Remove(analysisPath(h.cfg.VideoAnalysisDir, owner))
	h.hub.Broadcast("video-updated")
	w.WriteHeader(http.StatusNoContent)
}
