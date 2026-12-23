package videos

import (
	"encoding/json"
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

const swZip = "spielwerk-0.9.0-macos-arm64.zip"

func setupSpielwerkDownloads(t *testing.T, withClaims bool, files map[string]string) http.Handler {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	h := NewHandler(nil, nil, &appconfig.Config{VideoStreamSecret: testStreamSecret, SpielwerkDir: dir})
	r := chi.NewRouter()
	r.Get("/api/spielwerk/downloads/file/{name}", h.SpielwerkDownloadFile)
	r.Group(func(r chi.Router) {
		if withClaims {
			r.Use(func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
					next.ServeHTTP(w, req.WithContext(auth.ContextWithClaims(req.Context(), &auth.Claims{UserID: 42})))
				})
			})
		}
		r.Get("/api/spielwerk/downloads", h.SpielwerkDownloads)
	})
	return r
}

type spielwerkList struct {
	Version string              `json:"version"`
	Files   []SpielwerkDownload `json:"files"`
}

func getSpielwerkList(t *testing.T, r http.Handler) spielwerkList {
	t.Helper()
	rec := fetch(r, "/api/spielwerk/downloads", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("Liste: Status %d", rec.Code)
	}
	var l spielwerkList
	if err := json.Unmarshal(rec.Body.Bytes(), &l); err != nil {
		t.Fatal(err)
	}
	return l
}

func TestSpielwerkDownloads_Liste(t *testing.T) {
	r := setupSpielwerkDownloads(t, true, map[string]string{swZip: "app", "VERSION": "v0.9.0\n", "notes.txt": "x"})
	l := getSpielwerkList(t, r)
	if l.Version != "v0.9.0" || len(l.Files) != 1 {
		t.Fatalf("Liste = %+v", l)
	}
	f := l.Files[0]
	if f.Name != swZip || f.Platform != "macos-arm64" || f.Size != 3 || !strings.Contains(f.URL, "dt=") {
		t.Errorf("Eintrag = %+v", f)
	}
	rec := fetch(r, f.URL, nil)
	if rec.Code != http.StatusOK || rec.Body.String() != "app" {
		t.Fatalf("Datei: %d %q", rec.Code, rec.Body.String())
	}
	if !strings.HasPrefix(rec.Header().Get("Content-Disposition"), "attachment") {
		t.Errorf("Content-Disposition = %q", rec.Header().Get("Content-Disposition"))
	}
	if rec := fetch(r, f.URL, map[string]string{"Range": "bytes=1-"}); rec.Code != http.StatusPartialContent || rec.Body.String() != "pp" {
		t.Errorf("Range: %d %q", rec.Code, rec.Body.String())
	}
}

func TestSpielwerkDownloads_Plattformen(t *testing.T) {
	r := setupSpielwerkDownloads(t, true, map[string]string{
		swZip:                              "a",
		"spielwerk-0.9.0-macos-x64.zip":    "b",
		"spielwerk-0.9.0-windows-x64.zip":  "c",
		"spielwerk-0.9.0-windows-x64.dmg":  "d", // Windows nur als ZIP
		"spielwerk-0.9.0-macos-arm32.zip":  "e",
		"spielwerk-0.9.0-linux-x64.tar.gz": "f",
	})
	l := getSpielwerkList(t, r)
	got := map[string]string{}
	for _, f := range l.Files {
		got[f.Name] = f.Platform
	}
	want := map[string]string{
		swZip:                             "macos-arm64",
		"spielwerk-0.9.0-macos-x64.zip":   "macos-x64",
		"spielwerk-0.9.0-windows-x64.zip": "windows-x64",
	}
	if len(got) != len(want) {
		t.Fatalf("Liste = %v, erwartet %v", got, want)
	}
	for name, p := range want {
		if got[name] != p {
			t.Errorf("%s: Plattform %q, erwartet %q", name, got[name], p)
		}
	}
}

func TestSpielwerkDownloads_OhneLogin401(t *testing.T) {
	r := setupSpielwerkDownloads(t, false, map[string]string{swZip: "app"})
	if rec := fetch(r, "/api/spielwerk/downloads", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("Status %d, erwartet 401", rec.Code)
	}
}

func TestSpielwerkDownloadFile_Token(t *testing.T) {
	other := "spielwerk-0.8.0-macos-arm64.zip"
	r := setupSpielwerkDownloads(t, true, map[string]string{swZip: "app", other: "alt"})
	exp := time.Now().Add(time.Hour).Unix()
	base := "/api/spielwerk/downloads/file/" + swZip + "?dt="
	cases := map[string]string{
		"ohne Token":      "/api/spielwerk/downloads/file/" + swZip,
		"manipuliert":     base + "abc.def",
		"abgelaufen":      base + url.QueryEscape(signPurposeToken(spielwerkTokenPurpose, testStreamSecret, swZip, 42, time.Now().Add(-time.Minute).Unix())),
		"andere Datei":    base + url.QueryEscape(signPurposeToken(spielwerkTokenPurpose, testStreamSecret, other, 42, exp)),
		"Encoder-Token":   base + url.QueryEscape(signDownloadToken(testStreamSecret, swZip, 42, exp)),
		"Stream-Token":    base + url.QueryEscape(signStreamToken(testStreamSecret, 1, 42, exp)),
		"falsches Secret": base + url.QueryEscape(signPurposeToken(spielwerkTokenPurpose, "anders", swZip, 42, exp)),
	}
	for name, target := range cases {
		t.Run(name, func(t *testing.T) {
			if rec := fetch(r, target, nil); rec.Code != http.StatusForbidden {
				t.Errorf("Status %d, erwartet 403", rec.Code)
			}
		})
	}
	// Ein SpielWERK-Token öffnet keinen Encoder-Download.
	if _, err := verifyDownloadToken(testStreamSecret, signPurposeToken(spielwerkTokenPurpose, testStreamSecret, swZip, 42, exp), swZip, time.Now().Unix()); err == nil {
		t.Errorf("SpielWERK-Token als Encoder-Token angenommen")
	}
	for _, name := range []string{"..%2Fetc%2Fpasswd", "spielwerk-0.9.0-macos-arm64.exe", "teamwerk-video-encoder-macos.dmg", "spielwerk-0.9.0-windows.zip", "spielwerk-0.9.0-windows-x64.exe"} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/spielwerk/downloads/file/"+name+"?dt=x", nil))
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s: Status %d, erwartet 404", name, rec.Code)
		}
	}
}

// Ab 0.3.0 heißt die App TeamWERK-VideoAnalyse; die alten Namen bleiben für den Übergang erlaubt.
func TestSpielwerkDownloads_NeuerName(t *testing.T) {
	r := setupSpielwerkDownloads(t, true, map[string]string{
		"teamwerk-videoanalyse-0.3.0-macos-arm64.zip": "a",
		"teamwerk-videoanalyse-0.3.0-macos-x64.zip":   "b",
		"teamwerk-videoanalyse-0.3.0-windows-x64.zip": "c",
		"teamwerk-videoanalyse-0.3.0-windows-x64.dmg": "d",
		"teamwerk-videoencoder-1.91.0-macos.dmg":      "e",
	})
	got := map[string]string{}
	for _, f := range getSpielwerkList(t, r).Files {
		got[f.Name] = f.Platform
	}
	want := map[string]string{
		"teamwerk-videoanalyse-0.3.0-macos-arm64.zip": "macos-arm64",
		"teamwerk-videoanalyse-0.3.0-macos-x64.zip":   "macos-x64",
		"teamwerk-videoanalyse-0.3.0-windows-x64.zip": "windows-x64",
	}
	if len(got) != len(want) {
		t.Fatalf("Liste = %v, erwartet %v", got, want)
	}
	for n, p := range want {
		if got[n] != p {
			t.Errorf("%s: Plattform %q, erwartet %q", n, got[n], p)
		}
	}
}
