package members

import (
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/UlrichFrank/teamwerk-oss/internal/config"
	"github.com/UlrichFrank/teamwerk-oss/internal/files"
	"github.com/UlrichFrank/teamwerk-oss/internal/httpx"
	"github.com/UlrichFrank/teamwerk-oss/internal/mailer"
	"github.com/UlrichFrank/teamwerk-oss/internal/settings"
)

// WelcomeEmailHandler versendet die Begrüßungsmail. Betreff und Text pflegt der
// Vorstand unter Einstellungen → Verein (settings.GetWelcomeMail, sonst
// neutraler Standard); Anhänge sind die im Dokumente-Bereich markierten
// Dateien (files.WelcomeAttachments).
type WelcomeEmailHandler struct {
	db     *sql.DB
	mailer *mailer.Mailer
	cfg    *config.Config
}

func NewWelcomeEmailHandler(db *sql.DB, m *mailer.Mailer, cfg *config.Config) *WelcomeEmailHandler {
	return &WelcomeEmailHandler{db: db, mailer: m, cfg: cfg}
}

// POST /api/admin/members/{id}/welcome-email
func (h *WelcomeEmailHandler) Send(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var firstName, lastName, gender, memberNumber string
	var joinDate, welcomeSentAt sql.NullString
	var userEmail sql.NullString

	err := h.db.QueryRowContext(r.Context(), `
		SELECT m.first_name, m.last_name, COALESCE(m.gender,'u'),
		       COALESCE(m.member_number,''), m.join_date, m.welcome_email_sent_at,
		       u.email
		FROM members m
		LEFT JOIN users u ON u.id = m.user_id
		WHERE m.id = ?`, id,
	).Scan(&firstName, &lastName, &gender, &memberNumber, &joinDate, &welcomeSentAt, &userEmail)
	if err != nil {
		http.Error(w, "member not found", http.StatusNotFound)
		return
	}

	if !userEmail.Valid || userEmail.String == "" {
		http.Error(w, "no user account linked", http.StatusBadRequest)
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
	subject, body := settings.RenderWelcome(tmpl, settings.WelcomeValues{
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

	if err := h.mailer.SendWithAttachments(userEmail.String, subject, body, attachments); err != nil {
		httpx.WriteError(w, r, http.StatusBadGateway, "mail_delivery_failed", err)
		return
	}

	sentAt := time.Now().UTC().Format(time.RFC3339)
	h.db.ExecContext(r.Context(),
		`UPDATE members SET welcome_email_sent_at = ? WHERE id = ?`, sentAt, id)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"sent_at":"` + sentAt + `"}`))
}
