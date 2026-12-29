package app

import (
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func serveThroughSecurityHeaders(t *testing.T, hsts bool) http.Header {
	t.Helper()
	return serveWithAnalytics(t, hsts, "")
}

func serveWithAnalytics(t *testing.T, hsts bool, analyticsOrigin string) http.Header {
	t.Helper()
	h := securityHeaders(hsts, analyticsOrigin, false)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/healthz", nil))
	return rec.Result().Header
}

// B-4: alle Härtungsheader sind auf der Antwort vorhanden.
func TestSecurityHeaders_Present(t *testing.T) {
	hdr := serveThroughSecurityHeaders(t, false)

	if got := hdr.Get("X-Frame-Options"); got != "DENY" {
		t.Errorf("X-Frame-Options: erwartet DENY, bekam %q", got)
	}
	if got := hdr.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options: erwartet nosniff, bekam %q", got)
	}
	if got := hdr.Get("Referrer-Policy"); got == "" {
		t.Error("Referrer-Policy fehlt")
	}
	csp := hdr.Get("Content-Security-Policy")
	if !strings.Contains(csp, "frame-ancestors 'none'") {
		t.Errorf("CSP ohne frame-ancestors 'none': %q", csp)
	}
	if !strings.Contains(csp, "default-src 'self'") || !strings.Contains(csp, "object-src 'none'") || !strings.Contains(csp, "base-uri 'self'") {
		t.Errorf("CSP unvollständig: %q", csp)
	}
}

// B-4: HSTS wird nur bei aktivem Flag gesetzt, dann mit exaktem Wert
// (2 Jahre, includeSubDomains; kein preload, siehe design.md Entscheidung 5).
func TestSecurityHeaders_HSTSGated(t *testing.T) {
	if got := serveThroughSecurityHeaders(t, false).Get("Strict-Transport-Security"); got != "" {
		t.Errorf("HSTS sollte ohne Flag fehlen, war %q", got)
	}
	const wantHSTS = "max-age=63072000; includeSubDomains"
	if got := serveThroughSecurityHeaders(t, true).Get("Strict-Transport-Security"); got != wantHSTS {
		t.Errorf("HSTS mit Flag: erwartet %q, bekam %q", wantHSTS, got)
	}
}

// Das Google-Cast-Sender-SDK wird von www.gstatic.com geladen (web/src/lib/cast.ts).
// Fehlt der Ursprung in script-src, scheitert das SDK still und Chromecast ist
// in keinem Browser nutzbar.
func TestSecurityHeaders_CSPErlaubtCastSDK(t *testing.T) {
	csp := serveThroughSecurityHeaders(t, false).Get("Content-Security-Policy")
	for _, directive := range strings.Split(csp, ";") {
		fields := strings.Fields(directive)
		if len(fields) > 0 && fields[0] == "script-src" {
			for _, src := range fields[1:] {
				if src == "https://www.gstatic.com/cv/js/sender/" {
					return
				}
			}
			t.Fatalf("script-src ohne Cast-SDK-Pfad: %q", directive)
		}
	}
	t.Fatalf("CSP ohne script-src: %q", csp)
}

// nginx setzt die CSP als zweite Schicht. Zwei CSP-Header wirken im Browser als
// Schnittmenge — weicht nginx ab, blockt es, was die Go-Middleware erlaubt.
// Die nginx-Vorlagen tragen den Analytics-Host als Platzhalter ${ANALYTICS_SRC}
// (deploy/render-config.sh setzt " <Origin>" oder nichts ein); gerendert muss
// die CSP in beiden Fällen der der Go-Middleware entsprechen.
func TestSecurityHeaders_NginxCSPDeckungsgleich(t *testing.T) {
	// Die Beta-Vorlage läuft mit demselben Binary und braucht dieselbe CSP.
	re := regexp.MustCompile(`add_header Content-Security-Policy "([^"]*)" always;`)
	for _, name := range []string{"nginx-teamwerk.conf.example", "nginx-teamwerk-beta.conf.example"} {
		conf, err := os.ReadFile("../../deploy/" + name)
		if err != nil {
			t.Fatalf("nginx-Vorlage lesen: %v", err)
		}
		m := re.FindStringSubmatch(string(conf))
		if m == nil {
			t.Fatalf("deploy/%s setzt keine CSP", name)
		}
		for _, origin := range []string{"", "https://analytics.example.org"} {
			src := ""
			if origin != "" {
				src = " " + origin
			}
			if got := strings.ReplaceAll(m[1], "${ANALYTICS_SRC}", src); got != contentSecurityPolicy(origin) {
				t.Errorf("CSP in deploy/%s weicht mit Analytics %q von contentSecurityPolicy ab:\n%s\n%s",
					name, origin, got, contentSecurityPolicy(origin))
			}
		}
	}
}

// Ohne konfigurierte Analytics steht kein Fremd-Host in der CSP (außer den
// festen Ursprüngen für das Cast-SDK).
func TestSecurityHeaders_OhneAnalyticsKeinFremdhost(t *testing.T) {
	csp := serveWithAnalytics(t, false, "").Get("Content-Security-Policy")
	allowed := map[string]bool{
		"https://www.gstatic.com/cv/js/sender/": true, "https://www.gstatic.com/cast/sdk/": true, "https://www.gstatic.com/eureka/clank/": true,
	}
	for _, f := range strings.Fields(strings.ReplaceAll(csp, ";", " ")) {
		if strings.HasPrefix(f, "https://") && !allowed[f] {
			t.Errorf("Fremd-Host %q in CSP ohne Analytics: %q", f, csp)
		}
	}
}

// Mit Analytics erlaubt die CSP genau diesen Host für Skript, Bild und Beacon.
func TestSecurityHeaders_MitAnalyticsHostErlaubt(t *testing.T) {
	const origin = "https://analytics.example.org"
	csp := serveWithAnalytics(t, false, origin).Get("Content-Security-Policy")
	for _, want := range []string{"script-src", "img-src", "connect-src"} {
		found := false
		for _, directive := range strings.Split(csp, ";") {
			fields := strings.Fields(directive)
			if len(fields) > 0 && fields[0] == want {
				for _, src := range fields[1:] {
					if src == origin {
						found = true
					}
				}
			}
		}
		if !found {
			t.Errorf("%s ohne %s: %q", want, origin, csp)
		}
	}
}

// Mit CHAT_E2EE=on darf kein Fremdskript laufen: es könnte entschlüsselte Chats lesen.
func TestSecurityHeaders_NurEigeneSkripteBeiE2EE(t *testing.T) {
	h := securityHeaders(false, "https://analytics.example.org", true)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	csp := rec.Header().Get("Content-Security-Policy")
	if !strings.Contains(csp, "script-src 'self' 'wasm-unsafe-eval';") || strings.Contains(csp, "https://") {
		t.Errorf("CSP erlaubt Fremdquellen: %s", csp)
	}
}
