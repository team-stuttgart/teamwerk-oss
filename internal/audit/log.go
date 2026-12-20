package audit

import (
	"context"
	"database/sql"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/team-stuttgart/teamwerk-oss/internal/background"
	"github.com/team-stuttgart/teamwerk-oss/internal/health"
)

const (
	queueSize        = 1024
	batchSize        = 100
	flushInterval    = time.Second
	purgeInterval    = 24 * time.Hour
	defaultRetention = 90
)

var droppedTotal atomic.Int64

func init() {
	health.RegisterCounter("teamwerk_audit_dropped_total",
		"Wegen vollem Puffer verworfene Aktivitätsprotokoll-Einträge seit Prozessstart (internal/audit)",
		func() float64 { return float64(droppedTotal.Load()) })
}

// DroppedTotal zählt Einträge, die wegen vollem Puffer verworfen wurden
// (Metrik teamwerk_audit_dropped_total in internal/health).
func DroppedTotal() int64 { return droppedTotal.Load() }

// Log nimmt Einträge entgegen und schreibt sie asynchron. Ein Log ohne
// geöffnete Datei (disabled) verwirft alles still — der Server läuft weiter.
type Log struct {
	conn      *sql.DB
	mainDB    *sql.DB
	retention time.Duration
	ch        chan Entry
	flushReq  chan chan struct{}
	stop      chan struct{}
	done      chan struct{}
	closeOnce sync.Once
}

// Open öffnet die Protokoll-Datei und startet Writer und tägliche Löschung.
// mainDB dient nur dem Nachladen von Anzeigenamen. Scheitert das Öffnen,
// liefert Open einen deaktivierten Log (Requests bleiben unberührt).
func Open(path string, mainDB *sql.DB, retentionDays int) *Log {
	if retentionDays < 1 {
		retentionDays = defaultRetention
	}
	l := &Log{mainDB: mainDB, retention: time.Duration(retentionDays) * 24 * time.Hour}
	conn, err := openStore(path)
	if err != nil {
		slog.Error("audit: Protokoll deaktiviert", "path", path, "err", err)
		return l
	}
	l.conn = conn
	l.ch = make(chan Entry, queueSize)
	l.flushReq = make(chan chan struct{})
	l.stop = make(chan struct{})
	l.done = make(chan struct{})
	background.GoDaemon("audit-writer", l.run)
	return l
}

// Query liefert gefilterte Einträge (neueste zuerst) und die Gesamtzahl.
func (l *Log) Query(ctx context.Context, f Filter) ([]Entry, int, error) {
	if !l.Enabled() {
		return []Entry{}, 0, nil
	}
	if f.Limit <= 0 {
		f.Limit = 50
	}
	return query(ctx, l.conn, f)
}

// Enabled meldet, ob Einträge geschrieben werden.
func (l *Log) Enabled() bool { return l != nil && l.conn != nil }

// Record reiht einen Eintrag ein, ohne zu blockieren.
func (l *Log) Record(e Entry) {
	if !l.Enabled() {
		return
	}
	select {
	case l.ch <- e:
	default:
		droppedTotal.Add(1)
	}
}

// Flush wartet, bis alle bis jetzt eingereihten Einträge geschrieben sind.
func (l *Log) Flush() {
	if !l.Enabled() {
		return
	}
	ack := make(chan struct{})
	select {
	case l.flushReq <- ack:
		<-ack
	case <-l.done:
	}
}

// Close schreibt den Rest und schließt die Datei; wartet höchstens timeout.
func (l *Log) Close(timeout time.Duration) {
	if !l.Enabled() {
		return
	}
	l.closeOnce.Do(func() {
		close(l.stop)
		select {
		case <-l.done:
		case <-time.After(timeout):
			slog.Warn("audit: Writer nicht rechtzeitig beendet")
		}
		l.conn.Close()
	})
}

func (l *Log) run() {
	defer close(l.done)
	ctx := context.Background()
	l.purge(ctx)
	ticker := time.NewTicker(flushInterval)
	defer ticker.Stop()
	purgeTicker := time.NewTicker(purgeInterval)
	defer purgeTicker.Stop()

	batch := make([]Entry, 0, batchSize)
	write := func() {
		if len(batch) == 0 {
			return
		}
		if err := insertBatch(ctx, l.conn, batch); err != nil {
			slog.Error("audit: Schreiben fehlgeschlagen", "entries", len(batch), "err", err)
		}
		batch = batch[:0]
	}
	drain := func() {
		for {
			select {
			case e := <-l.ch:
				batch = append(batch, e)
				if len(batch) >= batchSize {
					write()
				}
			default:
				write()
				return
			}
		}
	}
	for {
		select {
		case e := <-l.ch:
			batch = append(batch, e)
			if len(batch) >= batchSize {
				write()
			}
		case <-ticker.C:
			write()
		case ack := <-l.flushReq:
			drain()
			close(ack)
		case <-purgeTicker.C:
			l.purge(ctx)
		case <-l.stop:
			drain()
			return
		}
	}
}

func (l *Log) purge(ctx context.Context) {
	n, err := purge(ctx, l.conn, time.Now(), l.retention)
	if err != nil {
		slog.Error("audit: Löschen alter Einträge fehlgeschlagen", "err", err)
		return
	}
	if n > 0 {
		slog.Info("audit: alte Einträge gelöscht", "count", n)
	}
}
