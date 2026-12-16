package characterindex

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"sync"

	"hermes/internal/database"
	"hermes/internal/omnibus"
)

const IndexVersion = 1

var ErrReaderActive = errors.New("reader active")

type Provider interface {
	ListIssueCharacters(
		context.Context, int,
	) ([]omnibus.MetronCharacterReference, error)

	GetCharacterDetails(
		context.Context, int,
	) (omnibus.MetronCharacterDetails, error)
}

type Service struct {
	db         *sql.DB
	readerBusy func() bool
	mu         sync.Mutex
}

type Result struct {
	Skipped        bool
	Characters     int
	References     int
	DetailRequests int
}

func New(
	ctx context.Context,
	db *sql.DB,
	readerBusy func() bool,
) (*Service, error) {
	_, err := db.ExecContext(ctx, `
        CREATE TABLE IF NOT EXISTS character_index_completed (
            book_id TEXT NOT NULL,
            issue_id INTEGER NOT NULL CHECK(issue_id > 0),
            source_modified INTEGER NOT NULL,
            source_size INTEGER NOT NULL,
            index_version INTEGER NOT NULL,
            completed_at INTEGER NOT NULL DEFAULT (unixepoch()),

            PRIMARY KEY(book_id,issue_id),

            FOREIGN KEY(book_id)
                REFERENCES books(id)
                ON DELETE CASCADE
        );

        CREATE TABLE IF NOT EXISTS character_provider_details (
            provider TEXT NOT NULL,
            external_id TEXT NOT NULL,
            image_url TEXT NOT NULL DEFAULT '',
            fetched_at INTEGER NOT NULL DEFAULT (unixepoch()),

            PRIMARY KEY(provider,external_id)
        );
    `)

	if err != nil {
		return nil, err
	}

	return &Service{
		db:         db,
		readerBusy: readerBusy,
	}, nil
}

func (s *Service) check(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if s.readerBusy != nil && s.readerBusy() {
		return ErrReaderActive
	}

	return nil
}

// ImportIssue accepts an explicitly resolved provider issue.
// It does not guess comic identities or assign universe variants.
func (s *Service) ImportIssue(
	ctx context.Context,
	provider Provider,
	bookID string,
	issueID int,
	modified, size int64,
) (Result, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var result Result

	if err := s.check(ctx); err != nil {
		return result, err
	}

	if provider == nil ||
		bookID == "" ||
		issueID < 1 ||
		size < 0 {
		return result, fmt.Errorf("invalid character index input")
	}

	var currentModified, currentSize int64

	err := s.db.QueryRowContext(ctx, `
        SELECT b.modified,b.size
        FROM books b
        JOIN libraries l ON l.id=b.library_id
        WHERE b.id=?
          AND b.available=1
          AND l.type='comics'
    `, bookID).Scan(
		&currentModified, &currentSize,
	)

	if err != nil {
		return result, err
	}

	if currentModified != modified ||
		currentSize != size {
		return result, fmt.Errorf("stale archive revision")
	}

	var completed int

	err = s.db.QueryRowContext(ctx, `
        SELECT COUNT(*)
        FROM character_index_completed
        WHERE book_id=?
          AND issue_id=?
          AND source_modified=?
          AND source_size=?
          AND index_version=?
    `, bookID, issueID, modified, size,
		IndexVersion,
	).Scan(&completed)

	if err != nil {
		return result, err
	}

	if completed > 0 {
		result.Skipped = true
		return result, nil
	}

	refs, err := provider.ListIssueCharacters(
		ctx, issueID,
	)

	if err != nil {
		return result, err
	}

	if len(refs) > 500 {
		return result, fmt.Errorf("too many characters")
	}

	imports := make(
		[]database.CharacterImport, 0, len(refs),
	)

	seen := make(map[int]bool)

	for _, ref := range refs {
		if err := s.check(ctx); err != nil {
			return result, err
		}

		if ref.ID < 1 || ref.Name == "" ||
			seen[ref.ID] {
			return result, fmt.Errorf(
				"invalid character reference",
			)
		}

		seen[ref.ID] = true

		externalID := strconv.Itoa(ref.ID)

		var imageURL string

		err := s.db.QueryRowContext(ctx, `
            SELECT image_url
            FROM character_provider_details
            WHERE provider='metron'
              AND external_id=?
        `, externalID).Scan(&imageURL)

		if errors.Is(err, sql.ErrNoRows) {
			details, err := provider.GetCharacterDetails(
				ctx, ref.ID,
			)

			if err != nil {
				return result, err
			}

			if details.ID != ref.ID ||
				details.Name == "" ||
				len(details.Image) > 8192 {
				return result, fmt.Errorf(
					"invalid character details",
				)
			}

			if err := s.check(ctx); err != nil {
				return result, err
			}

			result.DetailRequests++
			imageURL = details.Image

			_, err = s.db.ExecContext(ctx, `
                INSERT INTO character_provider_details (
                    provider,external_id,image_url
                )
                VALUES ('metron',?,?)
                ON CONFLICT(provider,external_id)
                DO NOTHING
            `, externalID, imageURL)

			if err != nil {
				return result, err
			}
		} else if err != nil {
			return result, err
		}

		imports = append(imports, database.CharacterImport{
			ExternalID: ref.ID,
			Name:       ref.Name,
			ImageURL:   imageURL,
		})
	}

	if err := s.check(ctx); err != nil {
		return result, err
	}

	saved, err := database.SaveIndexedMetronIssueCharacters(
		ctx, s.db, bookID, issueID,
		modified, size, imports, IndexVersion,
	)

	if err != nil {
		return result, err
	}

	result.Characters = saved.Characters
	result.References = saved.References

	return result, nil
}
