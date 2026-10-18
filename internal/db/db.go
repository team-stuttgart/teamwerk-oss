package db

import (
	"database/sql"
	"fmt"
	"io/fs"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/sqlite3"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "modernc.org/sqlite"
)

func Open(path string) (*sql.DB, error) {
	// Wir nutzen den Wrapping-Driver aus busy_driver.go, der den "sqlite"-Treiber
	// delegiert und SQLITE_BUSY zentral als teamwerk_sqlite_busy_total zählt.
	// _pragma=foreign_keys=on is applied to every new connection in the pool,
	// not just the first one. Without this, ON DELETE CASCADE is silently skipped
	// on connections that don't have the PRAGMA set.
	//
	// busy_timeout gilt aus demselben Grund pro Verbindung. Ohne ihn scheitert ein
	// zweiter gleichzeitiger Schreiber SOFORT mit SQLITE_BUSY — WAL erlaubt zwar
	// Leser neben einem Schreiber, aber immer nur einen Schreiber. Der Aufrufer sieht
	// dann einen Fehler, wo ein paar Millisekunden Warten gereicht hätten (z.B. zwei
	// Personen, die im selben Moment denselben Dienst übernehmen → HTTP 500 statt
	// 204/409). Der busy-Counter bleibt aussagekräftig: er zählt weiterhin, wenn der
	// Timeout wirklich ausläuft.
	//
	// secure_delete überschreibt gelöschte Inhalte mit Nullen. Ohne ihn bleiben sie im
	// ungenutzten Teil wiederverwendeter Seiten stehen und wandern mit jeder Kopie der
	// Datei mit: nach Migration 009 fanden sich Klartext-IBANs aus der gelöschten
	// Spalte noch Wochen später in Backups (Vorfall 2026-10-11).
	//
	// synchronous=NORMAL ist im WAL-Modus die übliche Stufe: fsync nur beim
	// Checkpoint statt bei jedem Commit (500 Einzel-Inserts 50 → 10 ms). Die
	// Datei bleibt konsistent; ein Stromausfall kann nur die letzten Commits
	// vor dem Checkpoint kosten, ein Prozessabsturz nichts.
	//
	// _txlock=immediate lässt jede Transaktion mit BEGIN IMMEDIATE starten. Eine
	// DEFERRED-Transaktion, die erst liest und dann schreibt, scheitert sonst bei
	// einem gleichzeitigen Schreiber sofort mit SQLITE_BUSY_SNAPSHOT — der
	// busy_timeout greift dort nicht.
	db, err := sql.Open(busyDriverName, path+"?_pragma=foreign_keys=on&_pragma=busy_timeout(5000)&_pragma=secure_delete(on)&_pragma=synchronous(NORMAL)&_pragma=cache_size(-8000)&_pragma=temp_store(MEMORY)&_txlock=immediate")
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	if _, err := db.Exec(`PRAGMA journal_mode=WAL`); err != nil {
		return nil, fmt.Errorf("pragma: %w", err)
	}
	// Mehr Verbindungen im Leerlauf halten als die Voreinstellung (2): Nach
	// einer SSE-Reload-Welle schloss der Pool sonst fast alle Verbindungen
	// wieder, und jede neue parst beim ersten Statement das ganze Schema.
	// Kein SetMaxOpenConns: Handler mit Abfragen innerhalb offener rows-Schleifen
	// halten zwei Verbindungen, ein hartes Limit könnte sie gegenseitig aushungern.
	db.SetMaxIdleConns(16)
	return db, nil
}

// maxIdleConns: Verbindungen, die der Pool im Leerlauf offen hält.
const maxIdleConns = 8

func MigrateForce(sqlDB *sql.DB, migrationsFS fs.FS, version int) error {
	sqlDB.SetMaxOpenConns(1)
	if _, err := sqlDB.Exec(`PRAGMA foreign_keys = OFF`); err != nil {
		return fmt.Errorf("pragma off: %w", err)
	}
	defer func() {
		sqlDB.Exec(`PRAGMA foreign_keys = ON`)
		sqlDB.SetMaxOpenConns(0)
	}()

	src, err := iofs.New(migrationsFS, "migrations")
	if err != nil {
		return fmt.Errorf("migration source: %w", err)
	}
	driver, err := sqlite3.WithInstance(sqlDB, &sqlite3.Config{})
	if err != nil {
		return fmt.Errorf("migration driver: %w", err)
	}
	m, err := migrate.NewWithInstance("iofs", src, "sqlite3", driver)
	if err != nil {
		return fmt.Errorf("migration init: %w", err)
	}
	return m.Force(version)
}

func Migrate(sqlDB *sql.DB, migrationsFS fs.FS) error {
	// PRAGMA foreign_keys is a no-op inside a transaction (SQLite limitation).
	// golang-migrate wraps migrations in transactions, so we disable FK enforcement
	// at the connection level here and restore it after migrations complete.
	sqlDB.SetMaxOpenConns(1)
	if _, err := sqlDB.Exec(`PRAGMA foreign_keys = OFF`); err != nil {
		return fmt.Errorf("pragma off: %w", err)
	}
	defer func() {
		sqlDB.Exec(`PRAGMA foreign_keys = ON`)
		sqlDB.SetMaxOpenConns(0)
	}()

	src, err := iofs.New(migrationsFS, "migrations")
	if err != nil {
		return fmt.Errorf("migration source: %w", err)
	}
	driver, err := sqlite3.WithInstance(sqlDB, &sqlite3.Config{})
	if err != nil {
		return fmt.Errorf("migration driver: %w", err)
	}
	m, err := migrate.NewWithInstance("iofs", src, "sqlite3", driver)
	if err != nil {
		return fmt.Errorf("migration init: %w", err)
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("migration up: %w", err)
	}
	return nil
}
