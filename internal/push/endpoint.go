package push

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// pushServiceHosts sind die Push-Dienste der Browser (Chrome/Edge über FCM,
// Firefox, Safari, Windows). Ein Abo darf nur auf diese zeigen: sonst
// registriert jeder Eingeloggte eine interne Adresse (127.0.0.1, Metadaten-
// Dienst, Beta-Instanz) und der Server POSTet bei jeder Benachrichtigung
// dorthin (blinde SSRF).
var pushServiceHosts = []string{
	"fcm.googleapis.com",
	"android.googleapis.com", // Alt-Abos aus der GCM-Zeit
	"push.services.mozilla.com",
	"push.apple.com",
	"notify.windows.com",
}

// ValidEndpoint meldet, ob raw eine https-URL auf einen bekannten Push-Dienst ist.
func ValidEndpoint(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Opaque != "" {
		return false
	}
	if p := u.Port(); p != "" && p != "443" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	for _, h := range pushServiceHosts {
		if host == h || strings.HasSuffix(host, "."+h) {
			return true
		}
	}
	return false
}

// httpClient ersetzt den Default-Client von webpush-go (ohne Timeout): ein
// hängender Push-Dienst hielt sonst die Versand-Goroutine unbegrenzt fest.
// Redirects folgt er nicht, damit ein Abo nicht vom Push-Dienst weggeleitet wird.
var httpClient = &http.Client{
	Timeout: 10 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error {
		return errors.New("push: redirect not followed")
	},
}
