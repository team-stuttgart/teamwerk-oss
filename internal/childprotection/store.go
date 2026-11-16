package childprotection

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"
)

// clock liefert „heute“; Tests stellen sie fest (SetClockForTest).
var clock = time.Now

// SetClockForTest stellt die Uhr fest und gibt eine Funktion zum Zurücksetzen.
func SetClockForTest(t time.Time) func() {
	prev := clock
	clock = func() time.Time { return t }
	return func() { clock = prev }
}

func today() time.Time { return clock().UTC() }

// Querier ist die gemeinsame Lese-Schnittstelle von *sql.DB und *sql.Tx.
type Querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func settingKey(k Kind) string { return "kinderschutz_gueltigkeit_" + string(k) }

// requiredSQL liefert die nachweispflichtigen Mitglieder: nicht ausgetreten
// und mit mindestens einer nicht archivierten Funktion, die die Pflicht trägt
// (vereinsweit oder mannschaftsgebunden; beide stehen in
// member_club_functions). Spalten: id, Vorname, Nachname, Funktionen.
const requiredSQL = `
	SELECT m.id, m.first_name, m.last_name,
	       group_concat(cf.label, ', ')
	FROM members m
	JOIN member_club_functions mcf ON mcf.member_id = m.id
	JOIN club_functions cf ON cf.key = mcf.function
	WHERE cf.child_protection_required = 1 AND cf.archived_at IS NULL
	  AND m.status <> 'ausgetreten'`

// Person ist ein Mitglied mit seinen pflichtig machenden Funktionen.
type Person struct {
	MemberID  int      `json:"member_id"`
	Name      string   `json:"name"`
	Functions []string `json:"functions"`
}

func scanPeople(rows *sql.Rows) ([]Person, error) {
	defer rows.Close()
	var out []Person
	for rows.Next() {
		var p Person
		var first, last string
		var fns sql.NullString
		if err := rows.Scan(&p.MemberID, &first, &last, &fns); err != nil {
			return nil, err
		}
		p.Name = strings.TrimSpace(first + " " + last)
		p.Functions = []string{}
		if fns.Valid && fns.String != "" {
			p.Functions = strings.Split(fns.String, ", ")
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// RequiredPeople liefert alle Pflichtigen, sortiert nach Nachname.
func RequiredPeople(ctx context.Context, q Querier) ([]Person, error) {
	rows, err := q.QueryContext(ctx, requiredSQL+` GROUP BY m.id ORDER BY m.last_name, m.first_name, m.id`)
	if err != nil {
		return nil, err
	}
	return scanPeople(rows)
}

// RequiredPerson liefert das Mitglied, wenn es pflichtig ist (ok=false sonst).
func RequiredPerson(ctx context.Context, q Querier, memberID int) (Person, bool, error) {
	rows, err := q.QueryContext(ctx, requiredSQL+` AND m.id = ? GROUP BY m.id`, memberID)
	if err != nil {
		return Person{}, false, err
	}
	ps, err := scanPeople(rows)
	if err != nil || len(ps) == 0 {
		return Person{}, false, err
	}
	return ps[0], true, nil
}

// Months liest die Gültigkeit je Art; fehlende oder ungültige Werte fallen
// auf DefaultMonths zurück.
func Months(ctx context.Context, q Querier) (map[Kind]int, error) {
	out := map[Kind]int{}
	for k, v := range DefaultMonths {
		out[k] = v
	}
	rows, err := q.QueryContext(ctx, `SELECT key, value FROM system_settings WHERE key LIKE 'kinderschutz_gueltigkeit_%'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var key, val string
		if err := rows.Scan(&key, &val); err != nil {
			return nil, err
		}
		k := Kind(strings.TrimPrefix(key, "kinderschutz_gueltigkeit_"))
		n, err := strconv.Atoi(val)
		if !k.Valid() || err != nil || n < 0 || n > MaxMonths {
			continue
		}
		out[k] = n
	}
	return out, rows.Err()
}

// RecordsByMember liefert alle Einträge der Mitglieder (nil = alle), neueste
// Erfassung zuerst.
func RecordsByMember(ctx context.Context, q Querier, memberID int) ([]Record, error) {
	query := `
		SELECT r.id, r.kind, r.done_on, COALESCE(r.issued_on, ''), r.no_relevant_entry,
		       COALESCE(NULLIF(TRIM(u.first_name || ' ' || u.last_name), ''), ''), r.recorded_at
		FROM child_protection_records r
		LEFT JOIN users u ON u.id = r.recorded_by
		WHERE r.member_id = ?
		ORDER BY r.recorded_at DESC, r.id DESC`
	rows, err := q.QueryContext(ctx, query, memberID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Record{}
	for rows.Next() {
		var r Record
		if err := rows.Scan(&r.ID, &r.Kind, &r.DoneOn, &r.IssuedOn, &r.NoRelevantEntry, &r.RecordedByName, &r.RecordedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// allRecords liefert die Einträge aller Mitglieder, gruppiert nach Mitglied.
func allRecords(ctx context.Context, q Querier) (map[int][]Record, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT member_id, id, kind, done_on, COALESCE(issued_on, ''), no_relevant_entry, recorded_at
		FROM child_protection_records`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int][]Record{}
	for rows.Next() {
		var mid int
		var r Record
		if err := rows.Scan(&mid, &r.ID, &r.Kind, &r.DoneOn, &r.IssuedOn, &r.NoRelevantEntry, &r.RecordedAt); err != nil {
			return nil, err
		}
		out[mid] = append(out[mid], r)
	}
	return out, rows.Err()
}

// errValidation kennzeichnet eine fachlich ungültige Eingabe (→ 400).
var errValidation = errors.New("validation")

// NewRecord ist die Eingabe zum Erfassen.
type NewRecord struct {
	Kind            Kind   `json:"kind"`
	DoneOn          string `json:"done_on"`
	IssuedOn        string `json:"issued_on"`
	NoRelevantEntry bool   `json:"no_relevant_entry"`
}

// monthStart normalisiert "2006-01" oder "2006-01-02" auf den Monatsersten.
func monthStart(s string) (string, error) {
	layout := dateLayout
	if len(s) == len("2006-01") {
		layout = "2006-01"
	}
	t, err := time.Parse(layout, s)
	if err != nil {
		return "", errValidation
	}
	return t.Format("2006-01") + "-01", nil
}

// normalize prüft die Eingabe gegen heute und liefert die zu speichernden
// Werte (§ 72a Abs. 5 SGB VIII: nur das Nötige):
//   - Ehrenkodex, Selbstverpflichtung: nur „vorgelegt“, done_on = heute.
//   - Schulung: done_on = Monatserster des angegebenen Monats.
//   - Führungszeugnis: issued_on = Monatserster, kein Datum der Einsichtnahme
//     (done_on = issued_on), „kein einschlägiger Eintrag“ ist Pflicht.
//
// Ein Monat in der Zukunft ist ungültig.
func (n NewRecord) normalize(now time.Time) (doneOn string, issuedOn any, err error) {
	thisMonth := now.Format("2006-01") + "-01"
	switch n.Kind {
	case Ehrenkodex, Selbstverpflichtung:
		return now.Format(dateLayout), nil, nil
	case Schulung:
		m, err := monthStart(n.DoneOn)
		if err != nil || m > thisMonth {
			return "", nil, errValidation
		}
		return m, nil, nil
	case Fuehrungszeugnis:
		m, err := monthStart(n.IssuedOn)
		if err != nil || m > thisMonth || !n.NoRelevantEntry {
			return "", nil, errValidation
		}
		return m, m, nil
	}
	return "", nil, errValidation
}
