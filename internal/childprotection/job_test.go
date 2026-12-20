package childprotection_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	cp "github.com/team-stuttgart/teamwerk-oss/internal/childprotection"
	"github.com/team-stuttgart/teamwerk-oss/internal/testutil"
)

func runOn(t *testing.T, db *sql.DB, d string) int64 {
	t.Helper()
	restore := cp.SetClockForTest(day(d).Add(3 * time.Hour))
	defer restore()
	n, err := cp.RunRetention(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func countKind(t *testing.T, db *sql.DB, member int, kind cp.Kind) int {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM child_protection_records WHERE member_id = ? AND kind = ?`, member, string(kind)).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func addRecords(t *testing.T, db *sql.DB, member int) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO child_protection_records (member_id, kind, done_on, issued_on, no_relevant_entry) VALUES
		(?, 'fuehrungszeugnis', '2026-01-10', '2026-01-02', 1),
		(?, 'schulung', '2026-01-10', NULL, 0),
		(?, 'ehrenkodex', '2026-01-10', NULL, 0)`, member, member, member); err != nil {
		t.Fatal(err)
	}
}

func dropFunction(t *testing.T, db *sql.DB, member int) {
	t.Helper()
	if _, err := db.Exec(`DELETE FROM member_club_functions WHERE member_id = ?`, member); err != nil {
		t.Fatal(err)
	}
}

// Funktion abgegeben: nach drei Monaten und einem Tag ist das
// Führungszeugnis gelöscht, die anderen Nachweise bleiben.
func TestRetention_FunktionAbgegeben(t *testing.T) {
	db := testutil.NewDB(t)
	m := testutil.CreateMember(t, db, 0)
	testutil.AddClubFunction(t, db, m, "trainer")
	addRecords(t, db, m)

	runOn(t, db, "2026-02-01") // pflichtig, Presence = 2026-02-01
	dropFunction(t, db, m)
	runOn(t, db, "2026-05-01") // genau drei Monate: noch nicht
	if countKind(t, db, m, cp.Fuehrungszeugnis) != 1 {
		t.Fatal("nach genau drei Monaten darf noch nichts gelöscht sein")
	}
	if n := runOn(t, db, "2026-05-02"); n != 1 {
		t.Errorf("gelöscht: %d, erwartet 1", n)
	}
	if countKind(t, db, m, cp.Fuehrungszeugnis) != 0 {
		t.Error("Führungszeugnis muss gelöscht sein")
	}
	if countKind(t, db, m, cp.Schulung) != 1 || countKind(t, db, m, cp.Ehrenkodex) != 1 {
		t.Error("andere Nachweise müssen bleiben")
	}
}

// Durchgehend pflichtig: das Führungszeugnis bleibt, egal wie alt.
func TestRetention_WeiterPflichtig(t *testing.T) {
	db := testutil.NewDB(t)
	m := testutil.CreateMember(t, db, 0)
	testutil.AddClubFunction(t, db, m, "trainer")
	addRecords(t, db, m)
	runOn(t, db, "2026-02-01")
	runOn(t, db, "2028-02-01")
	if countKind(t, db, m, cp.Fuehrungszeugnis) != 1 {
		t.Error("bei durchgehender Pflicht darf nichts gelöscht werden")
	}
}

// Nach zwei Monaten ohne Funktion wieder pflichtig: bleibt, und die Frist
// beginnt erst mit der nächsten Abgabe neu.
func TestRetention_WiederPflichtig(t *testing.T) {
	db := testutil.NewDB(t)
	m := testutil.CreateMember(t, db, 0)
	testutil.AddClubFunction(t, db, m, "trainer")
	addRecords(t, db, m)
	runOn(t, db, "2026-02-01")
	dropFunction(t, db, m)
	runOn(t, db, "2026-03-15")
	testutil.AddClubFunction(t, db, m, "trainer")
	runOn(t, db, "2026-09-01") // Presence = 2026-09-01
	dropFunction(t, db, m)
	runOn(t, db, "2026-11-30") // knapp drei Monate nach der letzten Pflicht
	if countKind(t, db, m, cp.Fuehrungszeugnis) != 1 {
		t.Error("die Frist muss mit der letzten Pflicht neu beginnen")
	}
}

// Führungszeugnis ohne erfasste Pflicht: die Frist beginnt mit dem ersten Lauf.
func TestRetention_OhnePresence(t *testing.T) {
	db := testutil.NewDB(t)
	m := testutil.CreateMember(t, db, 0)
	addRecords(t, db, m)
	runOn(t, db, "2026-03-01")
	runOn(t, db, "2026-06-01")
	if countKind(t, db, m, cp.Fuehrungszeugnis) != 1 {
		t.Fatal("die Frist beginnt erst mit dem ersten Lauf")
	}
	runOn(t, db, "2026-06-02")
	if countKind(t, db, m, cp.Fuehrungszeugnis) != 0 {
		t.Error("nach Ablauf der Frist muss gelöscht sein")
	}
}

// Ein zweiter Lauf am selben Tag tut nichts.
func TestRetention_EinmalProTag(t *testing.T) {
	db := testutil.NewDB(t)
	if n := runOn(t, db, "2026-03-01"); n != 0 {
		t.Errorf("erster Lauf: %d", n)
	}
	if n := runOn(t, db, "2026-03-01"); n != -1 {
		t.Errorf("zweiter Lauf am selben Tag: %d, erwartet -1", n)
	}
}
