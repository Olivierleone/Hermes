package characterartwork

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type Reference struct {
	ID          int64
	CharacterID int64
	URL         string
	Status      string
	Key         string
	SHA256      string
	Width       int
	Height      int
}

type Service struct {
	db    *sql.DB
	cache *Cache
}

func NewService(db *sql.DB, cache *Cache) *Service {
	return &Service{
		db:    db,
		cache: cache,
	}
}

func (s *Service) load(
	ctx context.Context,
	id int64,
) (Reference, error) {
	var ref Reference

	err := s.db.QueryRowContext(ctx, `
        SELECT
            id,
            character_id,
            source_url,
            status,
            COALESCE(cache_key,''),
            COALESCE(content_sha256,''),
            COALESCE(width,0),
            COALESCE(height,0)
        FROM character_references
        WHERE id = ?
          AND source = 'metron'
          AND verification != 'rejected'
    `, id).Scan(
		&ref.ID,
		&ref.CharacterID,
		&ref.URL,
		&ref.Status,
		&ref.Key,
		&ref.SHA256,
		&ref.Width,
		&ref.Height,
	)

	return ref, err
}

// cached verifies the stored file without contacting Metron.
func (s *Service) cached(
	ref Reference,
) (CachedArtwork, bool) {
	var result CachedArtwork

	if ref.Status != "ready" ||
		len(ref.SHA256) != 64 ||
		ref.Key != ref.SHA256+".jpg" ||
		ref.Width < 1 || ref.Height < 1 {
		return result, false
	}

	digest, err := hex.DecodeString(ref.SHA256)

	if err != nil || len(digest) != 32 {
		return result, false
	}

	path := filepath.Join(
		s.cache.directory, ref.Key,
	)

	info, err := os.Lstat(path)

	if err != nil ||
		!info.Mode().IsRegular() ||
		info.Size() < 1 ||
		info.Size() > MaxImageBytes {
		return result, false
	}

	file, err := os.Open(path)

	if err != nil {
		return result, false
	}

	defer file.Close()

	hash := sha256.New()

	count, err := io.Copy(
		hash,
		io.LimitReader(file, MaxImageBytes+1),
	)

	if err != nil ||
		count != info.Size() ||
		count > MaxImageBytes ||
		hex.EncodeToString(hash.Sum(nil)) != ref.SHA256 {
		return result, false
	}

	return CachedArtwork{
		Key:    ref.Key,
		SHA256: ref.SHA256,
		Width:  ref.Width,
		Height: ref.Height,
		Bytes:  count,
	}, true
}

// Ensure returns existing artwork or retrieves it.
// Network operations never hold a database transaction.
func (s *Service) Ensure(
	ctx context.Context,
	id int64,
) (CachedArtwork, bool, error) {
	var empty CachedArtwork

	ref, err := s.load(ctx, id)

	if err != nil {
		return empty, false, err
	}

	if ref.Status == "rejected" {
		return empty, false, fmt.Errorf(
			"artwork reference rejected",
		)
	}

	if artwork, ok := s.cached(ref); ok {
		return artwork, true, nil
	}

	if ref.URL == "" {
		return empty, false, fmt.Errorf(
			"artwork URL missing",
		)
	}

	// A known content-addressed file may have become
	// corrupted. Remove only a validated regular file.
	if ref.Status == "ready" &&
		len(ref.SHA256) == 64 &&
		ref.Key == ref.SHA256+".jpg" {

		decoded, decodeErr := hex.DecodeString(
			ref.SHA256,
		)

		if decodeErr == nil && len(decoded) == 32 {
			path := filepath.Join(
				s.cache.directory, ref.Key,
			)

			info, statErr := os.Lstat(path)

			if statErr == nil &&
				info.Mode().IsRegular() {

				if err := os.Remove(path); err != nil {
					return empty, false, err
				}
			}
		}
	}

	artwork, err := s.cache.Fetch(ctx, ref.URL)

	if err != nil {
		_, updateErr := s.db.ExecContext(ctx, `
            UPDATE character_references
            SET status='failed',
                updated_at=unixepoch()
            WHERE id=?
              AND source_url=?
              AND status!='rejected'
              AND verification!='rejected'
        `, id, ref.URL)

		if updateErr != nil {
			return empty, false, updateErr
		}

		return empty, false, err
	}

	updated, err := s.db.ExecContext(ctx, `
        UPDATE character_references
        SET
            status='ready',
            cache_key=?,
            content_sha256=?,
            width=?,
            height=?,
            updated_at=unixepoch()
        WHERE id=?
          AND source_url=?
          AND status!='rejected'
          AND verification!='rejected'
    `,
		artwork.Key,
		artwork.SHA256,
		artwork.Width,
		artwork.Height,
		id,
		ref.URL,
	)

	if err != nil {
		return empty, false, err
	}

	count, err := updated.RowsAffected()

	if err != nil {
		return empty, false, err
	}

	if count != 1 {
		return empty, false, fmt.Errorf(
			"artwork reference changed during download",
		)
	}

	return artwork, false, nil
}

// Pending returns a bounded batch of new artwork references.
// Failed references require a separate retry policy.
func (s *Service) Pending(
	ctx context.Context,
	limit int,
) ([]int64, error) {
	if limit < 1 || limit > 100 {
		return nil, fmt.Errorf("invalid artwork batch size")
	}

	rows, err := s.db.QueryContext(ctx, `
        SELECT id
        FROM character_references
        WHERE source='metron'
          AND status='pending'
          AND verification!='rejected'
          AND source_url!=''
        ORDER BY id
        LIMIT ?
    `, limit)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	result := make([]int64, 0)

	for rows.Next() {
		var id int64

		if err := rows.Scan(&id); err != nil {
			return nil, err
		}

		result = append(result, id)
	}

	return result, rows.Err()
}
