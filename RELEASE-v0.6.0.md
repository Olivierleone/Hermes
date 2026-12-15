# Hermes v0.6.0 — Your private universe

**Authentication · Multiverse · Cinematic timelines · Standalone deployment**

Hermes is a free, self-hosted comic and manga library designed to run on ordinary hardware. This release expands the reading experience while keeping archive access bounded and local.

## What's new

### Multiverse Atlas

![Multiverse Atlas](docs/screenshots/multiverse.webp)

Explore alternate realities through interactive planetary layouts, sourced descriptions and associated characters. Decorative planet positions do not establish canonical relationships. Personal character portraits are not bundled.

### Cinematic timeline

![Branching chronology](docs/screenshots/chronology.webp)

Expand connected realities, navigate story placements and use the timeline minimap. Personal reading journeys and collected-edition navigation help connect the catalog with your reading. Inferred or unverified locations remain reviewable rather than asserted as exact boundaries.

### Authentication and personal accounts

![Hermes login](docs/screenshots/login.webp)

Administrator and reader roles, per-account progress, preferences, avatars and session management. The optional remembered-cover mosaic is browser-local and can be disabled and forgotten. It may remain visible after logout if enabled.

### Reader and archive engine

- Decoded image replacement keeps the previous page visible while the next page is prepared.
- Bounded nearby-page caching and prefetching; initial loading remains visible.
- Hardened filesystem authorization, archive limits and cached identity validation.
- Optional ZIP64 end-record compatibility, including a previously rejected 3.39 GB omnibus.

### Optional metadata and recognition

Metron integration supports protected stored credentials. Experimental omnibus recognition combines native image features, optional OCR, artwork matching and review-only proposals. It is not a guarantee of correct issue identity or exact boundaries. External accounts and OCR are not required for ordinary reading.

### Standalone deployment

The Linux x86-64 RC4 executable embeds the production React frontend. No separate Vite or Node.js server is required at runtime. SQLite remains embedded. See the [main README](README.md) for build instructions and [authentication guide](docs/AUTHENTICATION.md) for administrator setup, exact origins and HTTPS configuration.

## Observed performance

| Measurement | Result |
| --- | ---: |
| RC4 executable | 23.87 MiB |
| RC3 current RSS | 53.2 MiB |
| RC3 peak RSS | 84.1 MiB |
| RC3 swap | 0 MiB |
| RC3 sampled successful page requests | 2.01–60.89 ms |
| Decorative public asset reduction during consolidation | 71.95% |

RC3 memory and timings are short-session observations on the development NAS; browser and separate OCR memory are excluded. RC4 size is measured separately. These are not minimum hardware requirements or cold-storage guarantees.

## Validation

- 183/183 frontend tests passed, with type checking and production build.
- Backend regression and static checks passed for RC3.
- Optional ZIP64 regression cases passed; previously rejected omnibus opened successfully.
- Gitleaks reported no detected secrets in 17 commits during the consolidation audit.
- Dependency scans reported no findings at the time of testing.
- RC3 standalone deployment, embedded JavaScript and CSP verified; RC4 compiled and uploaded.

Final publication checks must be completed on the release source. Security scans are not comprehensive security assessments.

## Upgrade notes

Create a consistent SQLite backup before upgrading and preserve the integration encryption key separately if stored credentials are used. Stop other writers before starting a new server instance. First administrator setup migrates legacy reading progress. Do not expose private HTTP mode through public port forwarding; use HTTPS for untrusted networks.

## Known limitations

Dedicated low-end hardware tests and Linux OCR inference validation remain outstanding. Omnibus recognition is experimental. Solid RAR archives can require sequential decompression. PDF, EPUB, native mobile applications and automatic translation are not supported release features. Browser rendering latency depends on the client, network and image size.

## License and artwork

Hermes software is MIT licensed. Applicable third-party software notices must accompany binary distributions. Decorative timeline and multiverse artwork is retained; personal character portraits and comic archives are not bundled. The screenshots depict a development library and require appropriate artwork permissions before public distribution.

[Main README](README.md) · [Authentication](docs/AUTHENTICATION.md) · [Previous release](RELEASE-v0.5.0.md)
