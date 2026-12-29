package scheduler

import "log/slog"

// purgeChatDevices meldet Chat-Geräte ab, die 90 Tage nicht benutzt wurden, und
// löscht, was für sie bereitlag. Wird das Gerät wieder benutzt, meldet es sich
// ohne Zutun der Person neu an.
func (s *Scheduler) purgeChatDevices() {
	for _, q := range []string{
		`UPDATE chat_devices SET removed_at = CURRENT_TIMESTAMP, removed_why = 'expired'
		 WHERE removed_at IS NULL AND last_seen_at < datetime('now', '-90 days')`,
		`DELETE FROM chat_queue WHERE device_id IN (SELECT id FROM chat_devices WHERE removed_at IS NOT NULL)`,
		`DELETE FROM chat_prekeys WHERE device_id IN (SELECT id FROM chat_devices WHERE removed_at IS NOT NULL)`,
		// Wer nach 90 Tagen nichts nachgereicht hat, tut es nicht mehr.
		`DELETE FROM chat_resends WHERE message_id IN (SELECT id FROM messages WHERE sent_at < datetime('now', '-90 days'))`,
		`DELETE FROM chat_transfers WHERE created_at < datetime('now', '-10 minutes')`,
	} {
		if _, err := s.db.Exec(q); err != nil {
			logIfBusy(err, "purgeChatDevices")
			slog.Error("scheduler chat devices purge failed", "error", err)
			return
		}
	}
}
