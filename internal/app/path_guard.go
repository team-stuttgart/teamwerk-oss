package app

import (
	"net/http"
	"path"
	"strings"
)

// rejectNonCanonicalPath weist Requests ab, deren Pfad Dot-Segmente oder
// doppelte Schrägstriche enthält. Präfix-Prüfungen außerhalb des Routers
// (Wartungsmodus: /api/auth/, Aktivitätsprotokoll: /api/) sehen den rohen
// Pfad, chi routet dagegen auf den bereinigten. Ohne diese Sperre lief
// PUT /api/auth/../members/5 im Wartungsmodus durch und /x/../api/… am
// Protokoll vorbei. Legitime Clients senden nie solche Pfade.
func rejectNonCanonicalPath(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isCanonicalPath(r.URL.Path) || (r.URL.RawPath != "" && !isCanonicalPath(r.URL.RawPath)) {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func isCanonicalPath(p string) bool {
	if p == "" || p == "/" {
		return true
	}
	if strings.Contains(strings.ToLower(p), "%2e") || strings.Contains(p, `\`) {
		return false
	}
	c := path.Clean(p)
	if strings.HasSuffix(p, "/") && c != "/" {
		c += "/"
	}
	return c == p
}
