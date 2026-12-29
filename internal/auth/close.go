package auth

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"github.com/team-stuttgart/teamwerk-oss/internal/background"
	"github.com/team-stuttgart/teamwerk-oss/internal/hub"
)

// Stufen der Datenreduktion eines geschlossenen Kontos. Nur aufwärts:
// none → pseudonym → anonym.
const (
	AnonNone      = "none"
	AnonPseudonym = "pseudonym"
	AnonAnonym    = "anonym"
)

func anonRank(level string) int {
	switch level {
	case AnonNone:
		return 0
	case AnonPseudonym:
		return 1
	case AnonAnonym:
		return 2
	}
	return -1
}

// Fehlercodes, die das Frontend matcht (web/src/lib/errors.ts).
const (
	codeAccountClosed        = "account_closed"
	codeAccountNotClosed     = "account_not_closed"
	codeAnonymizationNotHigh = "anonymization_not_higher"
)

// pseudonymAlphabet: ohne verwechselbare Zeichen (0/O, 1/I/L).
const pseudonymAlphabet = "23456789ABCDEFGHJKMNPQRSTUVWXYZ"

const pseudonymLen = 4

var errAlreadyClosed = errors.New("account already closed")

// closeUserRows schließt das Konto in der Transaktion des Aufrufers: Merker
// setzen, Anmeldung sperren, Sitzungen und Zubehör widerrufen, künftige
// Dienst-Zuteilungen freigeben. Alle übrigen Daten bleiben erhalten.
func closeUserRows(ctx context.Context, tx *sql.Tx, targetID, actorID int) error {
	res, err := tx.ExecContext(ctx,
		`UPDATE users SET closed_at = CURRENT_TIMESTAMP, closed_by = ?, can_login = 0,
		        updated_at = CURRENT_TIMESTAMP WHERE id = ? AND closed_at IS NULL`,
		actorID, targetID)
	if err != nil {
		return fmt.Errorf("close user: %w", err)
	}
	// Zustand in der Transaktion (BEGIN IMMEDIATE): hat ein gleichzeitiger Aufruf
	// das Konto schon geschlossen, darf dieser keine Stufe mehr anwenden.
	if n, _ := res.RowsAffected(); n == 0 {
		return errAlreadyClosed
	}
	for _, q := range []string{
		`DELETE FROM refresh_tokens WHERE user_id = ?`,
		`DELETE FROM password_reset_tokens WHERE user_id = ?`,
		`DELETE FROM email_change_tokens WHERE user_id = ?`,
		`DELETE FROM invitation_tokens WHERE used_at IS NULL AND LOWER(email) = LOWER((SELECT email FROM users WHERE id = ?))`,
		`DELETE FROM invitation_tokens WHERE used_at IS NULL AND member_id IN (SELECT id FROM members WHERE user_id = ?)`,
		`DELETE FROM push_subscriptions WHERE user_id = ?`,
		`DELETE FROM calendar_tokens WHERE user_id = ?`,
		// Künftige Zuteilungen werden frei; erledigte und vergangene bleiben als
		// Vereinsgeschichte (Dienst-Bilanz).
		`DELETE FROM duty_assignments WHERE user_id = ? AND duty_slot_id IN (
		   SELECT id FROM duty_slots WHERE event_date >= date('now'))`,
	} {
		if _, err := tx.ExecContext(ctx, q, targetID); err != nil {
			return fmt.Errorf("%s: %w", q, err)
		}
	}
	return nil
}

// reduction ist das, was nach dem Commit noch zu tun ist.
type reduction struct {
	photoFile  string // relativ zu UploadDir, leer wenn keins
	mediaFiles []string
	convs      []int
}

// reduceUserRows entfernt die personenbezogenen Daten eines geschlossenen Kontos
// auf der gewünschten Stufe (D4–D6). Idempotent: ein zweiter Aufruf auf
// derselben oder einer höheren Stufe räumt nach. Der Namensteil liegt in den
// Daten, deshalb zeigen alle Lesestellen den neuen Namen ohne Anpassung.
func reduceUserRows(ctx context.Context, tx *sql.Tx, targetID int, level string) (*reduction, error) {
	red := &reduction{}
	var photo sql.NullString
	var pseudonym sql.NullString
	if err := tx.QueryRowContext(ctx,
		`SELECT photo_path, pseudonym FROM users WHERE id = ?`, targetID).Scan(&photo, &pseudonym); err != nil {
		return nil, err
	}
	if photo.Valid && photo.String != "" {
		red.photoFile = photo.String
	}

	var first, last string
	var pseudoOut any
	switch level {
	case AnonPseudonym:
		p := pseudonym.String
		if p == "" {
			var err error
			if p, err = newPseudonym(ctx, tx); err != nil {
				return nil, err
			}
		}
		first, last, pseudoOut = "Ehemaliges Mitglied", "#"+p, p
	case AnonAnonym:
		first, last, pseudoOut = "Ehemaliges", "Mitglied", nil
	default:
		return nil, fmt.Errorf("reduceUserRows: invalid level %q", level)
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE users SET email = NULL, login_name = NULL, recovery_email = NULL,
		        street = NULL, zip = NULL, city = NULL, date_of_birth = NULL, photo_path = NULL,
		        password = '', first_name = ?, last_name = ?, pseudonym = ?, anonymization = ?,
		        updated_at = CURRENT_TIMESTAMP
		 WHERE id = ?`,
		first, last, pseudoOut, level, targetID); err != nil {
		return nil, fmt.Errorf("reduce user: %w", err)
	}

	for _, q := range []string{
		`DELETE FROM password_history WHERE user_id = ?`,
		`DELETE FROM user_phones WHERE user_id = ?`,
		`DELETE FROM user_visibility WHERE user_id = ?`,
		`DELETE FROM vehicle_info WHERE user_id = ?`,
		`DELETE FROM notification_preferences WHERE user_id = ?`,
		`DELETE FROM user_events WHERE user_id = ?`,
		`DELETE FROM member_change_drafts WHERE created_by_user_id = ?`,
	} {
		if _, err := tx.ExecContext(ctx, q, targetID); err != nil {
			return nil, fmt.Errorf("%s: %w", q, err)
		}
	}

	if level == AnonAnonym {
		for _, q := range []string{
			`UPDATE members SET user_id = NULL WHERE user_id = ?`,
			`DELETE FROM family_links WHERE parent_user_id = ?`,
		} {
			if _, err := tx.ExecContext(ctx, q, targetID); err != nil {
				return nil, fmt.Errorf("%s: %w", q, err)
			}
		}
	}

	if err := redactChat(ctx, tx, targetID, red); err != nil {
		return nil, err
	}
	return red, nil
}

// redactChat ersetzt alle Texte, Bilder und Umfrage-Labels des Kontos (D6). Die
// Nachrichten-IDs bleiben, damit Wasserstände, Lese-Marken, Reaktionen und
// Antwort-Bezüge gültig bleiben; die Nachricht erscheint wie eine gelöschte.
func redactChat(ctx context.Context, tx *sql.Tx, userID int, red *reduction) error {
	convs, err := userMessageConversations(ctx, tx, userID)
	if err != nil {
		return err
	}
	red.convs = convs

	// Bilder des Kontos: Album (message_media) und Altfeld messages.media_id.
	rows, err := tx.QueryContext(ctx,
		`SELECT m.id, m.disk_name FROM media m WHERE m.id IN (
		   SELECT mm.media_id FROM message_media mm JOIN messages x ON x.id = mm.message_id WHERE x.sender_id = ?
		   UNION
		   SELECT media_id FROM messages WHERE sender_id = ? AND media_id IS NOT NULL)`,
		userID, userID)
	if err != nil {
		return err
	}
	var mediaIDs []int
	for rows.Next() {
		var id int
		var disk string
		if err := rows.Scan(&id, &disk); err != nil {
			rows.Close()
			return err
		}
		mediaIDs = append(mediaIDs, id)
		red.mediaFiles = append(red.mediaFiles, disk)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	// Verknüpfungen vor den media-Zeilen (media_id hat kein CASCADE).
	for _, q := range []string{
		`DELETE FROM message_media WHERE message_id IN (SELECT id FROM messages WHERE sender_id = ?)`,
		`UPDATE messages SET body = '-', enc_body = NULL, media_id = NULL, edited_at = NULL,
		        deleted_at = COALESCE(deleted_at, CURRENT_TIMESTAMP)
		 WHERE sender_id = ?`,
		`UPDATE chat_poll_options SET label = '-'
		 WHERE message_id IN (SELECT id FROM messages WHERE sender_id = ?)`,
	} {
		if _, err := tx.ExecContext(ctx, q, userID); err != nil {
			return fmt.Errorf("%s: %w", q, err)
		}
	}
	// Konto-Schlüssel samt Sicherung widerrufen: das Konto liest nichts mehr.
	if _, err := tx.ExecContext(ctx,
		`UPDATE chat_identity_keys SET backup = '', revoked_at = COALESCE(revoked_at, CURRENT_TIMESTAMP)
		 WHERE user_id = ?`, userID); err != nil {
		return fmt.Errorf("revoke chat identity: %w", err)
	}
	// Geräte der Chat-Verschlüsselung samt Vorschlüsseln und Warteschlange, und
	// alles noch nicht Zugestellte dieses Kontos.
	for _, q := range []string{
		`DELETE FROM chat_devices WHERE user_id = ?`,
		`DELETE FROM chat_queue WHERE sender_user_id = ?`,
		`DELETE FROM chat_resends WHERE user_id = ?`,
	} {
		if _, err := tx.ExecContext(ctx, q, userID); err != nil {
			return fmt.Errorf("%s: %w", q, err)
		}
	}
	for _, id := range mediaIDs {
		if _, err := tx.ExecContext(ctx, `DELETE FROM media WHERE id = ?`, id); err != nil {
			return fmt.Errorf("delete media %d: %w", id, err)
		}
	}
	return nil
}

// newPseudonym würfelt ein freies Kürzel (crypto/rand). Die Transaktion beginnt
// mit BEGIN IMMEDIATE, daher kann zwischen Prüfung und Update niemand dazwischen.
func newPseudonym(ctx context.Context, tx *sql.Tx) (string, error) {
	max := big.NewInt(int64(len(pseudonymAlphabet)))
	for attempt := 0; attempt < 50; attempt++ {
		b := make([]byte, pseudonymLen)
		for i := range b {
			n, err := rand.Int(rand.Reader, max)
			if err != nil {
				return "", err
			}
			b[i] = pseudonymAlphabet[n.Int64()]
		}
		var taken bool
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) > 0 FROM users WHERE pseudonym = ?`, string(b)).Scan(&taken); err != nil {
			return "", err
		}
		if !taken {
			return string(b), nil
		}
	}
	return "", errors.New("no free pseudonym")
}

// closeTarget ist, was beide Handler vor jeder Änderung über das Ziel wissen
// müssen.
type closeTarget struct {
	role          string
	closed        bool
	anonymization string
}

// loadCloseTarget prüft in der Reihenfolge aus D7 (Objekt vor Validierung):
// Konto vorhanden (404), nicht das eigene (400), kein Admin-Konto für
// Nicht-Admins (403). ok=false heißt: Antwort ist geschrieben.
func (h *Handler) loadCloseTarget(w http.ResponseWriter, r *http.Request) (id int, t closeTarget, ok bool) {
	claims := ClaimsFromCtx(r.Context())
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		closeError(w, r, http.StatusBadRequest, "invalid_id", nil)
		return 0, t, false
	}
	var closedAt sql.NullString
	err = h.db.QueryRowContext(r.Context(),
		`SELECT role, closed_at, anonymization FROM users WHERE id = ?`, id,
	).Scan(&t.role, &closedAt, &t.anonymization)
	if errors.Is(err, sql.ErrNoRows) {
		closeError(w, r, http.StatusNotFound, "not_found", nil)
		return 0, t, false
	}
	if err != nil {
		closeError(w, r, http.StatusInternalServerError, "internal", err)
		return 0, t, false
	}
	t.closed = closedAt.Valid
	if claims == nil || claims.UserID == id {
		closeError(w, r, http.StatusBadRequest, "cannot_close_self", nil)
		return 0, t, false
	}
	if t.role == RoleAdmin && claims.Role != RoleAdmin {
		closeError(w, r, http.StatusForbidden, "forbidden", nil)
		return 0, t, false
	}
	return id, t, true
}

// CloseUser: POST /api/users/{id}/close  Body {"anonymization": "none|pseudonym|anonym"}
func (h *Handler) CloseUser(w http.ResponseWriter, r *http.Request) {
	targetID, t, ok := h.loadCloseTarget(w, r)
	if !ok {
		return
	}
	var req struct {
		Anonymization string `json:"anonymization"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		closeError(w, r, http.StatusBadRequest, "invalid_body", nil)
		return
	}
	if req.Anonymization == "" {
		req.Anonymization = AnonNone
	}
	if anonRank(req.Anonymization) < 0 {
		closeError(w, r, http.StatusBadRequest, "validation", nil)
		return
	}
	if t.closed {
		closeError(w, r, http.StatusConflict, codeAccountClosed, nil)
		return
	}
	actor := ClaimsFromCtx(r.Context()).UserID

	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		closeError(w, r, http.StatusInternalServerError, "internal", err)
		return
	}
	defer tx.Rollback()
	if err := closeUserRows(r.Context(), tx, targetID, actor); err != nil {
		if errors.Is(err, errAlreadyClosed) {
			closeError(w, r, http.StatusConflict, codeAccountClosed, nil)
			return
		}
		closeError(w, r, http.StatusInternalServerError, "internal", err)
		return
	}
	var red *reduction
	if req.Anonymization != AnonNone {
		if red, err = reduceUserRows(r.Context(), tx, targetID, req.Anonymization); err != nil {
			closeError(w, r, http.StatusInternalServerError, "internal", err)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		closeError(w, r, http.StatusInternalServerError, "internal", err)
		return
	}
	slog.Warn("user account closed", "actor_id", actor, "target_id", targetID, "anonymization", req.Anonymization)
	h.broadcastClosed(r, targetID, red)
	w.WriteHeader(http.StatusNoContent)
}

// AnonymizeUser: POST /api/users/{id}/anonymize  Body {"anonymization": "pseudonym|anonym"}
// Hebt die Stufe eines bereits geschlossenen Kontos an.
func (h *Handler) AnonymizeUser(w http.ResponseWriter, r *http.Request) {
	targetID, t, ok := h.loadCloseTarget(w, r)
	if !ok {
		return
	}
	var req struct {
		Anonymization string `json:"anonymization"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		closeError(w, r, http.StatusBadRequest, "invalid_body", nil)
		return
	}
	if req.Anonymization != AnonPseudonym && req.Anonymization != AnonAnonym {
		closeError(w, r, http.StatusBadRequest, "validation", nil)
		return
	}
	if !t.closed {
		closeError(w, r, http.StatusConflict, codeAccountNotClosed, nil)
		return
	}
	if anonRank(req.Anonymization) <= anonRank(t.anonymization) {
		closeError(w, r, http.StatusConflict, codeAnonymizationNotHigh, nil)
		return
	}
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		closeError(w, r, http.StatusInternalServerError, "internal", err)
		return
	}
	defer tx.Rollback()
	// Zustand in der Transaktion noch einmal prüfen: zwei gleichzeitige Aufrufe
	// dürfen die Stufe nicht senken oder doppelt anwenden.
	var cur string
	if err := tx.QueryRowContext(r.Context(), `SELECT anonymization FROM users WHERE id = ?`, targetID).Scan(&cur); err != nil {
		closeError(w, r, http.StatusInternalServerError, "internal", err)
		return
	}
	if anonRank(req.Anonymization) <= anonRank(cur) {
		closeError(w, r, http.StatusConflict, codeAnonymizationNotHigh, nil)
		return
	}
	red, err := reduceUserRows(r.Context(), tx, targetID, req.Anonymization)
	if err != nil {
		closeError(w, r, http.StatusInternalServerError, "internal", err)
		return
	}
	if err := tx.Commit(); err != nil {
		closeError(w, r, http.StatusInternalServerError, "internal", err)
		return
	}
	slog.Warn("user account reduced", "actor_id", ClaimsFromCtx(r.Context()).UserID, "target_id", targetID, "anonymization", req.Anonymization)
	h.broadcastClosed(r, targetID, red)
	w.WriteHeader(http.StatusNoContent)
}

// broadcastClosed erledigt, was nach dem Commit kommt: Live-Updates, Dateien löschen,
// offene Chat-Verläufe neu laden lassen.
func (h *Handler) broadcastClosed(r *http.Request, targetID int, red *reduction) {
	h.broadcastFinance(r.Context(), "users", targetID)
	if h.hub != nil {
		h.hub.BroadcastToUser(targetID, "permissions-changed")
	}
	if red == nil {
		return
	}
	var uploadDir, mediaDir string
	if h.cfg != nil {
		uploadDir, mediaDir = h.cfg.UploadDir, h.cfg.MediaDir
	}
	photo, media := red.photoFile, red.mediaFiles
	if (photo != "" && uploadDir != "") || (len(media) > 0 && mediaDir != "") {
		background.Go("auth.closeUserFiles", func() {
			remove := func(dir, name string) {
				if dir == "" || name == "" {
					return
				}
				// Nur der Dateiname: der Wert stammt aus der DB, nie aus dem Request.
				if err := os.Remove(filepath.Join(dir, filepath.Base(name))); err != nil && !errors.Is(err, os.ErrNotExist) {
					slog.Warn("close user: remove file failed", "dir", filepath.Base(dir), "err", err)
				}
			}
			remove(uploadDir, photo)
			for _, m := range media {
				remove(mediaDir, m)
			}
		})
	}
	if h.chatHub != nil {
		ctx := r.Context()
		for _, convID := range red.convs {
			ids, err := activeConversationUsers(ctx, h.db, convID)
			if err != nil {
				continue
			}
			for _, uid := range ids {
				h.chatHub.BroadcastToUser(uid, fmt.Sprintf("chat:new-message:%d", convID))
			}
		}
	}
}

// activeConversationUsers: Mitglieder einer Konversation, die noch dabei sind.
func activeConversationUsers(ctx context.Context, db *sql.DB, convID int) ([]int, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT cm.user_id FROM conversation_members cm
		 JOIN users u ON u.id = cm.user_id
		 WHERE cm.conversation_id = ? AND u.closed_at IS NULL`, convID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// SetChatHub hängt den Chat-Hub an (eigener Kanal, siehe main.go), damit offene
// Verläufe nach der Reduktion neu laden.
func (h *Handler) SetChatHub(c *hub.EventHub) { h.chatHub = c }

// closeError antwortet wie httpx.WriteError ({"error": code}, 5xx mit Log). httpx
// importiert auth, deshalb liegt der Helfer hier.
func closeError(w http.ResponseWriter, r *http.Request, status int, code string, err error) {
	if status >= 500 {
		slog.Error("http error", "method", r.Method, "path", r.URL.Path, "err", err)
	}
	writeCode(w, status, code)
}
