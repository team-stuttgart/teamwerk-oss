package matchreports

import (
	"errors"
	"testing"
	"time"
)

func TestTitleSlug_MatchesNachbarContract(t *testing.T) {
	// Fixture aus spike-match-report-import/fixture-payload.json:
	// slug ist NUR das title-Segment, kein /spielberichte/YYYY-YYYY/-Präfix.
	got := TitleSlug("Spike-Test — BV mA vs. VfL Kirchbrunn")
	if got != "spike-test-bv-ma-vs-vfl-kirchbrunn" {
		t.Errorf("TitleSlug = %q, want spike-test-bv-ma-vs-vfl-kirchbrunn", got)
	}
}

// Zwei Mannschaften gegen denselben Gegner in einer Saison (Default-Titel =
// Gegnername) und Hin-/Rückspiel derselben Mannschaft bekommen verschiedene
// Slugs — sonst löst TYPO3 die URL auf den älteren Bericht auf.
func TestReportSlug_DistinctPerTeamAndDate(t *testing.T) {
	cases := []struct {
		date, short, title, want string
	}{
		{"2026-10-18", "wC", "HC Winnenden", "2026-10-18-wc-hc-winnenden"},
		{"2026-09-20T00:00:00Z", "gD", "HC Winnenden", "2026-09-20-gd-hc-winnenden"},
		{"2027-02-14", "wC", "HC Winnenden", "2027-02-14-wc-hc-winnenden"},
		{"2026-10-11", "gD", "Souveräner Heimsieg der D-Jugend", "2026-10-11-gd-souveraener-heimsieg-der-d-jugend"},
		// Kein Kader in der aktiven Saison → Kürzel entfällt.
		{"2026-10-18", "", "HC Winnenden", "2026-10-18-hc-winnenden"},
		// Titel beginnt schon mit dem Kürzel → nicht verdoppeln.
		{"2026-10-18", "mC1", "mC1 holt Punkt gegen Schnaith", "2026-10-18-mc1-holt-punkt-gegen-schnaith"},
	}
	for _, c := range cases {
		if got := ReportSlug(c.date, c.short, c.title); got != c.want {
			t.Errorf("ReportSlug(%q, %q, %q) = %q, want %q", c.date, c.short, c.title, got, c.want)
		}
	}
}

func TestSlugify_UmlautsAndSpaces(t *testing.T) {
	cases := map[string]string{
		"Über die Alb":             "ueber-die-alb",
		"BV mA vs. VfL Kirchbrunn": "bv-ma-vs-vfl-kirchbrunn",
		"Straße & Sonne":           "strasse-sonne",
		"":                         "bericht", // Fallback
		"   ---   ":                "bericht",
	}
	for in, want := range cases {
		got := slugify(in)
		if got != want {
			t.Errorf("slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLoadSeasonRange_UsesSeasonDates(t *testing.T) {
	r := LoadSeasonRange("2025-08-01", "2026-06-30", 0)
	if r.StartYear != 2025 || r.EndYear != 2026 || r.Fallback {
		t.Errorf("expected 2025-2026 non-fallback, got %+v", r)
	}
	if got := r.SeasonSegment(); got != "2025-2026" {
		t.Errorf("SeasonSegment = %s", got)
	}
}

func TestLoadSeasonRange_FallbackAfterJuly(t *testing.T) {
	ts := time.Date(2026, time.September, 15, 12, 0, 0, 0, time.UTC).Unix()
	r := LoadSeasonRange("", "", ts)
	if r.StartYear != 2026 || r.EndYear != 2027 || !r.Fallback {
		t.Errorf("expected 2026-2027 fallback, got %+v", r)
	}
}

func TestLoadSeasonRange_FallbackBeforeJuly(t *testing.T) {
	ts := time.Date(2026, time.March, 15, 12, 0, 0, 0, time.UTC).Unix()
	r := LoadSeasonRange("", "", ts)
	if r.StartYear != 2025 || r.EndYear != 2026 || !r.Fallback {
		t.Errorf("expected 2025-2026 fallback, got %+v", r)
	}
}

func TestParseSeasonName_Standard(t *testing.T) {
	got, err := ParseSeasonName("2026/27")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "2026-2027" {
		t.Errorf("ParseSeasonName(%q) = %q, want %q", "2026/27", got, "2026-2027")
	}
}

func TestParseSeasonName_CenturyBoundary(t *testing.T) {
	got, err := ParseSeasonName("1999/00")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "1999-2000" {
		t.Errorf("ParseSeasonName(%q) = %q, want %q", "1999/00", got, "1999-2000")
	}
}

func TestParseSeasonName_Invalid(t *testing.T) {
	cases := []string{
		"",
		"2026-27",
		"foo",
		"2026/28", // End nicht Start+1
	}
	for _, in := range cases {
		t.Run(in, func(t *testing.T) {
			got, err := ParseSeasonName(in)
			if err == nil {
				t.Fatalf("ParseSeasonName(%q) = %q, want error", in, got)
			}
			if !errors.Is(err, ErrInvalidSeasonName) {
				t.Errorf("ParseSeasonName(%q) error = %v, want ErrInvalidSeasonName", in, err)
			}
		})
	}
}

func TestFormatMatchScore(t *testing.T) {
	i := func(n int) *int { return &n }
	if got := FormatMatchScore(i(24), i(22), i(12), i(9), false); got != "24:22 (12:9)" {
		t.Errorf("full score: %q", got)
	}
	if got := FormatMatchScore(i(24), i(22), nil, nil, false); got != "24:22" {
		t.Errorf("no HT: %q", got)
	}
	if got := FormatMatchScore(i(24), i(22), i(12), i(9), true); got != "" {
		t.Errorf("tournament: %q", got)
	}
	if got := FormatMatchScore(nil, i(22), nil, nil, false); got != "" {
		t.Errorf("incomplete: %q", got)
	}
}
