package development

import (
	"math"
	"testing"
)

func near(t *testing.T, name string, got *float64, want float64) {
	t.Helper()
	if got == nil || math.Abs(*got-want) > 1e-9 {
		t.Errorf("%s: %v, erwartet %v", name, got, want)
	}
}

// Zwei Bewertende: Passqualität 6 und 8 → 7, Wurftechnik nur 5 → 5; gesamt ist
// das Mittel der Kompetenzmittel (6), nicht das Mittel aller Werte (6,33).
func TestSummarize_MittelDerKompetenzmittel(t *testing.T) {
	s := summarize([]score{
		{1, 10, 1, 6}, {1, 11, 1, 8}, {1, 10, 2, 5},
	})
	if s.PerCompetency[1] != 7 || s.PerCompetency[2] != 5 {
		t.Errorf("je Kompetenz: %v", s.PerCompetency)
	}
	near(t, "gesamt", s.Overall, 6)
}

func TestSummarize_Leer(t *testing.T) {
	if s := summarize(nil); s.Overall != nil || len(s.PerCompetency) != 0 {
		t.Errorf("leer: %+v", s)
	}
}

func TestOnlyRater(t *testing.T) {
	all := []score{{1, 10, 1, 6}, {1, 11, 1, 8}, {2, 11, 1, 4}}
	if got := onlyRater(all, 0); len(got) != 3 {
		t.Errorf("0 = alle: %d", len(got))
	}
	got := byRound(onlyRater(all, 11))
	if len(got) != 2 || len(got[1]) != 1 || got[1][0].Value != 8 {
		t.Errorf("Filter auf 11: %v", got)
	}
	if got := onlyRater(all, 99); len(got) != 0 {
		t.Errorf("fremder Bewertender: %v", got)
	}
}

// Je Bewertendem zählt jede Runde einmal; das Mittel läuft über die
// Gesamtdurchschnitte seiner Bewertungen.
func TestCompareRaters(t *testing.T) {
	stats := compareRaters([]score{
		{1, 10, 1, 6}, {1, 10, 2, 8}, // Runde 1: 7
		{2, 10, 1, 9}, // Runde 2: 9
		{1, 11, 1, 4}, // Runde 1: 4
	}, map[int]string{10: "Anna Beispiel", 11: "Bernd Muster"})
	if len(stats) != 2 || stats[0].UserID != 10 || stats[1].UserID != 11 {
		t.Fatalf("Reihenfolge: %+v", stats)
	}
	if stats[0].Count != 2 || stats[1].Count != 1 {
		t.Errorf("Anzahl: %+v", stats)
	}
	near(t, "Anna", stats[0].Average, 8)
	near(t, "Bernd", stats[1].Average, 4)
}
