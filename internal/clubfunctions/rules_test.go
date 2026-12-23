package clubfunctions

import (
	"errors"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/rights"
)

// TestCheckEdit: die Pflegeregeln E6 als reine Funktion.
func TestCheckEdit(t *testing.T) {
	medien := state{Key: "medien", Scope: "verein", ExternAllowed: true,
		Levels: map[rights.Block]rights.Level{rights.Spielberichte: rights.Write}}
	trainer := state{Key: "trainer", Scope: "mannschaft", IsSystem: true, ExternAllowed: true,
		Levels: map[rights.Block]rights.Level{rights.Training: rights.Write}}
	with := func(s state, f func(*state)) state {
		n := s
		n.Levels = map[rights.Block]rights.Level{}
		for b, l := range s.Levels {
			n.Levels[b] = l
		}
		f(&n)
		return n
	}
	newFn := state{Scope: "verein", Levels: map[rights.Block]rights.Level{}}

	cases := []struct {
		name          string
		admin         bool
		before, after state
		holds         []string
		want          error
	}{
		{"vorstand: nicht-sensibler Block an fremder Funktion", false, medien,
			with(medien, func(s *state) { s.Levels[rights.Kader] = rights.Read }), []string{"vorstand"}, nil},
		{"vorstand: finanzen lesen geben", false, medien,
			with(medien, func(s *state) { s.Levels[rights.Finanzen] = rights.Read }), nil, errSensitive},
		{"vorstand: nutzer entziehen", false, with(medien, func(s *state) { s.Levels[rights.Nutzer] = rights.Write }),
			medien, nil, errSensitive},
		{"vorstand: mitglieder lesen geben", false, medien,
			with(medien, func(s *state) { s.Levels[rights.Mitglieder] = rights.Read }), nil, nil},
		{"vorstand: mitglieder schreiben geben", false, medien,
			with(medien, func(s *state) { s.Levels[rights.Mitglieder] = rights.Write }), nil, errSensitive},
		{"vorstand: mitglieder schreiben auf lesen senken", false,
			with(medien, func(s *state) { s.Levels[rights.Mitglieder] = rights.Write }),
			with(medien, func(s *state) { s.Levels[rights.Mitglieder] = rights.Read }), nil, errSensitive},
		{"vorstand: unveränderter sensibler Block stört nicht", false,
			with(medien, func(s *state) { s.Levels[rights.Finanzen] = rights.Write }),
			with(medien, func(s *state) {
				s.Levels[rights.Finanzen] = rights.Write
				s.Levels[rights.Kader] = rights.Read
			}), nil, nil},
		{"vorstand: eigene Funktion", false, medien, medien, []string{"medien"}, errOwnFunction},
		{"vorstand: Geltungsbereich", false, medien, with(medien, func(s *state) { s.Scope = "mannschaft" }), nil, errProperties},
		{"vorstand: Leitungsgruppe", false, medien, with(medien, func(s *state) { s.Leadership = true }), nil, errProperties},
		{"vorstand: Chat-Sichtbarkeit", false, medien, with(medien, func(s *state) { s.ChatVisibleDefault = true }), nil, errProperties},
		{"vorstand: Kinderschutz-Pflicht", false, medien, with(medien, func(s *state) { s.ChildProtection = true }), nil, errProperties},
		{"vorstand: kinderschutz lesen geben", false, medien,
			with(medien, func(s *state) { s.Levels[rights.Kinderschutz] = rights.Read }), nil, errSensitive},
		{"vorstand: spielerentwicklung lesen geben", false, medien,
			with(medien, func(s *state) { s.Levels[rights.Spielerentwicklung] = rights.Read }), nil, errSensitive},
		{"admin: Kinderschutz-Pflicht", true, medien, with(medien, func(s *state) { s.ChildProtection = true }), nil, nil},
		{"vorstand: neue Funktion mit Eigenschaft", false, newFn, with(newFn, func(s *state) { s.IsPlayer = true }), nil, errProperties},
		{"vorstand: neue Funktion nicht-sensibel", false, newFn,
			with(newFn, func(s *state) { s.Levels[rights.Kader] = rights.Read }), []string{"vorstand"}, nil},
		{"admin: sensibel und eigene Funktion", true, medien,
			with(medien, func(s *state) { s.Levels[rights.Finanzen] = rights.Write }), []string{"medien"}, nil},
		{"admin: Eigenschaft", true, medien, with(medien, func(s *state) { s.Leadership = true }), nil, nil},
		{"admin: Systemfunktion Geltungsbereich", true, trainer, with(trainer, func(s *state) { s.Scope = "verein" }), nil, errSystem},
		{"admin: Systemfunktion zählt als Spieler", true, trainer, with(trainer, func(s *state) { s.IsPlayer = true }), nil, errSystem},
		{"admin: Systemfunktion Rechte", true, trainer,
			with(trainer, func(s *state) { s.Levels[rights.Videos] = rights.Write }), nil, nil},
	}
	for _, c := range cases {
		if got := checkEdit(c.admin, c.before, c.after, c.holds); !errors.Is(got, c.want) {
			t.Errorf("%s: %v, erwartet %v", c.name, got, c.want)
		}
	}
}

func TestSlugify(t *testing.T) {
	for in, want := range map[string]string{
		"Jugendleitung":       "jugendleitung",
		"Jugend-Leitung":      "jugend_leitung",
		"  Größe Übung  ":     "groesse_uebung",
		"Vorstands-Beisitzer": "vorstands_beisitzer",
		"!!!":                 "",
		"Team 2 Manager":      "team_2_manager",
	} {
		if got := slugify(in); got != want {
			t.Errorf("slugify(%q) = %q, erwartet %q", in, got, want)
		}
	}
}
