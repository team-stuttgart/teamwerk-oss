package chat

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
	"github.com/team-stuttgart/teamwerk-oss/internal/httpx"
	"github.com/team-stuttgart/teamwerk-oss/internal/notify"
	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
)

// Meldungen aus verschlüsselten Chats. Das meldende Gerät verschlüsselt den
// Inhalt für die Personen mit dem Block kinderschutz; der Server sieht nur, wer
// wen gemeldet hat. Die gemeldete Person erfährt nie von der Meldung, auch wenn
// sie selbst zuständig ist.

const maxReportLen = 512 * 1024

const codeNoRecipient = "no_report_recipient"

// reportTarget lädt Absender und Sichtbarkeit der gemeldeten Nachricht; false =
// Antwort ist geschrieben.
func (h *Handler) reportTarget(w http.ResponseWriter, r *http.Request) (msgID, senderID int, ok bool) {
	claims := auth.ClaimsFromCtx(r.Context())
	msgID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, err)
		return 0, 0, false
	}
	var convID int
	if err := h.db.QueryRowContext(r.Context(),
		`SELECT conversation_id, sender_id FROM messages WHERE id = ? AND deleted_at IS NULL AND is_system = 0`, msgID).
		Scan(&convID, &senderID); err != nil || !h.canSeeMessage(r, convID, msgID, claims.UserID) {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
		return 0, 0, false
	}
	if claims.ImpersonatedBy != nil || senderID == claims.UserID {
		httpx.WriteError(w, r, http.StatusForbidden, httpx.CodeForbidden, nil)
		return 0, 0, false
	}
	return msgID, senderID, true
}

// reportRecipients: zuständige Personen mit Konto-Schlüssel, ohne die gemeldete
// und die meldende Person.
func reportRecipients(ctx context.Context, db *sql.DB, reporterID, reportedID int) (map[int]identityKey, error) {
	ids, err := rights.UsersWith(ctx, db, rights.Kinderschutz, rights.Read, rights.ClubScope)
	if err != nil {
		return nil, err
	}
	out := map[int]identityKey{}
	for _, id := range ids {
		if id == reporterID || id == reportedID {
			continue
		}
		var k identityKey
		err := db.QueryRowContext(ctx, `
			SELECT k.id, k.user_id, k.kem_pub, k.sign_pub, k.self_sig FROM chat_identity_keys k
			JOIN users u ON u.id = k.user_id
			WHERE k.user_id = ? AND k.revoked_at IS NULL AND u.closed_at IS NULL`, id).
			Scan(&k.ID, &k.UserID, &k.KemPub, &k.SignPub, &k.SelfSig)
		if err == sql.ErrNoRows {
			continue
		}
		if err != nil {
			return nil, err
		}
		out[id] = k
	}
	return out, nil
}

// GET /api/chat/messages/{id}/report-recipients
func (h *Handler) ReportRecipients(w http.ResponseWriter, r *http.Request) {
	_, senderID, ok := h.reportTarget(w, r)
	if !ok {
		return
	}
	rec, err := reportRecipients(r.Context(), h.db, auth.ClaimsFromCtx(r.Context()).UserID, senderID)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if len(rec) == 0 {
		httpx.WriteError(w, r, http.StatusConflict, codeNoRecipient, nil)
		return
	}
	type recipient struct {
		identityKey
		Name string `json:"name"`
	}
	out := make([]recipient, 0, len(rec))
	for uid, k := range rec {
		out = append(out, recipient{k, h.senderName(r, uid, "")})
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

// POST /api/chat/messages/{id}/report {sealed, recipients: [{userId, keyId, wrapped, sig}]}
func (h *Handler) ReportMessage(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	msgID, senderID, ok := h.reportTarget(w, r)
	if !ok {
		return
	}
	var body struct {
		Sealed     string      `json:"sealed"`
		Recipients []wrapInput `json:"recipients"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 2*maxReportLen)
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidBody, err)
		return
	}
	rec, err := reportRecipients(r.Context(), h.db, claims.UserID, senderID)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	own, err := ownKeyID(r.Context(), h.db, claims.UserID)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	valid := own != 0 && validB64(body.Sealed, maxReportLen) && len(body.Recipients) > 0
	seen := map[int]bool{}
	for _, in := range body.Recipients {
		k, known := rec[in.UserID]
		valid = valid && known && !seen[in.UserID] && in.valid() && *in.KeyID == k.ID
		seen[in.UserID] = true
	}
	if !valid {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeValidation, nil)
		return
	}

	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(r.Context(), `
		INSERT INTO chat_reports (message_id, reported_user_id, reporter_id, sealed) VALUES (?, ?, ?, ?)
		ON CONFLICT(message_id, reporter_id) DO NOTHING`, msgID, senderID, claims.UserID, body.Sealed)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		httpx.WriteError(w, r, http.StatusConflict, "already_reported", nil)
		return
	}
	reportID, _ := res.LastInsertId()
	recipients := make([]int, 0, len(body.Recipients))
	for _, in := range body.Recipients {
		if _, err := tx.ExecContext(r.Context(), `
			INSERT INTO chat_report_keys (report_id, user_id, key_id, wrapped, signer_key_id, sig) VALUES (?, ?, ?, ?, ?, ?)`,
			reportID, in.UserID, *in.KeyID, in.Wrapped, own, in.Sig); err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
			return
		}
		recipients = append(recipients, in.UserID)
	}
	if err := tx.Commit(); err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	for _, uid := range recipients {
		h.hub.BroadcastToUser(uid, "chat:report")
	}
	// Ohne Namen: Push-Texte stehen auf Sperrbildschirmen und im Ereignis-Log.
	notify.SendAsync(h.db, h.cfg, recipients, "sonstiges", "Neue Chat-Meldung",
		"Eine Nachricht wurde gemeldet.", "/kinderschutz")
	w.WriteHeader(http.StatusCreated)
}

// GET /api/chat/reports — Meldungen, die für den Aufrufer verschlüsselt sind.
func (h *Handler) ListReports(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	// Ein gemeldeter Admin sähe die Meldung sonst in der Ansicht einer
	// zuständigen Person.
	if claims.ImpersonatedBy != nil {
		httpx.WriteError(w, r, http.StatusForbidden, codeImpersonated, nil)
		return
	}
	type report struct {
		ID          int         `json:"id"`
		MessageID   int         `json:"messageId"`
		ConvID      int         `json:"conversationId"`
		ReporterID  int         `json:"reporterId"`
		Reporter    string      `json:"reporterName"`
		ReportedID  int         `json:"reportedUserId"`
		Reported    string      `json:"reportedName"`
		Sealed      string      `json:"sealed"`
		KeyID       int         `json:"keyId"`
		Wrapped     string      `json:"wrapped"`
		SignerKeyID int         `json:"signerKeyId"`
		Sig         string      `json:"sig"`
		CreatedAt   string      `json:"createdAt"`
		ClosedAt    *string     `json:"closedAt"`
		Signer      identityKey `json:"signer"`
		// ReportedKeys: alle Schlüssel der gemeldeten Person, um die Echtheit
		// ihrer Nachrichten zu prüfen.
		ReportedKeys []identityKey `json:"reportedKeys"`
	}
	rows, err := h.db.QueryContext(r.Context(), `
		SELECT c.id, c.message_id, COALESCE((SELECT conversation_id FROM messages WHERE id = c.message_id), 0), c.reporter_id, a.first_name || ' ' || a.last_name,
		       c.reported_user_id, b.first_name || ' ' || b.last_name,
		       c.sealed, k.key_id, k.wrapped, k.signer_key_id, k.sig, c.created_at, c.closed_at,
		       s.id, s.user_id, s.kem_pub, s.sign_pub, s.self_sig
		FROM chat_reports c
		JOIN chat_report_keys k ON k.report_id = c.id AND k.user_id = ?
		JOIN chat_identity_keys s ON s.id = k.signer_key_id
		JOIN users a ON a.id = c.reporter_id
		JOIN users b ON b.id = c.reported_user_id
		WHERE c.reported_user_id != ?
		ORDER BY c.closed_at IS NOT NULL, c.id DESC LIMIT 100`, claims.UserID, claims.UserID)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	out := []report{}
	for rows.Next() {
		var x report
		var closed sql.NullString
		if err := rows.Scan(&x.ID, &x.MessageID, &x.ConvID, &x.ReporterID, &x.Reporter, &x.ReportedID, &x.Reported,
			&x.Sealed, &x.KeyID, &x.Wrapped, &x.SignerKeyID, &x.Sig, &x.CreatedAt, &closed,
			&x.Signer.ID, &x.Signer.UserID, &x.Signer.KemPub, &x.Signer.SignPub, &x.Signer.SelfSig); err != nil {
			rows.Close()
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
			return
		}
		if closed.Valid {
			x.ClosedAt = &closed.String
		}
		x.ReportedKeys = []identityKey{}
		out = append(out, x)
	}
	rows.Close()
	for i := range out {
		keys, err := h.db.QueryContext(r.Context(),
			`SELECT id, user_id, kem_pub, sign_pub, self_sig FROM chat_identity_keys WHERE user_id = ?`, out[i].ReportedID)
		if err != nil {
			httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
			return
		}
		for keys.Next() {
			var k identityKey
			if keys.Scan(&k.ID, &k.UserID, &k.KemPub, &k.SignPub, &k.SelfSig) == nil {
				out[i].ReportedKeys = append(out[i].ReportedKeys, k)
			}
		}
		keys.Close()
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

// POST /api/chat/reports/{id}/close — Bearbeitung abgeschlossen; 12 Monate
// danach löscht der Scheduler die Meldung.
func (h *Handler) CloseReport(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	if claims.ImpersonatedBy != nil {
		httpx.WriteError(w, r, http.StatusForbidden, codeImpersonated, nil)
		return
	}
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidID, err)
		return
	}
	res, err := h.db.ExecContext(r.Context(), `
		UPDATE chat_reports SET closed_at = CURRENT_TIMESTAMP
		WHERE id = ? AND closed_at IS NULL AND reported_user_id != ?
		  AND EXISTS (SELECT 1 FROM chat_report_keys k WHERE k.report_id = chat_reports.id AND k.user_id = ?)`,
		id, claims.UserID, claims.UserID)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, nil)
		return
	}
	h.hub.BroadcastToUser(claims.UserID, "chat:report")
	w.WriteHeader(http.StatusNoContent)
}
