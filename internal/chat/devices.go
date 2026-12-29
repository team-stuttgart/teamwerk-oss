package chat

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/httpx"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
)

// Geräte der Chat-Verschlüsselung: Anmeldung, öffentliche Schlüssel, Abmeldung.

type publicKey struct {
	ID  int    `json:"id"`
	Key string `json:"key"`
	Sig string `json:"sig,omitempty"`
}

func (k publicKey) valid(keyLen int, signed bool) bool {
	return k.ID > 0 && validB64Bytes(k.Key, keyLen) && (!signed || validB64Bytes(k.Sig, signatureLen))
}

type ownDevice struct {
	ID        int    `json:"id"`
	Label     string `json:"label"`
	Identity  string `json:"identity"`
	CreatedAt string `json:"createdAt"`
	LastSeen  string `json:"lastSeenAt"`
}

// e2eeWrite prüft, was jede schreibende Route der Verschlüsselung verlangt.
// Impersonation bekommt nie ein eigenes Gerät und liest keine Warteschlange.
func (h *Handler) e2eeWrite(w http.ResponseWriter, r *http.Request, limit int64, body any) bool {
	if h.e2eeMode() == "" {
		httpx.WriteError(w, r, http.StatusConflict, codeEncryptionOff, nil)
		return false
	}
	if auth.ClaimsFromCtx(r.Context()).ImpersonatedBy != nil {
		httpx.WriteError(w, r, http.StatusForbidden, codeImpersonated, nil)
		return false
	}
	if body == nil {
		return true
	}
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	if err := json.NewDecoder(r.Body).Decode(body); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidBody, err)
		return false
	}
	return true
}

func internalError(w http.ResponseWriter, r *http.Request, err error) {
	httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// GET /api/chat/e2ee/me?device=<id>
func (h *Handler) E2EEMe(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	device, _ := strconv.Atoi(r.URL.Query().Get("device"))
	devices := []ownDevice{}
	rows, err := h.db.QueryContext(r.Context(), `
		SELECT id, label, identity, created_at, last_seen_at FROM chat_devices
		WHERE user_id = ? AND removed_at IS NULL ORDER BY id`, claims.UserID)
	if err != nil {
		internalError(w, r, err)
		return
	}
	for rows.Next() {
		var d ownDevice
		if err := rows.Scan(&d.ID, &d.Label, &d.Identity, &d.CreatedAt, &d.LastSeen); err != nil {
			rows.Close()
			internalError(w, r, err)
			return
		}
		devices = append(devices, d)
	}
	rows.Close()
	// Zustand des anfragenden Geräts: active, expired (darf sich still neu
	// anmelden), removed (die Person hat es abgemeldet) oder unknown.
	state, preKeys := "unknown", 0
	if device != 0 {
		var why sql.NullString
		err := h.db.QueryRowContext(r.Context(),
			`SELECT COALESCE(removed_why, 'active') FROM chat_devices WHERE id = ? AND user_id = ?`, device, claims.UserID).Scan(&why)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			internalError(w, r, err)
			return
		}
		if why.Valid {
			state = why.String
		}
		if err := h.db.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM chat_prekeys WHERE device_id = ?`, device).Scan(&preKeys); err != nil {
			internalError(w, r, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"mode": h.e2eeMode(), "impersonated": claims.ImpersonatedBy != nil,
		"devices": devices, "state": state, "preKeys": preKeys,
	})
}

func insertPreKeys(ctx context.Context, tx *sql.Tx, device int64, keys []publicKey) error {
	for _, k := range keys {
		if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO chat_prekeys (device_id, key_id, key) VALUES (?, ?, ?)`, device, k.ID, k.Key); err != nil {
			return err
		}
	}
	return nil
}

func validPreKeys(keys []publicKey) bool {
	return len(keys) <= 200 && !slices.ContainsFunc(keys, func(k publicKey) bool { return !k.valid(keyCurveLen, false) })
}

// retireDevices meldet Geräte ab und räumt auf, was nur für sie dalag.
func retireDevices(ctx context.Context, tx *sql.Tx, why string, ids ...int) error {
	for _, id := range ids {
		for _, q := range []string{
			`DELETE FROM chat_prekeys WHERE device_id = ?`,
			`DELETE FROM chat_queue WHERE device_id = ?`,
			`DELETE FROM chat_transfers WHERE device_id = ?`,
			`DELETE FROM chat_resends WHERE device_id = ?`,
		} {
			if _, err := tx.ExecContext(ctx, q, id); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE chat_devices SET removed_at = CURRENT_TIMESTAMP, removed_why = ? WHERE id = ? AND removed_at IS NULL`, why, id); err != nil {
			return err
		}
	}
	return nil
}

// POST /api/chat/e2ee/devices — meldet diesen Browser als Gerät an.
func (h *Handler) RegisterDevice(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	var body struct {
		Label        string      `json:"label"`
		Registration int         `json:"registration"`
		Identity     string      `json:"identity"`
		Signed       publicKey   `json:"signed"`
		Kyber        publicKey   `json:"kyber"`
		PreKeys      []publicKey `json:"preKeys"`
	}
	if !h.e2eeWrite(w, r, 256*1024, &body) {
		return
	}
	if n := utf8.RuneCountInString(body.Label); n < 1 || n > 60 || body.Registration < 1 || body.Registration > 16380 ||
		!validB64Bytes(body.Identity, keyCurveLen) || !body.Signed.valid(keyCurveLen, true) ||
		!body.Kyber.valid(keyKyberLen, true) || !validPreKeys(body.PreKeys) {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeValidation, nil)
		return
	}
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		internalError(w, r, err)
		return
	}
	defer tx.Rollback()
	// Browser ohne dauerhaften Speicher melden sich immer wieder neu an: die am
	// längsten unbenutzten Geräte weichen.
	rows, err := tx.QueryContext(r.Context(), `
		SELECT id FROM chat_devices WHERE user_id = ? AND removed_at IS NULL
		ORDER BY last_seen_at DESC, id DESC LIMIT -1 OFFSET ?`, claims.UserID, maxOwnDevices-1)
	if err != nil {
		internalError(w, r, err)
		return
	}
	var old []int
	for rows.Next() {
		var id int
		if rows.Scan(&id) == nil {
			old = append(old, id)
		}
	}
	rows.Close()
	if err := retireDevices(r.Context(), tx, "expired", old...); err != nil {
		internalError(w, r, err)
		return
	}
	res, err := tx.ExecContext(r.Context(), `
		INSERT INTO chat_devices (user_id, label, registration, identity, signed_id, signed_key, signed_sig, kyber_id, kyber_key, kyber_sig)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		claims.UserID, body.Label, body.Registration, body.Identity, body.Signed.ID, body.Signed.Key, body.Signed.Sig,
		body.Kyber.ID, body.Kyber.Key, body.Kyber.Sig)
	if err != nil {
		internalError(w, r, err)
		return
	}
	id, _ := res.LastInsertId()
	if err := insertPreKeys(r.Context(), tx, id, body.PreKeys); err != nil {
		internalError(w, r, err)
		return
	}
	if err := tx.Commit(); err != nil {
		internalError(w, r, err)
		return
	}
	h.broadcastKeysChanged(r, claims.UserID)
	writeJSON(w, http.StatusCreated, map[string]int64{"id": id})
}

// ownDeviceParam liest {id} und prüft, dass das Gerät dem Aufrufer gehört.
func (h *Handler) ownDeviceParam(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, err)
		return 0, false
	}
	return id, h.requireOwnDevice(w, r, id)
}

func (h *Handler) requireOwnDevice(w http.ResponseWriter, r *http.Request, id int) bool {
	ok, err := ownsDevice(r.Context(), h.db, auth.ClaimsFromCtx(r.Context()).UserID, id)
	if err != nil {
		internalError(w, r, err)
		return false
	}
	if !ok {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
	}
	return ok
}

// PUT /api/chat/e2ee/devices/{id}/keys — Einmal-Schlüssel nachfüllen, signierte
// Vorschlüssel wechseln.
func (h *Handler) UpdateDeviceKeys(w http.ResponseWriter, r *http.Request) {
	id, ok := h.ownDeviceParam(w, r)
	if !ok {
		return
	}
	var body struct {
		Signed  *publicKey  `json:"signed"`
		Kyber   *publicKey  `json:"kyber"`
		PreKeys []publicKey `json:"preKeys"`
	}
	if !h.e2eeWrite(w, r, 256*1024, &body) {
		return
	}
	if (body.Signed == nil) != (body.Kyber == nil) || !validPreKeys(body.PreKeys) ||
		(body.Signed != nil && (!body.Signed.valid(keyCurveLen, true) || !body.Kyber.valid(keyKyberLen, true))) {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeValidation, nil)
		return
	}
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		internalError(w, r, err)
		return
	}
	defer tx.Rollback()
	if body.Signed != nil {
		if _, err := tx.ExecContext(r.Context(), `
			UPDATE chat_devices SET signed_id = ?, signed_key = ?, signed_sig = ?, kyber_id = ?, kyber_key = ?, kyber_sig = ? WHERE id = ?`,
			body.Signed.ID, body.Signed.Key, body.Signed.Sig, body.Kyber.ID, body.Kyber.Key, body.Kyber.Sig, id); err != nil {
			internalError(w, r, err)
			return
		}
	}
	if err := insertPreKeys(r.Context(), tx, int64(id), body.PreKeys); err != nil {
		internalError(w, r, err)
		return
	}
	if err := tx.Commit(); err != nil {
		internalError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// DELETE /api/chat/e2ee/devices/{id}
func (h *Handler) RemoveDevice(w http.ResponseWriter, r *http.Request) {
	id, ok := h.ownDeviceParam(w, r)
	if !ok || !h.e2eeWrite(w, r, 0, nil) {
		return
	}
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		internalError(w, r, err)
		return
	}
	defer tx.Rollback()
	if err := retireDevices(r.Context(), tx, "removed", id); err != nil {
		internalError(w, r, err)
		return
	}
	if err := tx.Commit(); err != nil {
		internalError(w, r, err)
		return
	}
	h.broadcastKeysChanged(r, auth.ClaimsFromCtx(r.Context()).UserID)
	w.WriteHeader(http.StatusNoContent)
}

// broadcastKeysChanged meldet der Person selbst und allen Chat-Kontakten, dass
// sich ihre Geräte geändert haben: Deren Geräte reichen Ausstehendes nach.
func (h *Handler) broadcastKeysChanged(r *http.Request, userID int) {
	ids := []int{userID}
	rows, err := h.db.QueryContext(r.Context(), `
		SELECT DISTINCT o.user_id FROM conversation_members me
		JOIN conversation_members o ON o.conversation_id = me.conversation_id AND o.left_at IS NULL
		WHERE me.user_id = ?1 AND me.left_at IS NULL AND o.user_id != ?1`, userID)
	if err == nil {
		for rows.Next() {
			var id int
			if rows.Scan(&id) == nil {
				ids = append(ids, id)
			}
		}
		rows.Close()
	}
	for _, id := range ids {
		h.hub.BroadcastToUser(id, fmt.Sprintf("chat:keys-changed:%d", userID))
	}
}

type peerDevice struct {
	ID       int    `json:"id"`
	Identity string `json:"identity"`
}
type devicePeer struct {
	UserID  int          `json:"userId"`
	Name    string       `json:"name"`
	Devices []peerDevice `json:"devices"`
}

// loadPeers liefert zu Personen Namen und aktive Geräte.
func (h *Handler) loadPeers(r *http.Request, ids []int) ([]devicePeer, error) {
	out := make([]devicePeer, 0, len(ids))
	for _, uid := range ids {
		p := devicePeer{UserID: uid, Name: h.senderName(r, uid, ""), Devices: []peerDevice{}}
		rows, err := h.db.QueryContext(r.Context(), `SELECT id, identity FROM chat_devices WHERE user_id = ? AND removed_at IS NULL ORDER BY id`, uid)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var d peerDevice
			if err := rows.Scan(&d.ID, &d.Identity); err != nil {
				rows.Close()
				return nil, err
			}
			p.Devices = append(p.Devices, d)
		}
		rows.Close()
		out = append(out, p)
	}
	return out, nil
}

// GET /api/chat/conversations/{id}/devices — Empfänger-Geräte eines Chats.
func (h *Handler) ConversationDevices(w http.ResponseWriter, r *http.Request) {
	convID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, err)
		return
	}
	if !h.isActiveMember(r, convID, auth.ClaimsFromCtx(r.Context()).UserID) {
		httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden, nil)
		return
	}
	byUser, err := chatDevices(r.Context(), h.db, convID)
	if err != nil {
		internalError(w, r, err)
		return
	}
	ids := make([]int, 0, len(byUser))
	for uid := range byUser {
		ids = append(ids, uid)
	}
	slices.Sort(ids)
	peers, err := h.loadPeers(r, ids)
	if err != nil {
		internalError(w, r, err)
		return
	}
	var kind string
	if err := h.db.QueryRowContext(r.Context(), `SELECT type FROM conversations WHERE id = ?`, convID).Scan(&kind); err != nil {
		internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"type": kind, "members": peers})
}

// POST /api/chat/e2ee/bundles {devices: [id]} — Schlüsselpakete, um Sitzungen zu
// fremden Geräten aufzubauen. Gibt je Gerät einen Einmal-Schlüssel aus und löscht
// ihn. Nur für Geräte von Personen aus gemeinsamen Chats, eigene Geräte und (für
// Meldungen) die für Kinderschutz Zuständigen.
func (h *Handler) DeviceBundles(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	var body struct {
		Devices []int `json:"devices"`
	}
	if !h.e2eeWrite(w, r, 64*1024, &body) {
		return
	}
	if len(body.Devices) == 0 || len(body.Devices) > 200 {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeValidation, nil)
		return
	}
	guards, err := rights.UsersWith(r.Context(), h.db, rights.Kinderschutz, rights.Read, rights.ClubScope)
	if err != nil {
		internalError(w, r, err)
		return
	}
	type bundle struct {
		ID           int        `json:"id"`
		UserID       int        `json:"userId"`
		Registration int        `json:"registration"`
		Identity     string     `json:"identity"`
		Signed       publicKey  `json:"signed"`
		Kyber        publicKey  `json:"kyber"`
		PreKey       *publicKey `json:"preKey"`
	}
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		internalError(w, r, err)
		return
	}
	defer tx.Rollback()
	out := []bundle{}
	for _, id := range body.Devices {
		var b bundle
		var shared bool
		err := tx.QueryRowContext(r.Context(), `
			SELECT d.id, d.user_id, d.registration, d.identity, d.signed_id, d.signed_key, d.signed_sig, d.kyber_id, d.kyber_key, d.kyber_sig,
			  d.user_id = ?1 OR EXISTS (
			    SELECT 1 FROM conversation_members a
			    JOIN conversation_members b ON b.conversation_id = a.conversation_id
			    JOIN conversations c ON c.id = a.conversation_id
			    WHERE a.user_id = ?1 AND a.left_at IS NULL AND b.user_id = d.user_id AND (b.left_at IS NULL OR c.type = 'direct'))
			FROM chat_devices d WHERE d.id = ?2 AND d.removed_at IS NULL`, claims.UserID, id).
			Scan(&b.ID, &b.UserID, &b.Registration, &b.Identity, &b.Signed.ID, &b.Signed.Key, &b.Signed.Sig, &b.Kyber.ID, &b.Kyber.Key, &b.Kyber.Sig, &shared)
		if errors.Is(err, sql.ErrNoRows) {
			continue // gerade abgemeldet: der Client merkt es beim Senden
		}
		if err != nil {
			internalError(w, r, err)
			return
		}
		if !shared && !slices.Contains(guards, b.UserID) {
			httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden, nil)
			return
		}
		var k publicKey
		err = tx.QueryRowContext(r.Context(), `
			DELETE FROM chat_prekeys WHERE device_id = ?1
			  AND key_id = (SELECT MIN(key_id) FROM chat_prekeys WHERE device_id = ?1)
			RETURNING key_id, key`, id).Scan(&k.ID, &k.Key)
		if err == nil {
			b.PreKey = &k
		} else if !errors.Is(err, sql.ErrNoRows) {
			internalError(w, r, err)
			return
		}
		out = append(out, b)
	}
	if err := tx.Commit(); err != nil {
		internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}
