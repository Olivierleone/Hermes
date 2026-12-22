# Installing Hermes

## Docker installation

For Docker and compatible NAS platforms, see
[Installing Hermes with Docker](docs/DOCKER.md).

## Native installation

## Requirements

- Linux x86-64 for the precompiled release.
- Read access to your CBZ and CBR collection.
- Writable persistent storage for the database and cache.
- A modern web browser.

Node.js, Go, Python and a separate database server are not
required to run the core precompiled application.

Python is optional for administrator input and experimental OCR.
Dedicated low-end hardware testing remains outstanding.

## 1. Extract the release

Extract the release into a directory owned by an unprivileged user.

Run:

    chmod +x hermes-library hermes-admin
    sha256sum -c SHA256SUMS.txt
    mkdir -p data cache rar-index secrets
    chmod 700 data cache rar-index secrets

## 2. Create your administrator account

Stop any existing Hermes server before account setup or recovery.

When upgrading, create a consistent SQLite backup first.

With Python 3 available, run:

    python3 -c 'import getpass,json,sys; print("Username: ",end="",file=sys.stderr,flush=True); u=sys.stdin.readline().strip(); p=getpass.getpass("Password: "); print(json.dumps({"username":u,"password":p}))' | ./hermes-admin setup ./data/hermes.db

Passwords must contain at least 12 UTF-8 bytes.

See docs/AUTHENTICATION.md for additional setup and recovery
instructions.

## 3. Configure Hermes

For a trusted private network, replace the example IP address
and media directories with your own values:

    export HERMES_ADDR=0.0.0.0:8100
    export HERMES_PUBLIC_ORIGIN=http://192.168.1.100:8100
    export HERMES_PRIVATE_HTTP=1
    export HERMES_ALLOWED_ROOTS=/media/comics:/media/manga
    export HERMES_CACHE_DIR="$PWD/cache"
    export HERMES_RAR_INDEX_DIR="$PWD/rar-index"
    export HERMES_INTEGRATION_KEY_FILE="$PWD/secrets/integration.key"

For ordinary use, start with the default background worker
configuration before increasing concurrency.

Private HTTP does not encrypt passwords or session cookies.
Restrict access using your firewall and trusted network.
Never expose plain HTTP through public port forwarding.

For HTTPS deployment, follow docs/AUTHENTICATION.md and configure
an appropriate TLS reverse proxy.

## 4. Start Hermes

    ./hermes-library "$PWD/data/hermes.db"

Open the configured browser origin and sign in.

Go to Settings, configure your library directories and scan
your collection.

The production frontend is included in the server executable.
No Vite or Node.js server is needed.

## 5. Backups and upgrades

Preserve:

- The SQLite database, using a consistent backup.
- The integration encryption key, if stored credentials are used.
- Your private media and custom artwork.
- Your server environment configuration.

Do not run multiple Hermes servers against the same database.

Cover and archive index caches can be regenerated.

When recovering from a failed upgrade, retain the upgraded
database separately before restoring a compatible backup.

## Optional integrations

Metron is optional. Core reading and library functionality do
not require an external account.

Experimental OCR and omnibus recognition are not required
for normal reading. Linux OCR deployment remains unvalidated.

## Artwork and licensing

Hermes does not distribute user comic archives or private
character portraits.

See LICENSE and THIRD-PARTY-LICENSES for software license notices.
Third-party comic artwork remains subject to its own rights.

## Troubleshooting

- Verify that the configured library directories exist.
- Check filesystem permissions for the server account.
- Confirm that your browser URL matches HERMES_PUBLIC_ORIGIN.
- Check server logs and the /api/health endpoint.
- Consult docs/AUTHENTICATION.md for account recovery.
