package app

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5/middleware"
)

// Tokens aus Query und Pfad dürfen nicht ins Request-Log, der Handler sieht
// den Request aber unverändert.
func TestRedactedLogger(t *testing.T) {
	var buf bytes.Buffer
	old := middleware.DefaultLogger
	middleware.DefaultLogger = middleware.RequestLogger(&middleware.DefaultLogFormatter{Logger: log.New(&buf, "", 0), NoColor: true})
	t.Cleanup(func() { middleware.DefaultLogger = old })

	var seenToken, seenPath string
	h := RedactedLogger(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenToken = r.URL.Query().Get("token")
		seenPath = r.URL.Path
	}))
	for _, u := range []string{"/api/files/7/download?token=SECRET1", "/api/calendar/feed/SECRET2", "/api/members?search=Mustermann&limit=50"} {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, u, nil))
	}
	logged := buf.String()
	for _, secret := range []string{"SECRET1", "SECRET2", "Mustermann"} {
		if strings.Contains(logged, secret) {
			t.Errorf("Log enthält %q: %s", secret, logged)
		}
	}
	if !strings.Contains(logged, "limit=50") {
		t.Errorf("harmlose Parameter sollen erhalten bleiben: %s", logged)
	}
	if seenPath != "/api/members" || seenToken != "" {
		t.Errorf("Handler sah veränderten Request: path=%q", seenPath)
	}
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/api/files/7/download?token=SECRET1", nil))
	if seenToken != "SECRET1" {
		t.Errorf("Handler muss den echten Token sehen, sah %q", seenToken)
	}
}
