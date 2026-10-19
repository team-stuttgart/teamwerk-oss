package app

import (
	"bytes"
	"io/fs"
	"log/slog"
	"time"
)

// uiVariants sind die bekannten Oberflächen-Varianten. Das Frontend schaltet
// über [data-ui="…"] in index.css um; ohne Attribut gilt das klassische Design.
var uiVariants = map[string]bool{"eckfahne": true, "matchday": true}

// uiVariantPages bekommen das data-ui-Attribut: die SPA-Hülle (index.html,
// auch Ziel des SPA-Fallbacks) und das statische Benutzerhandbuch.
var uiVariantPages = []string{"index.html", "benutzerhandbuch.html"}

// WithUIVariant liefert ein FS, dessen HTML-Seiten <html data-ui="variant">
// tragen, und die tatsächlich wirksame Variante. Leere oder unbekannte Werte
// lassen static unverändert (unbekannte mit Warnung) — ein Tippfehler in der
// Env darf Prod nicht verändern.
func WithUIVariant(static fs.FS, variant string) (fs.FS, string) {
	if variant == "" {
		return static, ""
	}
	if !uiVariants[variant] {
		slog.Warn("UI_VARIANT unbekannt, klassisches Design aktiv", "ui_variant", variant)
		return static, ""
	}
	patched := map[string][]byte{}
	for _, name := range uiVariantPages {
		data, err := fs.ReadFile(static, name)
		if err != nil {
			continue
		}
		patched[name] = bytes.Replace(data, []byte("<html"), []byte(`<html data-ui="`+variant+`"`), 1)
	}
	return overlayFS{base: static, files: patched}, variant
}

// overlayFS ersetzt einzelne Dateien eines FS durch Inhalte im Speicher.
type overlayFS struct {
	base  fs.FS
	files map[string][]byte
}

func (o overlayFS) Open(name string) (fs.File, error) {
	data, ok := o.files[name]
	if !ok {
		return o.base.Open(name)
	}
	return &memFile{Reader: bytes.NewReader(data), name: name, size: int64(len(data))}, nil
}

// memFile erfüllt fs.File und io.Seeker (http.FileServer braucht Seek für
// Range-Anfragen und die Längenbestimmung).
type memFile struct {
	*bytes.Reader
	name string
	size int64
}

func (f *memFile) Stat() (fs.FileInfo, error) { return f, nil }
func (f *memFile) Close() error               { return nil }

func (f *memFile) Name() string       { return f.name }
func (f *memFile) Size() int64        { return f.size }
func (f *memFile) Mode() fs.FileMode  { return 0o444 }
func (f *memFile) ModTime() time.Time { return time.Time{} }
func (f *memFile) IsDir() bool        { return false }
func (f *memFile) Sys() any           { return nil }
