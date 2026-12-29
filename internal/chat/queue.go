package chat

import (
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/httpx"
)

// Zustellung an Geräte: Abholen und Quittieren, erneutes Verschlüsseln durch den
// Absender und die Übertragung des Verlaufs zwischen eigenen Geräten.

const maxTransferLen = 16 << 20

func (h *Handler) deviceQuery(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.URL.Query().Get("device"))
	if err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, err)
		return 0, false
	}
	if auth.ClaimsFromCtx(r.Context()).ImpersonatedBy != nil {
		httpx.WriteError(w, r, http.StatusForbidden, codeImpersonated, nil)
		return 0, false
	}
	return id, h.requireOwnDevice(w, r, id)
}

// GET /api/chat/e2ee/queue?device=<id> — älteste Umschläge zuerst; gelöscht wird
// erst mit der Quittung.
func (h *Handler) DeviceQueue(w http.ResponseWriter, r *http.Request) {
	device, ok := h.deviceQuery(w, r)
	if !ok {
		return
	}
	// Höchstens stündlich schreiben: die Route läuft bei jeder neuen Nachricht.
	if _, err := h.db.ExecContext(r.Context(), `
		UPDATE chat_devices SET last_seen_at = CURRENT_TIMESTAMP WHERE id = ? AND last_seen_at < datetime('now', '-1 hour')`, device); err != nil {
		internalError(w, r, err)
		return
	}
	rows, err := h.db.QueryContext(r.Context(), `
		SELECT q.id, COALESCE(q.message_id, 0), COALESCE(m.conversation_id, 0), COALESCE(q.report_id, 0),
		       q.sender_user_id, q.sender_device_id, q.kind, q.body, m.enc_body, COALESCE(m.sent_at, q.created_at)
		FROM chat_queue q LEFT JOIN messages m ON m.id = q.message_id
		WHERE q.device_id = ? ORDER BY q.id LIMIT 200`, device)
	if err != nil {
		internalError(w, r, err)
		return
	}
	defer rows.Close()
	type item struct {
		ID        int    `json:"id"`
		MessageID int    `json:"messageId"`
		ConvID    int    `json:"conversationId"`
		ReportID  int    `json:"reportId"`
		UserID    int    `json:"userId"`
		DeviceID  int    `json:"deviceId"`
		Kind      int    `json:"kind"`
		Body      string `json:"body"`
		// Enc ist der Stand der Nachricht (Kennung, Prüfwert, Gruppeninhalt);
		// leer, wenn sie inzwischen gelöscht wurde.
		Enc    string `json:"enc"`
		SentAt string `json:"sentAt"`
	}
	out := []item{}
	for rows.Next() {
		var it item
		var enc sql.NullString
		if err := rows.Scan(&it.ID, &it.MessageID, &it.ConvID, &it.ReportID, &it.UserID, &it.DeviceID, &it.Kind, &it.Body, &enc, &it.SentAt); err != nil {
			internalError(w, r, err)
			return
		}
		it.Enc = enc.String
		out = append(out, it)
	}
	writeJSON(w, http.StatusOK, out)
}

// POST /api/chat/e2ee/queue/ack {device, upTo}
func (h *Handler) AckQueue(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Device int `json:"device"`
		UpTo   int `json:"upTo"`
	}
	if !h.e2eeWrite(w, r, 1024, &body) || !h.requireOwnDevice(w, r, body.Device) {
		return
	}
	if _, err := h.db.ExecContext(r.Context(), `DELETE FROM chat_queue WHERE device_id = ? AND id <= ?`, body.Device, body.UpTo); err != nil {
		internalError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// POST /api/chat/messages/{id}/resend-request {device}
//
// Dieses Gerät konnte eine Nachricht nicht öffnen. Ob es sie noch einmal bekommt,
// entscheidet das Gerät des Absenders: nur, wer sie ursprünglich bekommen sollte.
func (h *Handler) RequestResend(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	msgID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, err)
		return
	}
	var convID, senderID int
	if err := h.db.QueryRowContext(r.Context(),
		`SELECT conversation_id, sender_id FROM messages WHERE id = ? AND deleted_at IS NULL AND enc_body IS NOT NULL`, msgID).
		Scan(&convID, &senderID); err != nil || !h.canSeeMessage(r, convID, msgID, claims.UserID) {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
		return
	}
	var body struct {
		Device int `json:"device"`
	}
	if !h.e2eeWrite(w, r, 1024, &body) || !h.requireOwnDevice(w, r, body.Device) {
		return
	}
	if _, err := h.db.ExecContext(r.Context(),
		`INSERT OR IGNORE INTO chat_resends (message_id, user_id, device_id) VALUES (?, ?, ?)`, msgID, claims.UserID, body.Device); err != nil {
		internalError(w, r, err)
		return
	}
	h.hub.BroadcastToUser(senderID, "chat:resend")
	w.WriteHeader(http.StatusAccepted)
}

// GET /api/chat/e2ee/resends?device=<id> — von diesem Gerät gesendete Nachrichten,
// die jemand noch braucht und jetzt bekommen kann. Nur das sendende Gerät weiß, an
// wen sie ging.
func (h *Handler) PendingResends(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	device, ok := h.deviceQuery(w, r)
	if !ok {
		return
	}
	rows, err := h.db.QueryContext(r.Context(), `
		SELECT x.message_id, m.conversation_id, x.user_id, x.device_id
		FROM chat_resends x
		JOIN messages m ON m.id = x.message_id AND m.sender_id = ? AND m.deleted_at IS NULL AND json_extract(m.enc_body, '$.d') = ?
		JOIN conversation_members cm ON cm.conversation_id = m.conversation_id AND cm.user_id = x.user_id AND cm.left_at IS NULL
		WHERE EXISTS (SELECT 1 FROM chat_devices d WHERE d.user_id = x.user_id AND d.removed_at IS NULL
		              AND (x.device_id = 0 OR d.id = x.device_id))
		ORDER BY x.message_id LIMIT 200`, claims.UserID, device)
	if err != nil {
		internalError(w, r, err)
		return
	}
	defer rows.Close()
	type item struct {
		MessageID int `json:"messageId"`
		ConvID    int `json:"conversationId"`
		UserID    int `json:"userId"`
		DeviceID  int `json:"deviceId"`
	}
	out := []item{}
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.MessageID, &it.ConvID, &it.UserID, &it.DeviceID); err != nil {
			internalError(w, r, err)
			return
		}
		out = append(out, it)
	}
	writeJSON(w, http.StatusOK, out)
}

// POST /api/chat/messages/{id}/envelopes {device, userId, deviceId, env}
//
// Der Absender verschlüsselt eine eigene Nachricht für Geräte einer Person noch
// einmal. Leeres env = er lehnt ab; die Anfrage ist damit erledigt.
func (h *Handler) ResendMessage(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	msgID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, err)
		return
	}
	var convID int
	err = h.db.QueryRowContext(r.Context(),
		`SELECT conversation_id FROM messages WHERE id = ? AND sender_id = ? AND deleted_at IS NULL`, msgID, claims.UserID).Scan(&convID)
	if err != nil {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
		return
	}
	var body struct {
		Device   int      `json:"device"`
		UserID   int      `json:"userId"`
		DeviceID int      `json:"deviceId"`
		Env      []cipher `json:"env"`
	}
	if !h.e2eeWrite(w, r, 1<<20, &body) || !h.requireOwnDevice(w, r, body.Device) {
		return
	}
	if !validCiphers(body.Env) {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeValidation, nil)
		return
	}
	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		internalError(w, r, err)
		return
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(r.Context(),
		`DELETE FROM chat_resends WHERE message_id = ? AND user_id = ? AND device_id = ?`, msgID, body.UserID, body.DeviceID)
	if err != nil {
		internalError(w, r, err)
		return
	}
	// Ein anderes eigenes Gerät war schneller.
	if n, _ := res.RowsAffected(); n == 0 {
		httpx.WriteError(w, r, http.StatusConflict, httpx.CodeConflict, nil)
		return
	}
	for _, c := range body.Env {
		res, err := tx.ExecContext(r.Context(), `
			INSERT INTO chat_queue (device_id, message_id, sender_user_id, sender_device_id, kind, body)
			SELECT d.id, ?, ?, ?, ?, ? FROM chat_devices d
			JOIN conversation_members cm ON cm.user_id = d.user_id AND cm.conversation_id = ? AND cm.left_at IS NULL AND cm.history_after_id < ?
			WHERE d.id = ? AND d.user_id = ? AND d.removed_at IS NULL`,
			msgID, claims.UserID, body.Device, c.Kind, c.Body, convID, msgID, c.Device, body.UserID)
		if err != nil {
			internalError(w, r, err)
			return
		}
		if n, _ := res.RowsAffected(); n == 0 {
			httpx.WriteError(w, r, http.StatusConflict, codeDevicesStale, nil)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		internalError(w, r, err)
		return
	}
	if len(body.Env) > 0 {
		h.hub.BroadcastToUser(body.UserID, fmt.Sprintf("chat:resent:%d", convID))
	}
	w.WriteHeader(http.StatusNoContent)
}

var transferID = regexp.MustCompile(`^[0-9a-f]{64}$`)

func (h *Handler) transferParams(w http.ResponseWriter, r *http.Request) (string, int, bool) {
	id := chi.URLParam(r, "transfer")
	if !transferID.MatchString(id) {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, nil)
		return "", 0, false
	}
	device, ok := h.deviceQuery(w, r)
	return id, device, ok
}

// PUT /api/chat/e2ee/transfers/{transfer}?device=<id> — verschlüsselter Verlauf
// dieses Geräts. Den Schlüssel kennt nur, wer den QR-Code gesehen hat.
func (h *Handler) PutTransfer(w http.ResponseWriter, r *http.Request) {
	id, device, ok := h.transferParams(w, r)
	if !ok || !h.e2eeWrite(w, r, 0, nil) {
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxTransferLen))
	if err != nil || len(data) == 0 {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidBody, err)
		return
	}
	userID := auth.ClaimsFromCtx(r.Context()).UserID
	if _, err := h.db.ExecContext(r.Context(), `DELETE FROM chat_transfers WHERE device_id = ? OR created_at < datetime('now', '-10 minutes')`, device); err != nil {
		internalError(w, r, err)
		return
	}
	if _, err := h.db.ExecContext(r.Context(),
		`INSERT INTO chat_transfers (id, user_id, device_id, data) VALUES (?, ?, ?, ?)`, id, userID, device, data); err != nil {
		internalError(w, r, err)
		return
	}
	h.hub.BroadcastToUser(userID, "chat:transfer")
	w.WriteHeader(http.StatusNoContent)
}

// GET /api/chat/e2ee/transfers/{transfer}?device=<id> — Verlauf des anderen
// eigenen Geräts; 404, solange es noch nichts geschickt hat. Abholen löscht ihn.
func (h *Handler) GetTransfer(w http.ResponseWriter, r *http.Request) {
	id, device, ok := h.transferParams(w, r)
	if !ok {
		return
	}
	var data []byte
	err := h.db.QueryRowContext(r.Context(), `
		DELETE FROM chat_transfers WHERE id = ? AND user_id = ? AND device_id != ? AND created_at >= datetime('now', '-10 minutes')
		RETURNING data`, id, auth.ClaimsFromCtx(r.Context()).UserID, device).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
		return
	}
	if err != nil {
		internalError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", "attachment")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(data)
}
