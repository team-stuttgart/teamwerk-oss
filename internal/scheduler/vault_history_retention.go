package scheduler

import (
	"fmt"
	"log/slog"
)

// vaultHistoryRetentionDays begrenzt das Wiederherstellungsfenster der
// Tresor-Historie (Migration 084). Eine Passphrase-Rotation, die eine
// ausgeschiedene Person aussperren soll, wirkt erst vollständig, wenn der alte
// passphrase-verschlüsselte Schlüssel auch aus der Historie verschwunden ist.
const vaultHistoryRetentionDays = 30

// purgeVaultHistory löscht Historien-Einträge außerhalb des Fensters.
// Idempotent; läuft bei jedem Tick (die Tabelle hat wenige Zeilen).
func (s *Scheduler) purgeVaultHistory() {
	if _, err := s.db.Exec(
		`DELETE FROM vault_history WHERE replaced_at < datetime('now', ?)`,
		fmt.Sprintf("-%d days", vaultHistoryRetentionDays)); err != nil {
		logIfBusy(err, "purgeVaultHistory")
		slog.Error("scheduler vault history purge failed", "error", err)
	}
}
