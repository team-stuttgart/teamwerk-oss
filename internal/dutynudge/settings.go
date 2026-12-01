// Package dutynudge lädt Familien, die bisher wenig Dienste übernommen haben,
// freundlich zu einem konkreten freien Dienst ein (Change dienst-motivation).
//
// Der tägliche Lauf (Cron) wählt die Konten über die Dienst-Bilanz
// (dutyfairness), legt je Konto höchstens eine Einladung in duty_nudges an und
// sendet sie über notify. Die App liest die offenen Einladungen über
// GET /api/duty-nudges/pending und zeigt sie als Sheet.
package dutynudge

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Category ist die Benachrichtigungs-Kategorie der Einladungen (Push, Anzeige, Event-Log).
const Category = "dienst_einladungen"

// Varianten. Die Reihenfolge von Kinds ist die Priorität im Modus „gezielt“:
// die konkreteste Einladung zuerst.
const (
	KindEinladung = "einladung"
	KindCountdown = "countdown"
	KindTeamziel  = "teamziel"
)

// Kinds listet alle Varianten in der Priorität des Modus „gezielt“.
var Kinds = []string{KindEinladung, KindCountdown, KindTeamziel}

// Modi der Auswahl.
const (
	ModeTargeted = "gezielt"
	ModeRandom   = "zufall"
)

const settingsPrefix = "dienst_motivation_"

// Settings sind die Vereins-Einstellungen der Dienst-Motivation (system_settings).
type Settings struct {
	Enabled      bool     `json:"enabled"`
	Variants     []string `json:"variants"`
	Mode         string   `json:"mode"`
	ThresholdPct int      `json:"threshold_pct"`
	IntervalDays int      `json:"interval_days"`
	Thanks       bool     `json:"thanks"`
	// ExemptFunctions sind Funktionsschlüssel (Daten, keine Namen im Code):
	// wessen eigenes Mitglied eine davon trägt, wird nicht eingeladen.
	ExemptFunctions []string `json:"exempt_functions"`
}

// Grenzen der Zahlenfelder.
const (
	minThreshold = 10
	maxThreshold = 100
	minInterval  = 7
	maxInterval  = 60
)

// Defaults entsprechen den Seeds der Migration 098 (ohne Ausnahmen, die hängen
// an den Funktionen der Instanz).
func Defaults() Settings {
	return Settings{
		Variants:     slices.Clone(Kinds),
		Mode:         ModeTargeted,
		ThresholdPct: 60,
		IntervalDays: 14,
		Thanks:       true,
	}
}

// ErrValidation kennzeichnet ungültige Einstellungen (HTTP 400).
var ErrValidation = errors.New("validation")

// LoadSettings liest die Einstellungen; fehlende Schlüssel behalten den Default.
func LoadSettings(ctx context.Context, db *sql.DB) (Settings, error) {
	s := Defaults()
	rows, err := db.QueryContext(ctx, `SELECT key, value FROM system_settings WHERE substr(key, 1, ?) = ?`,
		len(settingsPrefix), settingsPrefix)
	if err != nil {
		return s, fmt.Errorf("dutynudge settings: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return s, fmt.Errorf("dutynudge settings scan: %w", err)
		}
		switch strings.TrimPrefix(key, settingsPrefix) {
		case "aktiv":
			s.Enabled = value == "1"
		case "varianten":
			s.Variants = splitVariants(value)
		case "modus":
			s.Mode = value
		case "schwelle":
			if n, err := strconv.Atoi(value); err == nil {
				s.ThresholdPct = n
			}
		case "abstand_tage":
			if n, err := strconv.Atoi(value); err == nil {
				s.IntervalDays = n
			}
		case "danke":
			s.Thanks = value == "1"
		case "ausgenommen":
			var keys []string
			if err := json.Unmarshal([]byte(value), &keys); err == nil {
				s.ExemptFunctions = keys
			}
		}
	}
	if s.ExemptFunctions == nil {
		s.ExemptFunctions = []string{}
	}
	return s, rows.Err()
}

func splitVariants(v string) []string {
	out := []string{}
	for _, part := range strings.Split(v, ",") {
		if p := strings.TrimSpace(part); slices.Contains(Kinds, p) && !slices.Contains(out, p) {
			out = append(out, p)
		}
	}
	return out
}

// Validate prüft Wertebereiche, Varianten und dass jede ausgenommene Funktion
// existiert. Fehler wickeln ErrValidation ein.
func (s Settings) Validate(ctx context.Context, db *sql.DB) error {
	if s.Mode != ModeTargeted && s.Mode != ModeRandom {
		return fmt.Errorf("%w: modus %q", ErrValidation, s.Mode)
	}
	if s.ThresholdPct < minThreshold || s.ThresholdPct > maxThreshold {
		return fmt.Errorf("%w: schwelle %d", ErrValidation, s.ThresholdPct)
	}
	if s.IntervalDays < minInterval || s.IntervalDays > maxInterval {
		return fmt.Errorf("%w: abstand %d", ErrValidation, s.IntervalDays)
	}
	for _, v := range s.Variants {
		if !slices.Contains(Kinds, v) {
			return fmt.Errorf("%w: variante %q", ErrValidation, v)
		}
	}
	for _, key := range s.ExemptFunctions {
		var n int
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM club_functions WHERE key = ?`, key).Scan(&n); err != nil {
			return fmt.Errorf("dutynudge validate: %w", err)
		}
		if n == 0 {
			return fmt.Errorf("%w: funktion %q", ErrValidation, key)
		}
	}
	return nil
}

// SaveSettings schreibt alle Schlüssel in einer Transaktion.
func SaveSettings(ctx context.Context, db *sql.DB, s Settings, userID int) error {
	exempt, err := json.Marshal(dedupe(s.ExemptFunctions))
	if err != nil {
		return err
	}
	// Reihenfolge der Varianten folgt Kinds, damit „gezielt“ eindeutig bleibt.
	var variants []string
	for _, k := range Kinds {
		if slices.Contains(s.Variants, k) {
			variants = append(variants, k)
		}
	}
	values := map[string]string{
		"aktiv":        boolStr(s.Enabled),
		"varianten":    strings.Join(variants, ","),
		"modus":        s.Mode,
		"schwelle":     strconv.Itoa(s.ThresholdPct),
		"abstand_tage": strconv.Itoa(s.IntervalDays),
		"danke":        boolStr(s.Thanks),
		"ausgenommen":  string(exempt),
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // nach Commit wirkungslos
	for k, v := range values {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO system_settings (key, value, updated_at, updated_by) VALUES (?, ?, CURRENT_TIMESTAMP, ?)
			ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = CURRENT_TIMESTAMP, updated_by = excluded.updated_by`,
			settingsPrefix+k, v, nullUser(userID)); err != nil {
			return fmt.Errorf("dutynudge save %s: %w", k, err)
		}
	}
	return tx.Commit()
}

func dedupe(in []string) []string {
	out := []string{}
	for _, v := range in {
		if v != "" && !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}

func boolStr(b bool) string {
	if b {
		return "1"
	}
	return "0"
}

func nullUser(id int) any {
	if id <= 0 {
		return nil
	}
	return id
}
