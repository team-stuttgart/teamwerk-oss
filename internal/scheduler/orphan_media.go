package scheduler

import (
	"errors"
	"log/slog"
	"os"
	"path/filepath"
)

// purgeOrphanMedia löscht hochgeladene Bilder, die nach 24 h an keiner
// Nachricht und keiner Mitteilung hängen. Der Upload (POST /api/media) ist vom
// Absenden getrennt; ohne Aufräumen füllten nie versendete Bilder (bis 1 MB
// je Stück, beliebig viele) die Platte des VPS.
//
// Referenzen: message_media und broadcast_media (Migration 071) sowie die
// Kompatibilitätsspalten messages.media_id und broadcasts.media_id — eine
// referenzierte Zeile darf schon wegen des Fremdschlüssels nicht weg.
// Inline-SQL, weil der Scheduler als Foundation das Domain-Package media nicht
// importieren darf (Architektur-Test).
func (s *Scheduler) purgeOrphanMedia() {
	rows, err := s.db.Query(`
		SELECT m.id, m.disk_name FROM media m
		WHERE m.created_at < strftime('%Y-%m-%dT%H:%M:%SZ', 'now', '-1 day')
		  AND NOT EXISTS (SELECT 1 FROM message_media mm WHERE mm.media_id = m.id)
		  AND NOT EXISTS (SELECT 1 FROM broadcast_media bm WHERE bm.media_id = m.id)
		  AND NOT EXISTS (SELECT 1 FROM messages x WHERE x.media_id = m.id)
		  AND NOT EXISTS (SELECT 1 FROM broadcasts b WHERE b.media_id = m.id)
		LIMIT 500`)
	if err != nil {
		logIfBusy(err, "purgeOrphanMedia.query")
		slog.Error("scheduler orphan media query failed", "error", err)
		return
	}
	type row struct {
		id   int
		disk string
	}
	var due []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.disk); err == nil {
			due = append(due, r)
		}
	}
	rows.Close()

	for _, r := range due {
		// Erst die Zeile, dann die Datei: ohne Zeile ist das Bild unerreichbar,
		// eine liegengebliebene Datei ist nur Platz, kein Leck.
		if _, err := s.db.Exec(`DELETE FROM media WHERE id = ?`, r.id); err != nil {
			logIfBusy(err, "purgeOrphanMedia.delete")
			slog.Warn("orphan media: delete row failed", "media_id", r.id, "error", err)
			continue
		}
		if s.cfg != nil && s.cfg.MediaDir != "" {
			path := filepath.Join(s.cfg.MediaDir, filepath.Base(r.disk))
			if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
				slog.Warn("orphan media: remove file failed", "media_id", r.id, "error", err)
			}
		}
	}
	if len(due) > 0 {
		slog.Info("orphan media purged", "count", len(due))
	}
}
