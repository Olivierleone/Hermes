package database

import (
	"database/sql"
	"errors"
)

// migrateFavourites initializes account-specific saved books.
func migrateFavourites(db *sql.DB) error {
	_, err := db.Exec(`
        CREATE TABLE IF NOT EXISTS user_favourites (
            user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
            book_id TEXT NOT NULL REFERENCES books(id) ON DELETE CASCADE,
            created_at INTEGER NOT NULL DEFAULT (unixepoch()),
            PRIMARY KEY (user_id, book_id)
        );

        CREATE INDEX IF NOT EXISTS idx_user_favourites_recent
        ON user_favourites(user_id, created_at DESC, book_id);

        CREATE INDEX IF NOT EXISTS idx_user_favourites_book
        ON user_favourites(book_id);
    `)

	return err
}

var ErrFavouriteAccount = errors.New("account required")

// ListFavouriteIDs returns available favourite books for one account.
func ListFavouriteIDs(db *sql.DB, userID string) ([]string, error) {
	ids := make([]string, 0)

	if userID == "" {
		return ids, ErrFavouriteAccount
	}

	rows, err := db.Query(`
        SELECT f.book_id
        FROM user_favourites f
        JOIN books b ON b.id = f.book_id
        WHERE f.user_id = ? AND b.available = 1
        ORDER BY f.created_at DESC, f.book_id
    `, userID)

	if err != nil {
		return ids, err
	}

	defer rows.Close()

	for rows.Next() {
		var id string

		if err := rows.Scan(&id); err != nil {
			return ids, err
		}

		ids = append(ids, id)
	}

	return ids, rows.Err()
}

// SetFavourite adds or removes a saved book for one account.
func SetFavourite(
	db *sql.DB,
	userID string,
	bookID string,
	favourite bool,
) error {
	if userID == "" {
		return ErrFavouriteAccount
	}

	if !favourite {
		_, err := db.Exec(`
            DELETE FROM user_favourites
            WHERE user_id = ? AND book_id = ?
        `, userID, bookID)

		return err
	}

	result, err := db.Exec(`
        INSERT INTO user_favourites(user_id, book_id)
        SELECT ?, id FROM books
        WHERE id = ? AND available = 1
        ON CONFLICT(user_id, book_id) DO NOTHING
    `, userID, bookID)

	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()

	if err != nil {
		return err
	}

	if affected == 0 {
		var exists bool

		err := db.QueryRow(`
            SELECT EXISTS(
                SELECT 1 FROM books
                WHERE id = ? AND available = 1
            )
        `, bookID).Scan(&exists)

		if err != nil {
			return err
		}

		if !exists {
			return sql.ErrNoRows
		}
	}

	return nil
}
