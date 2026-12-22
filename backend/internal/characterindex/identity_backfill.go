package characterindex

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
)

// ReopenLegacyIdentityJob schedules a one-time strict
// identity upgrade without deleting existing imports.
//
// Resetting the issue set hides incomplete discovery
// results while preserving reusable ingestion records.
func (s *DiscoveryStore) ReopenLegacyIdentityJob(
	ctx context.Context,
	job DiscoveryJob,
	source DiscoverySource,
) (bool, error) {
	if len(job.IssueIDs) == 0 {
		return false, nil
	}

	eligible := 0

	for _, ref := range source.References {
		if !eligibleIdentityReference(ref) {
			continue
		}

		if _, err := canonicalGCDID(ref.GCDID); err != nil {
			// Do not manufacture missing catalog identities.
			return false, nil
		}

		eligible++
	}

	if eligible == 0 {
		return false, nil
	}

	fingerprint, err := DiscoveryFingerprint(source)
	if err != nil {
		return false, err
	}

	if source.BookID != job.BookID ||
		source.Modified != job.Modified ||
		source.Size != job.Size ||
		fingerprint != job.Fingerprint {
		return false, fmt.Errorf("stale legacy discovery source")
	}

	result, err := s.db.ExecContext(ctx, `
        UPDATE character_discovery_jobs
        SET status='pending',
            issue_ids_json='[]',
            attempts=0,
            next_attempt_at=0,
            updated_at=unixepoch()
        WHERE book_id=?
          AND fingerprint=?
          AND resolver_version=?
          AND status IN ('completed','resolved','failed')
          AND issue_ids_json!='[]'
          AND NOT EXISTS (
              SELECT 1
              FROM character_discovery_identities i
              WHERE i.book_id=character_discovery_jobs.book_id
                AND i.fingerprint=
                    character_discovery_jobs.fingerprint
          )
          AND EXISTS (
              SELECT 1
              FROM books b
              JOIN libraries l ON l.id=b.library_id
              WHERE b.id=character_discovery_jobs.book_id
                AND b.available=1
                AND l.type='comics'
                AND lower(b.format) IN ('cbz','cbr')
                AND b.modified=
                    character_discovery_jobs.source_modified
                AND b.size=
                    character_discovery_jobs.source_size
          )
    `, job.BookID, job.Fingerprint, DiscoveryVersion)

	if err != nil {
		return false, err
	}

	count, err := result.RowsAffected()
	if err != nil {
		return false, err
	}

	return count == 1, nil
}

// pruneUnverifiedIssueImports runs inside the same
// transaction that publishes verified issue identities.
//
// Imports for unchanged provider issue IDs are retained.
// Shared characters and portrait assets are untouched.
func pruneUnverifiedIssueImports(
	ctx context.Context,
	tx *sql.Tx,
	bookID string,
	ids []int,
) error {
	if err := validateIssueIDs(ids); err != nil {
		return err
	}

	encoded, err := json.Marshal(ids)
	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, `
        DELETE FROM character_issue_appearances
        WHERE book_id=?
          AND source='metron'
          AND external_issue_id NOT IN (
              SELECT CAST(value AS TEXT)
              FROM json_each(?)
          )
    `, bookID, string(encoded))

	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, `
        DELETE FROM character_index_completed
        WHERE book_id=?
          AND issue_id NOT IN (
              SELECT CAST(value AS INTEGER)
              FROM json_each(?)
          )
    `, bookID, string(encoded))

	return err
}
