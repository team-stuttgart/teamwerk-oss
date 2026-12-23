package auth

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	appconfig "github.com/team-stuttgart/teamwerk-oss/internal/config"
	"github.com/team-stuttgart/teamwerk-oss/internal/eventlog"
)

// Admin-Rolle auf Zeit (Change admin-rolle-auf-zeit): Admins melden sich als
// Standard-Nutzer an und nehmen die Admin-Rolle mit ihrem Passwort an. Sie gilt
// höchstens ADMIN_ELEVATION lang und nur in der Anmeldung (Refresh-Sitzung),
// in der sie angenommen wurde: refresh_tokens.admin_until.

// CodeAdminRoleRequired: Admin-Route, die Admin-Rolle ist aber nicht
// angenommen. Das Frontend öffnet daraufhin die Passwortabfrage.
const CodeAdminRoleRequired = "admin_role_required"

// adminElevation ist die Dauer einer angenommenen Admin-Rolle.
func (h *Handler) adminElevation() time.Duration {
	if h.cfg == nil || h.cfg.AdminElevation <= 0 {
		return appconfig.DefaultAdminElevation
	}
	return h.cfg.AdminElevation
}

// adminRoleSession löst die Refresh-Sitzung des Aufrufers auf: das Cookie muss
// zum Konto des Access-Tokens gehören und gültig sein.
func (h *Handler) adminRoleSession(r *http.Request, userID int) (tokenHash string, ok bool) {
	cookie, err := r.Cookie("refresh_token")
	if err != nil || cookie.Value == "" {
		return "", false
	}
	tokenHash = HashToken(cookie.Value)
	var owner int
	var expiresAt time.Time
	err = h.db.QueryRowContext(r.Context(),
		`SELECT user_id, expires_at FROM refresh_tokens WHERE token_hash = ?`, tokenHash,
	).Scan(&owner, &expiresAt)
	if err != nil || owner != userID || time.Now().After(expiresAt) {
		return "", false
	}
	return tokenHash, true
}

// adminRoleResponse stellt nach einer Änderung das neue Access-Token aus.
func (h *Handler) adminRoleResponse(w http.ResponseWriter, r *http.Request, claims *Claims, adm adminSession) {
	now := time.Now()
	grant, isParent, err := h.loadSessionExtras(r.Context(), claims.UserID, adm.active(now))
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	token, err := issueAccessToken(h.jwtSecret, claims.UserID, claims.Email, adm.role(now), grant, isParent, false, adm)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	resp := map[string]any{"access_token": token}
	if adm.active(now) {
		resp["admin_until"] = adm.Until.UTC().Format(time.RFC3339)
	}
	writeJSONStatus(w, http.StatusOK, resp)
}

// AdminRoleTake — POST /api/auth/admin-role {password}: nimmt die Admin-Rolle
// für diese Anmeldung an.
func (h *Handler) AdminRoleTake(w http.ResponseWriter, r *http.Request) {
	claims := ClaimsFromCtx(r.Context())
	if claims == nil {
		writeCode(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	// „Testen als“ trägt das Token eines anderen Kontos; daraus wird nie ein Admin.
	if claims.ImpersonatedBy != nil {
		writeCode(w, http.StatusForbidden, "forbidden")
		return
	}
	var req struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeCode(w, http.StatusBadRequest, "invalid_body")
		return
	}
	tokenHash, ok := h.adminRoleSession(r, claims.UserID)
	if !ok {
		writeCode(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var role, hash string
	var failed int
	var lockedUntil sql.NullString
	err := h.db.QueryRowContext(r.Context(),
		`SELECT role, password, failed_login_count, locked_until FROM users WHERE id = ? AND closed_at IS NULL`,
		claims.UserID).Scan(&role, &hash, &failed, &lockedUntil)
	if errors.Is(err, sql.ErrNoRows) {
		writeCode(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	if role != RoleAdmin {
		writeCode(w, http.StatusForbidden, "forbidden")
		return
	}
	// Dieselbe Kontosperre wie bei der Anmeldung: gesperrt antwortet ohne
	// bcrypt, ein Fehlversuch zählt mit.
	if accountLocked(lockedUntil) {
		writeCode(w, http.StatusTooManyRequests, "too_many_attempts")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(strings.TrimSpace(req.Password))) != nil {
		h.registerFailedLogin(r.Context(), claims.UserID, failed)
		writeCode(w, http.StatusUnauthorized, "invalid_credentials")
		return
	}
	h.resetLoginFailures(r.Context(), claims.UserID)

	until := time.Now().Add(h.adminElevation()).Truncate(time.Second)
	if _, err := h.db.ExecContext(r.Context(),
		`UPDATE refresh_tokens SET admin_until = ? WHERE token_hash = ?`, until.UTC(), tokenHash); err != nil {
		writeInternal(w, r, err)
		return
	}
	slog.Warn("admin role taken", "user_id", claims.UserID, "until", until.UTC().Format(time.RFC3339))
	eventlog.Record(h.db, []int{claims.UserID}, "admin",
		"Admin-Rolle angenommen",
		"Gültig bis "+until.Local().Format("02.01.2006 15:04")+" Uhr, nur auf diesem Gerät.",
		"")
	if h.hub != nil {
		h.hub.BroadcastToUser(claims.UserID, "permissions-changed")
	}
	h.adminRoleResponse(w, r, claims, adminSession{Can: true, Until: until})
}

// AdminRoleLeave — DELETE /api/auth/admin-role: beendet die Admin-Rolle dieser
// Anmeldung sofort. Ohne aktive Rolle ändert der Aufruf nichts.
func (h *Handler) AdminRoleLeave(w http.ResponseWriter, r *http.Request) {
	claims := ClaimsFromCtx(r.Context())
	if claims == nil {
		writeCode(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if claims.ImpersonatedBy != nil {
		writeCode(w, http.StatusForbidden, "forbidden")
		return
	}
	tokenHash, ok := h.adminRoleSession(r, claims.UserID)
	if !ok {
		writeCode(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	res, err := h.db.ExecContext(r.Context(),
		`UPDATE refresh_tokens SET admin_until = NULL WHERE token_hash = ? AND admin_until IS NOT NULL`, tokenHash)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	var role string
	if err := h.db.QueryRowContext(r.Context(), `SELECT role FROM users WHERE id = ?`, claims.UserID).Scan(&role); err != nil {
		writeInternal(w, r, err)
		return
	}
	if n, _ := res.RowsAffected(); n > 0 {
		slog.Info("admin role left", "user_id", claims.UserID)
		eventlog.Record(h.db, []int{claims.UserID}, "admin", "Admin-Rolle verlassen", "", "")
		if h.hub != nil {
			h.hub.BroadcastToUser(claims.UserID, "permissions-changed")
		}
	}
	h.adminRoleResponse(w, r, claims, adminSession{Can: role == RoleAdmin})
}
