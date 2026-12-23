<div align="center">

# ⚡ H E R M E S

**Your collection. Infinite worlds.**

[**v0.7.0 — The Showcase Update**](RELEASE-v0.7.0.md)

A fast, self-hosted comic and manga library built for your own hardware.

![Version](https://img.shields.io/badge/HERMES-v0.7.0-F5C344?style=for-the-badge&labelColor=17171B)
![Go](https://img.shields.io/badge/Go-Backend-00ADD8?style=for-the-badge&logo=go&logoColor=white&labelColor=17171B)
![React](https://img.shields.io/badge/React-Frontend-61DAFB?style=for-the-badge&logo=react&logoColor=white&labelColor=17171B)
![SQLite](https://img.shields.io/badge/SQLite-Database-003B57?style=for-the-badge&labelColor=17171B)
![Docker](https://img.shields.io/badge/Docker-AMD64%20%7C%20ARM64-2496ED?style=for-the-badge&logo=docker&logoColor=white&labelColor=17171B)

[Features](#features) · [Screenshots](#screenshots) · [Docker](#docker) · [Performance](#performance) · [Getting started](#getting-started) · [Release notes](RELEASE-v0.7.0.md)

*No subscription. No ads. No required cloud account.*

</div>

Hermes started with a simple problem: opening a comic stored on a NAS should not require waiting for the entire archive to be extracted. From a small manga volume to a multi-gigabyte omnibus, Hermes is designed to spend its time displaying pages, not preparing files you may never read.

Built with Go, SQLite, React and TypeScript, Hermes works with existing media directories and is designed with mechanical hard drives in mind.

## What's new in v0.7.0

- **Hermes Showcase:** an interactive 3D book presentation, generated spine and back artwork, original cover selection, uploads and a crop editor.
- **Collections:** a dedicated omnibus and collected-edition workspace, global pagination, publisher and reading-status filters, issue covers and manual corrections.
- **Reader:** refined zoom, Fit Height, touch gestures, vertical scrolling, progress saving and recovery from navigation changes.
- **Reading Universe:** expanded reality discovery, persistent atlas navigation, optional collection statistics, character and lore exploration, chronology and reading-order presentation.
- **Docker:** compact Alpine-based Linux AMD64 and ARM64 images, Compose configuration, administrator CLI, persistent storage, read-only media mounts and automated container publication workflow.
- **Security:** updated Go toolchain, local imaging security backport, non-root containers and expanded authentication, archive and API regression coverage.
- **Experimental recognition:** resumable omnibus analysis, automatic cover candidates and metadata-driven character intelligence. These are works in progress, not guaranteed automatic identification.

Read the [complete release notes](RELEASE-v0.7.0.md) for the fixes, technical changes, validation and known limitations.

## Screenshots

### Series
Browse comic and manga series with covers, publisher labels, book counts and reading progress.

![Series workspace](docs/screenshots/v0.7.0/series.webp)

### Collections
Explore collected editions and omnibuses separately from ordinary series, with search, filters and progress indicators.

![Collections workspace](docs/screenshots/v0.7.0/collections.webp)

### Inside an omnibus
Explore original issue covers and contained publications without splitting or modifying the source archive. Recognized covers do not establish verified issue boundaries; unknown page locations remain unresolved.

![Collection issue navigation](docs/screenshots/v0.7.0/collection-details.webp)

### Hermes Showcase — front
Rotate, zoom and inspect a virtual hardcover, including front artwork, an estimated book thickness and a generated spine when original spine artwork is unavailable.

![Interactive 3D front cover](docs/screenshots/v0.7.0/showcase-front.webp)

### Hermes Showcase — back
Inspect original back artwork when available. Automatic artwork detection is experimental; manual selection remains available.

![Interactive 3D back cover](docs/screenshots/v0.7.0/showcase-back.webp)

### Showcase artwork editor
Select an archive page or upload an image, adjust framing or wraparound artwork and preview individual surfaces without changing the archive or library cover.

![Showcase artwork editor](docs/screenshots/v0.7.0/showcase-editor.webp)

### Original-quality reader
Read CBZ and CBR files in a distraction-free interface with page navigation, zoom, Fit Height, fullscreen and saved progress.

![Hermes reader](docs/screenshots/v0.7.0/reader.webp)

### Multiverse Atlas
Explore alternate realities through an interactive planetary map. Planet positions are illustrative, not canonical spatial relationships.

![Multiverse Atlas](docs/screenshots/v0.7.0/multiverse.webp)

### Reality Explorer
Inspect available world history, lore, encyclopedia sources and character associations.

<img src="docs/screenshots/v0.7.0/reality-explorer.webp" alt="Reality Explorer panel" width="328">

### Branching chronology
Explore connected realities, story placements and story details with expandable branches. Unmatched stories and unresolved locations remain visibly identified.

![Branching chronology](docs/screenshots/v0.7.0/chronology.webp)

### Reading orders
Discover curated reading sequences and local suggestions, match entries against the collection and continue reading available books. Reading orders are not verified fictional dates.

![Curated reading orders](docs/screenshots/v0.7.0/reading-orders.webp)

<details>
<summary>More screenshots — library, login and themes</summary>

![Library overview](docs/screenshots/library.webp)
![Reading Universe](docs/screenshots/universes.webp)
![Login](docs/screenshots/login.webp)
![Theme settings](docs/screenshots/themes.webp)

| Comic Paper | Cyberpunk |
| :---: | :---: |
| <img src="docs/screenshots/theme-comic-paper.webp" alt="Comic Paper theme" width="100%"> | <img src="docs/screenshots/theme-cyberpunk.webp" alt="Cyberpunk theme" width="100%"> |

</details>

Screenshots illustrate a development library. Comic artwork and other third-party content belong to their respective rights holders. Hermes does not distribute comic archives or private metadata databases.

## Features

### Library & reading

- Separate or combined comic and manga libraries, search, filters and incremental scanning.
- Series grouping and dedicated globally paginated collections, with publisher and reading-status filters.
- Direct CBZ and CBR reading, including multi-gigabyte omnibuses.
- Single-page, double-page and vertical layouts, manga reading direction, nearby-page prefetching, zoom, fullscreen and Fit Height.
- Saved reading progress, Continue Reading and account-specific favourites.
- Persistent library scroll position and navigation preferences.

### Showcase & collected editions

- Interactive 3D book presentation with front, spine, back and page-edge views, zoom, fullscreen, museum mode and automatic rotation.
- Authentic archive artwork and uploaded originals; generated presentation surfaces when artwork is missing.
- Custom cropping, wraparound jacket controls, previews and persistent manual corrections.
- Issue cover browsing, confirmed editions and navigation to verified issue locations.
- Original files remain in place; presentation artwork and metadata are kept separately.

### Multiverse & timelines

- Interactive planetary atlas, global reality search, persistent viewport and optional ownership statistics.
- Reality Explorer, lore and documented character associations where available.
- Branching timelines, story inspection, curated and suggested reading orders, CBL import and reading journeys.
- Matched and unmatched story/issue states remain distinct; uncertain chronology is not represented as verified.

### Accounts & personalization

- Administrator and reader accounts with independent reading progress and preferences.
- Avatars, optional browser-local login cover mosaics, built-in themes and custom franchise and series artwork.
- Automatic cover generation with reader priority and pause, resume and retry controls.

### Metadata & experimental intelligence

- Offline metadata, synopses, lore and catalog support; optional Metron integration with encrypted stored credentials.
- **Omnibus and issue recognition — WIP:** native artwork comparison, optional OCR, numbered sequences, resumable collection recovery, contextual evidence and reviewable candidates. Coverage and accuracy vary.
- **Automatic showcase artwork detection — WIP:** explicit archive metadata, filenames and optional visual/OCR evidence; ambiguous or unsupported cases may show a generated surface instead.
- **Character/face recognition — prototype:** metadata-driven identity matching and character directory with experimental indexing and portrait infrastructure. Reliable face recognition across comic pages is not a supported release feature. Character indexing can be disabled.
- The standard Docker image does not include Python, RapidOCR, GPU inference or private metadata datasets. Optional OCR requires its own configured runtime.

### Performance & architecture

- On-demand original page delivery without permanent full-archive extraction.
- Persistent RAR indexes, shared archive metadata, bounded caching and decoder fallback.
- Hardened ZIP/RAR access, including ZIP64 compatibility, with reading prioritized over background work.
- Standalone Go server with the React frontend embedded; no separate frontend or database service required.

See [Architecture](ARCHITECTURE.md), [Performance](PERFORMANCE.md) and the [release notes](RELEASE-v0.7.0.md).

## Docker

Hermes v0.7.0 introduces Docker support for Linux AMD64 and ARM64. Use Docker Compose on a compatible NAS or desktop installation. Follow [the Docker installation guide](docs/DOCKER.md) for the full configuration, initial administrator setup, backups, upgrades and troubleshooting.

The release workflow builds images for GitHub Container Registry at `ghcr.io/olivierleone/hermes`. Registry publication is currently disabled pending final distribution review. The version tag is `v0.7.0`; use `latest` for the current stable release once its image has been published. Pin a version for controlled upgrades. The public package and manifest must be available before a registry pull can succeed.

Download `compose.yaml` from the repository and create a local `.env` beside it:

```dotenv
HERMES_IMAGE=ghcr.io/olivierleone/hermes:v0.7.0
HERMES_BIND_IP=127.0.0.1
HERMES_PORT=8101
HERMES_PUBLIC_ORIGIN=http://127.0.0.1:8101
HERMES_PRIVATE_HTTP=1
HERMES_COMICS_DIR=/absolute/path/to/comics
HERMES_CHARACTER_INDEX=0
```

Replace the comics path with your actual existing directory. Perform the administrator setup described in the Docker guide before signing in. Then start and check the service:

```sh
docker compose pull
docker compose up -d
docker compose ps
```

Open `http://127.0.0.1:8101`. In Hermes, configure the library directory as `/comics`, not the host's path, then scan.

The default example is loopback-only. For a trusted NAS LAN, configure the bind address and exact browser origin together, use firewall restrictions and never expose private HTTP through public port forwarding. HTTPS is recommended for untrusted networks; follow the authentication guide for proxy configuration.

The image runs as UID/GID 1000, with a writable named volume at `/data` and a read-only media bind mount at `/comics`. Preserve your database and encryption key across upgrades. Do not use `docker compose down -v` unless you explicitly intend to remove persistent data. For source builds, use the separate `compose.dev.yaml` override.

## Performance

### v0.7.0 — development release validation

| Measurement | Observed result |
| --- | ---: |
| Embedded Linux AMD64 server binary | 17.72 MiB |
| Native NAS process resident memory snapshot | 54.53 MiB |
| Docker image reported disk usage (AMD64) | 43.7 MB |
| Docker image reported disk usage (ARM64) | 42.7 MB |
| Fresh AMD64 container memory snapshot | 29.62 MiB |
| Frontend tests | 719/719 |
| Manual NAS regression checks | 12/12 |

The development NAS held 2,334 registered books. The earlier approximately ten-second first-open delay was no longer reproduced during the manual Dev15 check. Memory and latency observations are workload-specific, exclude separate browser/OCR processes for native measurements, and are not minimum hardware specifications. ARM64 startup was validated under emulation; native ARM64 performance has not been measured.

The earlier Debian-based AMD64 image reported 118 MB disk usage; the final local Alpine image reported 43.7 MB, approximately 63% smaller. This is Docker's reported disk usage, not a registry-download measurement.


### v0.6.0 — standalone release candidates

| Measurement | Observed result |
| --- | ---: |
| RC4 Linux x86-64 executable | 23.87 MiB |
| RC3 resident memory snapshot | 53.2 MiB |
| RC3 observed peak RSS | 84.1 MiB |
| RC3 swap | 0 MiB |
| RC3 sampled page delivery | 2.01–60.89 ms |
| Frontend tests | 183/183 |

RC3 measurements are from a short NAS session, exclude browser and OCR memory, and do not establish minimum hardware requirements. Historical benchmarks below are retained for comparison, not directly comparable workloads.


### v0.6.0 — recognition and consolidation

| Improvement | Observed result |
| --- | ---: |
| Native scan, 899-page CBZ, 1 vs. 8 workers | 71.487 → 14.013 s (5.10×) |
| Synthetic native feature extraction, 100 pages | ~233 → 98.51 ms (2.37×) |
| Synthetic feature allocation count | ~3.94 million → 4,658 (99.88% fewer) |
| Decorative public assets during consolidation | 7.38 → 2.07 MiB (~71.95% reduction) |

The scanning and feature benchmarks were measured on the development desktop, not the NAS; they do not measure end-to-end OCR or reader latency. One worker remains the default. Experimental recognition results, benchmark caveats and security changes are documented in [The Multiverse Update release notes](RELEASE-v0.6.0.md).

### v0.5.0 — archive engine

| Operation | Observed latency |
| --- | ---: |
| Small CBR index creation | **0.720 ms** |
| Small CBR index restoration | **0.679 ms** |
| 3.09 GiB CBR index restoration | **10.867 ms** |
| Small CBR metadata + first page | **10.866 ms** |
| 3.09 GiB CBR metadata + first page | **74.705 ms** |
| 3.01 GiB CBZ metadata + first page | **30.406 ms** |

The final HTTP benchmark completed 39/39 requests. A mixed-reader benchmark completed 180/180 requests across large CBR, small CBR and large CBZ archives. Persistent indexes covered 1,091 of 1,119 CBR-named archives, using approximately 53 MiB of storage. Index restoration avoids expensive repeated header traversal; warm ordinary scans can still be faster than restoration.

<details>
<summary><b>Concurrent reader benchmark</b></summary>

| Archive | Sequential mean | Three concurrent readers mean |
| --- | ---: | ---: |
| Large CBR | 85.61 ms | 96.03 ms |
| Small CBR | 7.90 ms | 13.74 ms |
| Large CBZ | 36.19 ms | 40.78 ms |

The archives were already open. These measurements test concurrent page delivery, not cold initialization.

</details>

See [v0.5.0 release notes](RELEASE-v0.5.0.md) for the complete benchmark methodology, validation and engine changes.

### Historical v0.4.0 benchmarks

Hermes is developed and tested on a NAS with mechanical hard drives. An SSD is not required to use the reader or generate covers.

The following measurements were recorded during v0.4.0 development on a UGREEN NAS with an Intel Pentium Gold 8505, six logical CPUs and approximately 31 GiB of RAM. Media, database and cover storage were on HDDs.

| Operation | Observed result |
| --- | ---: |
| Incremental scan of 1,959 unchanged comics | 28 ms |
| Fresh generation of 374 manga covers | 19 seconds |
| Manga cover generation throughput | 19.68 covers/s |
| Manga covers successfully generated | 374 / 374 |
| Full comic cover generation benchmark | 1,959 of 1,960 completed in approximately 158 seconds |
| Sequential page requests, 5.25 GiB CBZ, idle server | 19.54 ms average |
| Sequential page requests with six background workers enabled | 26.11 ms average |
| Server process RSS during six-worker cover generation | Approximately 88.5 MiB |

The comic cover benchmark encountered one archive that could not be read. The subsequent manga import completed without a failed cover job. The manga benchmark used six background workers and the optional Turbo JPEG decoder; its elapsed time is measured from the first job's start to the last job's completion, using whole-second timestamps.

Page timings are local HTTP measurements, not browser click-to-render timings. The two reader runs used different pacing, and reader priority intentionally defers new background work. The RSS measurement is a single process snapshot and excludes separate decoder subprocesses. Operating-system caches were not flushed. These figures describe observed workloads, not guaranteed performance on every collection or machine.

Archive structure matters too. CBZ and non-solid CBR files generally allow more direct page access, whereas solid RAR archives may require sequential decompression. Hermes does not extract an entire archive to a permanent directory just to display a page.

## Getting started

See the [installation guide](INSTALL.md) for setup, configuration and backups. For containers, see the dedicated Docker guide above. Fresh-install testing of the downloadable native release package remains outstanding.

Hermes v0.7.0 supports a standalone executable with the production web interface embedded. Node.js is required to build the frontend, not to run the resulting server.

Before starting, follow [Authentication and accounts](docs/AUTHENTICATION.md) to back up an existing database, create the first administrator locally and configure the exact public origin. HTTPS is the default; explicit private-network HTTP is available for trusted LANs only.

### Build the standalone server (Linux)

```sh
(cd frontend && npm ci && npm run build)
mkdir -p backend/cmd/library/webdist
# Clear only generated webdist assets before copying the fresh build.
find backend/cmd/library/webdist -mindepth 1 -maxdepth 1 -exec rm -rf -- {} +
cp -a frontend/dist/. backend/cmd/library/webdist/
(cd backend && CGO_ENABLED=0 go build -tags hermes_web -trimpath -o hermes-server ./cmd/library)
(cd backend && CGO_ENABLED=0 go build -trimpath -o hermes-admin ./cmd/admin)
```

Use a clean generated `webdist` directory and verify no user artwork is present in the frontend build. See the authentication guide for setup and startup configuration.

### Separate development frontend

The following instructions are for development, not public deployment. Configure authentication and the exact development origin before starting either process.

### Requirements

- Go, using the version required by `backend/go.mod`.
- Node.js and npm (development has been tested with Node.js 22).
- A directory containing CBZ or CBR files, readable by the backend process.
- Writable locations for the SQLite database and cover cache.

SQLite is provided through a pure-Go driver. A separate database server is not required. The optional Turbo JPEG decoder is not required for normal operation.

### 1. Build and start the backend

From the repository root, on Linux:

```sh
cd backend
go build -o hermes-server ./cmd/library
export HERMES_PUBLIC_ORIGIN=http://127.0.0.1:5173 HERMES_DEV_HTTP=1
mkdir -p ./data ./cache

HERMES_ADDR=127.0.0.1:8099 \
HERMES_ALLOWED_ROOTS=/path/to/comics:/path/to/manga \
HERMES_CACHE_DIR="$PWD/cache" \
./hermes-server "$PWD/data/hermes.db"
```

Replace the example media paths with existing absolute directories on the machine running Hermes. The database schema is initialized automatically; first administrator setup is a separate required step.

On Windows, using PowerShell:

```powershell
cd backend
go build -o hermes-server.exe ./cmd/library
New-Item -ItemType Directory -Force data, cache | Out-Null

$env:HERMES_PUBLIC_ORIGIN = "http://127.0.0.1:5173"
$env:HERMES_DEV_HTTP = "1"
$env:HERMES_ADDR = "127.0.0.1:8099"
$env:HERMES_ALLOWED_ROOTS = "D:\Comics;D:\Manga"
$env:HERMES_CACHE_DIR = "$PWD\cache"
.\hermes-server.exe "$PWD\data\hermes.db"
```

### 2. Start the web interface

Open another terminal from the repository root:

```sh
cd frontend
npm ci
npm run dev
```

Open the local URL printed by Vite (use `http://127.0.0.1:5173` to match the configured origin) in your browser. The development frontend proxies API requests to the backend at `http://localhost:8099` by default.

If the backend is running on another trusted machine, set `HERMES_BACKEND_URL` before starting Vite. For example:

```sh
HERMES_BACKEND_URL=http://nas-hostname:8099 npm run dev
```

In PowerShell:

```powershell
$env:HERMES_BACKEND_URL = "http://nas-hostname:8099"
npm.cmd run dev
```

A remote backend must listen on a reachable private interface, and access should be restricted to trusted clients.

### 3. Configure your libraries

1. Open **Settings → Libraries**.
2. Configure the default Comics library with the absolute comics directory on the backend machine.
3. Scan the library.
4. Add any additional libraries, choose their types and scan them individually.
5. Open **Settings → Cover Generation** to monitor background work.

The media paths are server-side paths, not paths on the computer running the browser. Each library must have a distinct, approved root directory. Overlapping roots are rejected, and a configured root cannot currently be relocated through the interface.

## Configuration

Backend configuration is provided through environment variables. The SQLite database filename is passed as the server's command-line argument.

| Variable | Default | Purpose |
| --- | --- | --- |
| `HERMES_ADDR` | `0.0.0.0:8099` | HTTP listen address. Set explicitly to a private interface or loopback. |
| `HERMES_ALLOWED_ROOTS` | None | Approved media roots. Separate paths with `:` on Linux or `;` on Windows. Required for library configuration and scanning. |
| `HERMES_CACHE_DIR` | Temporary Hermes cache directory | Cover cache location. Set an explicit persistent directory for regular use. |
| `HERMES_RAR_INDEX_DIR` | Unset (persistent indexing disabled) | Optional persistent RAR index directory; use a private directory owned by the backend user (mode `0700` on Linux). |
| `HERMES_BACKGROUND_WORKERS` | `2` | Background generation workers, from 1 to 8. |
| `HERMES_COVER_WORKERS` | `4` | Maximum concurrent thumbnail generation operations, from 1 to 8. |
| `HERMES_COVER_DECODER` | Native Go decoder | Set to `turbo` to opt into the external JPEG decoder. |

The frontend development server also accepts `HERMES_BACKEND_URL` (default `http://localhost:8099`).

Two background workers are a sensible starting point. Increase the count gradually on more capable hardware. Higher concurrency is not necessarily faster on a busy mechanical disk.

For Turbo JPEG decoding, `djpeg` must be available on the backend machine's `PATH` with the supported options. Hermes falls back to the native decoder when the optional decoder cannot process an image. Cover dimensions and output quality settings remain the same.

## Security and storage

**Hermes requires authentication and supports administrator/reader accounts.** Follow [local administrator setup and HTTPS configuration](docs/AUTHENTICATION.md) before using it. Keep access restricted; HTTPS reverse-proxy configurations require independent validation. The v0.5.0 release had no built-in authentication. Explicitly configure the backend listen address and protect it behind the intended HTTPS boundary.

Run the backend as an unprivileged user. Give it read access to your media and write access only to the database and cache locations it needs. Library root validation is an additional safeguard, not a substitute for operating-system permissions or trusted filesystem ownership.

Keep the database on persistent storage. It contains reading progress, registered libraries and generation jobs. Use a consistent SQLite backup before upgrading, and do not run multiple server instances against the same database. Cover files can be regenerated from the source archives if needed. Persistent RAR indexes and retry records are disposable cache metadata; interrupted writes may require rebuilding them. Do not treat them as database backups.

## Development

```text
backend/
  cmd/library/       HTTP library server
  cmd/covers/        Standalone cover generation utility
  internal/api/      HTTP endpoints
  internal/archive/  CBZ and CBR access
  internal/cache/    Archive cache
  internal/database/ SQLite metadata and job persistence
  internal/scanner/  Library discovery
  internal/thumbnail/ Cover decoding and generation
  internal/coverqueue/ Background generation and scheduling
  internal/metadataqueue/ Background metadata and RAR indexing
  third_party/rardecode/ Local RAR decoder extension
  third_party/imaging/ Patched image-processing dependency

frontend/
  src/components/    Reusable interface components
  src/pages/         Library, settings and reader views
  src/hooks/         React hooks
  src/lib/           API client and shared utilities
```

Run backend tests and static checks:

```sh
cd backend
go test ./... -count=1
go vet ./...
```

Run frontend checks:

```sh
cd frontend
npm ci
npm run test
npx tsc --noEmit
npm run build
```

### Historical v0.5.0 validation

| Check | Result |
| --- | --- |
| Frontend tests | 153/153 |
| Backend and local decoder regression | Passed |
| Final HTTP and mixed-reader benchmarks | 219/219 |
| Sampled page SHA-256 comparisons | 102/102 |
| Database integrity checks | 11/11 |
| npm audit and govulncheck | No vulnerabilities reported |
| Browser smoke test | User-confirmed pass |

Dependency scans are not comprehensive security assessments. The race detector was not run in the final Windows regression environment. The development backend was deployed and validated on Linux x86-64; production deployment is separate.

Changes should preserve reading progress, archive integrity and responsive page delivery. Performance changes should be measured against comparable workloads before making speed claims. Keep platform-specific filesystem behavior in mind, and document new public functions and non-obvious implementation choices.

## Current limitations

- Omnibus recognition, automatic artwork detection and character/face recognition remain experimental; manual review and correction are important.
- OCR is optional; standard containers do not bundle an OCR runtime. Native low-end hardware and Docker OCR validation are still incomplete.
- Native ARM64 performance, complete ARM64 reader workflows and NAS-specific Docker installations have not yet been fully validated.
- Some solid, encrypted or multivolume RAR archives require decoder fallback; the fastest indexed access is not available for every archive.
- PDF and EPUB reading, native mobile applications, OPDS, automatic library watching and server-side translation are not supported release features.
- Complete ComicInfo.xml integration and exhaustive chronology/character coverage remain incomplete.
- Resetting showcase artwork may still use a browser-native confirmation; interface refinement is planned.

## Roadmap

The next development cycle (v0.8.0) is intended to focus on the Multiverse Atlas and interface redesign, recognition accuracy and usability, character intelligence, and memory/resource optimization. Optional GPU acceleration should remain optional, with ordinary mid-range hardware as the primary target. OPDS, mobile web improvements and translation remain longer-term goals. Scope and sequencing may change.

## Project philosophy

Hermes is intended to remain free and open source. Core features should not require a paid tier, external account or mandatory cloud service. Optional acceleration should improve the experience without making specialized hardware a requirement.


## Third-party software

Hermes includes a modified local copy of [rardecode v2.4.5](https://github.com/nwaples/rardecode). See its [original license](backend/third_party/rardecode/LICENSE) and [Hermes modifications](backend/third_party/rardecode/HERMES.md). Hermes also includes a locally patched copy of [imaging v1.6.2](https://github.com/disintegration/imaging); see its [MIT license](backend/third_party/imaging/LICENSE) and [security backport notes](backend/third_party/imaging/HERMES-PATCH.md). See [LICENSE](LICENSE) for the Hermes project license. Binary and container distributions must include applicable third-party notices.

---

<div align="center">

**⚡ H E R M E S**

Built for speed. Designed for readers.

Independent. Free. Self-hosted.

</div>
