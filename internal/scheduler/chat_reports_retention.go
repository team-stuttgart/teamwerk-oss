package scheduler

import "log/slog"

// purgeChatReports löscht Chat-Meldungen 12 Monate nach ihrem Abschluss. Offene
// Meldungen bleiben.
func (s *Scheduler) purgeChatReports() {
	if _, err := s.db.Exec(
		`DELETE FROM chat_reports WHERE closed_at < datetime('now', '-12 months')`); err != nil {
		logIfBusy(err, "purgeChatReports")
		slog.Error("scheduler chat reports purge failed", "error", err)
	}
}
