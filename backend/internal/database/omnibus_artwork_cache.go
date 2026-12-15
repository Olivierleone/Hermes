package database

import (
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

const MaxOmnibusArtworkCacheBytes = 1 << 20

func EnsureOmnibusArtworkCache(
	ctx context.Context,
	db *sql.DB,
) error {
	_, err := db.ExecContext(ctx, `
        CREATE TABLE IF NOT EXISTS omnibus_artwork_cache (
            book_id TEXT PRIMARY KEY,
            source_fingerprint TEXT NOT NULL,
            reference_json TEXT NOT NULL,
            updated_at INTEGER NOT NULL DEFAULT (unixepoch()),

            FOREIGN KEY(book_id) REFERENCES books(id)
                ON DELETE CASCADE
        )
    `)

	return err
}

func validArtworkCacheFingerprint(
	fingerprint string,
) bool {
	if len(fingerprint) != 64 {
		return false
	}

	decoded, err := hex.DecodeString(fingerprint)

	return err == nil && len(decoded) == 32
}

func SaveOmnibusArtworkCache(
	ctx context.Context,
	db *sql.DB,
	bookID string,
	fingerprint string,
	references []byte,
) error {
	if bookID == "" ||
		!validArtworkCacheFingerprint(fingerprint) ||
		len(references) == 0 ||
		len(references) > MaxOmnibusArtworkCacheBytes ||
		!json.Valid(references) {
		return fmt.Errorf("invalid artwork cache entry")
	}

	_, err := db.ExecContext(ctx, `
        INSERT INTO omnibus_artwork_cache (
            book_id,
            source_fingerprint,
            reference_json
        )
        VALUES (?, ?, ?)
        ON CONFLICT(book_id) DO UPDATE SET
            source_fingerprint = excluded.source_fingerprint,
            reference_json = excluded.reference_json,
            updated_at = unixepoch()
    `, bookID, fingerprint, string(references))

	return err
}

func LoadOmnibusArtworkCache(
	ctx context.Context,
	db *sql.DB,
	bookID string,
	fingerprint string,
) ([]byte, error) {
	if !validArtworkCacheFingerprint(fingerprint) {
		return nil, fmt.Errorf("invalid artwork cache fingerprint")
	}

	var encoded string

	err := db.QueryRowContext(ctx, `
        SELECT reference_json
        FROM omnibus_artwork_cache
        WHERE book_id = ?
          AND source_fingerprint = ?
          AND length(reference_json) <= ?
    `, bookID, fingerprint, MaxOmnibusArtworkCacheBytes).
		Scan(&encoded)

	if err != nil {
		return nil, err
	}

	data := []byte(encoded)

	if len(data) > MaxOmnibusArtworkCacheBytes ||
		!json.Valid(data) {
		return nil, fmt.Errorf("invalid cached artwork references")
	}

	return data, nil
}

func migrateOmnibusArtworkCache(db *sql.DB) error {
	return EnsureOmnibusArtworkCache(context.Background(), db)
}
