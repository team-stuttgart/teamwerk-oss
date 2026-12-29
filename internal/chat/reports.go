package chat

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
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

// reportRecipients: zuständige Personen mit mindestens einem Gerät, ohne die
// gemeldete und die meldende Person.
func (h *Handler) reportRecipients(r *http.Request, reporterID, reportedID int) ([]devicePeer, error) {
	ids, err := rights.UsersWith(r.Context(), h.db, rights.Kinderschutz, rights.Read, rights.ClubScope)
	if err != nil {
		return nil, err
	}
	ids = slices.DeleteFunc(ids, func(id int) bool {
		return id == reporterID || id == reportedID || h.userClosed(r, id)
	})
	peers, err := h.loadPeers(r, ids)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(peers, func(p devicePeer) bool { return len(p.Devices) == 0 }), nil
}

// GET /api/chat/messages/{id}/report-recipients
func (h *Handler) ReportRecipients(w http.ResponseWriter, r *http.Request) {
	_, senderID, ok := h.reportTarget(w, r)
	if !ok {
		return
	}
	rec, err := h.reportRecipients(r, auth.ClaimsFromCtx(r.Context()).UserID, senderID)
	if err != nil {
		internalError(w, r, err)
		return
	}
	if len(rec) == 0 {
		httpx.WriteError(w, r, http.StatusConflict, codeNoRecipient, nil)
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

// reportFrank ist der Prüfwert einer Nachricht, wie ihn der Server beim Senden
// festgehalten hat. Er wird mit der Meldung gesichert, damit ein späteres
// Löschen des Chats den Beleg nicht vernichtet.
type reportFrank struct {
	MessageID int    `json:"messageId"`
	UserID    int    `json:"userId"`
	Frank     string `json:"frank"`
}

// reportContext ist, wie viele Nachrichten vor der gemeldeten belegt werden.
const reportContext = 20

func franksFor(ctx context.Context, q queryer, msgID int) (string, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT f.message_id, m.sender_id, f.frank FROM chat_franks f JOIN messages m ON m.id = f.message_id
		WHERE f.message_id IN (
		  SELECT id FROM messages WHERE id <= ?1 AND conversation_id = (SELECT conversation_id FROM messages WHERE id = ?1)
		  ORDER BY id DESC LIMIT ?2)`, msgID, reportContext+1)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	out := []reportFrank{}
	for rows.Next() {
		var f reportFrank
		if err := rows.Scan(&f.MessageID, &f.UserID, &f.Frank); err != nil {
			return "", err
		}
		out = append(out, f)
	}
	b, err := json.Marshal(out)
	return string(b), errors.Join(err, rows.Err())
}

// POST /api/chat/messages/{id}/report {device, sealed, env}
//
// sealed ist der Inhalt unter einem Einmal-Schlüssel, env trägt diesen Schlüssel
// zu jedem Gerät der zuständigen Personen.
func (h *Handler) ReportMessage(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	msgID, senderID, ok := h.reportTarget(w, r)
	if !ok {
		return
	}
	var body struct {
		Device int      `json:"device"`
		Sealed string   `json:"sealed"`
		Env    []cipher `json:"env"`
	}
	if !h.e2eeWrite(w, r, 2*maxReportLen, &body) {
		return
	}
	rec, err := h.reportRecipients(r, claims.UserID, senderID)
	if err != nil {
		internalError(w, r, err)
		return
	}
	owner := map[int]int{}
	for _, p := range rec {
		for _, d := range p.Devices {
			owner[d.ID] = p.UserID
		}
	}
	own, err := ownsDevice(r.Context(), h.db, claims.UserID, body.Device)
	if err != nil {
		internalError(w, r, err)
		return
	}
	if !own || !validB64(body.Sealed, maxReportLen) || len(body.Env) == 0 || !validCiphers(body.Env) ||
		slices.ContainsFunc(body.Env, func(c cipher) bool { return owner[c.Device] == 0 }) {
		httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeValidation, nil)
		return
	}

	tx, err := h.db.BeginTx(r.Context(), nil)
	if err != nil {
		internalError(w, r, err)
		return
	}
	defer tx.Rollback()
	franks, err := franksFor(r.Context(), tx, msgID)
	if err != nil {
		internalError(w, r, err)
		return
	}
	res, err := tx.ExecContext(r.Context(), `
		INSERT INTO chat_reports (message_id, reported_user_id, reporter_id, sealed, franks) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(message_id, reporter_id) DO NOTHING`, msgID, senderID, claims.UserID, body.Sealed, franks)
	if err != nil {
		internalError(w, r, err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		httpx.WriteError(w, r, http.StatusConflict, "already_reported", nil)
		return
	}
	reportID, _ := res.LastInsertId()
	recipients := []int{}
	for _, c := range body.Env {
		uid := owner[c.Device]
		if !slices.Contains(recipients, uid) {
			recipients = append(recipients, uid)
			if _, err := tx.ExecContext(r.Context(), `INSERT INTO chat_report_recipients (report_id, user_id) VALUES (?, ?)`, reportID, uid); err != nil {
				internalError(w, r, err)
				return
			}
		}
		if _, err := tx.ExecContext(r.Context(), `
			INSERT INTO chat_queue (device_id, report_id, sender_user_id, sender_device_id, kind, body) VALUES (?, ?, ?, ?, ?, ?)`,
			c.Device, reportID, claims.UserID, body.Device, c.Kind, c.Body); err != nil {
			internalError(w, r, err)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		internalError(w, r, err)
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

// GET /api/chat/reports — Meldungen, die an den Aufrufer gingen. Lesbar sind sie
// nur auf Geräten, die beim Melden schon angemeldet waren.
func (h *Handler) ListReports(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	// Ein gemeldeter Admin sähe die Meldung sonst in der Ansicht einer
	// zuständigen Person.
	if claims.ImpersonatedBy != nil {
		httpx.WriteError(w, r, http.StatusForbidden, codeImpersonated, nil)
		return
	}
	type report struct {
		ID         int             `json:"id"`
		MessageID  int             `json:"messageId"`
		ReporterID int             `json:"reporterId"`
		Reporter   string          `json:"reporterName"`
		ReportedID int             `json:"reportedUserId"`
		Reported   string          `json:"reportedName"`
		Sealed     string          `json:"sealed"`
		Franks     json.RawMessage `json:"franks"`
		CreatedAt  string          `json:"createdAt"`
		ClosedAt   *string         `json:"closedAt"`
	}
	rows, err := h.db.QueryContext(r.Context(), `
		SELECT c.id, c.message_id, c.reporter_id, a.first_name || ' ' || a.last_name,
		       c.reported_user_id, b.first_name || ' ' || b.last_name, c.sealed, c.franks, c.created_at, c.closed_at
		FROM chat_reports c
		JOIN chat_report_recipients k ON k.report_id = c.id AND k.user_id = ?
		JOIN users a ON a.id = c.reporter_id
		JOIN users b ON b.id = c.reported_user_id
		WHERE c.reported_user_id != ?
		ORDER BY c.closed_at IS NOT NULL, c.id DESC LIMIT 100`, claims.UserID, claims.UserID)
	if err != nil {
		internalError(w, r, err)
		return
	}
	defer rows.Close()
	out := []report{}
	for rows.Next() {
		var x report
		var franks string
		var closed sql.NullString
		if err := rows.Scan(&x.ID, &x.MessageID, &x.ReporterID, &x.Reporter, &x.ReportedID, &x.Reported,
			&x.Sealed, &franks, &x.CreatedAt, &closed); err != nil {
			internalError(w, r, err)
			return
		}
		x.Franks = json.RawMessage(franks)
		if closed.Valid {
			x.ClosedAt = &closed.String
		}
		out = append(out, x)
	}
	writeJSON(w, http.StatusOK, out)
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
		  AND EXISTS (SELECT 1 FROM chat_report_recipients k WHERE k.report_id = chat_reports.id AND k.user_id = ?)`,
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
