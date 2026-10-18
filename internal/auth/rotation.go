package auth

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Passwort-Rotation (passwort-rotation).
//
// Drei Phasen je Konto:
//   - Vorwarnung ab WarnFrom: Hinweis in der App, alles nutzbar.
//   - Pflichtwechsel ab DueAt: Login und Refresh stellen ein Token mit
//     pw_change_required aus, die App zeigt nur den Passwort-Dialog.
//   - Sperre: nur nach einer manuellen Rotation im Modus "lock" — Login und
//     Refresh verweigern, der Weg zurück führt über „Passwort vergessen".
//
// Altersbedingt: DueAt = letzte Setzung + password_max_age_days, WarnFrom =
// DueAt − password_warn_days. Manuell (password_rotations, betrifft jedes
// Passwort, das zum Auslösezeitpunkt oder früher gesetzt wurde): "warn" warnt
// ab sofort und verlangt den Wechsel nach password_warn_days, "lock" sperrt
// sofort ohne Vorwarnung.

// rotationState beschreibt eine anstehende Rotation eines Kontos.
type rotationState struct {
	WarnFrom time.Time `json:"warn_from"`
	DueAt    time.Time `json:"due_at"`
	Comment  string    `json:"comment,omitempty"`
	// Locked: eine manuelle Rotation im Modus "lock" betrifft das Konto.
	Locked bool `json:"-"`
}

func (s *rotationState) locked() bool { return s != nil && s.Locked }

// mustChangeNow meldet, ob das Konto jetzt nur noch sein Passwort ändern darf.
func (s *rotationState) mustChangeNow(now time.Time) bool {
	return s != nil && !s.Locked && !now.Before(s.DueAt)
}

// Einstellungen der Rotation in system_settings (Migration 074, /wartung).
const (
	settingMaxAgeDays    = "password_max_age_days"
	settingWarnDays      = "password_warn_days"
	defaultMaxAgeDays    = 365
	defaultWarnDays      = 7
	maxSettingMaxAgeDays = 3650
	maxSettingWarnDays   = 365
)

// rotationSettings liest Fälligkeit und Vorwarnzeit in Tagen. Fehlt ein
// Schlüssel oder ist er unlesbar, gilt der Default.
func (h *Handler) rotationSettings(ctx context.Context) (maxAgeDays, warnDays int) {
	maxAgeDays, warnDays = defaultMaxAgeDays, defaultWarnDays
	rows, err := h.db.QueryContext(ctx,
		`SELECT key, value FROM system_settings WHERE key IN (?, ?)`, settingMaxAgeDays, settingWarnDays)
	if err != nil {
		return
	}
	defer rows.Close()
	for rows.Next() {
		var k, v string
		if rows.Scan(&k, &v) != nil {
			continue
		}
		n, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil || n < 0 {
			continue
		}
		switch k {
		case settingMaxAgeDays:
			maxAgeDays = n
		case settingWarnDays:
			warnDays = n
		}
	}
	return
}

func days(n int) time.Duration { return time.Duration(n) * 24 * time.Hour }

// Modi einer manuellen Rotation.
const (
	rotationModeWarn = "warn" // Vorwarnung ab jetzt, Pflichtwechsel nach der Vorwarnzeit
	rotationModeLock = "lock" // Sperre ab jetzt, nur Reset per Mail
)

// passwordRotation liefert die wirksame Rotation eines Kontos oder nil, wenn
// weder die Altersregel noch eine manuelle Rotation greift.
func (h *Handler) passwordRotation(ctx context.Context, userID int) (*rotationState, error) {
	// Zwei Scan-Ziele statt COALESCE: COALESCE verliert den DATETIME-Typ, der
	// Treiber liefert dann einen String statt time.Time.
	var changed sql.NullTime
	var created time.Time
	if err := h.db.QueryRowContext(ctx,
		`SELECT password_changed_at, created_at FROM users WHERE id = ?`, userID,
	).Scan(&changed, &created); err != nil {
		return nil, err
	}
	changedAt := created
	if changed.Valid {
		changedAt = changed.Time
	}

	var best *rotationState
	merge := func(c rotationState) {
		if best == nil {
			best = &c
			return
		}
		if c.WarnFrom.Before(best.WarnFrom) {
			best.WarnFrom = c.WarnFrom
		}
		if c.DueAt.Before(best.DueAt) {
			best.DueAt = c.DueAt
		}
		if c.Comment != "" {
			best.Comment = c.Comment
		}
	}

	maxAgeDays, warnDays := h.rotationSettings(ctx)
	if maxAgeDays > 0 {
		due := changedAt.Add(days(maxAgeDays))
		merge(rotationState{WarnFrom: due.Add(-days(warnDays)), DueAt: due})
	}

	// Ältere zuerst, damit der Kommentar der jüngsten Rotation gewinnt.
	rows, err := h.db.QueryContext(ctx, `
		SELECT mode, created_at, due_at, comment FROM password_rotations
		WHERE created_at >= ? ORDER BY id`, sqlTime(changedAt))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var lock *rotationState
	for rows.Next() {
		var mode, comment string
		var createdAt, dueAt time.Time
		if err := rows.Scan(&mode, &createdAt, &dueAt, &comment); err != nil {
			return nil, err
		}
		if mode == rotationModeLock {
			lock = &rotationState{WarnFrom: createdAt, DueAt: createdAt, Comment: comment, Locked: true}
			continue
		}
		merge(rotationState{WarnFrom: createdAt, DueAt: dueAt, Comment: comment})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if lock != nil {
		return lock, nil
	}
	return best, nil
}

// pendingRotation liefert die Rotation ab Beginn der Vorwarnung (für Hinweis
// und Pflicht-Dialog), sonst nil.
func (h *Handler) pendingRotation(ctx context.Context, userID int, now time.Time) *rotationState {
	st, err := h.passwordRotation(ctx, userID)
	if err != nil || st == nil || st.Locked || now.Before(st.WarnFrom) {
		return nil
	}
	return st
}

// writePasswordExpired beantwortet einen Login eines gesperrten Kontos.
// Der Kommentar der Rotation geht mit, damit die Login-Seite den Grund nennen
// kann; er wird erst nach erfolgreicher Passwortprüfung gezeigt.
func writePasswordExpired(w http.ResponseWriter, st *rotationState) {
	writeJSONStatus(w, http.StatusForbidden, map[string]string{
		"error":   CodePasswordExpired,
		"comment": st.Comment,
	})
}

// rotationAdminStatus ist die Antwort von GET /api/admin/password-rotation.
type rotationAdminStatus struct {
	MaxAgeDays int                `json:"max_age_days"`
	WarnDays   int                `json:"warn_days"`
	History    int                `json:"history"`
	Last       *rotationAdminLast `json:"last"`
}

type rotationAdminLast struct {
	CreatedAt       time.Time `json:"created_at"`
	Mode            string    `json:"mode"`
	DueAt           time.Time `json:"due_at"`
	Comment         string    `json:"comment"`
	TriggeredByName string    `json:"triggered_by_name"`
	PendingUsers    int       `json:"pending_users"`
}

// GetPasswordRotationAdmin — GET /api/admin/password-rotation
func (h *Handler) GetPasswordRotationAdmin(w http.ResponseWriter, r *http.Request) {
	resp := rotationAdminStatus{History: h.passwordHistoryLimit()}
	resp.MaxAgeDays, resp.WarnDays = h.rotationSettings(r.Context())
	var last rotationAdminLast
	err := h.db.QueryRowContext(r.Context(), `
		SELECT pr.created_at, pr.mode, pr.due_at, pr.comment,
		       COALESCE(TRIM(u.first_name || ' ' || u.last_name), '')
		FROM password_rotations pr LEFT JOIN users u ON u.id = pr.triggered_by
		ORDER BY pr.id DESC LIMIT 1`,
	).Scan(&last.CreatedAt, &last.Mode, &last.DueAt, &last.Comment, &last.TriggeredByName)
	switch {
	case errors.Is(err, sql.ErrNoRows):
	case err != nil:
		writeInternal(w, r, err)
		return
	default:
		if err := h.db.QueryRowContext(r.Context(), `
			SELECT COUNT(*) FROM users
			WHERE can_login = 1 AND password <> ''
			  AND COALESCE(password_changed_at, created_at) <= ?`, sqlTime(last.CreatedAt),
		).Scan(&last.PendingUsers); err != nil {
			writeInternal(w, r, err)
			return
		}
		resp.Last = &last
	}
	writeJSONStatus(w, http.StatusOK, resp)
}

// TriggerPasswordRotation — POST /api/admin/password-rotation
// Body: {"comment": "...", "mode": "warn"|"lock"}. Betrifft alle Konten mit
// Passwort, auch das des auslösenden Admins.
func (h *Handler) TriggerPasswordRotation(w http.ResponseWriter, r *http.Request) {
	claims := ClaimsFromCtx(r.Context())
	var req struct {
		Comment string `json:"comment"`
		Mode    string `json:"mode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeCode(w, http.StatusBadRequest, "invalid_body")
		return
	}
	req.Comment = strings.TrimSpace(req.Comment)
	if req.Mode == "" {
		req.Mode = rotationModeWarn
	}
	if req.Mode != rotationModeWarn && req.Mode != rotationModeLock {
		writeCode(w, http.StatusBadRequest, "invalid_rotation_mode")
		return
	}
	if len([]rune(req.Comment)) > 500 {
		writeCode(w, http.StatusBadRequest, "comment_too_long")
		return
	}
	// Betroffen ist jedes Passwort mit password_changed_at <= created_at
	// (Sekundenauflösung: im Zweifel betroffen statt übersehen).
	now := time.Now()
	due := now
	if req.Mode == rotationModeWarn {
		_, warnDays := h.rotationSettings(r.Context())
		due = now.Add(days(warnDays))
	}
	var triggeredBy any
	if claims != nil {
		triggeredBy = claims.UserID
	}
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	defer tx.Rollback() //nolint:errcheck
	if _, err := tx.ExecContext(r.Context(), `
		INSERT INTO password_rotations (triggered_by, comment, mode, due_at, created_at)
		VALUES (?, ?, ?, ?, ?)`,
		triggeredBy, req.Comment, req.Mode, sqlTime(due), sqlTime(now),
	); err != nil {
		writeInternal(w, r, err)
		return
	}
	// „Sofort sperren“ ist die Reaktion auf einen Vorfall: bestehende Sitzungen
	// enden sofort, nicht erst beim nächsten /refresh. Sonst behielte ein
	// gestohlenes Refresh-Cookie bis zu seinem Ablauf Zugriff auf die
	// Cookie-Routen (Fotos, SSE). Access-Tokens laufen nach ≤ 15 min aus.
	if req.Mode == rotationModeLock {
		if _, err := tx.ExecContext(r.Context(),
			`DELETE FROM refresh_tokens WHERE user_id IN (SELECT id FROM users WHERE password <> '')`); err != nil {
			writeInternal(w, r, err)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		writeInternal(w, r, err)
		return
	}
	if h.hub != nil {
		h.hub.Broadcast("password-rotation")
	}
	w.WriteHeader(http.StatusNoContent)
}

// UpdatePasswordRotationSettings — PUT /api/admin/password-rotation/settings
// Body: {"max_age_days": int, "warn_days": int}. max_age_days 0 schaltet die
// altersbedingte Rotation ab; warn_days muss kleiner als max_age_days sein.
// Wirkt sofort auf alle Konten: eine verkürzte Fälligkeit kann Konten
// unmittelbar in die Vorwarnung oder den Pflichtwechsel schieben.
func (h *Handler) UpdatePasswordRotationSettings(w http.ResponseWriter, r *http.Request) {
	claims := ClaimsFromCtx(r.Context())
	var req struct {
		MaxAgeDays *int `json:"max_age_days"`
		WarnDays   *int `json:"warn_days"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.MaxAgeDays == nil || req.WarnDays == nil {
		writeCode(w, http.StatusBadRequest, "invalid_body")
		return
	}
	if *req.MaxAgeDays < 0 || *req.MaxAgeDays > maxSettingMaxAgeDays {
		writeCode(w, http.StatusBadRequest, "invalid_max_age_days")
		return
	}
	if *req.WarnDays < 0 || *req.WarnDays > maxSettingWarnDays ||
		(*req.MaxAgeDays > 0 && *req.WarnDays >= *req.MaxAgeDays) {
		writeCode(w, http.StatusBadRequest, "invalid_warn_days")
		return
	}
	var updatedBy any
	if claims != nil {
		updatedBy = claims.UserID
	}
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	defer tx.Rollback() //nolint:errcheck
	for key, val := range map[string]int{settingMaxAgeDays: *req.MaxAgeDays, settingWarnDays: *req.WarnDays} {
		if _, err := tx.ExecContext(r.Context(), `
			INSERT INTO system_settings (key, value, updated_at, updated_by) VALUES (?, ?, CURRENT_TIMESTAMP, ?)
			ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at, updated_by = excluded.updated_by`,
			key, strconv.Itoa(val), updatedBy); err != nil {
			writeInternal(w, r, err)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		writeInternal(w, r, err)
		return
	}
	if h.hub != nil {
		h.hub.Broadcast("password-rotation")
	}
	w.WriteHeader(http.StatusNoContent)
}

// CancelLatestPasswordRotation löscht die jüngste manuelle Rotation — CLI-
// Notausgang (`teamwerk password-rotation cancel`), falls sich nach einer
// Sperre („lock") niemand mehr anmelden kann (z. B. Mailversand gestört).
func CancelLatestPasswordRotation(ctx context.Context, db *sql.DB) (bool, error) {
	res, err := db.ExecContext(ctx,
		`DELETE FROM password_rotations WHERE id = (SELECT MAX(id) FROM password_rotations)`)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// writeCode schreibt {"error": code} — das Format von httpx.WriteError, das
// auth wegen des Importzyklus (httpx → auth) nicht selbst nutzen kann.
func writeCode(w http.ResponseWriter, status int, code string) {
	writeJSONStatus(w, status, map[string]string{"error": code})
}

func writeInternal(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("http error", "method", r.Method, "path", r.URL.Path, "err", err)
	writeCode(w, http.StatusInternalServerError, "internal")
}

func writeJSONStatus(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("http json encode", "status", status, "err", err)
	}
}
