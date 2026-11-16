package childprotection

import (
	"context"
	"database/sql"
	"log/slog"
	"time"
)

// jobMarkerKey hält in system_settings den Tag des letzten Löschlaufs.
const jobMarkerKey = "kinderschutz_loeschlauf"

// RetentionMonths: so lange nach der letzten Pflicht bleiben Angaben zum
// Führungszeugnis höchstens erhalten (§ 72a Abs. 5 SGB VIII: drei Monate
// nach Ende der Tätigkeit). Gesetzliches Maximum, nicht einstellbar.
const RetentionMonths = 3

// SchedulerJob liefert den Tick-Job für Scheduler.AddJob. Er läuft bei jedem
// Tick, arbeitet aber höchstens einmal je Kalendertag.
func SchedulerJob(db *sql.DB) func() {
	return func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		if _, err := RunRetention(ctx, db); err != nil {
			slog.Error("kinderschutz: Löschlauf fehlgeschlagen", "err", err)
		}
	}
}

// RunRetention führt den Löschlauf aus, wenn er heute noch nicht lief. Es
// liefert die Zahl gelöschter Führungszeugnis-Einträge (-1, wenn der Lauf
// heute schon stattfand).
func RunRetention(ctx context.Context, db *sql.DB) (int64, error) {
	day := today().Format(dateLayout)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback() //nolint:errcheck // nach Commit wirkungslos

	// Tagesmarker atomar beanspruchen; ein zweiter Prozess am selben Tag
	// ändert keine Zeile und bricht ab.
	if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO system_settings (key, value) VALUES (?, '')`, jobMarkerKey); err != nil {
		return 0, err
	}
	res, err := tx.ExecContext(ctx, `UPDATE system_settings SET value = ?, updated_at = CURRENT_TIMESTAMP
		WHERE key = ? AND value <> ?`, day, jobMarkerKey, day)
	if err != nil {
		return 0, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return -1, nil
	}

	// 1. Wer heute pflichtig ist, hat heute zuletzt die Pflicht.
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO child_protection_presence (member_id, last_required_on)
		SELECT id, ? FROM (`+requiredSQL+` GROUP BY m.id)
		WHERE true
		ON CONFLICT(member_id) DO UPDATE SET last_required_on = excluded.last_required_on`, day); err != nil {
		return 0, err
	}
	// 2. Führungszeugnisse ohne erfasste Pflicht: die Frist beginnt heute.
	if _, err := tx.ExecContext(ctx, `
		INSERT OR IGNORE INTO child_protection_presence (member_id, last_required_on)
		SELECT DISTINCT member_id, ? FROM child_protection_records WHERE kind = ?`, day, string(Fuehrungszeugnis)); err != nil {
		return 0, err
	}
	// 3. Nach Ablauf der Frist Angaben zum Führungszeugnis löschen.
	cutoff := today().AddDate(0, -RetentionMonths, 0).Format(dateLayout)
	res, err = tx.ExecContext(ctx, `
		DELETE FROM child_protection_records
		WHERE kind = ? AND member_id IN (
		    SELECT member_id FROM child_protection_presence WHERE last_required_on < ?)`,
		string(Fuehrungszeugnis), cutoff)
	if err != nil {
		return 0, err
	}
	deleted, _ := res.RowsAffected()
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	if deleted > 0 {
		slog.Info("kinderschutz: Führungszeugnis-Angaben nach Löschfrist entfernt", "anzahl", deleted)
	}
	return deleted, nil
}
