package database

import (
	"database/sql"
	"fmt"
)

// migrateSeriesInvalidation introduces automatic invalidation
// of series membership when grouping metadata changes.
//
// Reading progress and original archive records remain untouched.
func migrateSeriesInvalidation(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}

	defer tx.Rollback()

	_, err = tx.Exec(`
CREATE TRIGGER IF NOT EXISTS trg_metadata_series_invalidation
AFTER UPDATE ON book_metadata
WHEN OLD.series IS NOT NEW.series
  OR OLD.publisher IS NOT NEW.publisher
  OR OLD.volume IS NOT NEW.volume
  OR OLD.source_modified IS NOT NEW.source_modified
  OR OLD.source_size IS NOT NEW.source_size
BEGIN
    DELETE FROM series_books
    WHERE book_id = NEW.book_id;

    DELETE FROM book_series_context
    WHERE book_id = NEW.book_id;
END;

CREATE TRIGGER IF NOT EXISTS trg_context_series_invalidation
AFTER UPDATE ON book_series_context
WHEN OLD.number_kind IS NOT NEW.number_kind
  OR OLD.folder_path IS NOT NEW.folder_path
  OR OLD.series_start_year IS NOT NEW.series_start_year
  OR OLD.run_volume IS NOT NEW.run_volume
  OR OLD.source_modified IS NOT NEW.source_modified
  OR OLD.source_size IS NOT NEW.source_size
BEGIN
    DELETE FROM series_books
    WHERE book_id = NEW.book_id;
END;

CREATE TRIGGER IF NOT EXISTS trg_context_delete_invalidation
AFTER DELETE ON book_series_context
BEGIN
    DELETE FROM series_books
    WHERE book_id = OLD.book_id;
END;
`)

	if err != nil {
		return fmt.Errorf("create series invalidation triggers: %w", err)
	}

	return tx.Commit()
}
