package scheduler

import (
	"database/sql"
	"errors"
	"log/slog"
	"time"

	"github.com/team-stuttgart/teamwerk-oss/internal/timez"
)

// runHourly führt fn höchstens einmal erfolgreich pro Stunde (Europe/Berlin)
// aus, auch wenn scheduler:run jede Minute startet. Der Marker in
// system_settings wird erst nach einem erfolgreichen Lauf gesetzt (fn liefert
// true) — scheitert fn (SQLITE_BUSY, Abfragefehler), versucht es der nächste
// Minuten-Tick erneut, wie beim WAL-Checkpoint. Doppelte Versände bei
// überlappenden Läufen verhindert die Idempotenz der Jobs (notification_log).
//
// Für Jobs, die mit Tagesabständen rechnen (Dienst-Erinnerungen 7/3/2/1 Tage
// vorher): sie liefen jede Minute über Empfänger-Abfragen und Log-Prüfungen,
// auch wenn längst alles verschickt war (Performance-Review 10/2026). Stündlich
// erreicht ein nachmittags angelegter Dienst seine Erinnerung noch am selben Tag.
func (s *Scheduler) runHourly(key string, fn func() bool) {
	s.runHourlyAt(time.Now(), key, fn)
}

func (s *Scheduler) runHourlyAt(now time.Time, key string, fn func() bool) {
	slot := now.In(timez.Berlin()).Format("2006-01-02T15")
	var last string
	err := s.db.QueryRow(`SELECT value FROM system_settings WHERE key = ?`, key).Scan(&last)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		logIfBusy(err, "runHourly.read."+key)
		slog.Error("scheduler hourly marker read failed", "job", key, "error", err)
		return
	}
	if last == slot {
		return // in dieser Stunde bereits erfolgreich gelaufen
	}
	if !fn() {
		return // kein Marker: der nächste Tick versucht es erneut
	}
	if _, err := s.db.Exec(`
		INSERT INTO system_settings (key, value) VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = CURRENT_TIMESTAMP`, key, slot); err != nil {
		logIfBusy(err, "runHourly.write."+key)
		slog.Error("scheduler hourly marker write failed", "job", key, "error", err)
	}
}

const dutyRemindersRunKey = "scheduler_duty_reminders_hour"
