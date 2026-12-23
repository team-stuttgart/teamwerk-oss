package members

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/team-stuttgart/teamwerk-oss/internal/config"
	"github.com/team-stuttgart/teamwerk-oss/internal/files"
	"github.com/team-stuttgart/teamwerk-oss/internal/httpx"
	"github.com/team-stuttgart/teamwerk-oss/internal/mailer"
	"github.com/team-stuttgart/teamwerk-oss/internal/settings"
)

// WelcomeEmailHandler versendet die Begrüßungsmail. Betreff und Text pflegt der
// Vorstand unter Einstellungen → Verein (settings.GetWelcomeMail, sonst
// neutraler Standard); Anhänge sind die im Dokumente-Bereich markierten
// Dateien (files.WelcomeAttachments). Empfänger sind das Konto des Mitglieds
// und die Konten der verknüpften Eltern (family_links); die Mail geht an alle,
// wenn die Vorstandsauswahl nichts anderes bestimmt.
type WelcomeEmailHandler struct {
	db     *sql.DB
	mailer *mailer.Mailer
	cfg    *config.Config
}

func NewWelcomeEmailHandler(db *sql.DB, m *mailer.Mailer, cfg *config.Config) *WelcomeEmailHandler {
	return &WelcomeEmailHandler{db: db, mailer: m, cfg: cfg}
}

// WelcomeRecipient ist eine mögliche Adresse der Begrüßungsmail.
type WelcomeRecipient struct {
	UserID   int    `json:"user_id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Relation string `json:"relation"` // "member" (eigenes Konto) | "parent" (Elternkonto)
}

// recipients liefert das Konto des Mitglieds und die Konten seiner Eltern, die
// eine E-Mail-Adresse haben, jedes Konto einmal; das Mitglied zuerst.
func (h *WelcomeEmailHandler) recipients(ctx context.Context, memberID string) ([]WelcomeRecipient, error) {
	rows, err := h.db.QueryContext(ctx, `
		SELECT u.id, TRIM(u.first_name || ' ' || u.last_name), u.email, 'member'
		  FROM members m JOIN users u ON u.id = m.user_id
		 WHERE m.id = ? AND COALESCE(u.email, '') <> ''
		UNION ALL
		SELECT u.id, TRIM(u.first_name || ' ' || u.last_name), u.email, 'parent'
		  FROM family_links fl JOIN users u ON u.id = fl.parent_user_id
		 WHERE fl.member_id = ? AND COALESCE(u.email, '') <> ''
		 ORDER BY 4, 1`, memberID, memberID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []WelcomeRecipient{}
	seen := map[int]bool{}
	for rows.Next() {
		var rc WelcomeRecipient
		if err := rows.Scan(&rc.UserID, &rc.Name, &rc.Email, &rc.Relation); err != nil {
			return nil, err
		}
		if !seen[rc.UserID] {
			seen[rc.UserID] = true
			out = append(out, rc)
		}
	}
	return out, rows.Err()
}

// Recipients liefert die möglichen Empfänger und ob die Mail schon verschickt wurde.
//
// GET /api/members/{id}/welcome-email/recipients
func (h *WelcomeEmailHandler) Recipients(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var sentAt sql.NullString
	if err := h.db.QueryRowContext(r.Context(),
		`SELECT welcome_email_sent_at FROM members WHERE id = ?`, id).Scan(&sentAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			httpx.WriteError(w, r, http.StatusNotFound, httpx.CodeNotFound, err)
			return
		}
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	list, err := h.recipients(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"recipients": list,
		"sent_at":    sentAt.String,
	})
}

// Send verschickt die Begrüßungsmail an das Mitglied und seine Eltern.
//
// POST /api/members/{id}/welcome-email, Body optional: {"recipient_user_ids":[…]}
// schränkt die Empfänger ein. Jede ID muss zu den möglichen Empfängern des
// Mitglieds gehören, sonst 400.
func (h *WelcomeEmailHandler) Send(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var firstName, lastName, gender, memberNumber string
	var joinDate, welcomeSentAt sql.NullString

	err := h.db.QueryRowContext(r.Context(), `
		SELECT first_name, last_name, COALESCE(gender,'u'),
		       COALESCE(member_number,''), join_date, welcome_email_sent_at
		FROM members WHERE id = ?`, id,
	).Scan(&firstName, &lastName, &gender, &memberNumber, &joinDate, &welcomeSentAt)
	if err != nil {
		http.Error(w, "member not found", http.StatusNotFound)
		return
	}

	var body struct {
		RecipientUserIDs []int `json:"recipient_user_ids"`
	}
	if raw, _ := io.ReadAll(io.LimitReader(r.Body, 1<<16)); len(raw) > 0 {
		if err := json.Unmarshal(raw, &body); err != nil {
			httpx.WriteError(w, r, http.StatusBadRequest, httpx.CodeInvalidBody, err)
			return
		}
	}

	possible, err := h.recipients(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	targets := possible
	if body.RecipientUserIDs != nil {
		byID := make(map[int]WelcomeRecipient, len(possible))
		for _, rc := range possible {
			byID[rc.UserID] = rc
		}
		targets = nil
		for _, uid := range body.RecipientUserIDs {
			rc, ok := byID[uid]
			if !ok {
				httpx.WriteError(w, r, http.StatusBadRequest, "invalid_recipient", nil)
				return
			}
			targets = append(targets, rc)
			delete(byID, uid)
		}
	}
	if len(targets) == 0 {
		http.Error(w, "no recipient with an email address", http.StatusBadRequest)
		return
	}
	if welcomeSentAt.Valid && welcomeSentAt.String != "" {
		http.Error(w, "welcome email already sent", http.StatusConflict)
		return
	}

	salutation := "Liebe/r"
	switch gender {
	case "m":
		salutation = "Lieber"
	case "f":
		salutation = "Liebe"
	}

	dateStr := time.Now().Format("02.01.2006")
	if joinDate.Valid && len(joinDate.String) >= 10 {
		if t, err := time.Parse("2006-01-02", joinDate.String[:10]); err == nil {
			dateStr = t.Format("02.01.2006")
		}
	}

	memberNum := memberNumber
	if memberNum == "" {
		memberNum = "–"
	}

	tmpl, err := settings.GetWelcomeMail(r.Context(), h.db)
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}
	var legalName sql.NullString
	_ = h.db.QueryRowContext(r.Context(), `SELECT name FROM clubs ORDER BY id LIMIT 1`).Scan(&legalName)
	subject, text := settings.RenderWelcome(tmpl, settings.WelcomeValues{
		Anrede: salutation, Vorname: firstName, Nachname: lastName,
		Eintrittsdatum: dateStr, Mitgliedsnummer: memberNum,
		Verein: h.cfg.ClubName, Vereinsname: legalName.String,
	})

	attachments, err := files.WelcomeAttachments(r.Context(), h.db, h.cfg.FilesDir)
	if errors.Is(err, files.ErrWelcomeAttachmentsTooLarge) {
		httpx.WriteError(w, r, http.StatusConflict, "welcome_attachments_too_large", nil)
		return
	}
	if err != nil {
		httpx.WriteError(w, r, http.StatusInternalServerError, httpx.CodeInternal, err)
		return
	}

	sent, failed := 0, 0
	var lastErr error
	for _, rc := range targets {
		if err := h.mailer.SendWithAttachments(rc.Email, subject, text, attachments); err != nil {
			failed++
			lastErr = err
			continue
		}
		sent++
	}
	if sent == 0 {
		httpx.WriteError(w, r, http.StatusBadGateway, "mail_delivery_failed", lastErr)
		return
	}

	sentAt := time.Now().UTC().Format(time.RFC3339)
	h.db.ExecContext(r.Context(),
		`UPDATE members SET welcome_email_sent_at = ? WHERE id = ?`, sentAt, id)

	httpx.WriteJSON(w, http.StatusOK, map[string]any{"sent_at": sentAt, "sent": sent, "failed": failed})
}
