package auth

import (
	"context"
	"database/sql"
	"net/http"
	"strings"
	"time"

	"github.com/team-stuttgart/teamwerk-oss/internal/policy"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
)

type contextKey string

const claimsKey contextKey = "claims"

func Middleware(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var tokenStr string
			if header := r.Header.Get("Authorization"); strings.HasPrefix(header, "Bearer ") {
				tokenStr = strings.TrimPrefix(header, "Bearer ")
			}
			if tokenStr == "" {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			claims, err := ParseAccessToken(secret, tokenStr)
			if err != nil {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			if claims.PasswordChangeRequired && !passwordChangeAllowed(r) {
				writeCode(w, http.StatusForbidden, "password_change_required")
				return
			}
			ctx := context.WithValue(r.Context(), claimsKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// CookieMiddleware authenticates SSE endpoints via the HttpOnly refresh-token cookie.
// It validates the cookie against the database and sets minimal Claims in the context.
// Use exclusively for the /api/events endpoint — never for regular API routes.
func CookieMiddleware(db *sql.DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie("refresh_token")
			if err != nil {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			tokenHash := HashToken(cookie.Value)
			var userID int
			var email, role string
			var expiresAt time.Time
			var adminUntil sql.NullTime
			err = db.QueryRowContext(r.Context(),
				`SELECT u.id, u.email, u.role, rt.expires_at, rt.admin_until
				 FROM refresh_tokens rt JOIN users u ON u.id = rt.user_id
				 WHERE rt.token_hash = ?`, tokenHash,
			).Scan(&userID, &email, &role, &expiresAt, &adminUntil)
			if err != nil || time.Now().After(expiresAt) {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			// Aktive Rolle wie im Access-Token: admin nur bei angenommener,
			// noch gültiger Admin-Rolle dieser Sitzung (admin-rolle-auf-zeit).
			adm := adminSession{Can: role == RoleAdmin}
			if adminUntil.Valid {
				adm.Until = adminUntil.Time
			}
			claims := &Claims{UserID: userID, Email: email, Role: adm.role(time.Now()), CanAdmin: adm.Can}
			ctx := context.WithValue(r.Context(), claimsKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRole gates access by system role (admin|standard). Use with
// the explicit set of allowed roles — RoleAdmin does NOT fall through automatically,
// hierarchy is expressed at the call site (e.g. RequireRole(RoleAdmin)).
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	allowed := make(map[string]bool, len(roles))
	for _, r := range roles {
		allowed[r] = true
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := ClaimsFromCtx(r.Context())
			if claims == nil || !allowed[claims.Role] {
				// Admin-Rolle auf Zeit: ein Konto, das die Rolle annehmen darf,
				// erfährt, dass es nur noch das Passwort braucht.
				if claims != nil && claims.CanAdmin && claims.ImpersonatedBy == nil && allowed[RoleAdmin] {
					writeCode(w, http.StatusForbidden, CodeAdminRoleRequired)
					return
				}
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// Perm ist eine Block-Stufe für RequireAnyPermission.
type Perm struct {
	Block rights.Block
	Level rights.Level
}

// RequirePermission lässt durch, wer die Stufe am Block vereinsweit oder für
// irgendeine Mannschaft trägt (policy.CanAny). Für Routen, deren Handler die
// Mannschaft am Objekt prüft. Admins kommen immer durch.
func RequirePermission(b rights.Block, l rights.Level) func(http.Handler) http.Handler {
	return requireGrant(func(p *policy.Principal) bool { return policy.CanAny(p, b, l) })
}

// RequireClubPermission lässt nur vereinsweite Stufen durch (policy.Can). Für
// Routen ohne Mannschaftsbezug am Objekt — eine mannschaftsgebundene Funktion
// darf dort nichts, auch wenn der Block mannschaftsfähig ist.
func RequireClubPermission(b rights.Block, l rights.Level) func(http.Handler) http.Handler {
	return requireGrant(func(p *policy.Principal) bool { return policy.Can(p, b, l) })
}

// RequireAnyPermission lässt durch, wer mindestens eine der Stufen trägt (je
// policy.CanAny).
func RequireAnyPermission(perms ...Perm) func(http.Handler) http.Handler {
	return requireGrant(func(p *policy.Principal) bool {
		for _, x := range perms {
			if policy.CanAny(p, x.Block, x.Level) {
				return true
			}
		}
		return false
	})
}

func requireGrant(ok func(*policy.Principal) bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := ClaimsFromCtx(r.Context())
			if claims == nil || !ok(claims.Principal()) {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func ClaimsFromCtx(ctx context.Context) *Claims {
	c, _ := ctx.Value(claimsKey).(*Claims)
	return c
}

// UserIDFromCtx returns the authenticated user's ID, or 0 if no claims are
// present. It exists so foundation packages that must not import auth (e.g. the
// hub SSE handler — auth already imports hub, so the reverse would cycle) can be
// injected with a plain func(context.Context) int at the composition root.
func UserIDFromCtx(ctx context.Context) int {
	if c := ClaimsFromCtx(ctx); c != nil {
		return c.UserID
	}
	return 0
}

// ContextWithClaims returns a child context carrying the given claims under the
// same key the auth middleware uses, so ClaimsFromCtx can read them back. It
// exists for callers that obtain a non-HTTP context derived from an
// authenticated request (e.g. the tusd PreUploadCreateCallback, which receives a
// copy of the request context) and for tests that need to inject claims.
func ContextWithClaims(ctx context.Context, claims *Claims) context.Context {
	return context.WithValue(ctx, claimsKey, claims)
}

// passwordChangeAllowed: was ein Konto mit Pflicht-Passwortwechsel noch darf —
// den Wechsel selbst und GET /api/me (liefert dem Frontend den Grund).
// Login, Refresh und Logout liegen außerhalb dieser Middleware.
func passwordChangeAllowed(r *http.Request) bool {
	switch {
	case r.Method == http.MethodPost && r.URL.Path == "/api/profile/password":
		return true
	case r.Method == http.MethodGet && r.URL.Path == "/api/me":
		return true
	}
	return false
}
