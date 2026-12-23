package videos

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	appconfig "github.com/team-stuttgart/teamwerk-oss/internal/config"
)

const (
	encWinExe = "teamwerk-video-encoder-windows-amd64.exe"
	encMacDmg = "teamwerk-video-encoder-macos.dmg"
)

// setupEncoderDownloads legt ein Encoder-Verzeichnis mit den gegebenen Dateien
// an und liefert einen Router mit beiden Routen. withClaims steuert, ob die
// Liste einen angemeldeten Nutzer (uid 42) sieht.
func setupEncoderDownloads(t *testing.T, withClaims bool, files map[string]string) (http.Handler, string) {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	h := NewHandler(nil, nil, &appconfig.Config{VideoStreamSecret: testStreamSecret, VideoEncoderDir: dir})
	r := chi.NewRouter()
	r.Get("/api/videos/encoder-downloads/file/{name}", h.EncoderDownloadFile)
	r.Group(func(r chi.Router) {
		if withClaims {
			r.Use(func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
					next.ServeHTTP(w, req.WithContext(auth.ContextWithClaims(req.Context(), &auth.Claims{UserID: 42})))
				})
			})
		}
		r.Get("/api/videos/encoder-downloads", h.EncoderDownloads)
	})
	return r, dir
}

type encoderList struct {
	Version string            `json:"version"`
	Files   []EncoderDownload `json:"files"`
}

func getEncoderList(t *testing.T, r http.Handler) encoderList {
	t.Helper()
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/videos/encoder-downloads", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("Liste: Status %d, Body %s", rec.Code, rec.Body.String())
	}
	var l encoderList
	if err := json.Unmarshal(rec.Body.Bytes(), &l); err != nil {
		t.Fatal(err)
	}
	return l
}

func fetch(r http.Handler, target string, hdr map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, target, nil)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func urlFor(t *testing.T, l encoderList, name string) string {
	t.Helper()
	for _, f := range l.Files {
		if f.Name == name {
			return f.URL
		}
	}
	t.Fatalf("%s fehlt in der Liste: %+v", name, l.Files)
	return ""
}

func TestEncoderDownloads_ListeMitSigniertenLinks(t *testing.T) {
	r, dir := setupEncoderDownloads(t, true, map[string]string{
		encWinExe:   "WIN",
		encMacDmg:   "MAC",
		"notes.txt": "kein Asset",
		"../x.exe":  "",
	})
	_ = os.WriteFile(filepath.Join(dir, "VERSION"), []byte("v1.42.1\n"), 0o644)

	l := getEncoderList(t, r)
	if l.Version != "v1.42.1" {
		t.Errorf("version = %q", l.Version)
	}
	if len(l.Files) != 2 {
		t.Fatalf("erwartet 2 Assets, bekommen %+v", l.Files)
	}
	win := l.Files[1]
	if win.Name != encWinExe || win.Platform != "windows" || win.Kind != "app" || win.Size != 3 {
		t.Errorf("Windows-Eintrag falsch: %+v", win)
	}
	if !strings.HasPrefix(win.URL, "/api/videos/encoder-downloads/file/"+encWinExe+"?dt=") {
		t.Errorf("URL ohne Token: %s", win.URL)
	}
}

func TestEncoderDownloads_OhneLogin401(t *testing.T) {
	r, _ := setupEncoderDownloads(t, false, map[string]string{encWinExe: "WIN"})
	if rec := fetch(r, "/api/videos/encoder-downloads", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("Status %d, erwartet 401", rec.Code)
	}
}

func TestEncoderDownloads_FehlendeDateiNichtGelistet(t *testing.T) {
	r, _ := setupEncoderDownloads(t, true, map[string]string{encMacDmg: "MAC"})
	l := getEncoderList(t, r)
	if len(l.Files) != 1 || l.Files[0].Platform != "macos" {
		t.Fatalf("erwartet nur macOS, bekommen %+v", l.Files)
	}
	// Ganz ohne Verzeichnis: leere Liste statt Fehler.
	h := NewHandler(nil, nil, &appconfig.Config{VideoStreamSecret: testStreamSecret, VideoEncoderDir: filepath.Join(t.TempDir(), "fehlt")})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/videos/encoder-downloads", nil)
	h.EncoderDownloads(rec, req.WithContext(auth.ContextWithClaims(req.Context(), &auth.Claims{UserID: 1})))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"files":[]`) {
		t.Fatalf("Status %d, Body %s", rec.Code, rec.Body.String())
	}
}

func TestEncoderDownloadFile_GueltigerToken(t *testing.T) {
	r, _ := setupEncoderDownloads(t, true, map[string]string{encWinExe: "WINDOWS-BINARY"})
	rec := fetch(r, urlFor(t, getEncoderList(t, r), encWinExe), nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("Status %d", rec.Code)
	}
	if body, _ := io.ReadAll(rec.Body); string(body) != "WINDOWS-BINARY" {
		t.Errorf("Inhalt = %q", body)
	}
	if cd := rec.Header().Get("Content-Disposition"); cd != `attachment; filename="`+encWinExe+`"` {
		t.Errorf("Content-Disposition = %q", cd)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/octet-stream" {
		t.Errorf("Content-Type = %q", ct)
	}
}

func TestEncoderDownloadFile_RangeRequest(t *testing.T) {
	r, _ := setupEncoderDownloads(t, true, map[string]string{encWinExe: "0123456789"})
	rec := fetch(r, urlFor(t, getEncoderList(t, r), encWinExe), map[string]string{"Range": "bytes=4-"})
	if rec.Code != http.StatusPartialContent || rec.Body.String() != "456789" {
		t.Fatalf("Status %d, Body %q", rec.Code, rec.Body.String())
	}
}

func TestEncoderDownloadFile_OhneOderFalscherToken403(t *testing.T) {
	r, _ := setupEncoderDownloads(t, true, map[string]string{encWinExe: "WIN"})
	base := "/api/videos/encoder-downloads/file/" + encWinExe
	valid := urlFor(t, getEncoderList(t, r), encWinExe)
	u, _ := url.Parse(valid)
	tok := u.Query().Get("dt")
	expired := signDownloadToken(testStreamSecret, encWinExe, 42, time.Now().Add(-time.Minute).Unix())
	foreign := signDownloadToken("anderes-secret", encWinExe, 42, time.Now().Add(time.Hour).Unix())

	for name, target := range map[string]string{
		"ohne Token":     base,
		"manipuliert":    base + "?dt=" + url.QueryEscape(tok[:len(tok)-2]+"xx"),
		"abgelaufen":     base + "?dt=" + url.QueryEscape(expired),
		"fremdes Secret": base + "?dt=" + url.QueryEscape(foreign),
	} {
		if rec := fetch(r, target, nil); rec.Code != http.StatusForbidden {
			t.Errorf("%s: Status %d, erwartet 403", name, rec.Code)
		}
	}
}

func TestEncoderDownloadFile_TokenAndererDatei403(t *testing.T) {
	r, _ := setupEncoderDownloads(t, true, map[string]string{encWinExe: "WIN", encMacDmg: "MAC"})
	u, _ := url.Parse(urlFor(t, getEncoderList(t, r), encWinExe))
	target := "/api/videos/encoder-downloads/file/" + encMacDmg + "?dt=" + url.QueryEscape(u.Query().Get("dt"))
	if rec := fetch(r, target, nil); rec.Code != http.StatusForbidden {
		t.Fatalf("Status %d, erwartet 403", rec.Code)
	}
}

func TestEncoderDownloadFile_StreamTokenGiltNicht(t *testing.T) {
	r, _ := setupEncoderDownloads(t, true, map[string]string{encWinExe: "WIN"})
	stream := signStreamToken(testStreamSecret, 7, 42, time.Now().Add(time.Hour).Unix())
	target := "/api/videos/encoder-downloads/file/" + encWinExe + "?dt=" + url.QueryEscape(stream)
	if rec := fetch(r, target, nil); rec.Code != http.StatusForbidden {
		t.Fatalf("Status %d, erwartet 403", rec.Code)
	}
	// Umgekehrt: ein Download-Token öffnet keinen Stream.
	dl := signDownloadToken(testStreamSecret, encWinExe, 42, time.Now().Add(time.Hour).Unix())
	if _, err := verifyStreamToken(testStreamSecret, dl, 7, time.Now().Unix()); err == nil {
		t.Fatal("Download-Token wurde als Stream-Token akzeptiert")
	}
}

func TestEncoderDownloadFile_PathTraversal404(t *testing.T) {
	r, dir := setupEncoderDownloads(t, true, map[string]string{encWinExe: "WIN"})
	_ = os.WriteFile(filepath.Join(filepath.Dir(dir), "geheim.exe"), []byte("x"), 0o644)
	for _, name := range []string{
		"..%2Fgeheim.exe",
		"teamwerk-video-encoder-windows-amd64.sh",
		"geheim.exe",
		"teamwerk-video-encoder-..%2F..%2Fx.exe",
	} {
		tok := signDownloadToken(testStreamSecret, name, 42, time.Now().Add(time.Hour).Unix())
		rec := fetch(r, "/api/videos/encoder-downloads/file/"+name+"?dt="+url.QueryEscape(tok), nil)
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s: Status %d, erwartet 404", name, rec.Code)
		}
	}
	// Gültiger Name, aber Datei fehlt: ebenfalls 404 (nach dem Token).
	tok := signDownloadToken(testStreamSecret, encMacDmg, 42, time.Now().Add(time.Hour).Unix())
	if rec := fetch(r, "/api/videos/encoder-downloads/file/"+encMacDmg+"?dt="+url.QueryEscape(tok), nil); rec.Code != http.StatusNotFound {
		t.Errorf("fehlende Datei: Status %d, erwartet 404", rec.Code)
	}
}

// Ab 1.91 kommt der TeamWERK-VideoEncoder aus einem eigenen Repository, mit Version im Namen;
// die alten Namen bleiben für den Übergang erlaubt.
func TestEncoderDownloads_NeueNamenMitVersion(t *testing.T) {
	r, _ := setupEncoderDownloads(t, true, map[string]string{
		"teamwerk-videoencoder-1.91.0-macos.dmg":                   "MAC",
		"teamwerk-videoencoder-1.91.0-windows-x64.exe":             "WIN",
		"teamwerk-videoencoder-1.91.0-ffmpeg-licenses-windows.zip": "LIC",
		"teamwerk-videoencoder-macos.dmg":                          "ohne Version",
		"teamwerk-videoencoder-1.91.0-macos.dmg.part":              "",
		"teamwerk-videoanalyse-0.3.0-macos-arm64.zip":              "andere App",
	})
	got := map[string]string{}
	for _, f := range getEncoderList(t, r).Files {
		got[f.Name] = f.Platform + "/" + f.Kind
	}
	want := map[string]string{
		"teamwerk-videoencoder-1.91.0-macos.dmg":                   "macos/app",
		"teamwerk-videoencoder-1.91.0-windows-x64.exe":             "windows/app",
		"teamwerk-videoencoder-1.91.0-ffmpeg-licenses-windows.zip": "windows/licenses",
	}
	if len(got) != len(want) {
		t.Fatalf("Liste = %v, erwartet %v", got, want)
	}
	for n, w := range want {
		if got[n] != w {
			t.Errorf("%s: %q, erwartet %q", n, got[n], w)
		}
	}
}
