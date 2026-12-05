package members

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// Position ist ein Eintrag des festen Positions-Katalogs (Change
// spielerentwicklung-integriert). Name ist der gespeicherte Wert, Short das
// Kürzel für enge Ansichten (Kaderplanung).
type Position struct {
	Name  string `json:"name"`
	Short string `json:"short"`
}

// Positions ist der Katalog in Anzeigereihenfolge — die einzige Quelle; das
// Frontend bezieht ihn über GET /api/members/positions.
var Positions = []Position{
	{"Torwart", "TW"},
	{"Linksaußen", "LA"},
	{"Rechtsaußen", "RA"},
	{"Rückraum links", "RL"},
	{"Rückraum Mitte", "RM"},
	{"Rückraum rechts", "RR"},
	{"Kreisläufer", "KL"},
	{"Universal", "UN"},
}

// ThrowingHands sind die erlaubten Werte der Wurfhand (” = keine Angabe),
// deckungsgleich mit dem CHECK in Migration 101.
var ThrowingHands = []string{"", "rechts", "links", "beidseitig"}

var (
	errUnknownPosition   = errors.New("unknown_position")
	errDuplicatePosition = errors.New("duplicate_position")
	errUnknownHand       = errors.New("unknown_throwing_hand")
)

func isPosition(name string) bool {
	for _, p := range Positions {
		if p.Name == name {
			return true
		}
	}
	return false
}

// ValidatePositions prüft eine geordnete Positionsliste: nur Katalogwerte,
// keine Duplikate, keine Höchstzahl. Die erste ist die Hauptposition.
func ValidatePositions(in []string) ([]string, error) {
	out := make([]string, 0, len(in))
	seen := map[string]bool{}
	for _, p := range in {
		if !isPosition(p) {
			return nil, fmt.Errorf("%w: %q", errUnknownPosition, p)
		}
		if seen[p] {
			return nil, fmt.Errorf("%w: %q", errDuplicatePosition, p)
		}
		seen[p] = true
		out = append(out, p)
	}
	return out, nil
}

// ValidateThrowingHand prüft die Wurfhand gegen ThrowingHands.
func ValidateThrowingHand(h string) error {
	for _, v := range ThrowingHands {
		if v == h {
			return nil
		}
	}
	return errUnknownHand
}

// PositionList ist die geordnete Positionsliste eines Mitglieds, gespeichert
// als JSON-Text in members.positions. Scan liest die Spalte direkt.
type PositionList []string

// Scan implementiert sql.Scanner (TEXT/[]byte mit JSON-Array, NULL → leer).
func (p *PositionList) Scan(src any) error {
	var raw []byte
	switch v := src.(type) {
	case nil:
		*p = PositionList{}
		return nil
	case string:
		raw = []byte(v)
	case []byte:
		raw = v
	default:
		return fmt.Errorf("PositionList: unerwarteter Typ %T", src)
	}
	var out []string
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &out); err != nil {
			return err
		}
	}
	if out == nil {
		out = []string{}
	}
	*p = out
	return nil
}

// Value implementiert driver.Valuer (immer ein JSON-Array, nie NULL).
func (p PositionList) Value() (driver.Value, error) {
	if p == nil {
		return "[]", nil
	}
	b, err := json.Marshal([]string(p))
	return string(b), err
}

// ListPositions: GET /api/members/positions — Katalog und Wurfhand-Werte für
// alle Eingeloggten (Muster /api/club-functions/options).
func (h *Handler) ListPositions(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"positions":      Positions,
		"throwing_hands": ThrowingHands[1:],
	})
}

// positionAliases: frühere Bezeichnungen und Kürzel → Katalogname (wie die
// Überführung in Migration 101), für den CSV-Import.
var positionAliases = map[string]string{
	"tor": "Torwart", "kreis": "Kreisläufer",
	"links außen": "Linksaußen", "rechts außen": "Rechtsaußen",
}

// ParsePositionList liest eine Kommaliste (auch „;“ oder „/“) in Katalognamen;
// Kürzel und frühere Bezeichnungen werden übersetzt, Unbekanntes und Doppeltes
// fällt weg.
func ParsePositionList(s string) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, raw := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ';' || r == '/' }) {
		v := strings.TrimSpace(raw)
		name := ""
		for _, p := range Positions {
			if strings.EqualFold(p.Name, v) || strings.EqualFold(p.Short, v) {
				name = p.Name
			}
		}
		if name == "" {
			name = positionAliases[strings.ToLower(v)]
		}
		if name != "" && !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	return out
}

// positionsJSON: geordnete Liste als JSON-Text der Spalte members.positions.
func positionsJSON(list []string) string {
	v, _ := PositionList(list).Value()
	return v.(string)
}
