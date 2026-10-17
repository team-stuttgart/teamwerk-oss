package settings

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

// Schlüssel für die vom Vorstand gepflegte Begrüßungsmail. Fehlen sie, gilt
// der neutrale Standardtext (DefaultWelcomeSubject/-Body).
const (
	keyWelcomeSubject = "welcome_mail_subject"
	keyWelcomeBody    = "welcome_mail_body"
)

// Platzhalter, die beim Versand ersetzt werden (siehe RenderWelcome).
const (
	DefaultWelcomeSubject = "Herzlich willkommen bei {{Verein}}!"
	DefaultWelcomeBody    = `{{Anrede}} {{Vorname}},

herzlich willkommen bei {{Verein}}! Am {{Eintrittsdatum}} haben wir Dich unter der Mitgliedsnummer {{Mitgliedsnummer}} aufgenommen. Wichtige Unterlagen findest Du im Anhang dieser E-Mail.

Bei Fragen stehen Dir das Trainerteam und der Vorstand jederzeit gerne zur Verfügung.

Mit sportlichen Grüßen
{{Verein}}`
)

// WelcomePlaceholders sind die Platzhalter der Begrüßungsmail mit ihrer
// Bedeutung (für die Pflegemaske).
var WelcomePlaceholders = []struct{ Key, Label string }{
	{"{{Anrede}}", "Liebe/Lieber/Liebe/r je nach Geschlecht"},
	{"{{Vorname}}", "Vorname des Mitglieds"},
	{"{{Nachname}}", "Nachname des Mitglieds"},
	{"{{Eintrittsdatum}}", "Eintrittsdatum (TT.MM.JJJJ)"},
	{"{{Mitgliedsnummer}}", "Mitgliedsnummer"},
	{"{{Verein}}", "Vereinsname der Instanz (CLUB_NAME)"},
	{"{{Vereinsname}}", "Vereinsname aus Einstellungen → Verein"},
}

// MaxWelcomeBodyBytes begrenzt den gepflegten Text.
const MaxWelcomeBodyBytes = 20_000

// ErrWelcomeInvalid signalisiert einen zu langen Text oder einen Betreff mit
// Zeilenumbruch (Header-Injection).
var ErrWelcomeInvalid = errors.New("welcome_mail: ungültiger Betreff oder Text")

// WelcomeMail ist Betreff und Text der Begrüßungsmail (mit Platzhaltern).
type WelcomeMail struct {
	Subject    string `json:"subject"`
	Body       string `json:"body"`
	Configured bool   `json:"configured"`
}

// GetWelcomeMail liefert die gepflegte Begrüßungsmail, sonst den Standard.
func GetWelcomeMail(ctx context.Context, db RowQuerier) (WelcomeMail, error) {
	read := func(key string) (string, error) {
		var v string
		err := db.QueryRowContext(ctx, `SELECT value FROM system_settings WHERE key = ?`, key).Scan(&v)
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return v, err
	}
	subject, err := read(keyWelcomeSubject)
	if err != nil {
		return WelcomeMail{}, err
	}
	body, err := read(keyWelcomeBody)
	if err != nil {
		return WelcomeMail{}, err
	}
	if subject == "" || body == "" {
		return WelcomeMail{Subject: DefaultWelcomeSubject, Body: DefaultWelcomeBody}, nil
	}
	return WelcomeMail{Subject: subject, Body: body, Configured: true}, nil
}

// SetWelcomeMail speichert Betreff und Text; sind beide leer, gilt wieder der
// Standard. updatedBy 0 → NULL.
func SetWelcomeMail(ctx context.Context, db *sql.DB, subject, body string, updatedBy int) error {
	subject, body = strings.TrimSpace(subject), strings.TrimSpace(body)
	if strings.ContainsAny(subject, "\r\n") || len(subject) > 200 || len(body) > MaxWelcomeBodyBytes ||
		(subject == "") != (body == "") {
		return ErrWelcomeInvalid
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck
	if subject == "" {
		if _, err := tx.ExecContext(ctx, `DELETE FROM system_settings WHERE key IN (?, ?)`,
			keyWelcomeSubject, keyWelcomeBody); err != nil {
			return err
		}
		return tx.Commit()
	}
	var updatedByArg any
	if updatedBy > 0 {
		updatedByArg = updatedBy
	}
	for key, value := range map[string]string{keyWelcomeSubject: subject, keyWelcomeBody: body} {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO system_settings (key, value, updated_at, updated_by)
			 VALUES (?, ?, CURRENT_TIMESTAMP, ?)
			 ON CONFLICT(key) DO UPDATE SET value = excluded.value,
			   updated_at = excluded.updated_at, updated_by = excluded.updated_by`,
			key, value, updatedByArg); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// WelcomeValues sind die Werte für die Platzhalter einer konkreten Mail.
type WelcomeValues struct {
	Anrede, Vorname, Nachname, Eintrittsdatum, Mitgliedsnummer, Verein, Vereinsname string
}

// RenderWelcome ersetzt die Platzhalter in Betreff und Text.
func RenderWelcome(w WelcomeMail, v WelcomeValues) (subject, body string) {
	r := strings.NewReplacer(
		"{{Anrede}}", v.Anrede, "{{Vorname}}", v.Vorname, "{{Nachname}}", v.Nachname,
		"{{Eintrittsdatum}}", v.Eintrittsdatum, "{{Mitgliedsnummer}}", v.Mitgliedsnummer,
		"{{Verein}}", v.Verein, "{{Vereinsname}}", v.Vereinsname,
	)
	return r.Replace(w.Subject), r.Replace(w.Body)
}
