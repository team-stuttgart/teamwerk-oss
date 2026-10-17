package settings

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
)

// keyClubAliases ist der system_settings-Key für die Namen, unter denen die
// eigenen Mannschaften im Verbandsspielbetrieb (Handball4All) geführt werden,
// z. B. ["Beispielverein", "Beispielverein 2"]. Wert ist ein JSON-Array.
// Keine Default-Row: ohne Pflege ist die Liste leer, und der H4A-Import meldet
// das laut statt still keine eigenen Spiele zu erkennen.
const keyClubAliases = "club_aliases"

// Grenzen für die gepflegte Liste. Ein Verein hat wenige Mannschaftsnamen im
// Verband; die Obergrenzen schützen nur vor versehentlich eingefügtem Text.
const (
	maxClubAliases  = 20
	maxClubAliasLen = 100
)

// ErrInvalidClubAliases signalisiert eine Liste über den Grenzen.
var ErrInvalidClubAliases = errors.New("club_aliases: zu viele oder zu lange Einträge")

// NormalizeClubAliases trimmt, entfernt Leereinträge und Dubletten
// (Groß-/Kleinschreibung egal, erster gewinnt) und prüft die Grenzen.
func NormalizeClubAliases(in []string) ([]string, error) {
	out := make([]string, 0, len(in))
	seen := map[string]bool{}
	for _, a := range in {
		a = strings.TrimSpace(a)
		if a == "" {
			continue
		}
		if len(a) > maxClubAliasLen {
			return nil, ErrInvalidClubAliases
		}
		k := strings.ToLower(a)
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, a)
	}
	if len(out) > maxClubAliases {
		return nil, ErrInvalidClubAliases
	}
	return out, nil
}

// GetClubAliases liest die gepflegten Vereinsnamen. Fehlt die Row, ist die
// Liste leer (kein Fehler).
func GetClubAliases(ctx context.Context, db RowQuerier) ([]string, error) {
	var raw string
	err := db.QueryRowContext(ctx,
		`SELECT value FROM system_settings WHERE key = ?`, keyClubAliases,
	).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return []string{}, nil
	}
	if err != nil {
		return nil, err
	}
	var out []string
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil, err
	}
	if out == nil {
		out = []string{}
	}
	return out, nil
}

// SetClubAliases normalisiert und persistiert die Liste (Upsert, die Row
// entsteht beim ersten Speichern). updatedBy 0 → NULL.
func SetClubAliases(ctx context.Context, db *sql.DB, aliases []string, updatedBy int) ([]string, error) {
	norm, err := NormalizeClubAliases(aliases)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(norm)
	if err != nil {
		return nil, err
	}
	var updatedByArg any
	if updatedBy > 0 {
		updatedByArg = updatedBy
	}
	_, err = db.ExecContext(ctx,
		`INSERT INTO system_settings (key, value, updated_at, updated_by)
		 VALUES (?, ?, CURRENT_TIMESTAMP, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value,
		   updated_at = excluded.updated_at, updated_by = excluded.updated_by`,
		keyClubAliases, string(raw), updatedByArg)
	if err != nil {
		return nil, err
	}
	return norm, nil
}
