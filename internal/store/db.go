package store

import (
	"database/sql"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

const dbPath = "store/split.db"

// db is the shared database handle, set by Init.
var db *sql.DB

// Init opens the SQLite database, creating the parent directory and schema if needed.
func Init() error {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return err
	}

	dsn := dbPath + "?_pragma=journal_mode(WAL)&_pragma=foreign_keys(on)&_pragma=busy_timeout(5000)"
	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return err
	}
	// SQLite allows a single writer; serialise access in-process rather than
	// relying on busy-timeout back-off between competing connections.
	conn.SetMaxOpenConns(1)
	db = conn

	return migrate()
}

// migrate creates the tables if they do not already exist.
func migrate() error {
	const schema = `
CREATE TABLE IF NOT EXISTS persons (
    slug TEXT PRIMARY KEY,
    name TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS transactions (
    uuid       TEXT PRIMARY KEY,
    created_at DATETIME NOT NULL,
    name       TEXT NOT NULL,
    amount     REAL NOT NULL,
    split      INTEGER NOT NULL,
    payer      TEXT NOT NULL REFERENCES persons(slug)
);`
	_, err := db.Exec(schema)
	return err
}

// Close closes the database handle.
func Close() error {
	if db == nil {
		return nil
	}
	return db.Close()
}
