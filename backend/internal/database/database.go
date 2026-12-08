package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

func Open(filename string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(filename), 0755); err != nil {
		return nil, err
	}

	db, err := sql.Open("sqlite", filename)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(1)

	pragmas := []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA synchronous=NORMAL",
		"PRAGMA foreign_keys=ON",
		"PRAGMA busy_timeout=5000",
	}

	for _, pragma := range pragmas {
		if _, err := db.Exec(pragma); err != nil {
			db.Close()
			return nil, fmt.Errorf("database configuration: %w", err)
		}
	}

	if err := initialize(db); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func initialize(db *sql.DB) error {
	_, err := db.Exec(`
CREATE TABLE IF NOT EXISTS books (
id TEXT PRIMARY KEY,
title TEXT NOT NULL,
path TEXT NOT NULL UNIQUE,
relative_path TEXT NOT NULL,
format TEXT NOT NULL,
size INTEGER NOT NULL,
modified INTEGER NOT NULL,
page_count INTEGER NOT NULL DEFAULT 0,
available INTEGER NOT NULL DEFAULT 1,
created_at INTEGER NOT NULL DEFAULT (unixepoch()),
updated_at INTEGER NOT NULL DEFAULT (unixepoch())
);

CREATE INDEX IF NOT EXISTS idx_books_title
ON books(title COLLATE NOCASE);

CREATE INDEX IF NOT EXISTS idx_books_format
ON books(format);

CREATE TABLE IF NOT EXISTS reading_progress (
book_id TEXT PRIMARY KEY,
current_page INTEGER NOT NULL DEFAULT 1,
completed INTEGER NOT NULL DEFAULT 0,
updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
FOREIGN KEY(book_id) REFERENCES books(id)
ON DELETE CASCADE
);
`)

	return err
}
