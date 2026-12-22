package characterindex

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"hermes/internal/omnibus"
)

const DiscoveryVersion = 1

const MaxDiscoveryAttempts = 4

type DiscoverySource struct {
	BookID     string
	Modified   int64
	Size       int64
	References []omnibus.IssueReference
}

type DiscoveryJob struct {
	BookID      string
	Modified    int64
	Size        int64
	Fingerprint string
	Status      string
	IssueIDs    []int
	Attempts    int
	NextAttempt int64
}

type DiscoveryStore struct {
	db *sql.DB
}

func NewDiscoveryStore(
	ctx context.Context,
	db *sql.DB,
) (*DiscoveryStore, error) {
	_, err := db.ExecContext(ctx, `
        CREATE TABLE IF NOT EXISTS character_discovery_jobs (
            book_id TEXT PRIMARY KEY,
            source_modified INTEGER NOT NULL,
            source_size INTEGER NOT NULL,
            fingerprint TEXT NOT NULL,
            resolver_version INTEGER NOT NULL,

            status TEXT NOT NULL DEFAULT 'pending'
                CHECK(status IN (
                    'pending','resolved',
                    'failed','completed'
                )),

            issue_ids_json TEXT NOT NULL DEFAULT '[]',
            attempts INTEGER NOT NULL DEFAULT 0
                CHECK(attempts >= 0),

            next_attempt_at INTEGER NOT NULL DEFAULT 0,
            updated_at INTEGER NOT NULL DEFAULT (unixepoch()),

            FOREIGN KEY(book_id)
                REFERENCES books(id)
                ON DELETE CASCADE
        );

        CREATE TABLE IF NOT EXISTS character_discovery_identities (
            book_id TEXT NOT NULL,
            fingerprint TEXT NOT NULL,
            gcd_id TEXT NOT NULL,
            metron_id INTEGER NOT NULL CHECK(metron_id > 0),
            PRIMARY KEY(book_id,gcd_id),
            UNIQUE(book_id,metron_id),
            FOREIGN KEY(book_id)
                REFERENCES character_discovery_jobs(book_id)
                ON DELETE CASCADE
        );

        CREATE INDEX IF NOT EXISTS
            idx_character_discovery_gcd
        ON character_discovery_identities(gcd_id,book_id);

        CREATE INDEX IF NOT EXISTS
            idx_character_discovery_due
        ON character_discovery_jobs(
            status,next_attempt_at,book_id
        );
    `)

	if err != nil {
		return nil, err
	}

	return &DiscoveryStore{db: db}, nil
}

func DiscoveryFingerprint(
	source DiscoverySource,
) (string, error) {
	if source.BookID == "" ||
		source.Size < 0 ||
		len(source.References) < 1 ||
		len(source.References) > 2000 {
		return "", fmt.Errorf("invalid discovery source")
	}

	encoded, err := json.Marshal(struct {
		Version int
		Source  DiscoverySource
	}{
		Version: DiscoveryVersion,
		Source:  source,
	})

	if err != nil {
		return "", err
	}

	if len(encoded) > 4<<20 {
		return "", fmt.Errorf("discovery source too large")
	}

	digest := sha256.Sum256(encoded)

	return hex.EncodeToString(digest[:]), nil
}

// Sync registers a current metadata snapshot.
//
// A changed identity invalidates only Metron character
// appearances and completion records for this archive.
// Shared characters and artwork remain intact.
func (s *DiscoveryStore) Sync(
	ctx context.Context,
	source DiscoverySource,
) (bool, error) {
	fingerprint, err := DiscoveryFingerprint(source)

	if err != nil {
		return false, err
	}

	tx, err := s.db.BeginTx(ctx, nil)

	if err != nil {
		return false, err
	}

	defer tx.Rollback()

	var modified, size int64

	err = tx.QueryRowContext(ctx, `
        SELECT b.modified,b.size
        FROM books b
        JOIN libraries l ON l.id=b.library_id
        WHERE b.id=?
          AND b.available=1
          AND l.type='comics'
          AND lower(b.format) IN ('cbz','cbr')
    `, source.BookID).Scan(&modified, &size)

	if err != nil {
		return false, err
	}

	if modified != source.Modified ||
		size != source.Size {
		return false, fmt.Errorf("stale discovery source")
	}

	var previous string
	var version int

	err = tx.QueryRowContext(ctx, `
        SELECT fingerprint,resolver_version
        FROM character_discovery_jobs
        WHERE book_id=?
    `, source.BookID).Scan(&previous, &version)

	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return false, err
	}

	if err == nil &&
		previous == fingerprint &&
		version == DiscoveryVersion {
		return false, nil
	}

	// Previous pilot imports may exist without a
	// discovery record. Invalidate those as well.
	_, err = tx.ExecContext(ctx, `
        DELETE FROM character_issue_appearances
        WHERE book_id=? AND source='metron'
    `, source.BookID)

	if err != nil {
		return false, err
	}

	_, err = tx.ExecContext(ctx, `
        DELETE FROM character_discovery_identities
        WHERE book_id=?
    `, source.BookID)

	if err != nil {
		return false, err
	}

	_, err = tx.ExecContext(ctx, `
        DELETE FROM character_index_completed
        WHERE book_id=?
    `, source.BookID)

	if err != nil {
		return false, err
	}

	_, err = tx.ExecContext(ctx, `
        INSERT INTO character_discovery_jobs (
            book_id,source_modified,source_size,
            fingerprint,resolver_version
        )
        VALUES (?,?,?,?,?)
        ON CONFLICT(book_id) DO UPDATE SET
            source_modified=excluded.source_modified,
            source_size=excluded.source_size,
            fingerprint=excluded.fingerprint,
            resolver_version=excluded.resolver_version,
            status='pending',
            issue_ids_json='[]',
            attempts=0,
            next_attempt_at=0,
            updated_at=unixepoch()
    `,
		source.BookID,
		source.Modified,
		source.Size,
		fingerprint,
		DiscoveryVersion,
	)

	if err != nil {
		return false, err
	}

	if err := tx.Commit(); err != nil {
		return false, err
	}

	return true, nil
}

func (s *DiscoveryStore) Load(
	ctx context.Context,
	bookID string,
) (DiscoveryJob, error) {
	var job DiscoveryJob
	var encoded string

	err := s.db.QueryRowContext(ctx, `
        SELECT
            book_id,source_modified,source_size,
            fingerprint,status,issue_ids_json,
            attempts,next_attempt_at
        FROM character_discovery_jobs
        WHERE book_id=?
    `, bookID).Scan(
		&job.BookID,
		&job.Modified,
		&job.Size,
		&job.Fingerprint,
		&job.Status,
		&encoded,
		&job.Attempts,
		&job.NextAttempt,
	)

	if err != nil {
		return job, err
	}

	if len(encoded) > 65536 {
		return job, fmt.Errorf("invalid stored issue identities")
	}

	if err := json.Unmarshal(
		[]byte(encoded), &job.IssueIDs,
	); err != nil {
		return job, err
	}

	return job, nil
}

func validateIssueIDs(ids []int) error {
	if len(ids) < 1 || len(ids) > 2000 {
		return fmt.Errorf("invalid resolved issue count")
	}

	seen := make(map[int]bool)

	for _, id := range ids {
		if id < 1 || seen[id] {
			return fmt.Errorf("invalid resolved issue identity")
		}

		seen[id] = true
	}

	return nil
}

func requireOne(result sql.Result, err error) error {
	if err != nil {
		return err
	}

	count, err := result.RowsAffected()

	if err != nil {
		return err
	}

	if count != 1 {
		return fmt.Errorf("discovery job changed")
	}

	return nil
}

// SaveResolved persists the complete resolved issue set.
// Stale discovery responses cannot overwrite a newer job.
func (s *DiscoveryStore) SaveResolved(
	ctx context.Context,
	job DiscoveryJob,
	ids []int,
) error {
	return s.saveResolved(ctx, job, ids, nil)
}

func (s *DiscoveryStore) saveResolved(
	ctx context.Context,
	job DiscoveryJob,
	ids []int,
	identities []IssueIdentity,
) error {
	if err := validateIssueIDs(ids); err != nil {
		return err
	}

	if err := validatePersistedIdentities(ids, identities); err != nil {
		return err
	}

	encoded, err := json.Marshal(ids)
	if err != nil {
		return err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	err = requireOne(tx.ExecContext(ctx, `
        UPDATE character_discovery_jobs
        SET status='resolved',
            issue_ids_json=?,
            attempts=0,
            next_attempt_at=0,
            updated_at=unixepoch()
        WHERE book_id=?
          AND fingerprint=?
          AND resolver_version=?
          AND status IN ('pending','failed')
          AND EXISTS (
              SELECT 1
              FROM books b
              JOIN libraries l ON l.id=b.library_id
              WHERE b.id=character_discovery_jobs.book_id
                AND b.available=1
                AND l.type='comics'
                AND b.modified=
                    character_discovery_jobs.source_modified
                AND b.size=
                    character_discovery_jobs.source_size
          )
    `,
		string(encoded),
		job.BookID,
		job.Fingerprint,
		DiscoveryVersion,
	))

	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, `
        DELETE FROM character_discovery_identities
        WHERE book_id=?
    `, job.BookID)

	if err != nil {
		return err
	}

	if len(identities) > 0 {
		// A legacy backfill may have retained completed
		// imports. Remove only issues absent from the
		// newly verified provider identity set.
		if err := pruneUnverifiedIssueImports(
			ctx, tx, job.BookID, ids,
		); err != nil {
			return err
		}
	}

	for _, identity := range identities {
		_, err = tx.ExecContext(ctx, `
            INSERT INTO character_discovery_identities (
                book_id,fingerprint,gcd_id,metron_id
            )
            VALUES (?,?,?,?)
        `,
			job.BookID,
			job.Fingerprint,
			identity.GCDID,
			identity.MetronID,
		)

		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// Fail persists backoff without discarding resolved IDs.
// Cancellation and reader deferral should not call Fail.
func (s *DiscoveryStore) Fail(
	ctx context.Context,
	job DiscoveryJob,
	now time.Time,
) error {
	delays := []time.Duration{
		time.Minute,
		5 * time.Minute,
		30 * time.Minute,
	}

	if job.Attempts < 0 ||
		job.Attempts >= MaxDiscoveryAttempts {
		return fmt.Errorf("discovery retries exhausted")
	}

	attempts := job.Attempts + 1
	next := int64(0)

	if attempts < MaxDiscoveryAttempts {
		next = now.Add(delays[attempts-1]).Unix()
	}

	return requireOne(s.db.ExecContext(ctx, `
        UPDATE character_discovery_jobs
        SET status='failed',
            attempts=?,
            next_attempt_at=?,
            updated_at=unixepoch()
        WHERE book_id=?
          AND fingerprint=?
          AND resolver_version=?
          AND attempts=?
          AND status!='completed'
    `,
		attempts,
		next,
		job.BookID,
		job.Fingerprint,
		DiscoveryVersion,
		job.Attempts,
	))
}

func (j DiscoveryJob) Due(now time.Time) bool {
	return j.Status != "completed" &&
		j.Attempts < MaxDiscoveryAttempts &&
		j.NextAttempt <= now.Unix()
}

// Complete requires persisted ingestion results for
// every resolved issue, including explicit empty lists.
func (s *DiscoveryStore) Complete(
	ctx context.Context,
	job DiscoveryJob,
) error {
	tx, err := s.db.BeginTx(ctx, nil)

	if err != nil {
		return err
	}

	defer tx.Rollback()

	var encoded string

	err = tx.QueryRowContext(ctx, `
        SELECT j.issue_ids_json
        FROM character_discovery_jobs j
        JOIN books b ON b.id=j.book_id
        JOIN libraries l ON l.id=b.library_id
        WHERE j.book_id=?
          AND j.fingerprint=?
          AND j.resolver_version=?
          AND j.status IN ('resolved','failed')
          AND b.available=1
          AND l.type='comics'
          AND b.modified=j.source_modified
          AND b.size=j.source_size
    `, job.BookID, job.Fingerprint,
		DiscoveryVersion,
	).Scan(&encoded)

	if err != nil {
		return err
	}

	var ids []int

	if err := json.Unmarshal(
		[]byte(encoded), &ids,
	); err != nil {
		return err
	}

	if err := validateIssueIDs(ids); err != nil {
		return err
	}

	for _, id := range ids {
		var count int

		err := tx.QueryRowContext(ctx, `
            SELECT COUNT(*)
            FROM character_index_completed
            WHERE book_id=?
              AND issue_id=?
              AND source_modified=?
              AND source_size=?
              AND index_version=?
        `,
			job.BookID, id,
			job.Modified, job.Size,
			IndexVersion,
		).Scan(&count)

		if err != nil {
			return err
		}

		if count != 1 {
			return fmt.Errorf("issue ingestion incomplete")
		}
	}

	err = requireOne(tx.ExecContext(ctx, `
        UPDATE character_discovery_jobs
        SET status='completed',
            attempts=0,
            next_attempt_at=0,
            updated_at=unixepoch()
        WHERE book_id=?
          AND fingerprint=?
          AND resolver_version=?
    `, job.BookID, job.Fingerprint,
		DiscoveryVersion,
	))

	if err != nil {
		return err
	}

	return tx.Commit()
}
