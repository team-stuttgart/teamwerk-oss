package auth

import (
	"bufio"
	"compress/gzip"
	"context"
	"database/sql"
	"embed"
	"strings"
	"sync"
	"time"
	"unicode"

	"golang.org/x/crypto/bcrypt"
)

// Fehlercodes der Passwort-Richtlinie. Das Frontend übersetzt sie in
// web/src/lib/errors.ts.
const (
	CodePasswordTooShort = "password_too_short"
	CodePasswordTooLong  = "password_too_long"
	CodePasswordReused   = "password_reused"
	CodePasswordCommon   = "password_common"
	CodePasswordPersonal = "password_personal"
	CodePasswordExpired  = "password_expired"
)

//go:embed data/common-passwords.txt.gz
var commonPasswordsFS embed.FS

var (
	commonPasswordsOnce sync.Once
	commonPasswords     map[string]struct{}
)

// commonPasswordSet lädt die eingebettete Liste beim ersten Gebrauch
// (≈ 96 000 Einträge, Quelle: data/README.md).
func commonPasswordSet() map[string]struct{} {
	commonPasswordsOnce.Do(func() {
		commonPasswords = map[string]struct{}{}
		f, err := commonPasswordsFS.Open("data/common-passwords.txt.gz")
		if err != nil {
			return
		}
		defer f.Close()
		gz, err := gzip.NewReader(f)
		if err != nil {
			return
		}
		defer gz.Close()
		sc := bufio.NewScanner(gz)
		for sc.Scan() {
			if line := sc.Text(); line != "" {
				commonPasswords[line] = struct{}{}
			}
		}
	})
	return commonPasswords
}

// leetReplacer macht gängige Ersetzungen rückgängig („P@ssw0rt" → „passwort").
var leetReplacer = strings.NewReplacer(
	"@", "a", "4", "a", "3", "e", "1", "i", "!", "i", "0", "o", "$", "s", "5", "s", "7", "t",
)

// isCommonPassword meldet Passwörter, die in der Liste stehen — direkt, mit
// rückgängig gemachter Leetspeak-Ersetzung oder als Listenwort mit angehängten
// bzw. vorangestellten Ziffern und Sonderzeichen („Sommer2026!").
func isCommonPassword(pw string) bool {
	set := commonPasswordSet()
	lower := strings.ToLower(pw)
	core := strings.TrimFunc(lower, func(r rune) bool { return !unicode.IsLetter(r) })
	for _, c := range []string{lower, leetReplacer.Replace(lower), core, leetReplacer.Replace(core)} {
		if len(c) < 4 {
			continue
		}
		if _, ok := set[c]; ok {
			return true
		}
	}
	return false
}

// personalTokens sammelt die Bestandteile eigener Daten, die ein Passwort
// nicht enthalten darf: Vor-/Nachname, E-Mail-Lokalteil, Login-Name,
// Namen verknüpfter Mitglieder und der Vereinsname. Teile unter 4 Zeichen
// fallen weg (sonst trifft „Max" jedes zweite Passwort).
func personalTokens(parts ...string) []string {
	var out []string
	seen := map[string]bool{}
	for _, p := range parts {
		if at := strings.IndexByte(p, '@'); at >= 0 {
			p = p[:at]
		}
		for _, tok := range strings.FieldsFunc(strings.ToLower(p), func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsDigit(r)
		}) {
			if len([]rune(tok)) >= 4 && !seen[tok] {
				seen[tok] = true
				out = append(out, tok)
			}
		}
	}
	return out
}

func containsPersonal(pw string, tokens []string) bool {
	lower := strings.ToLower(pw)
	unleet := leetReplacer.Replace(lower)
	for _, t := range tokens {
		if strings.Contains(lower, t) || strings.Contains(unleet, t) {
			return true
		}
	}
	return false
}

// passwordHistoryLimit liefert, wie viele Passwörter (inkl. aktuellem) gesperrt sind.
func (h *Handler) passwordHistoryLimit() int {
	if h.cfg != nil && h.cfg.PasswordHistory > 1 {
		return h.cfg.PasswordHistory
	}
	return 1
}

// loadPersonalTokens liest die eigenen Daten eines bestehenden Kontos.
func (h *Handler) loadPersonalTokens(ctx context.Context, userID int) []string {
	var parts []string
	var email, login, first, last sql.NullString
	if err := h.db.QueryRowContext(ctx,
		`SELECT email, login_name, first_name, last_name FROM users WHERE id = ?`, userID,
	).Scan(&email, &login, &first, &last); err == nil {
		parts = append(parts, email.String, login.String, first.String, last.String)
	}
	rows, err := h.db.QueryContext(ctx, `
		SELECT first_name, last_name FROM members WHERE user_id = ?
		UNION
		SELECT m.first_name, m.last_name FROM family_links fl JOIN members m ON m.id = fl.member_id
		WHERE fl.parent_user_id = ?`, userID, userID)
	if err == nil {
		for rows.Next() {
			var f, l string
			if rows.Scan(&f, &l) == nil {
				parts = append(parts, f, l)
			}
		}
		rows.Close()
	}
	return append(personalTokens(parts...), h.clubTokens(ctx)...)
}

// clubTokens liefert die Bestandteile des Vereinsnamens (Tabelle clubs).
func (h *Handler) clubTokens(ctx context.Context) []string {
	var names []string
	rows, err := h.db.QueryContext(ctx, `SELECT name FROM clubs`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	for rows.Next() {
		var n string
		if rows.Scan(&n) == nil {
			names = append(names, n)
		}
	}
	return personalTokens(names...)
}

// validateNewPassword prüft ein neues Passwort gegen die Richtlinie und
// liefert einen Fehlercode oder "". userID 0 bedeutet „neues Konto" (keine
// Historie); extraPersonal ergänzt Daten, die noch nicht in der DB stehen
// (Registrierung).
func (h *Handler) validateNewPassword(ctx context.Context, userID int, pw string, extraPersonal ...string) string {
	if len([]rune(pw)) < h.passwordMinLength() {
		return CodePasswordTooShort
	}
	if len(pw) > maxPasswordBytes {
		return CodePasswordTooLong
	}
	tokens := personalTokens(extraPersonal...)
	if userID > 0 {
		tokens = append(tokens, h.loadPersonalTokens(ctx, userID)...)
	} else {
		tokens = append(tokens, h.clubTokens(ctx)...)
	}
	if containsPersonal(pw, tokens) {
		return CodePasswordPersonal
	}
	if isCommonPassword(pw) {
		return CodePasswordCommon
	}
	if userID > 0 && h.passwordReused(ctx, userID, pw) {
		return CodePasswordReused
	}
	return ""
}

// passwordReused vergleicht mit dem aktuellen Hash und der Historie.
func (h *Handler) passwordReused(ctx context.Context, userID int, pw string) bool {
	rows, err := h.db.QueryContext(ctx, `
		SELECT password FROM users WHERE id = ? AND password <> ''
		UNION ALL
		SELECT hash FROM (SELECT hash FROM password_history WHERE user_id = ? ORDER BY id DESC LIMIT ?)`,
		userID, userID, h.passwordHistoryLimit()-1)
	if err != nil {
		return false
	}
	defer rows.Close()
	for rows.Next() {
		var hash string
		if rows.Scan(&hash) == nil && bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)) == nil {
			return true
		}
	}
	return false
}

// storePassword setzt den neuen Hash, legt den bisherigen in die Historie,
// kürzt sie auf PASSWORD_HISTORY-1 Einträge und stempelt password_changed_at.
// extraSet ergänzt die SET-Klausel (z. B. "can_login=1").
func (h *Handler) storePassword(ctx context.Context, userID int, newHash []byte, extraSet string) error {
	tx, err := h.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO password_history (user_id, hash)
		SELECT id, password FROM users WHERE id = ? AND password <> ''`, userID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM password_history WHERE user_id = ? AND id NOT IN (
			SELECT id FROM password_history WHERE user_id = ? ORDER BY id DESC LIMIT ?)`,
		userID, userID, h.passwordHistoryLimit()-1); err != nil {
		return err
	}
	// Ein neu gesetztes Passwort hebt eine Login-Sperre auf: sonst hielte ein
	// Angreifer das Konto mit 5 Fehlversuchen je Fenster auch nach einem Reset
	// gesperrt.
	set := "password = ?, password_changed_at = ?, updated_at = CURRENT_TIMESTAMP, failed_login_count = 0, locked_until = NULL"
	if extraSet != "" {
		set += ", " + extraSet
	}
	if _, err := tx.ExecContext(ctx, `UPDATE users SET `+set+` WHERE id = ?`,
		string(newHash), sqlTime(time.Now()), userID); err != nil {
		return err
	}
	return tx.Commit()
}

// sqlTime schreibt Zeitpunkte im Format von CURRENT_TIMESTAMP (UTC), damit
// String-Vergleiche in SQL und der Scan in time.Time einheitlich bleiben.
func sqlTime(t time.Time) string {
	return t.UTC().Format("2006-01-02 15:04:05")
}
