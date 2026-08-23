package sqlite

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

func New(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)

	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	// Keep SQLite simple initially.
	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}

	store := &Store{
		db: db,
	}

	if err := store.init(); err != nil {
		return nil, fmt.Errorf("Store init failed; %w", err)
	}

	return store, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) init() error {
	queries := []string{
		`
		PRAGMA foreign_keys = ON;
		`,

		`
		CREATE TABLE IF NOT EXISTS webhooks (
			id TEXT PRIMARY KEY,
			url TEXT NOT NULL,
			created_at INTEGER NOT NULL
		);
		`,

		`
		CREATE TABLE IF NOT EXISTS events (
			id TEXT PRIMARY KEY,
			webhook_id TEXT NOT NULL,
			payload BLOB NOT NULL,
			status TEXT NOT NULL,
			created_at INTEGER NOT NULL,
			delivered_at INTEGER,
			error_count INTEGER NOT NULL DEFAULT 0,

			FOREIGN KEY (webhook_id)
				REFERENCES webhooks(id)
				ON DELETE CASCADE
		);
		`,

		`
		CREATE INDEX IF NOT EXISTS idx_events_webhook_created_at
		ON events(webhook_id, created_at DESC);
		`,
	}

	for _, query := range queries {
		if _, err := s.db.Exec(query); err != nil {
			return fmt.Errorf("initialize database: %w", err)
		}
	}

	return nil
}
