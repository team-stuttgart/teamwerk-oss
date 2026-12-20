package scheduler

import (
	"testing"
	"time"

	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

// runHourly: höchstens ein Lauf pro Stunde (Berlin), danach wieder.
func TestRunHourly_EinmalProStunde(t *testing.T) {
	db := testutil.NewDB(t)
	s := New(db, testutil.TestConfig(), nil)
	runs := 0
	fn := func() bool { runs++; return true }

	t0 := time.Date(2026, 10, 18, 14, 5, 0, 0, time.UTC) // 16:05 Berlin
	s.runHourlyAt(t0, "test_job", fn)
	s.runHourlyAt(t0.Add(30*time.Minute), "test_job", fn) // 16:35 — gleiche Stunde
	if runs != 1 {
		t.Fatalf("gleiche Stunde: erwartet 1 Lauf, got %d", runs)
	}
	s.runHourlyAt(t0.Add(60*time.Minute), "test_job", fn) // 17:05
	if runs != 2 {
		t.Fatalf("neue Stunde: erwartet 2 Läufe, got %d", runs)
	}
	// Ein anderer Job hat seinen eigenen Marker.
	s.runHourlyAt(t0.Add(60*time.Minute), "anderer_job", fn)
	if runs != 3 {
		t.Fatalf("anderer Job: erwartet 3 Läufe, got %d", runs)
	}
}

// Ein fehlgeschlagener Lauf setzt keinen Marker: der nächste Tick versucht es
// in derselben Stunde erneut.
func TestRunHourly_FehlschlagWirdWiederholt(t *testing.T) {
	db := testutil.NewDB(t)
	s := New(db, testutil.TestConfig(), nil)
	runs := 0
	t0 := time.Date(2026, 10, 18, 14, 5, 0, 0, time.UTC)
	s.runHourlyAt(t0, "flaky", func() bool { runs++; return false })
	s.runHourlyAt(t0.Add(time.Minute), "flaky", func() bool { runs++; return true })
	s.runHourlyAt(t0.Add(2*time.Minute), "flaky", func() bool { runs++; return true })
	if runs != 2 {
		t.Fatalf("erwartet 2 Läufe (Fehlschlag + Wiederholung, dann Marker), got %d", runs)
	}
}
