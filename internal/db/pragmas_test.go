package db_test

import (
	"path/filepath"
	"testing"

	"github.com/team-stuttgart/teamwerk-oss/internal/db"
)

// TestOpen_PerformancePragmas_JedeVerbindung: synchronous, cache_size und
// temp_store gelten pro Verbindung — auch eine zweite aus dem Pool muss sie
// tragen (Performance-Review 10/2026). WAL gilt für die Datei.
func TestOpen_PerformancePragmas_JedeVerbindung(t *testing.T) {
	sqlDB, err := db.Open(filepath.Join(t.TempDir(), "pragmas.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()

	ctx := t.Context()
	for i := 0; i < 2; i++ {
		c, err := sqlDB.Conn(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		var sync, temp, cache int
		var journal string
		for _, q := range []struct {
			sql string
			dst any
		}{
			{`PRAGMA synchronous`, &sync},
			{`PRAGMA temp_store`, &temp},
			{`PRAGMA cache_size`, &cache},
			{`PRAGMA journal_mode`, &journal},
		} {
			if err := c.QueryRowContext(ctx, q.sql).Scan(q.dst); err != nil {
				t.Fatalf("%s: %v", q.sql, err)
			}
		}
		if sync != 1 || temp != 2 || cache != -8000 || journal != "wal" {
			t.Errorf("Verbindung %d: synchronous=%d (1=NORMAL) temp_store=%d (2=MEMORY) cache_size=%d journal=%s",
				i+1, sync, temp, cache, journal)
		}
	}
}
