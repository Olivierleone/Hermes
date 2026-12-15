# Hermes v0.6.0

Hermes is an independent, free, self-hosted comic and manga library.

## Highlights

- Standalone Go executable with an embedded production web interface.
- Administrator and reader accounts with authenticated sessions.
- Account-specific reading progress and preferences.
- Hardened archive access and filesystem authorization.
- Bounded ZIP directory and archive entry processing.
- Standard and optional ZIP64 compatibility.
- Seamless decoded image replacement during reader navigation.
- Optional Metron integration with protected stored credentials.
- Experimental resumable omnibus recognition and artwork matching.
- Removal of unused code, duplicate implementations and unused frontend assets.

## Performance

Production release candidate measurements on the development NAS:

- Standalone Linux x86-64 executable: 23.89 MiB.
- Resident memory snapshot: 53.2 MiB.
- Observed peak resident memory: 84.1 MiB.
- Swap usage: zero.
- Sampled successful page requests: 2.01-60.89 ms.
- Public frontend asset reduction during consolidation: 71.95%.

These are observed development workloads, not guaranteed performance on other hardware.

## Validation

- 183 frontend tests passed.
- Backend regression and static validation passed.
- Embedded frontend build and deployment verified.
- Six optional ZIP64 regression cases passed.
- A previously rejected 3.39 GB ZIP64 omnibus opened successfully.
- Gitleaks reported no detected secrets in 17 scanned commits.
- Dependency vulnerability scans reported no known findings at the time of testing.

## Upgrading

Create a consistent SQLite backup before upgrading.
Preserve the integration encryption key separately when stored credentials are used.

Read docs/AUTHENTICATION.md before configuring access.
Use HTTPS for access beyond a trusted local network.

The production frontend can be embedded by compiling with the hermes_web build tag
after copying the production frontend into backend/cmd/library/webdist.

## Known limitations

- Dedicated low-end hardware testing remains outstanding.
- Linux OCR installation and inference require additional validation.
- Omnibus recognition and inferred issue boundaries remain experimental.
- Solid RAR archives may require additional sequential decompression.
- Browser rendering time depends on the client, network and image dimensions.
- PDF, EPUB, native mobile applications and automatic translation are not supported release features.

## Distribution

Review applicable software licenses and artwork permissions before distributing
source archives or binaries. User comic collections are not part of Hermes.

## Previous release

See RELEASE-v0.5.0.md for historical archive engine benchmarks.
