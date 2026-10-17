package audit

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func entryAt(ts time.Time, route string) Entry {
	return Entry{TS: ts.UTC().Format(tsLayout), Method: "PUT", Route: route, Status: 204, RequestID: "r-" + route}
}

// Schema entsteht beim Öffnen, Einträge lassen sich schreiben und filtern,
// alte Einträge fallen der Löschung zum Opfer.
func TestStore_InsertQueryPurge(t *testing.T) {
	conn, err := openStore(filepath.Join(t.TempDir(), "audit.db"))
	if err != nil {
		t.Fatalf("openStore: %v", err)
	}
	defer conn.Close()
	ctx := context.Background()
	now := time.Now()
	old := entryAt(now.Add(-91*24*time.Hour), "/api/old")
	fresh := entryAt(now.Add(-time.Hour), "/api/members/{id}")
	fresh.Status = 500
	if err := insertBatch(ctx, conn, []Entry{old, fresh}); err != nil {
		t.Fatalf("insert: %v", err)
	}

	items, total, err := query(ctx, conn, Filter{StatusMin: 500, StatusMax: 599, Limit: 10})
	if err != nil || total != 1 || len(items) != 1 || items[0].Route != "/api/members/{id}" {
		t.Fatalf("Statusfilter: items=%+v total=%d err=%v", items, total, err)
	}
	// LIKE-Sonderzeichen werden wörtlich gesucht.
	if _, total, _ := query(ctx, conn, Filter{RouteSubstr: "%", Limit: 10}); total != 0 {
		t.Errorf("Routenfilter %% trifft %d Einträge, erwartet 0", total)
	}

	n, err := purge(ctx, conn, now, 90*24*time.Hour)
	if err != nil || n != 1 {
		t.Fatalf("purge: n=%d err=%v, erwartet 1", n, err)
	}
	if _, total, _ := query(ctx, conn, Filter{Limit: 10}); total != 1 {
		t.Errorf("nach purge %d Einträge, erwartet 1", total)
	}
}

// Nicht beschreibbarer Pfad → deaktivierter Log, Record/Flush/Close sind No-ops.
func TestOpen_FehlerLiefertDeaktiviertenLog(t *testing.T) {
	l := Open(filepath.Join(t.TempDir(), "fehlt", "audit.db"), nil, 90)
	if l.Enabled() {
		t.Fatal("Log sollte deaktiviert sein")
	}
	l.Record(Entry{})
	l.Flush()
	l.Close(time.Second)
}

// Voller Puffer: Record blockiert nicht, sondern zählt den Drop.
func TestRecord_VollerPufferZaehltDrop(t *testing.T) {
	conn, err := openStore(filepath.Join(t.TempDir(), "audit.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	l := &Log{conn: conn, ch: make(chan Entry, 1)} // kein Writer liest
	before := DroppedTotal()
	done := make(chan struct{})
	go func() {
		l.Record(Entry{})
		l.Record(Entry{})
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Record blockiert bei vollem Puffer")
	}
	if got := DroppedTotal() - before; got != 1 {
		t.Errorf("Drops = %d, erwartet 1", got)
	}
}

// Close schreibt, was noch im Puffer liegt; die Retention-Einstellung < 1 fällt auf 90 Tage.
func TestClose_SchreibtRest(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit.db")
	l := Open(path, nil, 0)
	if l.retention != 90*24*time.Hour {
		t.Errorf("retention = %v, erwartet 90 Tage", l.retention)
	}
	for i := 0; i < 250; i++ {
		l.Record(entryAt(time.Now(), "/api/x"))
	}
	l.Close(2 * time.Second)

	conn, err := openStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, total, _ := query(context.Background(), conn, Filter{Limit: 1}); total != 250 {
		t.Errorf("%d Einträge geschrieben, erwartet 250", total)
	}
}
