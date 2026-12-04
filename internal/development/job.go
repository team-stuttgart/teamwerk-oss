package development

import (
	"context"
	"database/sql"
	"log/slog"
	"time"
)

// SchedulerJob löscht abgelaufene Schnellnotizen (Löschfrist
// NoteRetentionMonths). Der DELETE trifft den Index auf noted_on und ist
// idempotent; er läuft deshalb bei jedem Tick ohne Tagesmarker.
func SchedulerJob(db *sql.DB) func() {
	return func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		n, err := PurgeExpiredNotes(ctx, db)
		if err != nil {
			slog.Error("spielerentwicklung: Löschlauf Notizen fehlgeschlagen", "err", err)
			return
		}
		if n > 0 {
			slog.Info("spielerentwicklung: abgelaufene Notizen gelöscht", "count", n)
		}
	}
}
