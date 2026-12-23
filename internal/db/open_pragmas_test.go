package db_test

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/db"
)

// TestOpen_SynchronousNormal: Im WAL-Modus genügt NORMAL; FULL kostet je
// Commit einen fsync.
func TestOpen_SynchronousNormal(t *testing.T) {
	sqlDB, err := db.Open(filepath.Join(t.TempDir(), "sync.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()

	var mode int
	if err := sqlDB.QueryRow(`PRAGMA synchronous`).Scan(&mode); err != nil {
		t.Fatal(err)
	}
	if mode != 1 {
		t.Fatalf("synchronous = %d, erwartet 1 (NORMAL)", mode)
	}
}

// TestOpen_TransaktionNimmtSchreibsperreSofort: Begin() muss die Schreibsperre
// gleich zu Beginn nehmen (BEGIN IMMEDIATE). Ein fremder Schreiber ohne
// busy_timeout scheitert dann sofort, obwohl die Transaktion noch nichts
// geschrieben hat.
func TestOpen_TransaktionNimmtSchreibsperreSofort(t *testing.T) {
	path := filepath.Join(t.TempDir(), "txlock.db")
	sqlDB, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	if _, err := sqlDB.Exec(`CREATE TABLE t (id INTEGER PRIMARY KEY)`); err != nil {
		t.Fatal(err)
	}

	tx, err := sqlDB.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback() //nolint:errcheck

	other, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	_, err = other.Exec(`INSERT INTO t (id) VALUES (1)`)
	if err == nil || !strings.Contains(err.Error(), "locked") && !strings.Contains(err.Error(), "busy") {
		t.Fatalf("fremder Schreiber: err = %v, erwartet SQLITE_BUSY", err)
	}
}
