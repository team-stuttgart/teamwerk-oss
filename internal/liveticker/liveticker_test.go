package liveticker

import (
	"testing"
	"time"

	"github.com/team-stuttgart/teamwerk-oss/internal/timez"
)

func TestRunning_FensterAbAnwurfBisSechsStunden(t *testing.T) {
	kickoff := timez.ParseDT("2026-10-25", "18:00", timez.Berlin())
	cases := []struct {
		name string
		now  time.Time
		want bool
	}{
		{"eine Minute vor Anwurf", kickoff.Add(-time.Minute), false},
		{"Anwurf", kickoff, true},
		{"mittendrin", kickoff.Add(90 * time.Minute), true},
		{"genau sechs Stunden", kickoff.Add(ShowFor), true},
		{"sechs Stunden und eine Minute", kickoff.Add(ShowFor + time.Minute), false},
	}
	for _, c := range cases {
		if got := Running("2026-10-25T00:00:00Z", "18:00", c.now); got != c.want {
			t.Errorf("%s: Running = %v, erwartet %v", c.name, got, c.want)
		}
	}
}

func TestRunning_UngueltigeEingaben(t *testing.T) {
	now := timez.ParseDT("2026-10-25", "18:30", timez.Berlin())
	if Running("2026-10", "18:00", now) || Running("2026-10-25", "  ", now) || Running("", "18:00", now) {
		t.Error("ein unvollständiges Datum oder eine leere Anwurfzeit darf nie laufen")
	}
}
