package settings

import (
	"context"
	"database/sql"
	"errors"
)

// keyPrivacyMarkdown ist der system_settings-Key für die vom Vorstand gepflegte
// Datenschutzerklärung (Markdown). Fehlt die Row, zeigt die Anwendung die
// mitgelieferte Vorlage mit Hinweis.
const keyPrivacyMarkdown = "privacy_markdown"

// MaxPrivacyMarkdownBytes begrenzt die gepflegte Datenschutzerklärung.
const MaxPrivacyMarkdownBytes = 100_000

// ErrPrivacyTooLong signalisiert einen Text über MaxPrivacyMarkdownBytes.
var ErrPrivacyTooLong = errors.New("privacy_markdown: Text zu lang")

// GetPrivacyMarkdown liefert den gepflegten Text und ob einer gepflegt ist.
func GetPrivacyMarkdown(ctx context.Context, db RowQuerier) (string, bool, error) {
	var v string
	err := db.QueryRowContext(ctx,
		`SELECT value FROM system_settings WHERE key = ?`, keyPrivacyMarkdown).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return v, v != "", nil
}

// SetPrivacyMarkdown speichert den Text; ein leerer Text löscht die Row, die
// Anwendung fällt dann auf die Vorlage zurück. updatedBy 0 → NULL.
func SetPrivacyMarkdown(ctx context.Context, db *sql.DB, markdown string, updatedBy int) error {
	if len(markdown) > MaxPrivacyMarkdownBytes {
		return ErrPrivacyTooLong
	}
	if markdown == "" {
		_, err := db.ExecContext(ctx, `DELETE FROM system_settings WHERE key = ?`, keyPrivacyMarkdown)
		return err
	}
	var updatedByArg any
	if updatedBy > 0 {
		updatedByArg = updatedBy
	}
	_, err := db.ExecContext(ctx,
		`INSERT INTO system_settings (key, value, updated_at, updated_by)
		 VALUES (?, ?, CURRENT_TIMESTAMP, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value,
		   updated_at = excluded.updated_at, updated_by = excluded.updated_by`,
		keyPrivacyMarkdown, markdown, updatedByArg)
	return err
}
