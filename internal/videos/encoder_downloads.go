package videos

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/httpx"
)

// Download des Video-Encoder-Tools vom eigenen Server (Change
// video-encoder-download-server). Die Binaries liegen flach in
// cfg.VideoEncoderDir; die Liste läuft im Authenticated-Tier und stellt je
// Datei einen kurzlebigen Download-Link aus. Die Datei-Route selbst liegt wie
// die HLS-Routen außerhalb der JWT-Middleware: ein normaler Link-Klick (und
// ein vom Browser fortgesetzter Download) schickt den im Speicher gehaltenen
// Access-Token nicht mit, deshalb trägt der Link einen ?dt=-Token.
//
// Token-Payload: "dl|<name>|<uid>|<exp>". Der Zweck-Präfix und das "|" als
// Trenner machen Stream-Token ("<vid>.<uid>.<exp>") und Download-Token
// gegenseitig unbrauchbar, obwohl beide mit VideoStreamSecret signiert sind.

// encoderDownloadTTL ist bewusst großzügig: der Link entsteht beim Öffnen des
// Menüs, nicht beim Klick, und ein fortgesetzter Download (Range-Requests auf
// dieselbe URL) muss bei 70 MB über eine langsame Leitung noch gültig sein.
const encoderDownloadTTL = 2 * time.Hour

// encoderFileRe ist die Whitelist für {name}: nur die Release-Dateien des
// TeamWERK-VideoEncoders, kein Pfadanteil: teamwerk-videoencoder-<v>-… ab 1.91
// (eigenes Repository), teamwerk-video-encoder-… davor.
var encoderFileRe = regexp.MustCompile(`^(?:teamwerk-video-encoder-[a-z0-9-]+|teamwerk-videoencoder-[0-9][a-z0-9.-]*)\.(exe|dmg|zip)$`)

const downloadTokenPurpose = "dl"

func signDownloadToken(secret, name string, uid int, exp int64) string {
	return signPurposeToken(downloadTokenPurpose, secret, name, uid, exp)
}

// signPurposeToken signiert einen Datei-Download-Token mit Zweck-Präfix
// (dl = Encoder, sw = SpielWERK); ein Token eines Zwecks gilt für keinen anderen.
func signPurposeToken(purpose, secret, name string, uid int, exp int64) string {
	payload := purpose + "|" + name + "|" + strconv.Itoa(uid) + "|" + strconv.FormatInt(exp, 10)
	enc := b64.EncodeToString([]byte(payload))
	return enc + "." + b64.EncodeToString(streamHMAC(secret, enc))
}

// verifyDownloadToken prüft Signatur, Zweck, Bindung an wantName und Ablauf.
// Reine Funktion (Uhr als Parameter).
func verifyDownloadToken(secret, token, wantName string, nowUnix int64) (int, error) {
	return verifyPurposeToken(downloadTokenPurpose, secret, token, wantName, nowUnix)
}

// verifyPurposeToken prüft Signatur, Zweck, Bindung an wantName und Ablauf.
func verifyPurposeToken(purpose, secret, token, wantName string, nowUnix int64) (int, error) {
	if secret == "" {
		return 0, ErrInvalidStreamToken
	}
	enc, sigPart, ok := strings.Cut(token, ".")
	if !ok || enc == "" || sigPart == "" {
		return 0, ErrInvalidStreamToken
	}
	gotSig, err := b64.DecodeString(sigPart)
	if err != nil || subtle.ConstantTimeCompare(gotSig, streamHMAC(secret, enc)) != 1 {
		return 0, ErrInvalidStreamToken
	}
	raw, err := b64.DecodeString(enc)
	if err != nil {
		return 0, ErrInvalidStreamToken
	}
	parts := strings.Split(string(raw), "|")
	if len(parts) != 4 || parts[0] != purpose || parts[1] != wantName {
		return 0, ErrInvalidStreamToken
	}
	uid, err1 := strconv.Atoi(parts[2])
	exp, err2 := strconv.ParseInt(parts[3], 10, 64)
	if err1 != nil || err2 != nil {
		return 0, ErrInvalidStreamToken
	}
	if nowUnix >= exp {
		return 0, ErrExpiredStreamToken
	}
	return uid, nil
}

// EncoderDownload ist ein Eintrag der Download-Liste.
type EncoderDownload struct {
	Name     string `json:"name"`
	Platform string `json:"platform"` // windows | macos
	Kind     string `json:"kind"`     // app | licenses
	Size     int64  `json:"size"`
	URL      string `json:"url"`
}

// classifyEncoderFile leitet Plattform und Art aus dem Asset-Namen ab.
func classifyEncoderFile(name string) (platform, kind string) {
	switch {
	case strings.Contains(name, "windows"):
		platform = "windows"
	case strings.Contains(name, "macos"):
		platform = "macos"
	}
	kind = "app"
	if strings.Contains(name, "licenses") {
		kind = "licenses"
	}
	return platform, kind
}

// EncoderDownloads listet die vorhandenen Tool-Dateien mit signierten Links.
// GET /api/videos/encoder-downloads (Authenticated-Tier).
func (h *Handler) EncoderDownloads(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	if claims == nil {
		httpx.WriteError(w, r, http.StatusUnauthorized, "unauthorized", nil)
		return
	}
	if h.cfg.VideoStreamSecret == "" {
		httpx.WriteError(w, r, http.StatusServiceUnavailable, "downloads_unavailable", nil)
		return
	}
	entries, err := os.ReadDir(h.cfg.VideoEncoderDir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	exp := now().Add(encoderDownloadTTL).Unix()
	files := []EncoderDownload{}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !encoderFileRe.MatchString(name) {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		platform, kind := classifyEncoderFile(name)
		if platform == "" {
			continue
		}
		token := signDownloadToken(h.cfg.VideoStreamSecret, name, claims.UserID, exp)
		files = append(files, EncoderDownload{
			Name:     name,
			Platform: platform,
			Kind:     kind,
			Size:     info.Size(),
			URL:      "/api/videos/encoder-downloads/file/" + url.PathEscape(name) + "?dt=" + url.QueryEscape(token),
		})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Name < files[j].Name })

	version := ""
	if b, err := os.ReadFile(filepath.Join(h.cfg.VideoEncoderDir, "VERSION")); err == nil {
		version = strings.TrimSpace(string(b))
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "private, no-store")
	_ = json.NewEncoder(w).Encode(map[string]any{"version": version, "files": files})
}

// EncoderDownloadFile liefert eine Tool-Datei aus, geschützt nur durch den
// ?dt=-Token (kein JWT). GET /api/videos/encoder-downloads/file/{name}.
func (h *Handler) EncoderDownloadFile(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	if !encoderFileRe.MatchString(name) || filepath.Base(name) != name {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
		return
	}
	if _, err := verifyDownloadToken(h.cfg.VideoStreamSecret, r.URL.Query().Get("dt"), name, now().Unix()); err != nil {
		httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden, nil)
		return
	}
	f, err := os.Open(filepath.Join(h.cfg.VideoEncoderDir, name))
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
	// Der Token steht in der URL: weder Browser- noch Proxy-Cache.
	w.Header().Set("Cache-Control", "private, no-store")
	http.ServeContent(w, r, name, info.ModTime(), f)
}
