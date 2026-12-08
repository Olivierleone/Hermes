package database

import "database/sql"

// enforceLibraryOwnership installs database triggers that protect
// book ownership and prevent deletion of libraries containing books.
//
// Triggers enforce ownership without rebuilding the existing books
// table, preserving book IDs, reading progress and cached covers.
func enforceLibraryOwnership(tx *sql.Tx) error {
	_, err := tx.Exec(`
CREATE TRIGGER IF NOT EXISTS validate_book_library_insert
BEFORE INSERT ON books
FOR EACH ROW
WHEN NOT EXISTS (
    SELECT 1 FROM libraries WHERE id = NEW.library_id
)
BEGIN
    SELECT RAISE(ABORT, 'Unknown library');
END;

CREATE TRIGGER IF NOT EXISTS validate_book_library_update
BEFORE UPDATE OF library_id ON books
FOR EACH ROW
WHEN NOT EXISTS (
    SELECT 1 FROM libraries WHERE id = NEW.library_id
)
BEGIN
    SELECT RAISE(ABORT, 'Unknown library');
END;

CREATE TRIGGER IF NOT EXISTS protect_book_library_ownership
BEFORE UPDATE OF library_id ON books
FOR EACH ROW
WHEN OLD.library_id != NEW.library_id
BEGIN
    SELECT RAISE(ABORT, 'Book ownership cannot be changed');
END;

CREATE TRIGGER IF NOT EXISTS protect_library_deletion
BEFORE DELETE ON libraries
FOR EACH ROW
WHEN EXISTS (
    SELECT 1 FROM books WHERE library_id = OLD.id
)
BEGIN
    SELECT RAISE(ABORT, 'Library contains books');
END;

CREATE TRIGGER IF NOT EXISTS protect_default_library
BEFORE DELETE ON libraries
FOR EACH ROW
WHEN OLD.id = 'default'
BEGIN
    SELECT RAISE(ABORT, 'Default library cannot be deleted');
END;

CREATE TRIGGER IF NOT EXISTS protect_library_identity
BEFORE UPDATE OF id ON libraries
FOR EACH ROW
WHEN OLD.id != NEW.id
BEGIN
    SELECT RAISE(ABORT, 'Library identity cannot be changed');
END;
`)

	return err
}
