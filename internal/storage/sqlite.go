package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite" // registers the "sqlite" driver
)

// SQLite stores release records in a local SQLite database file.
type SQLite struct {
	db *sql.DB
}

var migrations = []string{
	`CREATE TABLE IF NOT EXISTS releases (
		id             TEXT PRIMARY KEY,
		repository     TEXT NOT NULL,
		commit_sha     TEXT NOT NULL,
		image_digest   TEXT NOT NULL DEFAULT '',
		policy_version TEXT NOT NULL,
		decision       TEXT NOT NULL,
		message        TEXT NOT NULL,
		checks_json    TEXT NOT NULL,
		findings_json  TEXT NOT NULL,
		created_at     INTEGER NOT NULL
	)`,
	`CREATE INDEX IF NOT EXISTS idx_releases_created_at ON releases (created_at DESC)`,
}

// Open opens (and creates, if needed) the database at path and applies the schema.
func Open(path string) (*SQLite, error) {
	if path == "" {
		return nil, errors.New("database path is empty")
	}
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return nil, fmt.Errorf("create database directory: %w", err)
		}
	}

	dsn := "file:" + path +
		"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	// One connection keeps SQLite simple: no "database is locked" surprises.
	db.SetMaxOpenConns(1)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	for _, stmt := range migrations {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			db.Close()
			return nil, fmt.Errorf("apply schema: %w", err)
		}
	}
	return &SQLite{db: db}, nil
}

// Close releases the database handle.
func (s *SQLite) Close() error { return s.db.Close() }

// Ping reports whether the database is reachable (useful for readiness later).
func (s *SQLite) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }
