package app

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/go-chi/chi/v5/middleware"
)

// redactedQueryKeys tragen Geheimnisse (Download-, Stream-, Reset- und
// Einladungs-Tokens) oder personenbezogene Suchbegriffe. Sie landeten mit
// chi's Logger (volle RequestURI) im Journal.
var redactedQueryKeys = map[string]bool{"token": true, "st": true, "dt": true, "search": true, "q": true}

// redactedPathPrefixes: das Pfadsegment danach ist ein Token.
var redactedPathPrefixes = []string{"/api/calendar/feed/"}

type origRequestKey struct{}

// RedactedLogger ist middleware.Logger, der Tokens und Suchbegriffe aus der
// geloggten URI entfernt. Der Handler bekommt den unveränderten Request.
func RedactedLogger(next http.Handler) http.Handler {
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		orig, _ := r.Context().Value(origRequestKey{}).(*http.Request)
		if orig == nil {
			next.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, orig.WithContext(r.Context()))
	})
	logger := middleware.Logger(inner)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		shown := r.Clone(context.WithValue(r.Context(), origRequestKey{}, r))
		shown.URL.RawQuery = redactQuery(r.URL.RawQuery)
		shown.URL.Path = redactPath(r.URL.Path)
		shown.URL.RawPath = ""
		shown.RequestURI = shown.URL.RequestURI()
		logger.ServeHTTP(w, shown)
	})
}

func redactQuery(raw string) string {
	if raw == "" {
		return ""
	}
	q, err := url.ParseQuery(raw)
	if err != nil {
		return "redacted"
	}
	for k := range q {
		if redactedQueryKeys[strings.ToLower(k)] {
			q[k] = []string{"redacted"}
		}
	}
	return q.Encode()
}

func redactPath(p string) string {
	for _, prefix := range redactedPathPrefixes {
		if strings.HasPrefix(p, prefix) {
			return prefix + "redacted"
		}
	}
	return p
}
