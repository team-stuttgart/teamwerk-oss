package videos

import (
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/UlrichFrank/teamwerk-oss/internal/auth"
	"github.com/UlrichFrank/teamwerk-oss/internal/httpx"
)

// Download der SpielWERK-App vom eigenen Server (Change spielwerk-analyse),
// gleiches Muster wie die Encoder-Downloads: Liste im Authenticated-Tier mit
// signierten Kurzzeit-Links, Datei-Route außerhalb der JWT-Middleware. Eigener
// Token-Zweck "sw": ein Encoder- oder Stream-Token öffnet SpielWERK nicht.
// Berechtigt sind alle Angemeldeten: ohne Web-Viewer ist die App der einzige
// Weg, eine Analyse anzusehen; was jemand sieht, entscheidet die Analyse-Route.

const spielwerkTokenPurpose = "sw"

// spielwerkFileRe: nur die Release-Assets von spielwerk-oss, kein Pfadanteil.
var spielwerkFileRe = regexp.MustCompile(`^spielwerk-[a-z0-9][a-z0-9.-]*-macos-arm64\.(dmg|zip)$`)

// SpielwerkDownload ist ein Eintrag der Download-Liste.
type SpielwerkDownload struct {
	Name     string `json:"name"`
	Platform string `json:"platform"` // macos-arm64
	Size     int64  `json:"size"`
	URL      string `json:"url"`
}

// SpielwerkDownloads listet die vorhandenen App-Dateien mit signierten Links.
// GET /api/spielwerk/downloads (Authenticated-Tier).
func (h *Handler) SpielwerkDownloads(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	if claims == nil {
		httpx.WriteError(w, r, http.StatusUnauthorized, "unauthorized", nil)
		return
	}
	if h.cfg.VideoStreamSecret == "" {
		httpx.WriteError(w, r, http.StatusServiceUnavailable, "downloads_unavailable", nil)
		return
	}
	entries, err := os.ReadDir(h.cfg.SpielwerkDir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	exp := now().Add(encoderDownloadTTL).Unix()
	files := []SpielwerkDownload{}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !spielwerkFileRe.MatchString(name) {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		token := signPurposeToken(spielwerkTokenPurpose, h.cfg.VideoStreamSecret, name, claims.UserID, exp)
		files = append(files, SpielwerkDownload{
			Name:     name,
			Platform: "macos-arm64",
			Size:     info.Size(),
			URL:      "/api/spielwerk/downloads/file/" + url.PathEscape(name) + "?dt=" + url.QueryEscape(token),
		})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Name < files[j].Name })

	version := ""
	if b, err := os.ReadFile(filepath.Join(h.cfg.SpielwerkDir, "VERSION")); err == nil {
		version = strings.TrimSpace(string(b))
	}
	w.Header().Set("Cache-Control", "private, no-store")
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"version": version, "files": files})
}

// SpielwerkDownloadFile liefert eine App-Datei aus, geschützt nur durch den
// ?dt=-Token (kein JWT). GET /api/spielwerk/downloads/file/{name}.
func (h *Handler) SpielwerkDownloadFile(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	if !spielwerkFileRe.MatchString(name) || filepath.Base(name) != name {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
		return
	}
	if _, err := verifyPurposeToken(spielwerkTokenPurpose, h.cfg.VideoStreamSecret, r.URL.Query().Get("dt"), name, now().Unix()); err != nil {
		httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden, nil)
		return
	}
	f, err := os.Open(filepath.Join(h.cfg.SpielwerkDir, name))
	if errors.Is(err, os.ErrNotExist) {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
		return
	}
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || info.IsDir() {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, err)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-store")
	http.ServeContent(w, r, name, info.ModTime(), f)
}
