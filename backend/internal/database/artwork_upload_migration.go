package database

import (
	"database/sql"
	"fmt"
)

// migrateArtworkUploads adds persistent original-image
// references without altering existing artwork overrides.
func migrateArtworkUploads(db *sql.DB) error {
	var count int

	err := db.QueryRow(`
SELECT COUNT(*)
FROM pragma_table_info('book_artwork')
WHERE name = 'original_key'
`).Scan(&count)

	if err != nil {
		return err
	}

	if count > 0 {
		return nil
	}

	_, err = db.Exec(`
ALTER TABLE book_artwork
ADD COLUMN original_key TEXT NOT NULL DEFAULT ''
CHECK (
    original_key = '' OR (
        length(original_key) = 64
        AND original_key NOT GLOB '*[^0-9a-f]*'
    )
)
`)

	if err != nil {
		return fmt.Errorf("add original artwork key: %w", err)
	}

	return nil
}
