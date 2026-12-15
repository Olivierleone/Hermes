# Hermes — agent rules

Hermes is the Go + React/TypeScript self-hosted comics/manga reader. Preserve the v0.5.0 baseline. Read only the relevant files for each task; consult ROADMAP.md, ARCHITECTURE.md, PERFORMANCE.md and SECURITY.md when relevant. Those documents describe the known baseline, not a substitute for inspecting current code.

## Non-negotiable boundaries
- The owner alone manages GitHub Desktop commits and releases. Never stage, commit, push, create branches/tags/PRs, merge, rebase, reset, stash, clean, or modify Git configuration. Read-only status/diff/log/show are fine.
- No NAS SSH, transfers, restart, deployment, production access or live database writes without explicit separate authorization. Use local temporary fixtures, not real user data. Do not modify original archives, metadata snapshots, artwork or user progress. File conversion is a future opt-in feature, not permission to convert the owner's collection.
- Do not expose credentials, personal paths, archives or private data in logs or repository artifacts. Do not install dependencies or change toolchain versions without justification and approval. Avoid destructive commands. Ask before overwriting unrelated existing work.
- Preserve original page bytes and quality, themes, reader modes, database compatibility and measured responsiveness. No speculative chronology facts, page offsets or issue cover identities. Keep upstream license and checksum checks.

## Working method
- Start with targeted inspection and a short plan. For audit-only tasks, do not edit files. For implementation tasks, keep scope small and reviewable; do not combine security, refactors and unrelated features.
- Prefer simple, cohesive modules; merge only where responsibilities genuinely overlap. Split oversized components if clearer. Do not optimize line count for its own sake. Profile before performance changes, compare equivalent workloads, keep background work subordinate to readers.
- Use existing Go and React patterns, gofmt and existing frontend conventions. Test with temporary data; add regression coverage for fixes. On Windows use npm.cmd/npx.cmd if necessary. Do not claim tests ran when they did not.
- Before finishing: report changed files, rationale, tests and results, measurable performance impact or lack of measurement, limitations, risks and manual steps. Stop for owner review. No automatic Git or deployment actions.
