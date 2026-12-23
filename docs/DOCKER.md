# Installing Hermes with Docker

Hermes supports Linux AMD64 and ARM64 containers.
The production frontend is embedded in the server executable.
No separate Node.js, Go or database server is required.

## Requirements

- Docker Engine with Docker Compose.
- Read access to your CBZ and CBR collection.
- Persistent writable storage.
- A modern web browser.

Compatible NAS platforms can use the Compose configuration.
Native ARM64 hardware performance has not yet been benchmarked.

## 1. Configuration

Download compose.yaml from the Hermes repository.

Create a .env file beside compose.yaml:

```dotenv
HERMES_IMAGE=ghcr.io/olivierleone/hermes:v0.7.0-r1
HERMES_BIND_IP=127.0.0.1
HERMES_PORT=8101
HERMES_PUBLIC_ORIGIN=http://127.0.0.1:8101
HERMES_PRIVATE_HTTP=1
HERMES_COMICS_DIR=/absolute/path/to/comics
HERMES_CHARACTER_INDEX=0
```

Replace the comic directory with your actual directory.

The default configuration is accessible only from the Docker host.
For trusted LAN access, use the host's private IP address for
HERMES_BIND_IP and HERMES_PUBLIC_ORIGIN, including the published
port in the origin.

Never expose plain HTTP through public port forwarding.
Private HTTP does not encrypt credentials or session cookies.

For HTTPS, configure a TLS reverse proxy, set
HERMES_PRIVATE_HTTP=0 and set HERMES_PUBLIC_ORIGIN to the exact
HTTPS browser origin. Preserve the original Host header.
See AUTHENTICATION.md for additional security requirements.

## 2. Download the image

```sh
docker compose -p hermes-stable pull
```

The image must be published and accessible before pulling.

## 3. Administrator setup

Stop any existing server using this database before setup
or account recovery.

Prepare the private integration key directory:

```sh
docker compose -p hermes-stable run --rm --no-deps --entrypoint sh hermes -c 'mkdir -p /data/secrets && chmod 700 /data/secrets'
```

On Linux, with Python 3 installed on the host:

```sh
python3 -c 'import getpass,json,sys; print("Username: ",end="",file=sys.stderr,flush=True); u=sys.stdin.readline().strip(); p=getpass.getpass("Password: "); print(json.dumps({"username":u,"password":p}))' | docker compose -p hermes-stable run --rm -T --no-deps --entrypoint /usr/local/bin/hermes-admin hermes setup /data/hermes.db
```

Passwords must contain at least 12 UTF-8 bytes.
Never put credentials in command arguments or Compose files.

For Windows PowerShell, use the hidden-password procedure
in AUTHENTICATION.md, replacing the native administrator
command with the Docker Compose run command above.

For administrator recovery, use recover instead of setup.

## 4. Start Hermes

```sh
docker compose -p hermes-stable up -d --no-build
docker compose -p hermes-stable ps
```

Open the configured browser origin and sign in.

In Settings, configure a library using /comics as its directory.
Scan the library and open a comic.

The container runs as UID 1000 and GID 1000.
Ensure this account can read your media.

Comic archives are mounted read-only.

## 5. Persistent storage

The named Docker volume stores /data, including:

- hermes.db and SQLite auxiliary files.
- Cover cache.
- RAR archive indexes.
- Integration encryption key, when configured.

Container recreation preserves the named volume.
Never use docker compose down -v unless intentionally
deleting the installation's persistent data.

Keep backups outside the application volume.

## 6. Release channels

Hermes is publicly available on GitHub Container Registry. Publication is controlled through the manual Docker Release workflow.

- v0.7.0-r1: published Docker packaging revision for Linux AMD64 and ARM64.
- latest and dev: reserved for future publication.

The original v0.7.0 application release remains unchanged.

Use separate Compose project names and host ports for
stable and development installations.

Never run two Hermes servers against the same database.

## 7. Updating Hermes

Before updating, stop the server and create a consistent
backup of its persistent data and integration encryption key.

```sh
docker compose -p hermes-stable stop
```

Back up the stopped installation's volume before continuing.

```sh
docker compose -p hermes-stable pull
docker compose -p hermes-stable up -d --no-build
docker compose -p hermes-stable ps
docker compose -p hermes-stable logs --tail 50 hermes
```

Verify login, library access and comic reading after updating.

NAS management interfaces may offer image update controls.
Availability and behavior depend on the NAS software version.

## 8. Rollback

Retain the previous image version and a consistent
pre-upgrade backup.

Stop the server before restoring data.
Preserve the upgraded database separately.

Set HERMES_IMAGE to the previous compatible version.
Restore its corresponding backup if database changes
prevent a safe downgrade.

Do not assume that older executables support newer schemas.

## 9. Optional integrations

Metron and offline metadata are optional.

External metadata, synopsis, lore and catalog resources
require additional mounts and environment configuration.

The standard Docker image does not bundle Python,
RapidOCR or GPU acceleration.

OCR-dependent artwork detection and experimental omnibus
recognition require additional runtime configuration.
Docker OCR deployment remains unvalidated.

Character and face recognition remain work in progress.

## 10. Existing native installations

Do not blindly copy an existing native database into Docker.

Existing absolute library paths must remain accessible or
be migrated safely. Preserve custom artwork, metadata,
integration encryption keys and consistent database backups.

Test migrations against an isolated copy first.

Native installation remains supported.

## 11. Building from source

Clone the repository and configure .env as above.

```sh
docker compose -p hermes-dev -f compose.yaml -f compose.dev.yaml up -d --build
```

Use a different host port and matching public origin if
running alongside the stable installation.

## Troubleshooting

```sh
docker compose -p hermes-stable ps
docker compose -p hermes-stable logs --tail 100 hermes
```

Check media permissions, persistent storage permissions,
the configured browser origin and container health.

For authentication and recovery, see AUTHENTICATION.md.
