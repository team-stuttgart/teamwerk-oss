// Package audit führt das Aktivitätsprotokoll: wer wann welche API-Route mit
// welchem Ergebnis ausgeführt hat, zur Fehleranalyse (Change audit-log).
//
// Datensparsam by design: ein Eintrag trägt Routen-Muster, numerische
// Pfad-IDs, Status, Dauer, Nutzer- und Request-ID — nie Body, Query-String,
// IP, Namen oder Tokens. Er liegt in einer eigenen SQLite-Datei
// (AUDIT_DB_PATH), damit er weder in die Backups noch in den Beta-Spiegel
// gelangt und die Speicherdauer (AUDIT_RETENTION_DAYS) wirklich gilt.
package audit

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// tsLayout ist UTC mit Millisekunden; lexikografisch sortierbar, deshalb
// reicht ein Text-Index für Zeitfilter und Retention.
const tsLayout = "2006-01-02T15:04:05.000Z"

// Entry ist ein Protokolleintrag.
type Entry struct {
	ID               int64  `json:"id"`
	TS               string `json:"ts"`
	UserID           *int   `json:"user_id"`
	UserName         string `json:"user_name"`
	ImpersonatedBy   *int   `json:"impersonated_by"`
	ImpersonatorName string `json:"impersonator_name"`
	Method           string `json:"method"`
	Route            string `json:"route"`
	Params           string `json:"params"`
	Status           int    `json:"status"`
	DurationMS       int64  `json:"duration_ms"`
	RequestID        string `json:"request_id"`
}

const schema = `
CREATE TABLE IF NOT EXISTS audit_log (
	id              INTEGER PRIMARY KEY,
	ts              TEXT    NOT NULL,
	user_id         INTEGER,
	impersonated_by INTEGER,
	method          TEXT    NOT NULL,
	route           TEXT    NOT NULL,
	params          TEXT    NOT NULL DEFAULT '',
	status          INTEGER NOT NULL,
	duration_ms     INTEGER NOT NULL,
	request_id      TEXT    NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_audit_ts ON audit_log(ts);
CREATE INDEX IF NOT EXISTS idx_audit_request ON audit_log(request_id);
`

// openStore öffnet die Protokoll-Datei und legt das Schema an. Bewusst keine
// golang-migrate-Kette: eine Tabelle in einer Wegwerf-Datei ohne
// Datenmigrationen. Nicht über db.Open: audit hängt an auth, auth an notify,
// und notify-Tests ziehen db → health — ein Import von db schlösse über
// health.RegisterCounter keinen Zyklus, hält audit aber unabhängig von der
// Haupt-DB-Konfiguration; die Pragmas sind dieselben.
func openStore(path string) (*sql.DB, error) {
	if path == "" {
		return nil, fmt.Errorf("audit: AUDIT_DB_PATH leer")
	}
	conn, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, fmt.Errorf("audit open: %w", err)
	}
	if _, err := conn.Exec(`PRAGMA journal_mode=WAL`); err != nil {
		conn.Close()
		return nil, fmt.Errorf("audit pragma: %w", err)
	}
	if _, err := conn.Exec(schema); err != nil {
		conn.Close()
		return nil, fmt.Errorf("audit schema: %w", err)
	}
	return conn, nil
}

func insertBatch(ctx context.Context, conn *sql.DB, batch []Entry) error {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO audit_log
		(ts, user_id, impersonated_by, method, route, params, status, duration_ms, request_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, e := range batch {
		if _, err := stmt.ExecContext(ctx, e.TS, e.UserID, e.ImpersonatedBy, e.Method, e.Route,
			e.Params, e.Status, e.DurationMS, e.RequestID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// purge löscht Einträge, die älter als retention sind, und liefert die Anzahl.
func purge(ctx context.Context, conn *sql.DB, now time.Time, retention time.Duration) (int64, error) {
	cutoff := now.Add(-retention).UTC().Format(tsLayout)
	res, err := conn.ExecContext(ctx, `DELETE FROM audit_log WHERE ts < ?`, cutoff)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// Filter schränkt die Abfrage ein; Nullwerte bedeuten „kein Filter".
type Filter struct {
	UserID      int
	Method      string
	StatusMin   int // inklusiv
	StatusMax   int // inklusiv
	RouteSubstr string
	RequestID   string
	From        string // ts >= From
	Before      string // ts < Before
	Limit       int
	Offset      int
}

func (f Filter) where() (string, []any) {
	conds := []string{}
	args := []any{}
	if f.UserID > 0 {
		conds = append(conds, "user_id = ?")
		args = append(args, f.UserID)
	}
	if f.Method != "" {
		conds = append(conds, "method = ?")
		args = append(args, f.Method)
	}
	if f.StatusMin > 0 {
		conds = append(conds, "status BETWEEN ? AND ?")
		args = append(args, f.StatusMin, f.StatusMax)
	}
	if f.RouteSubstr != "" {
		conds = append(conds, `route LIKE ? ESCAPE '\'`)
		args = append(args, "%"+escapeLike(f.RouteSubstr)+"%")
	}
	if f.RequestID != "" {
		conds = append(conds, "request_id = ?")
		args = append(args, f.RequestID)
	}
	if f.From != "" {
		conds = append(conds, "ts >= ?")
		args = append(args, f.From)
	}
	if f.Before != "" {
		conds = append(conds, "ts < ?")
		args = append(args, f.Before)
	}
	if len(conds) == 0 {
		return "", nil
	}
	return " WHERE " + strings.Join(conds, " AND "), args
}

func escapeLike(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}

func query(ctx context.Context, conn *sql.DB, f Filter) ([]Entry, int, error) {
	where, args := f.where()
	var total int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_log`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := conn.QueryContext(ctx,
		`SELECT id, ts, user_id, impersonated_by, method, route, params, status, duration_ms, request_id
		 FROM audit_log`+where+` ORDER BY ts DESC, id DESC LIMIT ? OFFSET ?`,
		append(args, f.Limit, f.Offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := []Entry{}
	for rows.Next() {
		var e Entry
		var uid, imp sql.NullInt64
		if err := rows.Scan(&e.ID, &e.TS, &uid, &imp, &e.Method, &e.Route, &e.Params,
			&e.Status, &e.DurationMS, &e.RequestID); err != nil {
			return nil, 0, err
		}
		if uid.Valid {
			v := int(uid.Int64)
			e.UserID = &v
		}
		if imp.Valid {
			v := int(imp.Int64)
			e.ImpersonatedBy = &v
		}
		items = append(items, e)
	}
	return items, total, rows.Err()
}
