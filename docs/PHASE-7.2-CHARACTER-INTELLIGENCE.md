# Phase 7.2 - Character Intelligence

## Status

Experimental checkpoint, December 15, 2026.
Automatic indexing remains opt-in and disabled by default.

## Implemented

- Persistent character identities and variant schema.
- Metron issue-level character metadata ingestion.
- Standalone and collected edition identity resolution.
- Persistent discovery jobs and bounded retries.
- Incremental indexing with restart persistence.
- Secure content-addressed portrait storage.
- Artwork integrity verification and storage budget.
- Reader-priority background processing.
- Bounded worker scheduling batches.
- Series identity caching with TTL and capacity limits.
- Atomic issue appearance and completion publication.
- Current metadata fingerprint visibility safeguards.
- Authenticated character and portrait endpoints.
- Book-level character gallery.
- Global searchable character directory.
- Character-to-comic reader navigation.
- Planetary Atlas character gallery.

## Validation

- Full backend regression passed.
- 183 frontend tests passed.
- TypeScript and production frontend build passed.
- Nine real reference portraits visually validated.
- Transaction failure rollback validated.
- Anonymous, mismatched and revoked sessions rejected.
- Series catalog cache reuse validated.
- Integrated discovery, ingestion, storage and restart test passed.
- Publisher metadata corrections invalidate obsolete associations.

## Limitations

- Generic portraits do not establish universe-specific variants.
- AI page-level recognition remains experimental.
- Exact omnibus-to-reality associations remain deferred.
- Metron publisher identity requires independent verification.
- Successful authenticated HTTP delivery for a fully matched
  comic still requires integration validation.
- Automatic background worker execution requires live validation.
- Large-library throughput and resource usage remain unbenchmarked.
- Metadata lock duration and unfinished collection scheduling
  require further optimization.
- Existing cached series identities may become stale during TTL.
- Hermes currently uses shared libraries with account-specific
  reading progress, not individual library access permissions.

## Activation

HERMES_CHARACTER_INDEX=1 enables experimental indexing.
Leave unset for normal operation until release validation.

## Next phase

Phase 7.3: Timeline and Reading Order Redesign.

Preserve existing provenance, reading progress, issue mappings,
authentication, archive integrity and reader performance.
