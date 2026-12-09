# Hermes v0.5.0

## The Universe and Performance Update

Hermes is a lightweight, self-hosted comic and manga
library server built for responsive browsing and
original-quality reading.

Version 0.5.0 introduces expanded comic universe
organization, chronology exploration, reading orders,
offline metadata and major archive performance improvements.

## Highlights

- Franchise and universe organization.
- Continuity and reality exploration.
- Interactive chronology graphs and story connections.
- Curated and automatically generated reading orders.
- Collected edition and individual issue matching.
- Verified issue locations inside collected editions.
- Offline comic metadata and synopsis support.
- Custom franchise and series artwork.
- Metadata editing and manual timeline management.
- Improved reader preparation and archive concurrency.

## Archive Performance

- Persistent metadata-only RAR indexes.
- Direct page access for supported non-solid RAR archives.
- Support for compatible RAR directory entries.
- Automatic incremental background index preparation.
- Persistent retry tracking for unsupported archives.
- Shared indexes for metadata and page-order inspection.
- Atomic cache publication without synchronous disk flushing.
- Read-only stale-index inventory auditing.
- Independent archive initialization to reduce reader blocking.
- Original page bytes and decoder checksum verification retained.

Unsupported archives retain the normal decoder path.

Persistent indexes are disposable cache metadata.
A power interruption can require their reconstruction.
Database durability is unchanged.

## Measured Performance

Measurements were collected on the development UGREEN NAS.

| Operation | Measured latency |
| --- | ---: |
| Small CBR index creation | 0.720 ms |
| Small CBR index restoration | 0.679 ms |
| 3.09 GiB CBR index restoration | 10.867 ms |
| Small CBR metadata and first page | 10.866 ms |
| Large CBR metadata and first page | 74.705 ms |
| Large CBZ metadata and first page | 30.406 ms |

These are observed benchmark results, not guaranteed
latency on every system or under cold storage conditions.

The historical large CBR first-page request took
approximately 5.67 seconds. The optimized measurements
were collected under different filesystem cache conditions.

## Development Library Validation

- 2,334 database book records.
- 2,333 discovered comic and manga archives.
- 2,333 cached scheduled covers.
- 1,091 persistent indexes for 1,119 CBR-named archives.
- 97.50 percent persistent index coverage.
- Approximately 53 MiB of persistent index storage.
- 1,713 catalog reading lists.
- 77,090 catalog comic identities.
- 338,570 catalog reading-list entries.
- 17 comic universes and 25 continuities.
- 28.07 MiB observed backend startup RSS.

Library counts describe the development installation,
not minimum requirements or bundled content.

## Automated Validation

- 153 frontend tests passed.
- Full backend regression suite passed.
- Third-party decoder regression suite passed.
- 102 matching sampled page hashes in the final engine benchmark.
- 39 successful final HTTP benchmark requests.
- 180 successful sequential and concurrent reader requests.
- All 11 database integrity checks passed.
- No vulnerabilities reported by npm audit or govulncheck.

Dependency scanning is not a comprehensive security assessment.

## Known Limitations

- Solid, encrypted and multivolume RAR archives may not
  support persistent indexing.
- Existing damaged or unsupported archive entries may
  remain unreadable through the original decoder.
- Chronology coverage depends on available evidence.
- Unverified issue locations are not presented as verified.
- Automatic stale-cache deletion is disabled.
- Cold storage access may remain slower than warm-cache
  benchmark measurements.
- Hermes is intended for trusted private network use.
  Public internet exposure is not recommended.

## Third-Party Software

Hermes includes a modified local copy of rardecode v2.4.5.

Upstream:
https://github.com/nwaples/rardecode

The original license and copyright notice are retained at:

backend/third_party/rardecode/LICENSE

Hermes modifications are documented in:

backend/third_party/rardecode/HERMES.md

Binary distributions must include the applicable
third-party license notices.

## Upgrade Notes

Back up the existing database before upgrading.

Persistent RAR indexes are compatible with the index
format used during the v0.5.0 development cycle.

Original comic and manga archives do not require
conversion, rewriting or relocation.

This release does not include personal comic archives,
private metadata databases or user library contents.
