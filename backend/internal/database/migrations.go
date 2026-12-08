package database

import (
	"database/sql"
	"fmt"
)

// DefaultLibraryID identifies the original library imported before
// multiple-library support. Its books retain their existing IDs.
const DefaultLibraryID = "default"

// migrateLibraries introduces library ownership without replacing
// existing book records, reading progress or archive identities.
//
// The migration is transactional and safe to run repeatedly.
// Existing books are assigned to the default library. Its root
// directory must be configured before library-aware scanning.
func migrateLibraries(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`
CREATE TABLE IF NOT EXISTS libraries (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    root_path TEXT NOT NULL DEFAULT '',
    type TEXT NOT NULL DEFAULT 'comics',
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch())
);

INSERT INTO libraries (id, name, root_path, type)
VALUES ('default', 'Comics', '', 'comics')
ON CONFLICT(id) DO NOTHING;
`)
	if err != nil {
		return fmt.Errorf("create libraries: %w", err)
	}

	rows, err := tx.Query("PRAGMA table_info(books)")
	if err != nil {
		return err
	}

	hasLibraryID := false

	for rows.Next() {
		var cid, notNull, primaryKey int
		var name, columnType string
		var defaultValue sql.NullString

		if err := rows.Scan(
			&cid,
			&name,
			&columnType,
			&notNull,
			&defaultValue,
			&primaryKey,
		); err != nil {
			rows.Close()
			return err
		}

		if name == "library_id" {
			hasLibraryID = true
		}
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}

	rows.Close()

	if !hasLibraryID {
		_, err = tx.Exec(`
ALTER TABLE books
ADD COLUMN library_id TEXT NOT NULL DEFAULT 'default'
`)
		if err != nil {
			return fmt.Errorf("add library ownership: %w", err)
		}
	}

	_, err = tx.Exec(`
CREATE INDEX IF NOT EXISTS idx_books_library
ON books(library_id);

CREATE INDEX IF NOT EXISTS idx_books_library_available
ON books(library_id, available);
`)
	if err != nil {
		return fmt.Errorf("create library indexes: %w", err)
	}

	if err := enforceLibraryOwnership(tx); err != nil {
		return fmt.Errorf("library ownership protection: %w", err)
	}

	return tx.Commit()
}
