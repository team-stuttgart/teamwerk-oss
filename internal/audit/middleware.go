package audit

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/httpx"
)

// Route ist das Routen-Muster der Einsicht; ihr Abruf wird immer protokolliert.
const Route = "/api/admin/audit-log"

// confidential sind Routen, die nie im Protokoll stehen: eine Chat-Meldung darf
// auch einem gemeldeten Admin nicht verraten, dass und von wem sie kam.
var confidential = map[string]bool{
	"/api/chat/messages/{id}/report":            true,
	"/api/chat/messages/{id}/report-recipients": true,
}

// Middleware vergibt jedem Request eine Request-ID (Header X-Request-ID,
// Context für httpx) und protokolliert nach der Antwort, was die Filterregel
// verlangt. Sie sitzt außen in der Kette, damit sie auch Requests sieht, die
// Wartungsmodus, Rate-Limit oder Auth abweisen — deshalb liest sie die Claims
// selbst aus dem Bearer-Header (wie settings.MaintenanceMiddleware).
func Middleware(l *Log, jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !strings.HasPrefix(r.URL.Path, "/api/") {
				next.ServeHTTP(w, r)
				return
			}
			reqID := newRequestID()
			w.Header().Set("X-Request-ID", reqID)
			r = r.WithContext(httpx.WithRequestID(r.Context(), reqID))
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			start := time.Now()

			// defer statt Code nach ServeHTTP: auch ein Panic (den health.Recoverer
			// weiter außen als 500 beantwortet) hinterlässt einen Eintrag. Kein
			// recover hier — der Recoverer soll den ursprünglichen Stack loggen.
			completed := false
			defer func() {
				status := ww.Status()
				switch {
				case !completed:
					status = http.StatusInternalServerError
				case status == 0:
					status = http.StatusOK
				}
				l.record(r, jwtSecret, reqID, status, start)
			}()
			next.ServeHTTP(ww, r)
			completed = true
		})
	}
}

func (l *Log) record(r *http.Request, jwtSecret, reqID string, status int, start time.Time) {
	if !l.Enabled() {
		return
	}
	rctx := chi.RouteContext(r.Context())
	route := ""
	if rctx != nil {
		route = rctx.RoutePattern()
	}
	if !shouldRecord(r.Method, route, status) {
		return
	}
	if route == "" || route == "/*" {
		// Kein Treffer im Routenbaum: den Rohpfad nicht speichern (kann Tokens tragen).
		route = "-"
	}
	e := Entry{
		TS:         time.Now().UTC().Format(tsLayout),
		Method:     r.Method,
		Route:      route,
		Params:     numericParams(rctx),
		Status:     status,
		DurationMS: time.Since(start).Milliseconds(),
		RequestID:  reqID,
	}
	if claims := bearerClaims(r, jwtSecret); claims != nil {
		uid := claims.UserID
		e.UserID = &uid
		e.ImpersonatedBy = claims.ImpersonatedBy
	}
	l.Record(e)
}

// shouldRecord: Mutationen immer; Lesezugriffe nur bei Fehler außer 401
// (abgelaufenes Access-Token ist Teil des normalen Refresh-Ablaufs); die
// Einsicht in das Protokoll immer.
func shouldRecord(method, route string, status int) bool {
	if confidential[route] {
		return false
	}
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	}
	if route == Route {
		return true
	}
	if status >= 500 {
		return true
	}
	return status >= 400 && status != http.StatusUnauthorized
}

// numericParams liefert nur Pfadparameter mit rein numerischem Wert als
// "key=value,…" — Tokens, Dateinamen und Wildcards fallen ohne Pflegeliste heraus.
func numericParams(rctx *chi.Context) string {
	if rctx == nil {
		return ""
	}
	parts := []string{}
	for i, k := range rctx.URLParams.Keys {
		if k == "*" || i >= len(rctx.URLParams.Values) {
			continue
		}
		v := rctx.URLParams.Values[i]
		if v == "" || len(v) > 18 {
			continue
		}
		if _, err := strconv.ParseUint(v, 10, 64); err != nil {
			continue
		}
		parts = append(parts, k+"="+v)
	}
	return strings.Join(parts, ",")
}

func bearerClaims(r *http.Request, jwtSecret string) *auth.Claims {
	header := r.Header.Get("Authorization")
	if !strings.HasPrefix(header, "Bearer ") {
		return nil
	}
	claims, err := auth.ParseAccessToken(jwtSecret, strings.TrimPrefix(header, "Bearer "))
	if err != nil {
		return nil
	}
	return claims
}

func newRequestID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 16)
	}
	return hex.EncodeToString(b)
}
