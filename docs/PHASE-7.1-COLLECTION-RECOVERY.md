# Hermes Phase 7.1 — Collection Artwork Recovery

## Implemented

- Recognition proposal ranking before truncation.
- Rejected artwork observation diagnostics.
- Collection-position-aware gap planning.
- Native target-specific artwork matching.
- Bounded eight-page recovery windows.
- Resumable single-page checkpoints.
- Archive, reference, catalog and plan fingerprint binding.
- Background scheduler integration.
- Reader priority and cancellation handling.
- Duplicate and reversed recovery conflict handling.
- Administrative API exposure.
- Frontend recovery review and page previews.

## Young Avengers validation

- 1,018 archive pages.
- 42 reference identities.
- 204 candidate pages.
- 33 accepted native artwork identities.
- Zero incorrect accepted native artwork identities.
- Six dynamically generated recovery tasks.
- Six correct top-ranked locations in native benchmark.
- Five correct review proposals.
- One unresolved recovery.
- Zero incorrect recovery proposals.
- 48 recovery comparisons.
- Integrated recovery elapsed: 1.886 seconds.
- Checkpoint pause and restoration verified.
- Legacy fixture identifiers normalized separately.

## Ultimate Spider-Man validation

- 899 archive pages.
- 40 reference identities.
- 71 candidate pages.
- Four accepted native artwork matches.
- Four dynamically generated recovery tasks.
- Two review proposals matching previous recognition.
- Two unresolved recoveries.
- 32 recovery comparisons.
- Artwork baseline elapsed: 6.526 seconds.
- Direct archive recovery elapsed: 3.301 seconds.

## Limitations

- Artwork-only recognition is insufficient for some editions.
- Spider-Man results require independent visual verification.
- Provider reference order is not authoritative collection order.
- Issue 1/2 demonstrates the collection ordering limitation.
- Full HTTP-triggered production job validation remains pending.
- Real database restart validation remains pending.
- Race detector unavailable in current CGO-disabled environment.
- No calibrated identity probability established.
- All recovered identities and boundaries remain review-only.

## Activation

HERMES_OMNIBUS_ARTWORK=1
HERMES_OMNIBUS_COLLECTION_RECOVERY=1

Disabled by default.

No new dependencies or database migrations.

## Next development phase

Phase 7.2 — Experimental incremental character recognition.

Preserve optional OCR and native artwork fusion.
Prioritize low-resource hardware and reader responsiveness.