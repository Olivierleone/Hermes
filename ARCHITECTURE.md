# Architecture — v0.5.0 baseline

Known from development sessions; verify all paths, symbols and behavior against the current checkout before making changes. Windows owner repo: `$HOME/Desktop/Hermes`. Go backend (`backend/`), pure-Go SQLite, React/TypeScript/Vite (`frontend/`). No mandatory cloud account. Server and frontend run separately in development.

## Backend map
- `cmd/library`: HTTP library server. `internal/api`: library, reader, artwork, series, chronology, reality, catalog and synopsis APIs.
- `internal/database`: migrations, metadata, progress, series/issue matching, collected editions, chronology and reading order relationships. Inspect connection constraints before changing SQL; background queries have deliberately released rows before nested reads.
- `internal/archive`: signature-based ZIP/RAR detection, on-demand streaming, page ordering, limits, ComicInfo, persistent index and retry helpers.
- `internal/cache/archive_cache.go`: bounded archive cache, per-archive single-flight open outside global mutex, refs and eviction. Preserve concurrent initialization semantics.
- `internal/activity`, `internal/coverqueue`, `internal/metadataqueue`: reader priority, background cover and metadata jobs, incremental index preparation; reader activity defers new work.
- `internal/catalog`, `internal/lore`, `internal/offline`, `internal/metadata`, `internal/readinglist`: offline metadata sources, reading lists, chronology and matching.
- `third_party/rardecode`: local extension of rardecode/v2 v2.4.5, via go.mod replace. Keep LICENSE and HERMES.md. Metadata-only persistent index supports eligible single-volume non-solid unencrypted archives; unsupported input falls back to original decoder.

## RAR index invariants
Opt-in HERMES_RAR_INDEX_DIR, private directory, fingerprint includes absolute path/size/mtime and Linux dev/inode/ctime. Bounded serialized metadata with digest, validation of offsets/decoder/checksums and source identity. Temporary file + close + atomic rename; intentionally no fsync on disposable cache publication. Retry records are fingerprint-bound; unsupported and temporary errors cool down, ZIP signature skips until source changes. Never use an index to bypass decoder CRC or source authorization. Do not delete caches automatically (audit-only tool exists). Warm direct listing may beat restoration; indexing primarily avoids cold header traversal. Existing page bytes must remain unchanged.

## Frontend map
`src/pages/LibraryPage.tsx`, `ReaderPage.tsx`, `ReadingUniversePage.tsx`, `UniverseDashboard.tsx`, series pages; `src/components/ChronologyGraph.tsx`, `ChronologyViewer.tsx`, `RealityExplorer.tsx`, reading-order panels and editors; `src/lib` API and chronology/reader helpers; hooks for cover requests, issue locations, branches, archive preparation. Inspect exact component relationships. Reader prefetch is bounded (two workers); hover preparation is best effort for large CBRs. Preserve state on back navigation and all themes.

## Future virtual issue model
Separate canonical issue identity from physical archive and from source-specific order placement. A physical archive can contain many issues; one issue can occur in several archives. Store verified page-range and cover provenance, confidence and user overrides separately from chronology. Do not infer exact page offsets from issue counts. Distinguish cover page from issue start. Cache thumbnails with archive identity + issue + verified offset + rendering revision. Keep fallback imagery labeled. Completion belongs to per-user issue identity, while resume position references selected archive/location. Keep archive-level progress compatible. Reading journeys are ordered references with source/version and explicit ambiguity; do not present invented canon. Handle missing/unknown locations without silent skipping.

## Deployment boundary
Development port 8100 was running v0.5.0 on the UGREEN NAS at last verification; production port 8099 was intentionally untouched. Latest development binary was launched from /tmp, not reboot-persistent. Do not assume PID or server state remains current. No live access by default. Use fixture databases and synthetic archives locally. Actual environment, routes and build commands must be verified against checkout. Current README and release notes contain user-facing setup and benchmarks.
