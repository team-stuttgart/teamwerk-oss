package app

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func spaFixture() fstest.MapFS {
	return fstest.MapFS{
		"index.html":           {Data: []byte("<html><head><title>TeamWERK</title></head><body></body></html>")},
		"manifest.webmanifest": {Data: []byte(`{"name":"TeamWERK","description":"TeamWERK – Vereinsverwaltung"}`)},
		"logo.svg":             {Data: []byte("<svg>neutral</svg>")},
		"icons/icon-192.png":   {Data: []byte("neutral-png")},
	}
}

func read(t *testing.T, f fs.FS, name string) string {
	t.Helper()
	b, err := fs.ReadFile(f, name)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return string(b)
}

func TestWithInstance_TitelUndManifest(t *testing.T) {
	f, _ := WithInstance(spaFixture(), InstanceOptions{ClubName: "SV Musterstadt <e. V.>"})
	if got := read(t, f, "index.html"); !strings.Contains(got, "<title>TeamWERK – SV Musterstadt &lt;e. V.&gt;</title>") {
		t.Errorf("Titel nicht gesetzt/escaped: %s", got)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(read(t, f, "manifest.webmanifest")), &m); err != nil {
		t.Fatal(err)
	}
	if m["description"] != "SV Musterstadt <e. V.> – Verwaltungsplattform" || m["name"] != "TeamWERK" {
		t.Errorf("Manifest = %v", m)
	}
	if strings.Contains(read(t, f, "index.html"), "theme.css") {
		t.Error("theme.css eingebunden, obwohl keine vorhanden ist")
	}
}

// Instanz-Farben ohne Rebuild: theme.css aus INSTANCE_ASSETS_DIR wird nach dem
// gebauten Stylesheet eingebunden; Logo und Icons ersetzen die eingebauten.
func TestWithInstance_AssetsUndTheme(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, content string) {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("theme.css", ":root { --color-brand-accent: #00AAFF; }")
	write("logo.svg", "<svg>verein</svg>")
	write("icons/icon-192.png", "verein-png")
	write("index.html", "<script>evil()</script>") // nicht ersetzbar
	write("icons/sub/x.png", "x")                  // nicht ersetzbar

	base := spaFixture()
	f, seedWith := WithInstance(base, InstanceOptions{AssetsDir: dir})
	if got := read(t, f, "theme.css"); !strings.Contains(got, "--color-brand-accent: #00AAFF") {
		t.Errorf("theme.css = %q", got)
	}
	idx := read(t, f, "index.html")
	if !strings.Contains(idx, `<link rel="stylesheet" href="/theme.css" />`) || strings.Contains(idx, "evil") {
		t.Errorf("index.html = %s", idx)
	}
	if read(t, f, "logo.svg") != "<svg>verein</svg>" || read(t, f, "icons/icon-192.png") != "verein-png" {
		t.Error("Logo/Icon nicht ersetzt")
	}
	if _, err := fs.Stat(f, "icons/sub/x.png"); err == nil {
		t.Error("nicht erlaubter Pfad ausgeliefert")
	}
	_, seedWithout := WithInstance(base, InstanceOptions{})
	if seedWith == seedWithout {
		t.Error("ETag-Saat ändert sich nicht mit den Instanz-Dateien")
	}
}
