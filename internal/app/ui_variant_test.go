package app

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func uiVariantTestFS() fstest.MapFS {
	fsys := spaTestFS()
	fsys["index.html"] = &fstest.MapFile{Data: []byte(`<!doctype html><html lang="de"><body></body></html>`)}
	fsys["benutzerhandbuch.html"] = &fstest.MapFile{Data: []byte(`<!DOCTYPE html><html lang="de"></html>`)}
	return fsys
}

func getBody(t *testing.T, h http.Handler, path string) (int, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	body, _ := io.ReadAll(rec.Body)
	return rec.Code, string(body)
}

// Beta (UI_VARIANT=eckfahne): SPA-Hülle, SPA-Fallback und Benutzerhandbuch
// tragen data-ui, andere Dateien bleiben unverändert.
func TestUIVariant_Eckfahne(t *testing.T) {
	static, variant := WithUIVariant(uiVariantTestFS(), "eckfahne")
	if variant != "eckfahne" {
		t.Fatalf("variant = %q", variant)
	}
	h := spaFallback(static, "hash-eckfahne")
	for _, path := range []string{"/", "/termine/12", "/benutzerhandbuch.html"} {
		code, body := getBody(t, h, path)
		if code != http.StatusOK || !strings.Contains(body, `<html data-ui="eckfahne" lang="de">`) {
			t.Errorf("%s: %d %q — data-ui fehlt", path, code, body)
		}
	}
	if _, body := getBody(t, h, "/sw.js"); body != "// service worker" {
		t.Errorf("sw.js verändert: %q", body)
	}
}

// Beta (UI_VARIANT=matchday): wie die Eckfahne, nur mit anderem Wert.
func TestUIVariant_Matchday(t *testing.T) {
	static, variant := WithUIVariant(uiVariantTestFS(), "matchday")
	if variant != "matchday" {
		t.Fatalf("variant = %q", variant)
	}
	h := spaFallback(static, "hash-matchday")
	for _, path := range []string{"/", "/termine/12", "/benutzerhandbuch.html"} {
		code, body := getBody(t, h, path)
		if code != http.StatusOK || !strings.Contains(body, `<html data-ui="matchday" lang="de">`) {
			t.Errorf("%s: %d %q — data-ui fehlt", path, code, body)
		}
	}
}

// Prod (leer) und Tippfehler: index.html bleibt byte-gleich, kein data-ui.
func TestUIVariant_KlassischOhneOderMitUnbekanntemWert(t *testing.T) {
	for _, v := range []string{"", "eckfane"} {
		static, variant := WithUIVariant(uiVariantTestFS(), v)
		if variant != "" {
			t.Errorf("%q: variant = %q, want leer", v, variant)
		}
		_, body := getBody(t, spaFallback(static, "hash"), "/")
		if strings.Contains(body, "data-ui") {
			t.Errorf("%q: data-ui gesetzt: %q", v, body)
		}
	}
}
