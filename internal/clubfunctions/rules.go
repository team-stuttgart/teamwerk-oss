package clubfunctions

import (
	"errors"
	"slices"
	"strings"

	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
)

// reservedKeys dürfen keine Vereinsfunktion werden: elternteil (Elternstatus
// ist eine Beziehung, keine Funktion), die System-Rollen und eltern (Wert der
// Dienst-Zielgruppe „Eltern“).
var reservedKeys = []string{"elternteil", "eltern", "admin", "standard"}

var (
	errOwnFunction = errors.New("own_function")
	errSensitive   = errors.New("sensitive_block")
	errProperties  = errors.New("properties_admin_only")
	errSystem      = errors.New("system_function")
)

// state ist der fachliche Zustand einer Funktion, den checkEdit vergleicht.
type state struct {
	Key                string
	Scope              string
	ExternAllowed      bool
	Leadership         bool
	ChatVisibleDefault bool
	IsPlayer           bool
	ChildProtection    bool
	IsSystem           bool
	Levels             map[rights.Block]rights.Level
}

// checkEdit setzt die Pflegeregeln aus E6 durch. before ist der gespeicherte
// Zustand (beim Anlegen der Default-Zustand ohne Schlüssel), after der
// beabsichtigte, actorHolds die Funktionsschlüssel, die der Aufrufer laut DB
// zum Zeitpunkt der Anfrage trägt. Reine Funktion.
//
//   - Systemfunktionen: Geltungsbereich und „zählt als Spieler“ unveränderlich,
//     auch für admin (errSystem → 409).
//   - Nicht-admin: keine Funktion, die er selbst innehat (errOwnFunction), keine
//     Eigenschaften (errProperties), keine sensiblen Blöcke geben oder
//     entziehen (errSensitive) — jeweils 403.
func checkEdit(admin bool, before, after state, actorHolds []string) error {
	if before.IsSystem && (before.Scope != after.Scope || before.IsPlayer != after.IsPlayer) {
		return errSystem
	}
	if admin {
		return nil
	}
	if before.Key != "" && slices.Contains(actorHolds, before.Key) {
		return errOwnFunction
	}
	if before.Scope != after.Scope || before.ExternAllowed != after.ExternAllowed ||
		before.Leadership != after.Leadership || before.ChatVisibleDefault != after.ChatVisibleDefault ||
		before.IsPlayer != after.IsPlayer || before.ChildProtection != after.ChildProtection {
		return errProperties
	}
	for _, info := range rights.Catalog() {
		b := info.Block
		was, will := before.Levels[b], after.Levels[b]
		if was != will && rights.Sensitive(b, max(was, will)) {
			return errSensitive
		}
	}
	return nil
}

// slugify bildet aus einem Label den Kandidaten für einen Schlüssel:
// Kleinbuchstaben, Umlaute ausgeschrieben, alles andere als '_'.
func slugify(label string) string {
	r := strings.NewReplacer("ä", "ae", "ö", "oe", "ü", "ue", "ß", "ss",
		"Ä", "ae", "Ö", "oe", "Ü", "ue")
	s := strings.ToLower(r.Replace(strings.TrimSpace(label)))
	var b strings.Builder
	underscore := false
	for _, c := range s {
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
			b.WriteRune(c)
			underscore = false
			continue
		}
		if !underscore && b.Len() > 0 {
			b.WriteByte('_')
			underscore = true
		}
	}
	return strings.TrimSuffix(b.String(), "_")
}
