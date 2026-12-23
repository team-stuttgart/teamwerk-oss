package files

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	appdb "github.com/team-stuttgart/teamwerk-oss/internal/db"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/httpx"
	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
	"github.com/team-stuttgart/teamwerk-oss/internal/mailer"
	"github.com/team-stuttgart/teamwerk-oss/internal/policy"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
)

type Handler struct {
	db       *sql.DB
	filesDir string
	secret   string
	hub      *hub.EventHub
	// quotaBytes begrenzt die Summe der Dokumente je hochladender Person
	// (0 = ohne Grenze). Ohne Kontingent füllte jeder mit Schreibrecht auf
	// irgendeinen Ordner die Platte mit 50-MB-Dateien.
	quotaBytes int64
}

// WithQuota setzt das Kontingent je hochladender Person in Byte (0 = aus).
func (h *Handler) WithQuota(bytes int64) *Handler {
	h.quotaBytes = bytes
	return h
}

func NewHandler(db *sql.DB, filesDir, secret string) *Handler {
	if err := os.MkdirAll(filesDir, 0755); err != nil {
		panic(fmt.Sprintf("files: cannot create storage dir %s: %v", filesDir, err))
	}
	return &Handler{db: db, filesDir: filesDir, secret: secret}
}

// WithHub hängt den Event-Hub für Live-Updates ein (Event "files").
func (h *Handler) WithHub(eh *hub.EventHub) *Handler {
	h.hub = eh
	return h
}

// folderAccess returns the effective read/write access for the caller on folderID.
//
// Thin adapter over policy.FolderAccess — the single implementation of the folder
// permission model (owner precedence, nearest-ancestor-wins, family and team
// context). A second copy used to live here; keeping both in sync was a standing
// hazard, because only FolderContents ever called the policy variant.
//
// A nil claims value means an unauthenticated caller on the public download route
// and resolves to no access.
func folderAccess(db *sql.DB, claims *auth.Claims, folderID int) (canRead, canWrite bool, err error) {
	if claims == nil {
		return false, false, nil
	}
	return policy.FolderAccess(db, principalFromClaims(claims), folderID)
}

// principalFromClaims adapts JWT claims to the policy layer's Principal.
func principalFromClaims(claims *auth.Claims) *policy.Principal {
	return claims.Principal()
}

// checkAntiEscalation returns true if the caller is allowed to grant the requested rights.
// Admin may always grant anything. Everyone else may only grant rights they themselves
// hold on this folder: managing permissions at all requires can_write, and neither a read
// nor a write grant may exceed the caller's own effective access (resolved along the folder
// path). This closes a read-escalation gap for the degenerate write-without-read case, where
// a caller could otherwise hand out read access they don't have.
func checkAntiEscalation(db *sql.DB, claims *auth.Claims, folderID int, newRead, newWrite bool) (bool, error) {
	if claims.Role == "admin" {
		return true, nil
	}
	callerRead, callerWrite, err := folderAccess(db, claims, folderID)
	if err != nil {
		return false, err
	}
	// Managing permissions requires can_write.
	if !callerWrite {
		return false, nil
	}
	// A grant may not exceed the caller's own rights.
	if newWrite && !callerWrite {
		return false, nil
	}
	if newRead && !callerRead {
		return false, nil
	}
	return true, nil
}

// ─── Folder API ──────────────────────────────────────────────────────────────

type folderResponse struct {
	ID            int    `json:"id"`
	Name          string `json:"name"`
	ParentID      *int   `json:"parent_id"`
	HasChildren   bool   `json:"has_children"`
	CanRead       bool   `json:"can_read"`
	CanWrite      bool   `json:"can_write"`
	CreatedAt     string `json:"created_at"`
	CreatedByName string `json:"created_by_name"`
}

// GET /api/folders — root folders visible to the caller
func (h *Handler) ListRootFolders(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	rows, err := h.db.QueryContext(r.Context(),
		`SELECT f.id, f.name, f.created_at, u.first_name || ' ' || u.last_name
		   FROM file_folders f JOIN users u ON u.id = f.created_by
		  WHERE f.parent_id IS NULL ORDER BY f.name`)
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	result := []folderResponse{}
	for rows.Next() {
		var f folderResponse
		if err := rows.Scan(&f.ID, &f.Name, &f.CreatedAt, &f.CreatedByName); err != nil {
			continue
		}
		cr, cw, _ := folderAccess(h.db, claims, f.ID)
		if !cr {
			continue
		}
		f.CanRead, f.CanWrite = cr, cw
		var childCount int
		h.db.QueryRowContext(r.Context(),
			`SELECT COUNT(*) FROM file_folders WHERE parent_id = ?`, f.ID).Scan(&childCount)
		f.HasChildren = childCount > 0
		result = append(result, f)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// POST /api/folders
func (h *Handler) CreateFolder(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	var req struct {
		Name     string `json:"name"`
		ParentID *int   `json:"parent_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	if req.ParentID != nil {
		_, cw, err := folderAccess(h.db, claims, *req.ParentID)
		if err != nil {
			http.Error(w, "db error", http.StatusInternalServerError)
			return
		}
		if !cw {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
	} else if !policy.CanCreateRootFolder(principalFromClaims(claims)) {
		// Top level: no parent ACL to consult, so the standalone right decides.
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	var parentVal any
	if req.ParentID != nil {
		parentVal = *req.ParentID
	}
	res, err := h.db.ExecContext(r.Context(),
		`INSERT INTO file_folders (name, parent_id, created_by) VALUES (?, ?, ?)`,
		strings.TrimSpace(req.Name), parentVal, claims.UserID)
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	id, _ := res.LastInsertId()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{"id": id})
}

type contentsResponse struct {
	Folders  []folderResponse `json:"folders"`
	Files    []fileResponse   `json:"files"`
	CanRead  bool             `json:"can_read"`
	CanWrite bool             `json:"can_write"`
}

// GET /api/folders/{id}/contents
func (h *Handler) FolderContents(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	cr, cw, err := folderAccess(h.db, claims, id)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if !cr {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	// Sub-folders
	frows, err := h.db.QueryContext(r.Context(),
		`SELECT f.id, f.name, f.created_at, u.first_name || ' ' || u.last_name
		   FROM file_folders f JOIN users u ON u.id = f.created_by
		  WHERE f.parent_id = ? ORDER BY f.name`, id)
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	defer frows.Close()

	folders := []folderResponse{}
	for frows.Next() {
		var f folderResponse
		f.ParentID = &id
		if err := frows.Scan(&f.ID, &f.Name, &f.CreatedAt, &f.CreatedByName); err != nil {
			continue
		}
		fcr, fcw, _ := folderAccess(h.db, claims, f.ID)
		if !fcr {
			continue
		}
		f.CanRead, f.CanWrite = fcr, fcw
		var cc int
		h.db.QueryRowContext(r.Context(),
			`SELECT COUNT(*) FROM file_folders WHERE parent_id = ?`, f.ID).Scan(&cc)
		f.HasChildren = cc > 0
		folders = append(folders, f)
	}

	// Files
	fls, err := h.listFiles(r, id)
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(contentsResponse{
		Folders:  folders,
		Files:    fls,
		CanRead:  cr,
		CanWrite: cw,
	})
}

// PUT /api/folders/{id}
func (h *Handler) RenameFolder(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	_, cw, err := folderAccess(h.db, claims, id)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if !cw {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if _, err := h.db.ExecContext(r.Context(),
		`UPDATE file_folders SET name = ? WHERE id = ?`, strings.TrimSpace(req.Name), id); err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// DELETE /api/folders/{id}
func (h *Handler) DeleteFolder(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	_, cw, err := folderAccess(h.db, claims, id)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if !cw {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	// Only delete if empty
	var childCount, fileCount int
	h.db.QueryRowContext(r.Context(),
		`SELECT COUNT(*) FROM file_folders WHERE parent_id = ?`, id).Scan(&childCount)
	h.db.QueryRowContext(r.Context(),
		`SELECT COUNT(*) FROM files WHERE folder_id = ?`, id).Scan(&fileCount)
	if childCount > 0 || fileCount > 0 {
		http.Error(w, "folder not empty", http.StatusConflict)
		return
	}

	h.db.ExecContext(r.Context(), `DELETE FROM file_folders WHERE id = ?`, id)
	w.WriteHeader(http.StatusNoContent)
}

// ─── Permission API ──────────────────────────────────────────────────────────

type permResponse struct {
	ID            int    `json:"id"`
	PrincipalType string `json:"principal_type"`
	PrincipalRef  string `json:"principal_ref"`
	DisplayName   string `json:"display_name,omitempty"`
	CanRead       bool   `json:"can_read"`
	CanWrite      bool   `json:"can_write"`
}

// GET /api/folders/{id}/permissions
func (h *Handler) ListPermissions(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	folderID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	_, cw, err := folderAccess(h.db, claims, folderID)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if !cw {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	rows, err := h.db.QueryContext(r.Context(),
		`SELECT id, principal_type, COALESCE(principal_ref,''), can_read, can_write
		   FROM folder_permissions WHERE folder_id = ?`, folderID)
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	result := []permResponse{}
	if owner, ok := h.ownerEntry(r, folderID); ok {
		result = append(result, owner)
	}
	for rows.Next() {
		var p permResponse
		var cr, cw int
		if err := rows.Scan(&p.ID, &p.PrincipalType, &p.PrincipalRef, &cr, &cw); err != nil {
			continue
		}
		p.CanRead = cr == 1
		p.CanWrite = cw == 1
		switch p.PrincipalType {
		case "user":
			p.DisplayName = h.lookupName(r,
				`SELECT first_name || ' ' || last_name FROM users WHERE id = ?`, p.PrincipalRef)
		case "team", "team_parents":
			p.DisplayName = h.lookupName(r, `SELECT `+appdb.TeamLongName("t")+` FROM teams t WHERE t.id = ?`, p.PrincipalRef)
		}
		result = append(result, p)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// lookupName resolves a principal_ref to a display name, falling back to the raw
// ref when the referenced row is gone. Returns "" for an empty ref.
func (h *Handler) lookupName(r *http.Request, query, ref string) string {
	if ref == "" {
		return ""
	}
	var name string
	if err := h.db.QueryRowContext(r.Context(), query, ref).Scan(&name); err != nil {
		return ref
	}
	return name
}

// ownerEntry builds the synthetic `owner` row for the folder creator. It is not a
// folder_permissions row (id 0, rejected by AddPermission) but the owner holds the
// strongest right on the folder, and without this entry it would be the only right
// invisible in the UI.
func (h *Handler) ownerEntry(r *http.Request, folderID int) (permResponse, bool) {
	var createdBy int
	if err := h.db.QueryRowContext(r.Context(),
		`SELECT created_by FROM file_folders WHERE id = ?`, folderID).Scan(&createdBy); err != nil {
		return permResponse{}, false
	}
	ref := strconv.Itoa(createdBy)
	return permResponse{
		ID:            0,
		PrincipalType: "owner",
		PrincipalRef:  ref,
		DisplayName: h.lookupName(r,
			`SELECT first_name || ' ' || last_name FROM users WHERE id = ?`, ref),
		CanRead:  true,
		CanWrite: true,
	}, true
}

// POST /api/folders/{id}/permissions
func (h *Handler) AddPermission(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	folderID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var req struct {
		PrincipalType string `json:"principal_type"`
		PrincipalRef  string `json:"principal_ref"`
		CanRead       bool   `json:"can_read"`
		CanWrite      bool   `json:"can_write"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	// "owner" is deliberately absent: it is a read-only synthetic entry derived from
	// file_folders.created_by, not a storable ACL row.
	validTypes := map[string]bool{
		"everyone": true, "role": true, "club_function": true,
		"user": true, "team": true, "team_parents": true,
	}
	if !validTypes[req.PrincipalType] {
		http.Error(w, "invalid principal_type", http.StatusBadRequest)
		return
	}

	// team|team_parents carry a teams.id — an empty or non-numeric ref would store a
	// row that can never match anyone.
	if req.PrincipalType == "team" || req.PrincipalType == "team_parents" {
		if _, err := strconv.Atoi(req.PrincipalRef); err != nil {
			http.Error(w, "principal_ref must be a team id", http.StatusBadRequest)
			return
		}
	}

	ok, err := checkAntiEscalation(h.db, claims, folderID, req.CanRead, req.CanWrite)
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	if !ok {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	var ref any
	if req.PrincipalType != "everyone" && req.PrincipalRef != "" {
		ref = req.PrincipalRef
	}
	cr, cw := 0, 0
	if req.CanRead {
		cr = 1
	}
	if req.CanWrite {
		cw = 1
	}

	res, err := h.db.ExecContext(r.Context(),
		`INSERT INTO folder_permissions (folder_id, principal_type, principal_ref, can_read, can_write)
		 VALUES (?, ?, ?, ?, ?)`,
		folderID, req.PrincipalType, ref, cr, cw)
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	id, _ := res.LastInsertId()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{"id": id})
}

// DELETE /api/folders/{id}/permissions/{permId}
func (h *Handler) DeletePermission(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	folderID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	permID, err := strconv.Atoi(chi.URLParam(r, "permId"))
	if err != nil {
		http.Error(w, "invalid permId", http.StatusBadRequest)
		return
	}

	_, cw, err := folderAccess(h.db, claims, folderID)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if !cw {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	h.db.ExecContext(r.Context(),
		`DELETE FROM folder_permissions WHERE id = ? AND folder_id = ?`, permID, folderID)
	w.WriteHeader(http.StatusNoContent)
}

// ─── File API ────────────────────────────────────────────────────────────────

type fileResponse struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	Size           int64  `json:"size"`
	MimeType       string `json:"mime_type"`
	UploadedByName string `json:"uploaded_by_name"`
	UploadedByID   int    `json:"uploaded_by_user_id"`
	CreatedAt      string `json:"created_at"`
	// WelcomeAttachment: die Datei liegt der Begrüßungsmail bei.
	WelcomeAttachment bool `json:"welcome_attachment"`
}

func (h *Handler) listFiles(r *http.Request, folderID int) ([]fileResponse, error) {
	rows, err := h.db.QueryContext(r.Context(),
		`SELECT f.id, f.original_name, f.size, f.mime_type, f.created_at,
		        COALESCE(u.first_name||' '||u.last_name, u.email), u.id, f.welcome_attachment
		   FROM files f
		   JOIN users u ON u.id = f.uploaded_by
		  WHERE f.folder_id = ?
		  ORDER BY f.created_at DESC`, folderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []fileResponse{}
	for rows.Next() {
		var f fileResponse
		if err := rows.Scan(&f.ID, &f.Name, &f.Size, &f.MimeType, &f.CreatedAt, &f.UploadedByName, &f.UploadedByID, &f.WelcomeAttachment); err != nil {
			continue
		}
		result = append(result, f)
	}
	return result, rows.Err()
}

// POST /api/folders/{folderId}/files
func (h *Handler) UploadFile(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	folderID, err := strconv.Atoi(chi.URLParam(r, "folderId"))
	if err != nil {
		http.Error(w, "invalid folderId", http.StatusBadRequest)
		return
	}

	_, cw, err := folderAccess(h.db, claims, folderID)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if !cw {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	const maxSize = 50 << 20 // 50 MB
	r.Body = http.MaxBytesReader(w, r.Body, maxSize)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "file too large or invalid form", http.StatusRequestEntityTooLarge)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "missing file field", http.StatusBadRequest)
		return
	}
	defer file.Close()

	if h.quotaBytes > 0 {
		var used int64
		if err := h.db.QueryRowContext(r.Context(),
			`SELECT COALESCE(SUM(size), 0) FROM files WHERE uploaded_by = ?`, claims.UserID).Scan(&used); err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
			return
		}
		if used+header.Size > h.quotaBytes {
			httpx.WriteError(w, r, http.StatusRequestEntityTooLarge, "files_quota_exceeded", nil)
			return
		}
	}

	// Typ und Endung nie vom Client übernehmen (siehe contenttype.go).
	head := make([]byte, 512)
	n, _ := io.ReadFull(file, head)
	mimeType := detectStoredType(head[:n], safeExt(header.Filename))
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		http.Error(w, "storage error", http.StatusInternalServerError)
		return
	}
	diskName := uuid.New().String() + safeExt(header.Filename)
	dst := filepath.Join(h.filesDir, diskName)

	out, err := os.Create(dst)
	if err != nil {
		http.Error(w, "storage error", http.StatusInternalServerError)
		return
	}
	defer out.Close()

	written, err := io.Copy(out, file)
	if err != nil {
		os.Remove(dst)
		http.Error(w, "storage error", http.StatusInternalServerError)
		return
	}

	// Kontingent atomar: Prüfung und Eintrag in einer Anweisung, sonst
	// bestünden parallele Uploads die Vorprüfung oben gemeinsam.
	limit := h.quotaBytes
	if limit <= 0 {
		limit = math.MaxInt64
	}
	res, err := h.db.ExecContext(r.Context(),
		`INSERT INTO files (folder_id, original_name, disk_name, size, mime_type, uploaded_by)
		 SELECT ?, ?, ?, ?, ?, ?
		 WHERE (SELECT COALESCE(SUM(size), 0) FROM files WHERE uploaded_by = ?) <= ? - ?`,
		folderID, header.Filename, diskName, written, mimeType, claims.UserID,
		claims.UserID, limit, written)
	if err != nil {
		os.Remove(dst)
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		os.Remove(dst)
		httpx.WriteError(w, r, http.StatusRequestEntityTooLarge, "files_quota_exceeded", nil)
		return
	}
	id, _ := res.LastInsertId()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{"id": id, "name": header.Filename, "size": written})
}

// GET /api/files/{id}/download-token
func (h *Handler) HandleDownloadToken(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var folderID int
	err = h.db.QueryRowContext(r.Context(), `SELECT folder_id FROM files WHERE id = ?`, id).Scan(&folderID)
	if err == sql.ErrNoRows {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}

	cr, _, err := folderAccess(h.db, claims, folderID)
	if err != nil || !cr {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	token := generateDownloadToken(id, claims.UserID, h.secret)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"token": token})
}

// GET /api/files/{id}/download
// Accepts either a Bearer JWT (via auth middleware context) or a ?token= query param.
func (h *Handler) DownloadFile(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var folderID int
	var originalName, diskName, mimeType string
	err = h.db.QueryRowContext(r.Context(),
		`SELECT folder_id, original_name, disk_name, mime_type FROM files WHERE id = ?`, id).
		Scan(&folderID, &originalName, &diskName, &mimeType)
	if err == sql.ErrNoRows {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}

	inline := false
	tokenParam := r.URL.Query().Get("token")
	if tokenParam != "" {
		userID, err := validateDownloadToken(tokenParam, id, h.secret)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		claims, err := h.claimsForUser(r, userID)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		cr, _, err := folderAccess(h.db, claims, folderID)
		if err != nil || !cr {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		inline = true
	} else {
		claims := auth.ClaimsFromCtx(r.Context())
		if claims == nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		cr, _, err := folderAccess(h.db, claims, folderID)
		if err != nil || !cr {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
	}

	path := filepath.Join(h.filesDir, diskName)
	f, err := os.Open(path)
	if err != nil {
		http.Error(w, "file not found", http.StatusNotFound)
		return
	}
	defer f.Close()

	contentType, inlineOK := servedType(mimeType)
	w.Header().Set("Content-Type", contentType)
	disposition := "attachment"
	if inline && inlineOK {
		disposition = "inline"
	}
	if contentType != "application/pdf" {
		// Ein Dokument läuft nie als Teil der App: ohne Skripte, ohne Formulare,
		// eigener Origin. (Chromes PDF-Viewer verweigert unter sandbox die Anzeige.)
		w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src 'self'; style-src 'unsafe-inline'; sandbox")
	}
	w.Header().Set("Content-Disposition", disposition+`; filename="`+sanitizeFilename(originalName)+`"`)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, originalName, time.Time{}, f)
}

// claimsForUser builds auth.Claims from the DB for token-based download auth —
// dieselben Rechte wie Login und Refresh (rights.Effective).
func (h *Handler) claimsForUser(r *http.Request, userID int) (*auth.Claims, error) {
	var role string
	if err := h.db.QueryRowContext(r.Context(), `SELECT role FROM users WHERE id = ?`, userID).Scan(&role); err != nil {
		return nil, err
	}
	g, err := rights.Effective(r.Context(), h.db, userID)
	if err != nil {
		return nil, err
	}
	return auth.NewClaims(userID, role, g, false), nil
}

// PUT /api/files/{id}
func (h *Handler) RenameFile(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	var folderID int
	err = h.db.QueryRowContext(r.Context(), `SELECT folder_id FROM files WHERE id = ?`, id).Scan(&folderID)
	if err == sql.ErrNoRows {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	_, cw, err := folderAccess(h.db, claims, folderID)
	if err != nil || !cw {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if _, err := h.db.ExecContext(r.Context(),
		`UPDATE files SET original_name = ? WHERE id = ?`, strings.TrimSpace(req.Name), id); err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// DELETE /api/files/{id}
func (h *Handler) DeleteFile(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var folderID int
	var diskName string
	err = h.db.QueryRowContext(r.Context(),
		`SELECT folder_id, disk_name FROM files WHERE id = ?`, id).
		Scan(&folderID, &diskName)
	if err == sql.ErrNoRows {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}

	_, cw, err := folderAccess(h.db, claims, folderID)
	if err != nil || !cw {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	h.db.ExecContext(r.Context(), `DELETE FROM files WHERE id = ?`, id)
	os.Remove(filepath.Join(h.filesDir, diskName))
	w.WriteHeader(http.StatusNoContent)
}

func sanitizeFilename(name string) string {
	return strings.NewReplacer(`"`, `'`, `\`, `-`).Replace(name)
}

// ─── Begrüßungs-Anhänge ──────────────────────────────────────────────────────

// MaxWelcomeAttachmentBytes deckelt die Summe der Begrüßungs-Anhänge; größere
// Mails weisen viele Mailserver ab.
const MaxWelcomeAttachmentBytes = 15 << 20

// ErrWelcomeAttachmentsTooLarge: die markierten Dateien sind zusammen zu groß.
var ErrWelcomeAttachmentsTooLarge = errors.New("welcome attachments too large")

// SetWelcomeAttachment markiert eine Datei als Begrüßungs-Anhang oder hebt die
// Markierung auf. Body `{"enabled": bool}`. Vorstand-Tier (Router); zusätzlich
// muss der Aufrufer den Ordner lesen dürfen — sonst könnte er über die
// Begrüßungsmail eine Datei verschicken, die er selbst nicht sehen darf (404).
//
// PUT /api/files/{id}/welcome-attachment
func (h *Handler) SetWelcomeAttachment(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	if claims == nil {
		httpx.WriteError(w, r, http.StatusUnauthorized, "unauthorized", nil)
		return
	}
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, nil)
		return
	}
	var folderID int
	err = h.db.QueryRowContext(r.Context(), `SELECT folder_id FROM files WHERE id = ?`, id).Scan(&folderID)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
		return
	}
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if canRead, _, err := folderAccess(h.db, claims, folderID); err != nil || !canRead {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, err)
		return
	}
	var body struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidBody, nil)
		return
	}
	res, err := h.db.ExecContext(r.Context(),
		`UPDATE files SET welcome_attachment = ? WHERE id = ?`, body.Enabled, id)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
		return
	}
	if h.hub != nil {
		h.hub.Broadcast("files")
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"id": id, "welcome_attachment": body.Enabled})
}

// WelcomeAttachments lädt die als Begrüßungs-Anhang markierten Dateien
// (alphabetisch nach Name). Keine Markierung ⇒ leere Liste.
func WelcomeAttachments(ctx context.Context, db *sql.DB, filesDir string) ([]mailer.Attachment, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT original_name, disk_name, mime_type, size FROM files
		  WHERE welcome_attachment = 1 ORDER BY original_name COLLATE NOCASE, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type ref struct{ name, disk, mime string }
	var refs []ref
	var total int64
	for rows.Next() {
		var f ref
		var size int64
		if err := rows.Scan(&f.name, &f.disk, &f.mime, &size); err != nil {
			return nil, err
		}
		total += size
		refs = append(refs, f)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if total > MaxWelcomeAttachmentBytes {
		return nil, ErrWelcomeAttachmentsTooLarge
	}
	out := make([]mailer.Attachment, 0, len(refs))
	for _, f := range refs {
		data, err := os.ReadFile(filepath.Join(filesDir, filepath.Base(f.disk)))
		if err != nil {
			return nil, fmt.Errorf("welcome attachment %q: %w", f.name, err)
		}
		mt, _ := servedType(f.mime)
		// Steuerzeichen raus: der Name landet in einem Mail-Header.
		name := strings.Map(func(r rune) rune {
			if r < 0x20 || r == 0x7f {
				return -1
			}
			return r
		}, sanitizeFilename(f.name))
		out = append(out, mailer.Attachment{Filename: name, Data: data, MIMEType: mt})
	}
	return out, nil
}
