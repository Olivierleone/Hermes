package database

import (
	"database/sql"
	"fmt"
)

// SavePreparedMetadata atomically saves descriptive metadata,
// series context and optional primary series membership.
func SavePreparedMetadata(
	db *sql.DB,
	metadata BookMetadata,
	context BookSeriesContext,
	series *SeriesRecord,
) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}

	defer tx.Rollback()

	if err := savePreparedMetadata(
		tx, metadata, context, series,
	); err != nil {
		return err
	}

	return tx.Commit()
}

// savePreparedMetadata persists a prepared extraction using
// an existing transaction, allowing job completion and
// metadata publication to remain atomic.
func savePreparedMetadata(
	tx *sql.Tx,
	metadata BookMetadata,
	context BookSeriesContext,
	series *SeriesRecord,
) error {
	if metadata.BookID != context.BookID {
		return fmt.Errorf("metadata and context book IDs differ")
	}

	if err := saveBookMetadata(
		tx, metadata,
	); err != nil {
		return err
	}

	if err := saveSeriesContext(
		tx, metadata, context,
	); err != nil {
		return err
	}

	if series != nil {
		if err := assignBookToSeries(
			tx,
			*series,
			metadata.BookID,
			metadata.SourceModified,
			metadata.SourceSize,
		); err != nil {
			return err
		}
	} else {
		_, err := tx.Exec(`
DELETE FROM series_books
WHERE book_id = ?
`, metadata.BookID)

		if err != nil {
			return err
		}
	}

	return nil
}
