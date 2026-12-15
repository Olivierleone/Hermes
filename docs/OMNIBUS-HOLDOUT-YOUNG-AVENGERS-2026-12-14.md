# Independent omnibus holdout: Young Avengers by Heinberg & Cheung (2022)

Date: 2026-12-14 (America/New_York)
Validation scope: read-only local CBR; no archive, database, manga, NAS or Git changes.

## Archive and method

- Archive: `Young Avengers by Heinberg & Cheung Omnibus (2022) (Digital-Empire).cbr`
- Size: 1,536,476,474 bytes (1.43 GiB decimal approximation).
- Native decoder: Hermes CBR decoder (`archive.Open`); no conversion or extraction of a replacement archive.
- Pages decoded: 1,018; skipped pages: none reported by the harness.
- Pipeline: native visual scan, adaptive cover/contextual scoring, footer/divider evidence, persistent RapidOCR V4-C evidence, then review-only candidate output. Current thresholds and algorithms were unchanged.
- OCR worker: disposable local RapidOCR/ONNX Runtime CPU worker, `rapidocr-onnxruntime==1.4.4`, persistent mode, V4-C crop configuration (six inference threads, one inter-op thread, OpenCV capped at one). This worker is not a Hermes runtime dependency.
- Private comic pages were not uploaded to a web service.

## Public contents ground truth

Marvel's collected-edition listing identifies the contents as Young Avengers (2005) #1-12; Young Avengers Special #1; Civil War: Young Avengers & Runaways #1-4; Young Avengers Presents #1-6; Secret Invasion: Runaways/Young Avengers #1-3; Dark Reign: Young Avengers #1-5; Siege: Young Avengers; Avengers: The Children's Crusade #1-9; Avengers: The Children's Crusade - Young Avengers; Young Avengers #1 Director's Cut; and material from Uncanny X-Men (1981) #526. The listing specifies 1,056 pages and ISBN 978-1-302-93389-0. See the [Marvel/PRH collected-editions listing](https://prhcomics.com/wp-content/uploads/2021/11/PREVIEWS2021003_DEC_2022_FINAL.pdf#page=76), lines 2189-2204.

The cover-detection denominator below is 42 story/issue covers: 12 + 1 + 4 + 6 + 3 + 5 + 1 + 9 + 1. The Director's Cut is a reprint/variant of Young Avengers #1, and the Uncanny X-Men material is not counted as a separate cover. Variants, divider art and bonus/editorial pages are not silently counted as individual issues.

Reference sources used for identity and cover comparison:

- [GCD Young Avengers (2005) series](https://www.comics.org/series/12880/) (12-issue run and cover records).
- [GCD Young Avengers group](https://my.comics.org/group/264/series/) (related Young Avengers series).
- [GCD Dark Reign: Young Avengers timeline](https://my.comics.org/series/37159/details/timeline/) (issues #1-#5 and publication order).
- [GCD Dark Reign group issue index](https://www.comics.org/group_name/1902/issues/) (cover/issue records).
- [GCD Siege: Young Avengers #1](https://www.comics.org/issue/751857/) (one-shot identity).
- [Marvel Avengers: The Children's Crusade #1](https://www.marvel.com/comics/issue/31134/avengers_the_childrens_crusade_2010_1) (official cover reference).
- [Marvel Avengers: The Children's Crusade - Young Avengers](https://www.marvel.com/comics/issue/37421/avengers_the_childrens_crusade_-_young_avengers_2010_1) (official one-shot reference).

Local thumbnails were visually compared with the published cover/title/trade-dress references. Where the local cover did not expose a readable issue number, the identity is marked as a visual/order assignment rather than an OCR-confirmed number.

## Native run results

The first unchanged-timeout run was allowed to use Hermes' default 1.5 s worker timeout. It produced 196 observations, then ended with a recoverable `context deadline exceeded` state after 245.279 s. It did not modify the archive. A completion run used the existing validation-only `HERMES_OCR_TIMEOUT_MS=5000` override so the full holdout could finish; no recognition threshold or algorithm was changed.

| Metric | Complete run |
|---|---:|
| Pages/features | 1,018 / 1,018 |
| Review candidates | 211 |
| OCR observations | 211 |
| OCR status/failures | complete / 0 |
| Empty OCR observations | 20 |
| OCR timeouts | 0 in complete run; default run ended at the parent context deadline |
| OCR/text signal candidates | 191 |
| Contextual-peak signal candidates | 174 |
| Adaptive-cover signal candidates | 89 |
| Footer/layout signal candidates | 9 |
| Wall time | 270.558 s |
| Go heap in use / heap allocated | 116,531,200 / 114,974,944 bytes |
| Go cumulative allocation counter | 128,664,960,840 bytes (not retained memory) |

Process sampling near completion (not a peak measurement): Go process working set 204,677,120 bytes (~195.3 MiB), cumulative CPU 148.796 s; Python worker working set 233,058,304 bytes (~222.1 MiB), cumulative CPU 1,604.546 s. The host exposed 20 logical CPUs. These counters are samples, not a claim of peak RSS or exact utilization; the combined sampled CPU time was about 1,753.342 s over 270.558 s wall time.

### Candidate precision and recall

- 41 of the 42 independently established cover anchors were present in the 211 review candidates.
- Dark Reign: Young Avengers #4 is the one missed cover (page 680); its local thumbnail is a published-cover composition, but the current detector emitted no candidate there.
- Page 702 is a known extra candidate: it is an interior “an hour later” page, not an issue cover. The remaining unmatched candidates are review proposals driven by contextual peaks, OCR, adaptive artwork or footer evidence; they include interior pages and bonus/editorial material and are not all independently labelled as false covers.
- Raw review-candidate cover precision: 41 / 211 = **19.4%**.
- Cover-anchor recall: 41 / 42 = **97.6%**.
- These metrics describe the current broad review-candidate stream, not an automatically verified issue detector. No proposal was promoted.

## Issue-by-issue cover results

“Provisional visual/order” means the local cover art and title/trade dress agree with the independently sourced contents and the ordered block, but OCR did not provide a reliable number. “OCR-number” means the issue number was readable in the bounded OCR output. Proposed end is the page before the next cover anchor; these are review-only intervals, not verified page mappings. A dash in detected page means the cover was visually present but not proposed by the native detector.

| Expected issue | Detected cover page | Evidence | Proposed interval | Result |
|---|---:|---|---:|---|
| Young Avengers (2005) #1 | 4 | OCR-number (1), visual/order | 4-26 | detected |
| Young Avengers (2005) #2 | 27 | title/trade dress; no reliable number | 27-49 | detected, visual/order |
| Young Avengers (2005) #3 | 50 | OCR-number (3) | 50-71 | detected |
| Young Avengers (2005) #4 | 72 | title/trade dress; no reliable number | 72-93 | detected, visual/order |
| Young Avengers (2005) #5 | 94 | OCR-number (5) | 94-115 | detected |
| Young Avengers (2005) #6 | 116 | OCR-number (6) | 116-138 | detected |
| Young Avengers (2005) #7 | 139 | OCR-number (7) | 139-161 | detected |
| Young Avengers (2005) #8 | 162 | OCR-number (8) | 162-184 | detected |
| Young Avengers Special #1 | 185 | title/trade dress; OCR “SPECIAL” | 185-221 | detected |
| Young Avengers (2005) #9 | 222 | visual/order; OCR emitted an incorrect “6” | 222-244 | detected, OCR conflict |
| Young Avengers (2005) #10 | 245 | OCR-number (10) | 245-267 | detected |
| Young Avengers (2005) #11 | 268 | visual/order; OCR emitted an incorrect “1” | 268-288 | detected, OCR conflict |
| Young Avengers (2005) #12 | 289 | OCR-number (12) | 289-309 | detected |
| Civil War: Young Avengers & Runaways #1 | 310 | visual cover/title; number unreadable | 310-333 | detected, visual/order |
| Civil War: Young Avengers & Runaways #2 | 334 | visual cover/title; number unreadable | 334-356 | detected, visual/order |
| Civil War: Young Avengers & Runaways #3 | 357 | visual cover/title; number unreadable | 357-379 | detected, visual/order |
| Civil War: Young Avengers & Runaways #4 | 380 | visual cover/title; OCR unusable | 380-404 | detected, visual/order |
| Young Avengers Presents #1 | 405 | OCR-number (1) plus title | 405-427 | detected |
| Young Avengers Presents #2 | 428 | OCR-number (2) plus title | 428-449 | detected |
| Young Avengers Presents #3 | 450 | OCR-number (3) plus title | 450-472 | detected |
| Young Avengers Presents #4 | 473 | title; number unreadable | 473-495 | detected, visual/order |
| Young Avengers Presents #5 | 496 | OCR-number (5) plus title | 496-519 | detected |
| Young Avengers Presents #6 | 520 | OCR-number (6) plus title | 520-542 | detected |
| Secret Invasion: Runaways/Young Avengers #1 | 543 | title block; number unreadable | 543-565 | detected, visual/order |
| Secret Invasion: Runaways/Young Avengers #2 | 566 | OCR-number (2) plus title | 566-588 | detected |
| Secret Invasion: Runaways/Young Avengers #3 | 589 | title block; number unreadable | 589-612 | detected, visual/order |
| Dark Reign: Young Avengers #1 | 613 | title block; number unreadable | 613-634 | detected, visual/order |
| Dark Reign: Young Avengers #2 | 635 | title; number unreadable | 635-656 | detected, visual/order |
| Dark Reign: Young Avengers #3 | 657 | title; number unreadable | 657-679 | detected, visual/order |
| Dark Reign: Young Avengers #4 | 680 | visual cover; no native candidate | 680-705 | **missed cover** |
| Dark Reign: Young Avengers #5 | 706 | visual cover; OCR unusable | 706-725 | detected, visual/order |
| Siege: Young Avengers #1 | 726 | OCR/title “SIEGE: YOUNG AVENGERS” | 726-757 | detected |
| Avengers: The Children’s Crusade #1 | 758 | OCR number was corrupted; visual/order | 758-779 | detected, visual/order |
| Avengers: The Children’s Crusade #2 | 780 | OCR-number (2) | 780-802 | detected |
| Avengers: The Children’s Crusade #3 | 803 | OCR-number (3) | 803-824 | detected |
| Avengers: The Children’s Crusade #4 | 825 | visual/order; OCR emitted an incorrect “6” | 825-844 | detected, OCR conflict |
| Avengers: The Children’s Crusade - Young Avengers | 845 | OCR/title includes “YOUNG AVENGERS”; one-shot artwork | 845-866 | detected |
| Avengers: The Children’s Crusade #5 | 867 | OCR-number (5) | 867-888 | detected |
| Avengers: The Children’s Crusade #6 | 889 | OCR-number (6) | 889-910 | detected |
| Avengers: The Children’s Crusade #7 | 911 | OCR-number (7) | 911-931 | detected |
| Avengers: The Children’s Crusade #8 | 932 | OCR-number (8) | 932-951 | detected |
| Avengers: The Children’s Crusade #9 | 952 | OCR-number (9) | 952-976 (unverified) | detected |

The archive's Director's Cut, Uncanny X-Men material, interview, credits and cover-gallery pages occur outside this 42-cover denominator. Page 702 is logged as an extra candidate rather than an issue identity. The native harness did not produce verified issue-boundary records for this holdout; the intervals above are manual review proposals only. No actual boundary accuracy percentage is claimed because no independently labelled start/end page manifest was available.

## Identity and failure accounting

- Correct cover anchors: 41/42; one missed cover (#4 Dark Reign, p.680).
- Confirmed incorrect issue identity: none among the 41 cover anchors after visual/order and catalog review. This is not a statistical accuracy claim: 19 anchors rely on visual/order evidence rather than a readable issue number.
- Direct OCR-number support: 22/41 detected anchors. Four pages produced contradictory numeric text (#9 and #11 of the first series, Children’s Crusade #1 and #4); the remaining non-OCR-number cases were title-only, unreadable or garbled.
- Extra review candidates: 170 pages unmatched to the 42 cover anchors; page 702 is the manually confirmed interior false candidate. Their final cover/bonus/interior labels require a larger independently labelled page manifest.
- OCR failures: 0 worker failures and 0 per-request timeouts in the completed run; 20 successful observations contained no useful text. The unchanged default-timeout run ended recoverably at the parent context deadline after 196 observations.
- No automatic verification, catalog mapping, archive rewriting or issue splitting occurred.

## Limitations and handoff

This is an independent single-book holdout, not production accuracy. The archive has no supplied page-level labels for all covers and boundaries, so cover anchors were established by local visual inspection plus public contents/cover references. Exact issue identity and boundaries remain review proposals where OCR is absent or contradictory. The detector's broad candidate stream is intentionally review-oriented, which explains the low raw candidate precision. The Dark Reign #4 miss and the page-702 interior extra are actionable regression observations, but no book-specific tuning was performed.

The native archive bytes were only read. No source archive, manga, production database, NAS, Git state or version indicator was changed. The disposable validation executables and thumbnails remain outside the source tree's runtime and are not Hermes dependencies.

## Phase 2 validation status

The current native Go scanner was rerun directly against this CBR using `archive.Open` and the unchanged `native-visual-proposals-v3` detector: 1,018/1,018 pages, 204 candidates, 131.990 seconds wall time and approximately 97.7 MiB Go heap in use at completion. The current archive fingerprint is size 1,536,476,474 bytes and SHA-256 `F62244F963A1BF2AD2B44BAEB9D11992A210B0B775602B253B2394B649924DE2`; the preserved OCR export has no size, mtime or hash field. The old 211-observation RapidOCR export was therefore replayed by page index for diagnostic comparison only, not counted as fresh end-to-end validation. It yielded 2 unambiguous identity proposals, 22 ambiguous anchors, 18 unmatched anchors and 89 duplicate alternatives; no mapping was accepted. The fresh run had no live OCR provider, so its 204 identity proposals are all unmatched and identity precision/recall are undefined.

At the earlier checkpoint the machine had Python 3.11 but no RapidOCR, ONNX Runtime or OpenCV modules, so a live run was still required. That requirement is now satisfied by the disposable Phase 2B run below; global dependencies remain untouched.

## Phase 1 detector refinement rerun

The bounded layout-cluster refinement changed the detector version to `native-visual-proposals-v3`. It used no book-specific rules and no OCR threshold changes. Page 680's repeated cover-border layout supplied `layout_cluster` support (0.983), while page 702's weaker layout support (0.921) no longer met the adaptive/cluster rules. Strong adaptive scores, contextual peaks, footer/divider evidence and unique-layout pages remain independently eligible.

| Metric | Previous v2 | Phase 1 v3 |
|---|---:|---:|
| Review candidates | 211 | 204 |
| Correct cover anchors | 41/42 | 42/42 |
| Missed covers | 1 (p.680) | 0 |
| Unmatched candidates | 170 | 162 |
| Raw candidate precision | 19.4% | **20.6%** |
| Cover-anchor recall | 97.6% | **100.0%** |
| Known page-702 interior candidate | present | removed |
| Visual-only wall time | 131.731 s | 132.444 s |
| Sampled peak working set | 444,559,360 bytes | 441,380,864 bytes |

The new visual-only run's sampled cumulative CPU was 134.734 s; the old process CPU counter was unavailable after exit. Working-set values are process samples rather than a cgroup peak. The small wall-time increase is within archive/cache variance and reflects the bounded descriptor comparisons. The earlier complete persistent-OCR run (270.558 s) remains a separate reference and was not conflated with this visual-only comparison.

Thor v1/v2 candidate pages remained 52/51, and X-Men Hickman remained 24 divider candidates with the existing 24/24 divider recall. Sequential visual-only Phase 1 scans measured approximately 21.060 s, 21.077 s and 66.568 s respectively on the same local host; these timings are not compared with prior OCR-enabled runs.

No second independently labelled real-world unseen omnibus was present in the permitted local workspace. Synthetic archives are useful for safety/regression tests but are not substituted for a publisher/era-diverse accuracy holdout.

## Phase 2 resolver note

The Young Avengers measurements above remain the Phase 1 detector/holdout baseline. The new native second-stage resolver is review-only: it reuses canonical collected-edition references and existing `issue_identities` where available, preserves separate cover/identity/boundary confidence, and leaves ambiguous, variant, missing-cover and promotional pages unresolved. It does not retroactively convert the visual anchor table into exact identity ground truth, write segments or alter Collection, CBL, timeline or progress data.

## Phase 2B live OCR checkpoint

The optional persistent RapidOCR V4-C worker was run in the disposable project-local `.validation-node/rapidocr-v4c/venv` created by `tools/rapidocr-v4c/setup.ps1` from the pinned `tools/rapidocr-v4c/requirements.lock`. No global dependencies or Hermes runtime dependencies were changed. The environment is 286.5 MiB; the worker uses RapidOCR 1.4.4, ONNX Runtime CPU 1.32.0, six intra-op threads, one inter-op thread and OpenCV threads capped at one, with bounded framed payloads and outputs.

Fresh end-to-end validation used the native CBR decoder and unchanged `native-visual-proposals-v3`. The archive is 1,536,476,474 bytes, 1,018 pages, SHA-256 `F62244F963A1BF2AD2B44BAEB9D11992A210B0B775602B253B2394B649924DE2`. All 204 candidates received fresh OCR observations (204/204, zero failures/timeouts). Visual scan took 132.637 s, live OCR 191.096 s, resolver 0.601 s and total wall time 324.341 s. Completion heap was 6.1 MiB in use / 5.0 MiB allocated; RSS, CPU and reader-latency peaks were not sampled. Raw and resolved artifacts are `.validation-node/phase2-live-young-avengers-v2.json` and `.validation-node/phase2-live-young-avengers-resolved-v2-current7.json`.

Against the independently sourced 42-item contents labels, 23 anchors were unambiguous probable correct, one was an unambiguous but incorrect probable (`Secret Invasion ... #2` read as `Young Avengers #2`), six were ambiguous with sequence alternatives (including the three OCR-number conflicts), and 12 were unmatched. Diagnostic accepted-probable precision is 23/24 (95.8%) and recall is 23/42 (54.8%); including review-only expected alternatives gives 29/42 candidate coverage, not accepted production accuracy. There were 104 non-empty identity proposals on 69 pages, 35 unique IDs and 69 duplicate alternatives; 39 identity-bearing pages were outside labelled anchors. Reference-cover matching was not measured because the temporary canonical references contain no reference images/fingerprints. The full 42-row reconciliation table is in `docs/OMNIBUS-ANALYSIS.md` and the resolved artifact; all identities and boundaries remain review-only.

The live runtime removes the previous “OCR unavailable” blocker, but Phase 3 remains gated. Remaining weaknesses are OCR number substitutions, unreadable crossover covers, series/title collisions and permissive approximate-title matches on interior pages. No archive, database, collection, timeline, reading progress or Git state was modified.

## Phase 2C reconciliation checkpoint

The existing canonical store provides issue IDs and ordered collected-edition references, but no provider-owned canonical cover artwork. Administrator `issue_cover_overrides` are private overrides and are not used as reference data. Hermes now supports optional crop-resistant reference descriptors (four visual crops, layout fingerprint and quadrant colors) with a bounded 2,048-entry fingerprint cache. The implementation is dependency-free and stores descriptors only; real-artwork matching remains unmeasured until a sourced reference manifest is available.

The collection-wide resolver reuses the same Phase 2B observations and adds duplicate-occurrence and ordered-position evidence. It never assigns an unmatched page from position alone. A probable proposal that conflicts with a strong preceding contents position and lacks reference-cover evidence is demoted to `ambiguous`, preserving manual review. The corrupted `Secret Invasion: Runaways/Young Avengers #2` title now resolves to its correct series; the previous false `Young Avengers #2` probable is gone. Page 405's spurious `Young Avengers #1` is now ambiguous rather than accepted.

| Metric | Phase 2B | Phase 2C |
|---|---:|---:|
| Correct probable anchors | 23 | 23 |
| Incorrect probable anchors | 1 | **0** |
| Ambiguous anchors | 6 | 8 |
| Unmatched anchors | 12 | 11 |
| Any expected proposal | 29/42 | 30/42 |
| Accepted probable precision | 95.8% | **100%** |
| Accepted probable recall | 54.8% | 54.8% |

The 90% accepted-recall development target is not met. The remaining failures are primarily unreadable crossover/variant covers, OCR number substitutions and missing canonical cover evidence. All proposals and boundaries remain review-only. The Phase 2C derived artifact is `.validation-node/phase2c-live-young-avengers-current.json`; the full issue-level table remains in `docs/OMNIBUS-ANALYSIS.md`.

## Phase 2D reference-artwork checkpoint

Hermes' configured offline providers were audited. The Grand Comics Database snapshot supplies canonical issue/variant/publication metadata and collected-edition/reprint relationships; the Marvel Database synopsis snapshot supplies descriptions and source URLs. Neither local schema contains provider-owned cover bytes. CBL/catalog imports supply ordered contents only. `issue_cover_overrides` is private administrator artwork and is not used as independent reference data.

The new provider-neutral `ReferenceArtworkProvider`/`ReferenceArtworkManager` seam validates canonical ID and provenance, bounds images to 4 MiB and 4096 pixels, limits retries/concurrency, computes SHA-256 plus versioned crop/layout/color fingerprints, and supports bounded memory caching with explicit invalidation. No live provider, credential or external fetch was configured. The Young Avengers reference-artwork availability is therefore 0/42; no target-archive image was reused.

The Phase 2C resolver remains the current measured result: 23/23 probable anchors correct, 8 ambiguous and 11 unmatched (23/42 accepted recall, 54.8%). Synthetic reference/cache tests pass, but real OCR-only versus visual-only versus combined artwork metrics and cold/warm provider timings are unavailable without an independently licensed artwork manifest. Phase 3 remains gated; no production mappings or archive data changed.

## Phase 2E external cover hashes and offline reference matching

The official [Metron API documentation](https://github.com/Metron-Project/metron/blob/master/api/README.md) specifies `cover_hash` as Python ImageHash's default 8x8 phash (64 bits/16 hex characters), with `cover_hash_near` using Hamming distance (default maximum 10; 20 only for broad candidates). Main covers are searched, not variants, and wraparound covers must be split before hashing. Metron responses can expose GCD IDs, which fit Hermes' existing canonical identity store. The [ImageHash implementation](https://github.com/JohannesBuchner/imagehash/blob/master/imagehash/__init__.py) confirms the phash shape and DCT pipeline.

Hermes' native visual fingerprint is not ImageHash phash. Phase 2E therefore adds strict hash normalization and Hamming comparison, but does not generate provider hashes or claim cross-implementation compatibility. No Metron request, credential use or artwork download occurred. Metron's current published limits are 20 requests/minute and 5,000/day, with rate headers and `Retry-After`; the [rate-limit notice](https://metron-project.github.io/blog/api-rate-limit-reduction) and [best-practices guidance](https://metron-project.github.io/blog/api-best-practices) require bounded backoff, conditional caching and no blind retries.

Metron's [licensing guidance](https://metron-project.github.io/blog/commercial-api-use) distinguishes CC BY-SA 4.0 database content from cover images, for which Metron does not hold redistribution rights. Hash-only identification avoids copying artwork; any future image retrieval requires a separate rights, attribution and retention decision.

The offline path accepts only already verified standalone-issue identities. It excludes both the target book ID and target archive SHA-256, rejects omnibus-derived/unverified proposals and keeps only bounded descriptors (no image bytes). `LocalCoverReference` carries native crop/layout/color fingerprints for an independently indexed standalone CBZ/CBR, while `CoverHashReference` carries optional Metron-format hash metadata. `OfflineCoverHashIndex`, `FilterOfflineReferences`, `FilterLocalCoverReferences`, strict 16-hex validation and one-bit Hamming tests are in `backend/internal/omnibus/cover_hash.go`; no database migration was made. `ReferenceArtworkProvider` remains unchanged for optional artwork providers, while the separate hash-only provider interface is inert until an administrator-approved source is configured.

### Phase 2E status

No independently indexed standalone Young Avengers issue covers or external Metron hashes are available locally, so reference coverage is **0/42**. OCR-only/collection-wide metrics remain the Phase 2C baseline (23 correct probable, 8 ambiguous, 11 unmatched; 100% accepted-probable precision and 54.8% accepted-probable recall). Combined hash metrics, duplicate reduction, and cold/warm provider timing are not measured and are not inferred from synthetic unit tests. The next step requires explicit approval of provider credentials/terms or a verified local standalone manifest; until then, no identities, boundaries, collections, timelines, progress or archives are changed and Phase 3 remains gated.

## Phase 2F real-reference preparation checkpoint

`MetronHashProvider` now implements the existing optional hash-provider seam but is disabled unless `HERMES_METRON_ENABLED=1`. It accepts preferred Bearer authentication from `HERMES_METRON_API_TOKEN` (taking precedence over the legacy username/password pair), defaults to HTTPS `https://metron.cloud`, enforces bounded 20/minute and 5,000/day limits, caps responses at 4 MiB and uses cancellable bounded retry/backoff for 429/5xx responses. It performs hash-only requests and maps results through an existing-identity callback; unmapped GCD IDs are discarded. `cmd/metron-connectivity` performs one explicit read-only probe and never prints credentials. No external request or credential use occurred.

`cmd/omnibus-reference-discover` is a local read-only discovery tool. Given a verified identity manifest, it reads one selected cover page from standalone CBZ/CBR files and emits existing Hermes fingerprints. It excludes the target book ID and archive SHA-256, ignores unverified entries and never writes archives, databases or mappings. The exact setup commands and manifest shape are documented in `docs/OMNIBUS-ANALYSIS.md`.

Young Avengers reference coverage remains **0/42**. No real-reference validation was run; OCR-only/collection-wide results remain 23 correct probable, 8 ambiguous and 11 unmatched. Phase 3 remains gated pending explicit provider credentials/terms approval or an independently verified local standalone manifest.

| Source | Young Avengers identities with usable independent references | Status |
|---|---:|---|
| OCR/catalog/contents | 30/42 any expected proposal; 23/42 accepted probable | Existing Phase 2C baseline |
| Local standalone fingerprints | 0/42 | No verified local manifest available |
| Metron hashes | 0/42 | Disabled; no credentials or requests |
| Combined resolution | Not measurable | Awaiting independent references |

## Phase 2G validation handoff

The owner's configured PowerShell session is not available to this process, and the API token was not inspected. No Metron request was made. `cmd/metron-reference-query` is ready for an authorized local run using a credential-free 42-page ImageHash manifest and a reviewed Metron `gcd_id` to existing-Hermes-ID map. Results must be joined to the SHA-256-bound OCR artifact by page and reviewed; no mapping is persisted. Exact commands are in `docs/OMNIBUS-ANALYSIS.md`. Until that command is run, reference coverage and cold/warm timings remain unmeasured and Phase 3 remains gated.

The requested files now exist at `backend/.validation-node/young-avengers-phash.json` (42 unique anchor pages, 42 valid 16-hex hashes) and `backend/.validation-node/young-avengers-gcd-map.json` (`{}`). The phash values were generated by a local ImageHash-4.3.2-compatible implementation after native CBR extraction; the ImageHash wheel was not downloaded. The empty GCD map is deliberate: no verified local GCD identities were available and no mappings were fabricated. Archive fingerprint consistency was confirmed against SHA-256 `F62244F963A1BF2AD2B44BAEB9D11992A210B0B775602B253B2394B649924DE2`.
