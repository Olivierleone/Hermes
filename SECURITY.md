# Security — next implementation specification

## Baseline

The v0.6.0 working tree now implements account authentication. See
[setup, session behavior and validation boundaries](docs/AUTHENTICATION.md).
The paragraph below describes the preserved v0.5.0 release baseline, not the
current working-tree authentication behavior. Browser smoke testing and real
deployment/proxy validation remain release gates.
v0.5.0 is trusted-private-network software without built-in authentication. Do not expose publicly. Dependency scans are not a security audit. Authentication must protect server resources, not just hide UI. Preserve allowed-root validation, archive bounds and checksum checks.

## Staged implementation
1. Read-only audit of all routes, static/media endpoints, configuration/migrations, Vite proxy and threat boundaries. Identify current progress ownership and legacy migration needs. Write plan, no edits until owner approves.
2. Bootstrap: one-time administrator initialization, atomic uniqueness and race protection; no default password or open remote takeover. Require trusted local/setup mechanism; explicitly document recovery. Use synthetic fixtures. Preserve existing progress with deliberate migration/ownership plan approved by owner.
3. Passwords: vetted Argon2id implementation with unique random salts, configurable resource-conscious parameters, constant-time verification, safe limits. No plaintext, tokens or hashes in logs. Do not hand-roll cryptography. Approve new dependency before installation.
4. Sessions: opaque cryptographically random tokens, server-side revocation and expiration, store token digest, rotate on login, revoke on logout/password change as appropriate. HttpOnly, SameSite, Secure under HTTPS; explicit local HTTP development behavior. CSRF defense for state-changing cookie-authenticated requests; avoid permissive CORS. Rate-limit login and bootstrap, generic failure messages, no user enumeration. Trust proxy headers only when explicitly configured.
5. Authorization: deny by default for all library, pages, covers, metadata, artwork, downloads, paths/settings and administrative endpoints. Protect direct media URLs and prevent cross-user ID access; test unauthorized HTTP requests, not just UI. Roles admin/reader, per-user progress and preferences. Public routes limited to intentionally public login/bootstrap/static UI and minimal health (no private data).
6. Login UI: all Hermes themes, branded traditional first visit. Per the owner's final v0.6.0 decision, remembered animated covers default on after successful login unless disabled on this browser. Generate only bounded local thumbnails while authenticated; no unauthenticated cover endpoints or private library API fetch after logout. Show the privacy notice before sign-in and in My Account; disable/forget removes local art and prevents regeneration until re-enabled. Recommend disabling on shared/public devices. Never store credentials/session tokens in localStorage. Prevent shared-cache leaks and respect reduced-motion, accessibility and low-end devices.
7. Verification: route inventory, bootstrap race, login/logout/expiry, CSRF, rate limit, admin/reader permissions, per-user progress isolation, safe migration/rollback, path traversal, private artwork/cache behavior, browser smoke test and regression. No production deployment until explicit approval and verified backups.

## Future file management
Administrator-only conversion/migration. Allowlisted paths, canonicalization, no traversal/symlink escapes, bounded extraction, safe temporary destinations, free-space checks, cancellation, verified atomic publication and rollback. Keep originals by default; deletion requires separate explicit confirmation after integrity/progress verification. PDF conversion may lose text/vector/interactive properties. No automatic destructive actions.
