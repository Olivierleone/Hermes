package characterindex

import (
	"context"
	"fmt"

	"hermes/internal/omnibus"
)

// validatePersistedIdentities ensures every stored mapping
// belongs to the same resolved issue set.
func validatePersistedIdentities(
	ids []int,
	identities []IssueIdentity,
) error {
	// Legacy jobs may contain provider IDs without GCD evidence.
	if len(identities) == 0 {
		return nil
	}

	if len(ids) != len(identities) {
		return fmt.Errorf("incomplete persisted identity bridge")
	}

	allowed := make(map[int]bool)
	seenGCD := make(map[string]bool)

	for _, id := range ids {
		allowed[id] = true
	}

	for _, identity := range identities {
		gcdID, err := canonicalGCDID(identity.GCDID)

		if err != nil ||
			gcdID != identity.GCDID ||
			seenGCD[gcdID] ||
			!allowed[identity.MetronID] {
			return fmt.Errorf("invalid persisted identity bridge")
		}

		seenGCD[gcdID] = true
		delete(allowed, identity.MetronID)
	}

	return nil
}

// SaveResolvedIdentities must receive strict metadata
// resolution results, never artwork fallback matches.
func (s *DiscoveryStore) SaveResolvedIdentities(
	ctx context.Context,
	job DiscoveryJob,
	source DiscoverySource,
	resolved []omnibus.MetronSeriesReference,
) error {
	fingerprint, err := DiscoveryFingerprint(source)
	if err != nil {
		return err
	}

	if source.BookID != job.BookID ||
		source.Modified != job.Modified ||
		source.Size != job.Size ||
		fingerprint != job.Fingerprint {
		return fmt.Errorf("stale identity bridge source")
	}

	identities, err := BuildIssueIdentities(
		source.References,
		resolved,
	)

	if err != nil {
		return err
	}

	ids := make([]int, 0, len(identities))

	for _, identity := range identities {
		ids = append(ids, identity.MetronID)
	}

	return s.saveResolved(ctx, job, ids, identities)
}

// LoadIssueIdentities returns mappings for a current
// discovery fingerprint and physical archive revision.
// This internal method does not perform account authorization.
func (s *DiscoveryStore) LoadIssueIdentities(
	ctx context.Context,
	job DiscoveryJob,
) ([]IssueIdentity, error) {
	rows, err := s.db.QueryContext(ctx, `
        SELECT i.gcd_id,i.metron_id
        FROM character_discovery_identities i
        JOIN character_discovery_jobs j
          ON j.book_id=i.book_id
         AND j.fingerprint=i.fingerprint
        JOIN books b ON b.id=j.book_id
        JOIN libraries l ON l.id=b.library_id
        WHERE j.book_id=?
          AND j.fingerprint=?
          AND j.resolver_version=?
          AND j.status IN ('resolved','completed','failed')
          AND b.available=1
          AND l.type='comics'
          AND b.modified=j.source_modified
          AND b.size=j.source_size
        ORDER BY i.gcd_id
    `, job.BookID, job.Fingerprint, DiscoveryVersion)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	identities := make([]IssueIdentity, 0)

	for rows.Next() {
		var identity IssueIdentity

		if err := rows.Scan(
			&identity.GCDID,
			&identity.MetronID,
		); err != nil {
			return nil, err
		}

		identities = append(identities, identity)

		if len(identities) > 2000 {
			return nil, fmt.Errorf("identity bridge exceeds limit")
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return identities, nil
}
