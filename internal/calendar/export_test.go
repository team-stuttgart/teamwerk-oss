package calendar

import "time"

// SetFeedClockForTest stellt die Uhr des Feed-Fensters (nur in Tests).
func SetFeedClockForTest(now func() time.Time) { feedNow = now }
