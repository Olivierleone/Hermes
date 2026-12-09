package database

import "database/sql"

// migrateUniverseState tracks completed classification attempts,
// including books for which no franchise could be identified.
func migrateUniverseState(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}

	defer tx.Rollback()

	_, err = tx.Exec(`
CREATE TABLE IF NOT EXISTS comic_universe_state (
    book_id TEXT PRIMARY KEY,
    source_modified INTEGER NOT NULL,
    source_size INTEGER NOT NULL,
    rule_version INTEGER NOT NULL,
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),

    FOREIGN KEY(book_id)
        REFERENCES books(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS comic_catalog_classification_attempts (
    book_id TEXT PRIMARY KEY,
    source_modified INTEGER NOT NULL,
    source_size INTEGER NOT NULL,
    series TEXT NOT NULL,
    number TEXT NOT NULL,
    publication_year INTEGER NOT NULL,
    original_publisher TEXT NOT NULL,
    catalog_snapshot TEXT NOT NULL,
    rule_version INTEGER NOT NULL,
    status TEXT NOT NULL,
    checked_at INTEGER NOT NULL DEFAULT (unixepoch()),

    FOREIGN KEY(book_id)
        REFERENCES books(id) ON DELETE CASCADE
);

CREATE TRIGGER IF NOT EXISTS trg_catalog_attempt_source_changed
AFTER UPDATE OF modified, size ON books
WHEN OLD.modified IS NOT NEW.modified
  OR OLD.size IS NOT NEW.size
BEGIN
    DELETE FROM comic_catalog_classification_attempts
    WHERE book_id = NEW.id;
END;

CREATE TRIGGER IF NOT EXISTS trg_catalog_attempt_metadata_deleted
AFTER DELETE ON book_metadata
BEGIN
    DELETE FROM comic_catalog_classification_attempts
    WHERE book_id = OLD.book_id;
END;

CREATE TABLE IF NOT EXISTS comic_catalog_classifications (
    book_id TEXT PRIMARY KEY,
    source_modified INTEGER NOT NULL,
    source_size INTEGER NOT NULL,
    series TEXT NOT NULL,
    number TEXT NOT NULL,
    publication_year INTEGER NOT NULL,
    original_publisher TEXT NOT NULL,
    catalog_publisher TEXT NOT NULL,
    catalog_edition_id INTEGER NOT NULL CHECK(catalog_edition_id > 0),
    catalog_snapshot TEXT NOT NULL,
    rule_version INTEGER NOT NULL,
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),

    FOREIGN KEY(book_id)
        REFERENCES books(id) ON DELETE CASCADE
);

CREATE TRIGGER IF NOT EXISTS trg_catalog_classification_metadata_deleted
AFTER DELETE ON book_metadata
BEGIN
    DELETE FROM comic_catalog_classifications
    WHERE book_id = OLD.book_id;
END;

CREATE TRIGGER IF NOT EXISTS trg_catalog_classification_source_changed
AFTER UPDATE OF modified, size ON books
WHEN OLD.modified IS NOT NEW.modified
  OR OLD.size IS NOT NEW.size
BEGIN
    DELETE FROM comic_catalog_classifications
    WHERE book_id = NEW.id;
END;

CREATE TRIGGER IF NOT EXISTS trg_universe_metadata_deleted
AFTER DELETE ON book_metadata
BEGIN
    DELETE FROM comic_universe_state
    WHERE book_id = OLD.book_id;

    DELETE FROM comic_universe_memberships
    WHERE book_id = OLD.book_id
      AND source = 'automatic';
END;

CREATE TRIGGER IF NOT EXISTS trg_universe_source_changed
AFTER UPDATE OF modified, size ON books
WHEN OLD.modified IS NOT NEW.modified
  OR OLD.size IS NOT NEW.size
BEGIN
    DELETE FROM comic_universe_state
    WHERE book_id = NEW.id;

    DELETE FROM comic_universe_memberships
    WHERE book_id = NEW.id
      AND source = 'automatic';
END;
`)

	if err != nil {
		return err
	}

	return tx.Commit()
}
