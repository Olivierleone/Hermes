# Hermes v0.7.0 — The Showcase Update

Hermes v0.7.0 expands the comic and manga library into a more complete collected-edition, reading and exploration experience. This release introduces interactive book presentation, a dedicated collections workspace, reader improvements, an expanded Reading Universe, Docker packaging and security maintenance. Recognition and character intelligence remain experimental.

> **Scope:** This is a core application release, not a declaration that every recognition feature is production-ready. The standard installation can be used without OCR, character indexing or external metadata services.

## Highlights

- Interactive 3D Showcase with front, spine, back and page-edge views, plus a dedicated artwork editor.
- A separate Collections workspace with issue navigation, official cover candidates and manual correction.
- Improved reader gestures, zoom recovery, archive access and navigation/progress persistence.
- Expanded Multiverse Atlas, Reality Explorer, chronology, reading orders and character metadata.
- Docker images for Linux AMD64 and ARM64, Compose deployment and persistent storage.
- Smaller container runtime, patched toolchain and image-processing dependency, and substantially expanded regression testing.

## 1. Library, series and collections

### New and improved

- Dedicated Collections page for omnibuses and collected editions; no need to browse them only through the general library or series.
- Global collection pagination (48 items per page), with total counts across the filtered result rather than filtering only the current page.
- Search, publisher filters, reading-status filters, omnibus and confirmed-edition filters.
- Collection cards expose size, reading progress and a direct edition action.
- Collected-edition details separate the overview, contained issues, characters and experimental intelligence.
- Original physical edition remains intact; the collection view is a representation layered over the source archive.
- Library and series navigation refined with more consistent cover sizing, clearer issue numbering, themed navigation and direct reading/showcase actions.
- Account-specific favourites with persistent database storage and synchronized UI state.
- Continue Reading and library navigation retain relevant position and state when returning from a book.
- Collection tracking, publisher normalization, run/volume grouping, collection-family matching and confirmation workflows improved.
- Archive fingerprints and persistent issue-cover data support source-aware corrections.

### Fixes

- Corrected favourite synchronization and pagination behaviour.
- Improved collection filtering and counts across multiple pages.
- Preserved library and collection scroll position and navigation state.
- Issue cards show the actual issue number rather than an inferred position in a list.
- Manual issue-cover corrections persist; cover choices and issue locations are managed separately.
- Improved matching of collected editions, issue editions and reading journeys.
- Unknown issue start/end pages remain explicitly unresolved; selecting a cover does not silently mark an issue as mapped or read.

## 2. Hermes Showcase

The Showcase is a visual presentation of a physical book using the archive and available metadata, separate from the original-quality reader.

### Interactive presentation

- Three-dimensional front, spine, back and page-edge views.
- Drag to rotate, zoom, fullscreen, reset, keyboard/touch interaction, museum presentation and automatic rotation.
- Hardcover presentation with estimated paper edges, thickness and binding; these are visual approximations, not measured physical dimensions.
- Image-aware framing and generated spine and back surfaces using available title, publisher, credits, palette or synopsis information.
- Authentic artwork takes precedence when a saved assignment is available.
- Clear distinction between detected, generated and manually assigned presentation artwork.
- Shared asset loading, texture readiness and failure fallback improve presentation resilience.
- Updated controls, spacing, crop handling, aspect-ratio handling and surface selection.

### Artwork editor

- Side-by-side book presentation and artwork editing.
- Independent front, spine and back selections.
- Archive page preview or uploaded image as the source.
- Crop positioning, advanced dimensions, wraparound jacket controls, preview, save and restore default.
- Persistent manual artwork overrides do not modify the original comic archive or its ordinary library cover.
- Preview and thumbnail endpoints handle authorized archives and access checks.

### Automatic artwork detection — experimental

- Uses explicit ComicInfo page metadata when its page ordering can be verified, unambiguous filename evidence, and corroborated candidates.
- Optional back-cover OCR examines the last archive page for publisher and collected-issue wording; it is deliberately conservative.
- Conflicting, ambiguous or invalid source-page candidates are not automatically treated as proven artwork.
- Qualified presentation candidates may be displayed provisionally without being saved as a user-confirmed assignment.
- Positive visual candidates are cached against archive identity to avoid repeating successful recognition. Failed/empty detections are not treated as permanent proof of absence.
- Source identity and authorization are rechecked before publishing results.
- OCR uses bounded image input and work slots; expensive solid-RAR visual extraction is avoided and active reading takes priority.
- Missing artwork falls back to a generated presentation. Manual assignment remains available.

**Known limitation:** The Absolute Carnage Omnibus example successfully detected its original last-page back cover on the development NAS after the OCR timeout was adjusted. Other tested omnibuses still returned no automatic candidate. Automatic artwork detection depends on archive structure, evidence and an available OCR provider; it is not universal. Resetting artwork can still trigger a browser-native confirmation.

## 3. Reader and archive access

- Improved reading controls, zoom recovery and Fit Height.
- Refined single-page, double-page and vertical reading layouts and gesture behaviour.
- Better touch/pinch and scroll handling, page anchoring, reader entry and restoration of user settings.
- Reliable queued progress writes and resume behaviour; Continue Reading remains usable after navigation.
- Compact reading controls, fullscreen and a distraction-free view.
- Improved authorized archive opening and shared archive cache integration for reader and showcase paths.
- Original page delivery remains on demand, without persistent whole-archive extraction or conversion.
- Existing ZIP64 support, persistent RAR index acceleration, fallback decoding and original archive integrity protections remain in place.
- Foreground reading is prioritized over background tasks; scheduling and activity handling improved.

**Observed improvement:** the earlier approximately ten-second delay on the first comic opening after restarting the NAS server was no longer reproduced in the Dev15 manual validation. This was a user-observed result, not a controlled latency benchmark or a guarantee for every archive.

## 4. Omnibus recognition and issue intelligence — WIP

The goal is to identify individual publications inside collected editions while preserving the parent archive.

- Resumable collection artwork recovery, saved checkpoints and recovery of interrupted analyses.
- Native artwork comparison, contextual issue recognition and optional OCR evidence.
- Canonical issue matching and acceptance logic, explicit reviewable evidence and automatic-acceptance safeguards.
- Numbered issue sequence handling and collection-gap recovery.
- Collection family and origin discovery; publisher, run, volume and edition matching.
- Metron identity resolution, series fallback, collection references and bridges to offline catalog identifiers where available.
- Improved candidate refusion and recovery from partial evidence.
- Automatic cover selection, persistent cover corrections and manual issue mapping.
- Clear separation between candidate covers, verified issue identities and verified page ranges.

Development experiments exercised RapidOCR and native image analysis against selected omnibus fixtures. The results were promising but not uniform: cover matches and issue numbering can be available even when page anchors are missing, evidence conflicts or a catalog cannot supply ordered references. No accuracy guarantee is made.

The collection screenshot shows 39 automatically selected covers for one edition, not 39 verified page boundaries. Unresolved boundaries remain visible. OCR is optional, and the standard container does not ship the Python runtime or recognition models.

See [collection recovery notes](docs/PHASE-7.1-COLLECTION-RECOVERY.md) and [omnibus analysis](docs/OMNIBUS-ANALYSIS.md).

## 5. Reading Universe, multiverse and chronology

- Expanded global reality discovery and searchable reality lists, beyond the initially visible planetary map.
- Persistent Atlas viewport, zoom and navigation preferences.
- Improved planetary navigation, reality detail panels and encyclopedia-style history/lore display.
- Optional collection ownership statistics and snapshots, so statistics need not be fetched constantly.
- Reality-to-character associations and canonical identity matching where supporting records exist.
- Expandable branching chronology with related realities, story inspector, full-screen views and layout/zoom controls.
- Story overview, publication information, matching status and availability of locally owned editions.
- Improved reading-order presentation, curated catalog discovery and local suggestions.
- Matching and progression indicators distinguish locally available items, unresolved references and unmatched entries.
- Personal reading journeys and CBL-imported reading orders remain supported.
- Navigation between universe workspaces, collections and reader preserves relevant state.

Planet locations are decorative and reading sequences are not verified fictional dates. Lore, ownership, chronology and character coverage depend on configured data and are not exhaustive.

## 6. Character intelligence — prototype

- Experimental metadata-driven character index, character directory and book character views.
- Character discovery, identity mapping/bridges and backfill from available metadata/catalog references.
- Persistence and migration of character and identity records.
- Optional character artwork cache, storage and background worker with portrait fallback.
- Reality-specific character associations, authorization and visibility tests.
- Configurable character indexing; normal reading does not depend on it.

Character/face recognition from page imagery is research and development, not a reliable supported automatic recognition system. The current prototype is primarily metadata-driven; it should not be advertised as identifying every drawn face or character. Character indexing can remain disabled (`HERMES_CHARACTER_INDEX=0`) and is disabled in the default Compose configuration. Private character portraits, recognition datasets and models are not shipped.

See [character intelligence development notes](docs/PHASE-7.2-CHARACTER-INTELLIGENCE.md).

## 7. Docker support

### Packaging

- Added `Dockerfile`, `.dockerignore`, production `compose.yaml`, a separate development build override and [Docker installation documentation](docs/DOCKER.md).
- Multi-stage build: Node.js 22 builds the frontend; Go 1.27.5 builds the embedded library server and administrator CLI; Alpine 3.25 supplies the lightweight runtime.
- No separate Node.js server, Go toolchain, Python runtime or external database server is needed for core functionality in the final image.
- Linux AMD64 and ARM64 build targets.
- Non-root execution as UID/GID 1000 by default.
- Persistent `/data` storage for SQLite, caches, archive indexes and the configured integration key.
- Read-only `/comics` bind mount, explicit approved root and host-path validation.
- Administrator CLI available inside the image for local setup and recovery.
- Default published loopback port 8101 maps to internal port 8099; private HTTP configuration uses the exact browser origin.
- HTTP health check uses the configured Host header, avoiding false failures from the private-network origin guard.
- Graceful restarts, isolated development testing and verified persistent-volume backup/restore.

### Distribution workflow

Hermes is published to GitHub Container Registry through the manual Docker Release workflow:

The versioned Docker image is publicly available. Anonymous registry access, both architecture manifests, SBOM and provenance availability, and the AMD64 download have been verified.

- Published packaging revision: `ghcr.io/olivierleone/hermes:v0.7.0-r1`.
- Reserved future stable rolling tag: `ghcr.io/olivierleone/hermes:latest`.
- Reserved future development tag: `ghcr.io/olivierleone/hermes:dev`. Automatic publication is disabled.
- Commit-derived tags for traceability.

The manual release workflow includes Buildx, QEMU, multi-platform builds, registry authentication, build caching, SBOM and maximum-mode provenance generation. The automatic Docker workflow builds without publishing. The versioned release is public and its architecture manifests and attestations have been verified.

NAS platforms that support Docker Compose can use the documented configuration. UGREEN native Linux deployment has been tested; the full NAS-specific Docker deployment and native ARM64 performance matrix remain outstanding.

### Upgrade guidance

Read the Docker or native installation guide before upgrading. Back up the database consistently, preserve encryption keys, configuration and custom artwork, and avoid running two instances against the same database. Keep media read-only where possible. Do not delete the persistent volume during routine updates. Private HTTP does not encrypt credentials or session traffic; use it only on a restricted trusted network, never public port forwarding.

## 8. Security and dependency maintenance

- Upgraded the Go toolchain from 1.27.4 to 1.27.5 in the backend module and Docker build stage, followed by a vulnerability rescan.
- Moved the runtime from Debian Bookworm slim to Alpine 3.25 and updated installed runtime packages.
- Added a local MIT-licensed imaging v1.6.2 security backport for CVE-2023-36308 (malformed palette array indexing), retaining the original licence and recording the patch provenance in [HERMES-PATCH.md](backend/third_party/imaging/HERMES-PATCH.md).
- Added a malformed-palette regression test and ran the local imaging module regression suite.
- Retained the modified local RAR decoder and its licence.
- Expanded authentication, library authorization, secure filesystem, archive and API regression coverage.
- Added character authorization/visibility tests and protected artwork access.
- Retained explicit authentication origin validation, administrator/reader separation and restricted approved media roots.
- Artwork detection validates archive identity and authorization, constrains encoded input size/pixel count and limits concurrent OCR.
- The container runs without root privileges; the media mount is read-only.
- Secret-scanned the Git history and staged release changes; neither scan reported a leak. A broad working-directory scan also reported potential findings in local development material; ignored environments and local secrets must stay outside the published repository and release assets.

Security scans are time-specific evidence, not a security certification or a promise that the project has no vulnerabilities. A full independent penetration test, exhaustive platform-specific analysis and continuous future CVE monitoring are not established by these results.

## 9. Performance and size

| Measurement | Result |
| --- | ---: |
| Linux AMD64 embedded Dev15 binary | 18,575,520 bytes (17.72 MiB) |
| Native NAS resident memory sample | 55,840 KiB (54.53 MiB) |
| Native NAS sampled process CPU | 5.0% |
| Earlier Debian AMD64 image disk usage | 118 MB |
| Final Alpine AMD64 image disk usage | 43.7 MB |
| Final Alpine ARM64 image disk usage | 42.7 MB |
| AMD64 container idle startup memory sample | 29.62 MiB |
| ARM64 emulated startup memory sample | 60.48 MiB |
| Native NAS library size at regression | 2,334 books |

The final AMD64 container was approximately 63% smaller than the earlier local Debian image by Docker-reported disk usage. Docker Scout reported a 23 MB analyzed AMD64 image size; this is a separate measurement from local disk usage.

Native deployment was exercised on the development UGREEN NAS with an Intel Pentium Gold 8505 and HDD-backed storage. The memory and CPU figures are short samples, not peaks or minimum requirements. Native process RSS does not include browser or separate OCR process memory. ARM64 testing occurred under Docker Desktop emulation, so its memory and timings should not be interpreted as native ARM device performance. No controlled cross-version cold-cache reader benchmark is claimed.

The [performance documentation](PERFORMANCE.md) and older [v0.6.0](RELEASE-v0.6.0.md) and [v0.5.0](RELEASE-v0.5.0.md) notes retain historical measurements and limitations.

## 10. Validation

Validation was performed during the v0.7.0 development release preparation (Dev15 and the associated secured local container builds). The final packaging revision passed local dual-architecture runtime tests, vulnerability scans and GitHub Actions builds. Published manifests and attestations were verified. Native ARM64 performance and runtime testing of the exact published ARM64 image remain outstanding.

| Check | Observed result |
| --- | --- |
| TypeScript validation | Passed |
| Frontend tests | 719 passed across 46 files |
| Frontend production build | Passed |
| Full Go backend regression | Passed |
| Embedded frontend Go regression | Passed |
| Go vet | Passed |
| Imaging module regression and malformed-palette test | Passed |
| Go vulnerability scan, patched toolchain | No findings reported |
| Native embedded binary vulnerability scan | No findings reported |
| npm audit (full and production) | No findings reported |
| Secured local AMD64 Docker Scout image scan | 0 critical, high, medium or low findings reported |
| Local ARM64 container startup and health | Passed under emulation |
| AMD64 container authentication, media mount and reading | Passed |
| Isolated Docker volume backup and restore | Passed; file contents matched and restored application authenticated |
| Git history and final staged secret scans | No leaks reported |
| Git whitespace validation | Passed (line-ending warnings only) |
| Native NAS backup and upgrade | Passed; SQLite integrity check and 2,334-book count preserved |
| Manual NAS functional regression | 12/12 passed |

### Manual NAS checks

1. Login and library load.
2. First comic opening.
3. Reopen the same comic.
4. Open a different comic.
5. Reader settings, zoom and Fit Height.
6. Vertical reading mode.
7. Showcase front, spine and back presentation.
8. Showcase artwork editor.
9. Collections and issue navigation.
10. Universe and Multiverse Atlas.
11. Library scroll-position preservation.
12. Continue Reading.

The native executable was staged and SHA-256 verified before deployment. The prior server was stopped gracefully; a consistent approximately 97 MB database backup passed integrity verification and retained the same catalog count. The new server passed its health endpoint and ran under the existing unprivileged account.

The Docker restore test used an isolated named volume and a read-only media mount. The restored application started healthy and retained account setup and cached cover state. This is a functional backup/restore smoke test, not a guarantee for every production installation.

## 11. Known limitations and next development cycle

- Experimental omnibus recognition still requires review, particularly when issue boundaries or ordered catalogue references are missing.
- Automatic back/spine artwork discovery is incomplete and may fail on some archives; use manual selection or generated artwork.
- Character/face recognition is an unfinished prototype; recognition models and optional OCR are not bundled in the standard image.
- Resetting showcase artwork can still produce a browser-native confirmation.
- Atlas and Reality Explorer redesign, accessibility/interface polish, deeper performance and memory optimization, and recognition improvements are planned for future development, with v0.8.0 as the next intended cycle.
- Dedicated low-end and native ARM64 performance testing, Docker OCR and broader NAS deployment verification remain outstanding.
- PDF and EPUB reading, OPDS, native mobile applications, automatic watching and server-side translation are not supported features in this release.
- Some RAR variants require fallback scanning/decoding, and archive structure can affect latency.

## Installation and documentation

- [README and screenshots](README.md)
- [Installation](INSTALL.md)
- [Docker deployment](docs/DOCKER.md)
- [Authentication](docs/AUTHENTICATION.md)
- [Architecture](ARCHITECTURE.md)
- [Performance](PERFORMANCE.md)
- [Previous release — v0.6.0](RELEASE-v0.6.0.md)

Hermes remains an independent, free, self-hosted application. Core reading does not require a paid subscription, a cloud account, specialized GPU hardware or experimental recognition.

Comic artwork and other third-party content belong to their respective rights holders. The project license is in [LICENSE](LICENSE); applicable third-party notices must accompany distributions.
