<div align="center">

# ⚡ H E R M E S


**Your collection. Infinite worlds.**

A fast, self-hosted comic and manga library built for your own hardware.

![Version](https://img.shields.io/badge/HERMES-v0.6.0-F5C344?style=for-the-badge&labelColor=17171B)
![Go](https://img.shields.io/badge/Go-Backend-00ADD8?style=for-the-badge&logo=go&logoColor=white&labelColor=17171B)
![React](https://img.shields.io/badge/React-Frontend-61DAFB?style=for-the-badge&logo=react&labelColor=17171B)
![SQLite](https://img.shields.io/badge/SQLite-Database-003B57?style=for-the-badge&logo=sqlite&logoColor=white&labelColor=17171B)

![Self hosted](https://img.shields.io/badge/Self--hosted-Local-F5C344?style=flat-square)
![Frontend tests](https://img.shields.io/badge/Frontend_tests-183%2F183-2EA043?style=flat-square)
![HTTP benchmark](https://img.shields.io/badge/HTTP_benchmark-219%2F219-2EA043?style=flat-square)

[Features](#features) · [Screenshots](#screenshots) · [Performance](#performance) · [Getting started](#getting-started) · [Configuration](#configuration) · [Release notes](RELEASE-v0.6.0.md)

<img src="docs/screenshots/library.webp" alt="Hermes black-and-gold library with comic covers and search filters" width="100%">

*No subscription. No ads. No required cloud account.*

</div>

---

Hermes started with a simple problem: opening a comic stored on a NAS should not require waiting for the entire archive to be extracted. From a small manga volume to a multi-gigabyte omnibus, Hermes is designed to spend its time displaying pages, not preparing files you may never read.

Built with Go, SQLite, React and TypeScript, Hermes works with existing media directories and is designed with mechanical hard drives in mind.

## At a glance

| Small CBR opening | Large CBR opening | Startup RSS | Persistent RAR indexes |
| :---: | :---: | :---: | :---: |
| **10.87 ms** | **74.71 ms** | **28.13 MiB** | **97.50%** |
| Metadata + first page | 3.09 GiB, metadata + first page | Backend process | 1,091 of 1,119 CBR-named files |

Measured on the development NAS; not guaranteed cold-storage or browser-render latency.

## Screenshots

### Your collection, organized

The library above brings comics and manga together with cover browsing, search, format filters and reading progress.

### Reading Universe

Explore franchises, connected stories and alternate realities across your collection.

![Reading Universe dashboard](docs/screenshots/universes.webp)

### Interactive chronology

Explore story placements in fictional timelines, inspect story details and jump into matched collected editions. Unverified issue locations remain explicitly unverified.

![Marvel 2099 chronology and story inspector](docs/screenshots/chronology.webp)

### Original-quality reading

Read directly from CBZ and CBR archives with flexible page layouts, zoom, fullscreen and saved progress.

![Hermes reader displaying a Spider-Man 2099 cover](docs/screenshots/reader.webp)

### Make Hermes your own

Choose from built-in themes, including the classic black-and-gold Hermes appearance, dark OLED-friendly palettes and vintage comic styling.

![Hermes appearance settings and theme gallery](docs/screenshots/themes.webp)

| Comic Paper | Cyberpunk |
| :---: | :---: |
| <img src="docs/screenshots/theme-comic-paper.webp" alt="Comic Paper theme" width="100%"> | <img src="docs/screenshots/theme-cyberpunk.webp" alt="Cyberpunk theme" width="100%"> |

Screenshots show a development library. Comic artwork belongs to its respective rights holders; no comic archives or private metadata databases are distributed with Hermes.

---

## Features

| 📚 Library & organization | 📖 Reading experience |
| :--- | :--- |
| Separate comic and manga libraries with a combined view | CBZ and CBR support, including multi-gigabyte archives |
| Incremental discovery of new, modified, missing and restored books | Single-page, double-page and vertical scrolling layouts |
| Search, format filters, reading-status filters and pagination | Left-to-right and right-to-left reading directions |
| Continue reading, recently added books and saved progress | Fit-to-width, fit-to-height, zoom and fullscreen |
| In-memory caching of recently visited library queries | Cover-first spreads and automatic landscape-page handling |
| Existing archives remain in place | On-demand page access and nearby-page prefetching |

| 🌌 Universes & metadata | 🎨 Covers & personalization |
| :--- | :--- |
| Franchise, series and continuity exploration | Built-in themes, including OLED-friendly and vintage styles |
| Interactive chronology graphs and story connections | Custom franchise and series artwork |
| Curated and automatically generated reading orders | Persistent background cover generation |
| Individual issue and collected edition matching | Visible missing covers prioritized |
| Verified issue locations where available | Pause, resume and retry cover jobs from Settings |
| Offline metadata, synopses, editing and manual timelines | Responsive navigation for smaller screens |

### ⚡ Performance-first archive engine

| Capability | Benefit |
| :--- | :--- |
| Persistent RAR indexing | Avoids repeated header traversal for compatible single-volume, non-solid, unencrypted archives |
| Automatic index preparation | Incremental background indexing with persistent retry tracking |
| Shared archive indexes | Reuses metadata for page-order and metadata inspection |
| Independent archive initialization | Reduces blocking between readers |
| Atomic cache publication | Efficient publication of disposable index metadata |
| Original page streaming | No permanent extraction or conversion; decoder checksum verification retained |
| Decoder fallback | Unsupported indexes retain the original decoder path |

<details>
<summary><b>Cover generation and image quality</b></summary>

- Automatic cover scheduling after library scans.
- Reader activity takes priority over new background cover jobs.
- Covers generated at up to 600 pixels wide using Lanczos resizing and JPEG quality 95.
- Optional libjpeg-turbo decoder, with native Go decoding as the default and fallback.

</details>

---

## Performance

### v0.6.0 - standalone production deployment

| Measurement | Observed result |
| --- | ---: |
| Linux x86-64 executable with embedded frontend | 23.89 MiB |
| Backend resident memory | 53.2 MiB |
| Observed peak resident memory | 84.1 MiB |
| Swap usage | 0 MiB |
| Sampled successful page requests | 2.01-60.89 ms |
| Frontend tests | 183/183 |

These measurements were recorded during a short RC3 session on the development NAS.
They exclude browser memory and separate OCR processes.
They are not minimum hardware requirements or guaranteed cold-storage performance.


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

Hermes v0.6.0 requires administrator setup and authentication.
Before starting this checkout, follow [Authentication and accounts](docs/AUTHENTICATION.md)
to back up an existing database, create the first administrator locally, and set
`HERMES_PUBLIC_ORIGIN`. Local HTTP development also requires `HERMES_DEV_HTTP=1`
and a loopback listener. Historical v0.5.0 benchmarks below are unchanged.

Hermes supports a standalone executable containing both the backend and production web interface.

For production packaging, build the frontend, copy the contents of `frontend/dist` into `backend/cmd/library/webdist`, and compile the backend with the `hermes_web` build tag.

The resulting executable does not require Node.js or a separate frontend server at runtime.

Follow the authentication guide before starting the server. The separate backend and Vite instructions below remain available for development.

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
mkdir -p ./data ./cache

HERMES_ADDR=127.0.0.1:8099 \
HERMES_ALLOWED_ROOTS=/path/to/comics:/path/to/manga \
HERMES_CACHE_DIR="$PWD/cache" \
./hermes-server "$PWD/data/hermes.db"
```

Replace the example media paths with existing absolute directories on the machine running Hermes. The database is initialized automatically.

On Windows, using PowerShell:

```powershell
cd backend
go build -o hermes-server.exe ./cmd/library
New-Item -ItemType Directory -Force data, cache | Out-Null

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

Open the local URL printed by Vite (normally `http://localhost:5173`) in your browser. The development frontend proxies API requests to the backend at `http://localhost:8099` by default.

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

**The v0.6.0 working tree requires authentication and supports administrator/reader accounts.** Follow [local administrator setup and HTTPS configuration](docs/AUTHENTICATION.md) before using it. Keep access restricted while browser, proxy and deployment validation remain pending. The v0.5.0 release had no built-in authentication. Explicitly configure the backend listen address and protect it behind the intended HTTPS boundary.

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

### v0.5.0 validation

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

Hermes is a young project. The following are not implemented or not yet offered as supported release features:

- PDF reading (PDF files may be discovered by the scanner); EPUB reading.
- Complete ComicInfo.xml metadata integration and exhaustive chronology coverage.
- Persistent indexing for all RAR variants (solid, encrypted and multivolume archives may require fallback).
- Automatic deletion of stale persistent indexes.
- Official container installation or native mobile application.
- Automatic library watching and server-side translation.

## Roadmap

Series grouping, metadata and universe organization have expanded in v0.5.0. Authentication and more complete deployment options remain important before Hermes can be recommended for wider access. Reader improvements, OPDS support, mobile web usability and optional translation are longer-term goals.

The order may change as the project develops. The goal remains the same: a reader that is quick to open, comfortable to use and practical to host on ordinary hardware.

## Project philosophy

Hermes is intended to remain free and open source. Core features should not require a paid tier, external account or mandatory cloud service. Optional acceleration should improve the experience without making specialized hardware a requirement.


## Third-party software

Hermes includes a modified local copy of [rardecode v2.4.5](https://github.com/nwaples/rardecode). See its [original license](backend/third_party/rardecode/LICENSE) and [Hermes modifications](backend/third_party/rardecode/HERMES.md). Binary distributions must include applicable third-party notices.

---

<div align="center">

**⚡ H E R M E S**

Built for speed. Designed for readers.

Independent. Free. Self-hosted.

</div>
