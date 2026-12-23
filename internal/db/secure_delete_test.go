package db_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/db"
)

// TestOpen_SecureDelete_KeineResteInDerDatei: Ein gelöschter Wert darf nach dem
// Checkpoint nicht mehr in der DB-Datei stehen. Ohne secure_delete bleibt er im
// ungenutzten Teil der Seite liegen und reist mit jedem Backup mit.
func TestOpen_SecureDelete_KeineResteInDerDatei(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secure.db")
	sqlDB, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()

	marker := "GELOESCHT-" + strings.Repeat("X", 40)
	for _, stmt := range []string{
		`CREATE TABLE t (id INTEGER PRIMARY KEY, v TEXT)`,
		`INSERT INTO t (v) VALUES ('bleibt')`,
		`INSERT INTO t (v) VALUES ('` + marker + `')`,
		`DELETE FROM t WHERE v = '` + marker + `'`,
		`PRAGMA wal_checkpoint(TRUNCATE)`,
	} {
		if _, err := sqlDB.Exec(stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}

	for _, f := range []string{path, path + "-wal"} {
		raw, err := os.ReadFile(f)
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		if bytes.Contains(raw, []byte(marker)) {
			t.Errorf("gelöschter Wert steht noch in %s", filepath.Base(f))
		}
	}
}

// TestOpen_SecureDelete_JedeVerbindung: Das Pragma gilt pro Verbindung, also muss
// auch eine zweite Verbindung aus dem Pool es tragen.
func TestOpen_SecureDelete_JedeVerbindung(t *testing.T) {
	sqlDB, err := db.Open(filepath.Join(t.TempDir(), "pool.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	sqlDB.SetMaxIdleConns(2)

	ctx := t.Context()
	c1, err := sqlDB.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer c1.Close()
	c2, err := sqlDB.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer c2.Close()

	var v1, v2 int
	if err := c1.QueryRowContext(ctx, `PRAGMA secure_delete`).Scan(&v1); err != nil {
		t.Fatal(err)
	}
	if err := c2.QueryRowContext(ctx, `PRAGMA secure_delete`).Scan(&v2); err != nil {
		t.Fatal(err)
	}
	if v1 != 1 || v2 != 1 {
		t.Errorf("secure_delete = %d / %d, erwartet 1 auf beiden Verbindungen", v1, v2)
	}
}
