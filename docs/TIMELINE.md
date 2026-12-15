# Timeline and journeys — v0.6.0 implementation checkpoint

The four experiences retain separate purposes: Timeline shows sourced branching placements; Multiverse Atlas offers planetary discovery; Reading Orders guides an ordered issue journey; Collection shows physical editions and their documented contents. Existing Hermes navigation and theme tokens remain in use.

## Current implementation

- Durable issue identities and per-user issue completion survive catalog deletion/reimport. Journey steps retain stable identities for unchanged issues, with retired steps retained. Existing archive progress is not overwritten by issue completion.
- Reading Orders offers start/continue, pagination, explicit completion/skips, missing/unresolved states, owned-only filtering and spoiler artwork controls. Verified starts drive navigation across archives; missing entries stop the journey instead of being silently skipped. Journey resume is separate from archive progress.
- Independent evidence is stored for identity, cover, start and end. Administrator mappings reject out-of-range, stale and accidental overlapping ranges; shared pages require explicit consent. Unknown ends are not inferred from the next cover.
- Collection has a dedicated contained-issue view, manual verification, optional native showcase and administrator recognition proposals. It opens original archive pages without rewriting or splitting the source.
- Individual issue covers use verified internal locations or a validated administrator upload. Unknown artwork is visibly unresolved. The private thumbnail endpoint has bounded memory storage and shares background scheduling with metadata/analysis.
- Timeline retains horizontal/vertical layouts and existing navigation controls, with a viewport minimap. Canonical issue completion takes precedence when an unambiguous identity is available.
- The SVG planetary Atlas supports selection, pan, zoom, fullscreen, search and a keyboard-accessible list fallback. Artwork comes through existing authenticated infrastructure. Orbits are explicitly decorative; no unsupported chronology edges or ownership percentages are invented.

## Important limits and remaining review

The planetary surface is capped at 16 realities; the list exposes the rest of the current result page. Atlas ownership/completion totals and relationship edges require sourced aggregate data before they can be displayed. Visual overlap, mobile behavior and all-theme appearance need manual review.

Guided journeys currently materialize imported catalog reading orders. Generated chronology routes, disagreement comparisons, essential/completionist variants and character/event paths are not fabricated. Additional sourced adapters remain future work. Identity reconciliation deliberately avoids ambiguous merges, so equivalent references with different metadata may remain unresolved.

Manual corrections store the latest mapping, not a full editorial revision history. Recognition produces reviewable proposals only. OCR is now an optional, bounded candidate-page worker path; automatic verification remains disabled. See [native analysis checkpoint](OMNIBUS-ANALYSIS.md) for exact bounds, measurements, tests and outstanding research.

## Main changed modules

- Database: `journey_migration.go`, `journeys.go`, `issue_editions.go`, `collection_issues.go`, `chronology_issue_state.go`, `chronology_browse.go`, `omnibus_analysis.go`, startup migration integration and associated tests.
- API: `journey_api.go`, `issue_cover_api.go`, `issue_artwork_api.go`, `omnibus_analysis_api.go`, `omnibus_catalog.go`, route/authorization registration and library worker startup.
- Research integration: `internal/omnibus/features.go`, `recognition.go`, `scan.go`, `ocr.go`; offline `reprint_evidence.go`, `enrichment.go` and tests.
- Frontend: `journeyApi.ts`, `JourneyView`, `JourneyReaderBar`, `IssueCover`, `IssueMappingEditor`, `CollectionIssueNavigator`, `TimelineMinimap`, `PlanetaryAtlas`, `BookShowcase`, `OmnibusAnalysisPanel`; integration in the reader, universe dashboard, chronology graph and curated order panel; corresponding CSS and tests.

This is an implementation checkpoint, not a claim that every long-term roadmap item or release gate is complete. The full local backend, archive decoder and frontend regression checks passed; no new manual browser or hardware performance validation is claimed. Existing authentication, profile/sidebar code and the owner's frontend improvements were preserved.

## Validation update

The OCR integration preserves native page order, resumable visual/OCR checkpoints, bounded worker input/output and reader-priority deferral. A missing worker completes analysis with an explicit unavailable state and leaves reading fully functional. The final frontend regression passes with 183 tests in 20 files, TypeScript checking and a production build.

Actual browser automation was attempted against the disposable loopback server but could not start: the installed Computer Use bridge requires Node.js `>=22.22.0`, while this host exposes `v22.15.1`. No system-wide Node upgrade or dependency installation was performed, and browser validation is therefore not claimed. Authenticated HTTP integration checks covered the same server routes and synthetic archive, while responsive layout, loading animation and 3D pointer interaction still require a supported browser session.

The remaining validation work is now isolated in the native analysis package: a strict independent holdout manifest/evaluator, an OCR/reader latency benchmark command with p50/p95/p99 and Linux RSS/CPU reporting, and reader-priority admission/lifecycle regression tests. A disposable RapidOCR V4-C adapter now supports a persistent length-framed worker with lazy startup, bounded cancellation, crash recovery and idle shutdown; one-shot workers remain compatible. Windows synthetic measurements show persistent warm inference materially below one-shot startup cost, but the historical Thor calibration is not claimed as reproduced. No independent holdout archive or Linux runtime was available, so accuracy and Linux RSS/CPU remain unmeasured.

The approved portable Node.js v22.22.0 runtime was downloaded and SHA-256 verified in an isolated directory without changing PATH or system installation. The Computer Use browser host still reported unavailable independently of that runtime, and the local Hermes process could not start under the current sandbox because temporary database/library directories returned `Access is denied`; no browser pass is claimed.

Omnibus recognition remains review-only and separate from the four timeline experiences. The native scanner now carries compact visual/layout evidence, calibrated footer/divider evidence, persistent optional OCR and transparent issue/boundary proposals. The X-Men divider rerun reduced the prior 193 candidates to 24 for 24 labeled divider pages; Thor calibration reruns retained 52/51 candidates with no missed labeled cover pages. These are calibration reproductions, not independent chronology or identity accuracy, and no timeline node or verified mapping is changed automatically.
