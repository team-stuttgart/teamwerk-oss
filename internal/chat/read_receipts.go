package chat

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/team-stuttgart/teamwerk-oss/internal/auth"
)

// advanceReadMark rückt den Wasserstand (conversation_members.last_read_message_id)
// des Lesers auf die höchste Nachricht der Konversation vor und schreibt dann
// genau eine Lese-Marke (message_read_marks) für die Lesezeit. Rückgabe: pro
// Absender die höchste dabei neu gelesene message_id — Grundlage des coalesced
// chat:read-receipt-Events. Ohne Neues (oder bei Fehler) bleibt alles, wie es
// ist, und die Map ist leer.
//
// Nebenläufigkeit ohne Transaktion: das UPDATE greift nur, wenn der Wasserstand
// noch der gelesene ist (Compare-and-Set). Hat ein paralleler Aufruf ihn schon
// vorgerückt, wird mit dem neuen Stand erneut verglichen.
func (h *Handler) advanceReadMark(ctx context.Context, convID, readerID int) map[int]int {
	out := map[int]int{}
	for attempt := 0; attempt < 3; attempt++ {
		var old, newest int
		if err := h.db.QueryRowContext(ctx, `
			SELECT cm.last_read_message_id,
			       COALESCE((SELECT MAX(m.id) FROM messages m WHERE m.conversation_id = cm.conversation_id), 0)
			FROM conversation_members cm
			WHERE cm.conversation_id = ? AND cm.user_id = ?`, convID, readerID).Scan(&old, &newest); err != nil {
			return out
		}
		if newest <= old {
			return out
		}
		// Neu Gelesenes je Absender VOR dem Vorrücken ermitteln: scheitert die
		// Abfrage, bleibt der Wasserstand stehen und der nächste Aufruf holt
		// Events und Marke nach.
		rows, err := h.db.QueryContext(ctx, `
			SELECT m.sender_id, MAX(m.id)
			FROM messages m
			WHERE m.conversation_id = ? AND m.id > ? AND m.id <= ? AND m.sender_id != ?
			GROUP BY m.sender_id`, convID, old, newest, readerID)
		if err != nil {
			return out
		}
		bySender := map[int]int{}
		for rows.Next() {
			var sender, upTo int
			if err := rows.Scan(&sender, &upTo); err != nil {
				rows.Close()
				return out
			}
			bySender[sender] = upTo
		}
		rows.Close()
		res, err := h.db.ExecContext(ctx, `
			UPDATE conversation_members SET last_read_message_id = ?
			WHERE conversation_id = ? AND user_id = ? AND last_read_message_id = ?`,
			newest, convID, readerID, old)
		if err != nil {
			return out
		}
		if n, _ := res.RowsAffected(); n == 0 {
			continue
		}
		out = bySender
		// Nur eigene Nachrichten neu: keine Lesezeit nötig, keine Marke.
		if len(out) > 0 {
			h.writeReadMark(ctx, convID, readerID, newest)
		}
		return out
	}
	return out
}

// readMarkWindowSeconds: eine Lese-Marke, die jünger ist, wird verlängert statt neu
// angelegt. Bei offenem Chat ruft der Client MarkRead für jede eintreffende
// Nachricht; ohne Zusammenfassen entstünde wieder eine Zeile je Nachricht und
// Leser. Die verlängerten Nachrichten kamen nach dem Markenbeginn an, ihre
// Lesezeit ist ihre Sendezeit (MessageReads) — höchstens um das Fenster zu früh.
const readMarkWindowSeconds = 120

// writeReadMark verlängert die jüngste Marke des Lesers, wenn sie im Fenster
// liegt, und legt sonst eine neue an.
func (h *Handler) writeReadMark(ctx context.Context, convID, readerID, upTo int) {
	res, err := h.db.ExecContext(ctx, `
		UPDATE message_read_marks SET up_to_message_id = ?
		WHERE conversation_id = ? AND user_id = ?
		  AND up_to_message_id = (SELECT MAX(up_to_message_id) FROM message_read_marks
		                          WHERE conversation_id = ? AND user_id = ?)
		  AND read_at > CAST(strftime('%s', 'now') AS INTEGER) - ?`,
		upTo, convID, readerID, convID, readerID, readMarkWindowSeconds)
	if err == nil {
		if n, _ := res.RowsAffected(); n > 0 {
			return
		}
	}
	_, _ = h.db.ExecContext(ctx, `
		INSERT OR IGNORE INTO message_read_marks (conversation_id, user_id, up_to_message_id)
		VALUES (?, ?, ?)`, convID, readerID, upTo)
}

// messageReader ist ein Eintrag der Reader-Liste einer Nachricht.
type messageReader struct {
	UserID int    `json:"userId"`
	Name   string `json:"name"`
	ReadAt string `json:"readAt"`
}

// GET /api/chat/messages/{id}/reads
// Liefert die Leser-Liste (ohne den Absender) einer eigenen Nachricht, sortiert
// nach read_at aufsteigend. Nur der Absender darf sie sehen (403 sonst); für
// fehlende oder gelöschte Nachrichten 404.
func (h *Handler) MessageReads(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	msgID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var senderID int
	var deletedAt sql.NullString
	if err := h.db.QueryRowContext(r.Context(),
		`SELECT sender_id, deleted_at FROM messages WHERE id = ?`, msgID).
		Scan(&senderID, &deletedAt); err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if deletedAt.Valid {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	// Reads Dritter sind nur für den Absender sichtbar (WhatsApp-Semantik).
	if senderID != claims.UserID {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	// Leser = Mitglieder, deren Wasserstand die Nachricht abdeckt. Lesezeit =
	// früheste Marke, die sie abdeckt, frühestens die Sendezeit (verlängerte
	// Marke, siehe readMarkWindowSeconds; ohne Marke — nur Seeds — die
	// Sendezeit). Rechnet in Unix-Sekunden (read_at); strftime liefert das
	// RFC3339-Format, das der Treiber für eine DATETIME-Spalte liefert.
	rows, err := h.db.QueryContext(r.Context(), `
		SELECT u.id, u.first_name || ' ' || u.last_name,
		       strftime('%Y-%m-%dT%H:%M:%SZ', MAX(
		         COALESCE((SELECT MIN(mk.read_at) FROM message_read_marks mk
		                   WHERE mk.conversation_id = cm.conversation_id AND mk.user_id = cm.user_id
		                     AND mk.up_to_message_id >= ?), 0),
		         CAST(strftime('%s', m.sent_at) AS INTEGER)), 'unixepoch') AS read_at
		FROM messages m
		JOIN conversation_members cm ON cm.conversation_id = m.conversation_id
		JOIN users u ON u.id = cm.user_id
		WHERE m.id = ? AND cm.user_id != m.sender_id AND cm.last_read_message_id >= m.id
		ORDER BY read_at ASC, u.id ASC`, msgID, msgID)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	readers := []messageReader{}
	for rows.Next() {
		var mr messageReader
		if err := rows.Scan(&mr.UserID, &mr.Name, &mr.ReadAt); err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		readers = append(readers, mr)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(readers)
}

// GET /api/chat/broadcasts/{id}/reads
// Spiegel von MessageReads für Mitteilungen: Leserliste ohne den Absender,
// nach read_at aufsteigend. Nur der Absender darf sie sehen — auch Empfänger
// derselben Mitteilung bekommen 403; unbekannte ID → 404.
func (h *Handler) BroadcastReads(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromCtx(r.Context())
	broadcastID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var senderID int
	if err := h.db.QueryRowContext(r.Context(),
		`SELECT sender_id FROM broadcasts WHERE id = ?`, broadcastID).Scan(&senderID); err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if senderID != claims.UserID {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	rows, err := h.db.QueryContext(r.Context(), `
		SELECT u.id, u.first_name || ' ' || u.last_name, br.read_at
		FROM broadcast_reads br
		JOIN users u ON u.id = br.user_id
		WHERE br.broadcast_id = ? AND br.user_id != ? AND br.read_at IS NOT NULL
		ORDER BY br.read_at ASC`, broadcastID, senderID)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	readers := []messageReader{}
	for rows.Next() {
		var mr messageReader
		if err := rows.Scan(&mr.UserID, &mr.Name, &mr.ReadAt); err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		readers = append(readers, mr)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(readers)
}
