package calendar_test

import (
	"os"
	"testing"
	"time"

	"github.com/team-stuttgart/teamwerk-oss/internal/calendar"
)

// feedTestNow: feste Uhr für das Feed-Fenster (feedPastDays). Die Tests legen
// Termine mit festen Daten (2026) an und prüfen sie im ICS-Text — ohne feste Uhr
// fielen sie ein Jahr später aus dem Fenster.
var feedTestNow = time.Date(2026, 10, 1, 12, 0, 0, 0, time.UTC)

func TestMain(m *testing.M) {
	calendar.SetFeedClockForTest(func() time.Time { return feedTestNow })
	os.Exit(m.Run())
}
