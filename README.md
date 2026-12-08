# Hermes

A fast, self-hosted comic and manga library built for your own hardware.

Hermes started with a simple problem: opening a comic stored on a NAS should not require waiting for the entire archive to be extracted. Whether it is a small manga volume or a multi-gigabyte comic collection, the reader should spend its time displaying pages, not preparing files you may never read.

The backend is written in Go, with SQLite for library metadata and reading progress. The web interface uses React and TypeScript. Hermes runs locally, works with existing media directories, and is designed with mechanical hard drives in mind.

No subscription, no ads, no required cloud account.

<!-- Add actual application screenshots here before publishing the release.
Suggested files: docs/screenshots/library.png, docs/screenshots/reader.png,
and docs/screenshots/comic-paper.png. Use relative Markdown image links. -->

## Features

### Library

- Separate comic and manga libraries, with a combined view when needed.
- Incremental scanning that detects new, modified, missing and restored books.
- Search, format filters, reading-status filters and pagination.
- Continue reading, recently added books and saved reading progress.
- In-memory caching of recently visited library queries.
- Existing archive files remain in place; Hermes does not reorganize or rewrite your collection.

### Reader

- CBZ and CBR support, including large archives.
- Single-page, double-page and vertical scrolling layouts.
- Left-to-right and right-to-left reading directions.
- Fit-to-width, fit-to-height, zoom and fullscreen controls.
- Cover-first spreads and automatic landscape-page handling.
- On-demand page access, archive caching and nearby-page prefetching.

### Covers and appearance

- Persistent background cover generation with automatic scheduling after scans.
- Prioritization of missing covers currently visible in the browser.
- Reader activity takes priority over new background cover jobs.
- Pause, resume and retry failed cover generation from Settings.
- Covers generated at up to 600 pixels wide using Lanczos resizing and JPEG quality 95.
- Optional libjpeg-turbo decoder, with native Go decoding as the default and fallback.
- Multiple interface themes, including OLED-friendly dark themes and a vintage Comic Paper theme.
- Responsive navigation for smaller screens.

## Performance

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

Hermes is currently in early development. The following setup runs the backend and frontend separately from a local checkout of the repository. It is a development setup, not an internet-facing production deployment.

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

Open `http://localhost:5173` in your browser. The development frontend proxies API requests to the backend at `http://localhost:8099` by default.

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
| `HERMES_BACKGROUND_WORKERS` | `2` | Background generation workers, from 1 to 8. |
| `HERMES_COVER_WORKERS` | `4` | Maximum concurrent thumbnail generation operations, from 1 to 8. |
| `HERMES_COVER_DECODER` | Native Go decoder | Set to `turbo` to opt into the external JPEG decoder. |

The frontend development server also accepts `HERMES_BACKEND_URL` (default `http://localhost:8099`).

Two background workers are a sensible starting point. Increase the count gradually on more capable hardware. Higher concurrency is not necessarily faster on a busy mechanical disk.

For Turbo JPEG decoding, `djpeg` must be available on the backend machine's `PATH` with the supported options. Hermes falls back to the native decoder when the optional decoder cannot process an image. Cover dimensions and output quality settings remain the same.

## Security and storage

**Hermes does not currently implement authentication or multi-user access control.** Run it on a trusted private network or behind appropriate external access controls. Do not forward its port to the public internet. The default listen address binds to all interfaces, so explicitly configure it when starting the server.

Run the backend as an unprivileged user. Give it read access to your media and write access only to the database and cache locations it needs. Library root validation is an additional safeguard, not a substitute for operating-system permissions or trusted filesystem ownership.

Keep the database on persistent storage. It contains reading progress, registered libraries and generation jobs. Use a consistent SQLite backup before upgrading, and do not run multiple server instances against the same database. Cover files can be regenerated from the source archives if needed.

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

The v0.4.0 development cycle has passed all eight compiled backend test suites on Linux x86-64, including filesystem tests that required Linux validation, and 72 frontend tests. The final browser and release checks are separate from these automated results.

Changes should preserve reading progress, archive integrity and responsive page delivery. Performance changes should be measured against comparable workloads before making speed claims. Keep platform-specific filesystem behavior in mind, and document new public functions and non-obvious implementation choices.

## Current limitations

Hermes is a young project. The following are not implemented or not yet offered as supported release features:

- Built-in authentication and separate user accounts.
- PDF reading (PDF files may be discovered by the scanner); EPUB reading.
- Series grouping and full ComicInfo.xml metadata integration.
- A packaged production frontend, official container installation or native mobile application.
- Automatic library watching and server-side translation.

## Roadmap

The next priorities are series grouping, metadata, collections and stronger library organization. Authentication and more complete deployment options are important before Hermes can be recommended for wider access. Reader improvements, OPDS support, mobile web usability and optional translation are longer-term goals.

The order may change as the project develops. The goal remains the same: a reader that is quick to open, comfortable to use and practical to host on ordinary hardware.

## Project philosophy

Hermes is intended to remain free and open source. Core features should not require a paid tier, external account or mandatory cloud service. Optional acceleration should improve the experience without making specialized hardware a requirement.
