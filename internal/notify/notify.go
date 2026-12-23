// Package notify provides a category-aware notification fan-out facade.
// Callers pass a category (e.g. "duties") and the facade dispatches push and
// email per user according to notification_preferences.
package notify

import (
	"database/sql"
	"fmt"
	"log/slog"
	"strings"

	"github.com/team-stuttgart/teamwerk-oss/internal/background"
	appconfig "github.com/team-stuttgart/teamwerk-oss/internal/config"
	"github.com/team-stuttgart/teamwerk-oss/internal/eventlog"
	"github.com/team-stuttgart/teamwerk-oss/internal/mailer"
	"github.com/team-stuttgart/teamwerk-oss/internal/push"
)

// options steuert die Zustellzweige. Der Event-Log ist bewusst nicht
// abschaltbar — er ist per Definition vollständig.
type options struct {
	noEmail      bool
	skipPushPref bool
}

// Option konfiguriert einen einzelnen Send-Aufruf. Variadisch, damit die
// bestehenden Aufrufstellen unverändert gültig bleiben.
type Option func(*options)

// NoEmail unterdrückt den Email-Zweig vollständig.
//
// Für Meldungen, die bewusst push-only sind (Mitfahr-Paarungen,
// Spielbericht-Freigabe), und für Aufrufer, die eine eigene, fachlich
// abweichende Mail bauen (der Dienst-Reminder verschickt eine strukturierte
// Liste aller offenen Slots, keine Ein-Zeilen-Meldung).
func NoEmail() Option { return func(o *options) { o.noEmail = true } }

// SkipPushPref sendet Push unabhängig von notification_preferences.
//
// Ausschließlich für Meldungen, deren Nichtzustellung Datenverlust bedeutet —
// derzeit nur die Video-Löschwarnung. Der Email-Zweig bleibt
// präferenzgesteuert: wer keine Mails will, bekommt trotzdem keine.
func SkipPushPref() Option { return func(o *options) { o.skipPushPref = true } }

// Send fans out a notification for the given category to the given users.
//
// Reihenfolge ist das Wesentliche: der Event-Log wird aus der UNGEFILTERTEN
// Empfängerliste geschrieben, bevor irgendeine Präferenz ausgewertet wird.
// `userIDs` beantwortet "wen betrifft das?", notification_preferences
// beantwortet "auf welchem Weg erfährt er es?" — zwei Fragen, die vor dem
// event-log-Change unbeabsichtigt gekoppelt waren. Stünde der Log hinter dem
// Filter, wäre er für genau die Nutzer leer, für die er am wertvollsten ist:
// die mit abgeschalteten Pushes.
//
// Push goes to users with push_enabled=1 (default true).
// Email goes to users with email_enabled=1 (default false).
// Both default values match notification_preferences semantics.
//
// Send is fire-and-forget for email (one background job, at most mailParallel
// SMTP connections at a time). Push runs synchronously inside push.SendToUsers
// (bounded parallel per subscription).
//
// Send is a package var (not a plain func) so tests can capture which category
// and recipients a domain handler dispatches, without standing up the full
// push/email path. Production callers use notify.Send(...) unchanged.
var Send = func(db *sql.DB, cfg *appconfig.Config, userIDs []int, category, title, body, url string, opts ...Option) {
	if len(userIDs) == 0 {
		return
	}

	var o options
	for _, opt := range opts {
		opt(&o)
	}

	// Geschlossene Konten bekommen weder Log-Zeile noch Push noch Mail — noch
	// vor dem Event-Log, damit auch dort nichts Neues zu einem Konto entsteht,
	// das ohne Personendaten stillgelegt ist.
	userIDs = DropClosed(db, userIDs)
	if len(userIDs) == 0 {
		return
	}

	eventlog.Record(db, userIDs, category, title, body, url)

	pushUIDs := userIDs
	if !o.skipPushPref {
		pushUIDs = push.FilterByPushPref(db, userIDs, category)
	}
	if len(pushUIDs) > 0 {
		push.SendToUsers(db, cfg, pushUIDs, title, body, url)
	}

	if o.noEmail {
		return
	}
	mailUIDs := filterByEmailPref(db, userIDs, category)
	if len(mailUIDs) == 0 {
		return
	}
	background.Go("notify.sendCategoryEmail", func() {
		background.Each("notify.sendCategoryEmail", len(mailUIDs), mailParallel, func(i int) {
			sendCategoryEmail(db, cfg, mailUIDs[i], title, body, url)
		})
	})
}

// DropClosed entfernt geschlossene Konten (users.closed_at) aus einer
// Empfängerliste. Gefiltert wird über die geschlossenen: unbekannte IDs bleiben
// unberührt. Bei einem Query-Fehler bleibt die Liste unverändert (Meldung vor
// Verlust), der Fehler wird protokolliert.
func DropClosed(db *sql.DB, userIDs []int) []int {
	if len(userIDs) == 0 {
		return userIDs
	}
	args := make([]any, len(userIDs))
	ph := make([]string, len(userIDs))
	for i, id := range userIDs {
		args[i], ph[i] = id, "?"
	}
	rows, err := db.Query(`SELECT id FROM users WHERE closed_at IS NOT NULL AND id IN (`+strings.Join(ph, ",")+`)`, args...)
	if err != nil {
		slog.Error("notify.DropClosed: query failed", "error", err)
		return userIDs
	}
	defer rows.Close()
	closed := map[int]bool{}
	for rows.Next() {
		var id int
		if rows.Scan(&id) == nil {
			closed[id] = true
		}
	}
	if len(closed) == 0 {
		return userIDs
	}
	out := make([]int, 0, len(userIDs))
	for _, id := range userIDs {
		if !closed[id] {
			out = append(out, id)
		}
	}
	return out
}

// mailParallel begrenzt gleichzeitige SMTP-Verbindungen je Meldung. Vorher
// öffnete jeder Empfänger seine eigene; Provider drosseln oder lehnen das ab.
const mailParallel = 3

// SendAsync ist die asynchrone Fassade über Send (2.1/2.2): sie feuert den
// kompletten Fan-out (Event-Log, Push, Mail) in einer über internal/background
// panic-sicher gestarteten Goroutine ab und kehrt sofort zurück. Für Aufrufer
// im HTTP-Pfad, die den Versand bewusst fire-and-forget betreiben, aber dabei
// nicht mehr — wie vor diesem Change — einen unbehandelten Panic riskieren
// dürfen, der den ganzen Prozess mitreißt.
func SendAsync(db *sql.DB, cfg *appconfig.Config, userIDs []int, category, title, body, url string, opts ...Option) {
	// Send ist eine austauschbare Variable (Test-Doubles); im Request greifen,
	// nicht erst im Hintergrund — sonst konkurriert der Lesezugriff mit dem
	// Zurücksetzen im Test-Cleanup.
	send := Send
	background.Go("notify.Send", func() {
		send(db, cfg, userIDs, category, title, body, url, opts...)
	})
}

// Message ist eine Benachrichtigung für SendAsyncSeq.
type Message struct {
	UserIDs                    []int
	Category, Title, Body, URL string
	Opts                       []Option
}

// SendAsyncSeq verschickt mehrere Meldungen in EINEM Hintergrund-Job, in der
// gegebenen Reihenfolge (z. B. erst Dienst-, dann Terminabsage). Wie SendAsync
// wartet die Antwort nicht auf den Fan-out.
func SendAsyncSeq(db *sql.DB, cfg *appconfig.Config, msgs ...Message) {
	send := Send // Test-Double im Request greifen, siehe SendAsync
	background.Go("notify.SendSeq", func() {
		for _, m := range msgs {
			send(db, cfg, m.UserIDs, m.Category, m.Title, m.Body, m.URL, m.Opts...)
		}
	})
}

// FilterByEmailPref returns the subset of userIDs that have email_enabled=1
// for the given category. Users without a row default to false.
func FilterByEmailPref(db *sql.DB, userIDs []int, category string) []int {
	return filterByEmailPref(db, userIDs, category)
}

// filterByEmailPref returns the subset of userIDs that have email_enabled=1
// for the given category. Users without a row default to false.
func filterByEmailPref(db *sql.DB, userIDs []int, category string) []int {
	if len(userIDs) == 0 {
		return nil
	}
	args := make([]any, len(userIDs)+1)
	args[0] = category
	placeholders := make([]string, len(userIDs))
	for i, id := range userIDs {
		args[i+1] = id
		placeholders[i] = "?"
	}
	query := fmt.Sprintf(
		`SELECT user_id FROM notification_preferences
		 WHERE category = ? AND email_enabled = 1 AND user_id IN (%s)`,
		strings.Join(placeholders, ","),
	)
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var result []int
	for rows.Next() {
		var id int
		rows.Scan(&id)
		result = append(result, id)
	}
	return result
}

// SendEmail loads the user's email and sends a plain-text notification mail.
// The body gets a direct-link line appended pointing into the app.
// Exported so callers outside the package can reuse the email dispatch path.
func SendEmail(db *sql.DB, cfg *appconfig.Config, userID int, title, body, url string) {
	sendCategoryEmail(db, cfg, userID, title, body, url)
}

// sendCategoryEmail loads the user's email and sends a plain-text notification mail.
// The body gets a direct-link line appended pointing into the app.
func sendCategoryEmail(db *sql.DB, cfg *appconfig.Config, userID int, title, body, url string) {
	var email string
	if err := db.QueryRow(`SELECT email FROM users WHERE id = ?`, userID).Scan(&email); err != nil || email == "" {
		return
	}
	fullBody := body
	if url != "" {
		fullBody = body + "\n\nDirektlink: " + cfg.BaseURL + url
	}
	m := mailer.New(cfg.SMTP, cfg.BaseURL, cfg.ClubName, cfg.MailerDisabled)
	if err := sendMail(m, email, title, fullBody); err != nil {
		slog.Error("send mail failed", "user", userID, "error", err)
	}
}

// sendMail is the seam over Mailer.Send. Tests override it to capture the
// composed message (subject/body) without a real SMTP dial.
var sendMail = func(m *mailer.Mailer, to, subject, body string) error {
	return m.Send(to, subject, body)
}
