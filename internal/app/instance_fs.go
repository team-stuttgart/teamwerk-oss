package app

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"html"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// InstanceOptions beschreibt, wie die eingebettete SPA für diese Instanz
// angepasst wird — ohne Neubau des Frontends.
type InstanceOptions struct {
	// ClubName erscheint im Tab-Titel und in der Beschreibung des PWA-Manifests.
	ClubName string
	// AssetsDir (INSTANCE_ASSETS_DIR) enthält optionale Ersatzdateien:
	// logo.svg, icons/*.png und theme.css (überschreibt --color-brand-*).
	AssetsDir string
}

// instanceAssetAllowed sind die Pfade, die eine Instanz ersetzen darf. Bewusst
// eng: kein JS, kein HTML — eine Instanz ändert Erscheinungsbild, nicht Code.
func instanceAssetAllowed(rel string) bool {
	switch {
	case rel == "logo.svg", rel == "theme.css":
		return true
	case strings.HasPrefix(rel, "icons/") && strings.HasSuffix(rel, ".png") && !strings.Contains(rel[len("icons/"):], "/"):
		return true
	}
	return false
}

// WithInstance liefert ein FS, in dem index.html und manifest.webmanifest den
// Vereinsnamen tragen und die Ersatzdateien aus AssetsDir die eingebauten
// verdecken. Der zweite Rückgabewert ändert sich mit jedem Inhalt, der nicht
// aus dem Build stammt (für die ETag-Saat).
func WithInstance(static fs.FS, opts InstanceOptions) (fs.FS, string) {
	files := map[string][]byte{}
	if opts.AssetsDir != "" {
		_ = filepath.WalkDir(opts.AssetsDir, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			rel, err := filepath.Rel(opts.AssetsDir, p)
			if err != nil {
				return nil
			}
			rel = filepath.ToSlash(rel)
			if !instanceAssetAllowed(rel) {
				slog.Warn("INSTANCE_ASSETS_DIR: Datei ignoriert (nicht ersetzbar)", "file", rel)
				return nil
			}
			data, err := os.ReadFile(p)
			if err != nil {
				slog.Warn("INSTANCE_ASSETS_DIR: Datei nicht lesbar", "file", rel, "error", err)
				return nil
			}
			files[rel] = data
			return nil
		})
	}

	if data, err := fs.ReadFile(static, "index.html"); err == nil {
		files["index.html"] = patchIndexHTML(data, opts.ClubName, files["theme.css"] != nil)
	}
	if data, err := fs.ReadFile(static, "manifest.webmanifest"); err == nil {
		if patched, err := patchManifest(data, opts.ClubName); err == nil {
			files["manifest.webmanifest"] = patched
		}
	}

	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	h := sha256.New()
	for _, n := range names {
		fmt.Fprintf(h, "%s\x00%x\x00", n, sha256.Sum256(files[n]))
	}
	return overlayFS{base: static, files: files}, fmt.Sprintf("%x", h.Sum(nil)[:4])
}

// patchIndexHTML setzt den Vereinsnamen in den Titel und bindet theme.css nach
// dem gebauten Stylesheet ein, damit dessen Variablen gewinnen.
func patchIndexHTML(data []byte, clubName string, withTheme bool) []byte {
	if clubName != "" {
		data = bytes.Replace(data, []byte("<title>TeamWERK</title>"),
			[]byte("<title>TeamWERK – "+html.EscapeString(clubName)+"</title>"), 1)
	}
	if withTheme {
		data = bytes.Replace(data, []byte("</head>"),
			[]byte(`<link rel="stylesheet" href="/theme.css" />`+"\n  </head>"), 1)
	}
	return data
}

// patchManifest setzt die Beschreibung des PWA-Manifests auf den Verein.
func patchManifest(data []byte, clubName string) ([]byte, error) {
	if clubName == "" {
		return data, nil
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	m["description"] = clubName + " – Verwaltungsplattform"
	return json.Marshal(m)
}
