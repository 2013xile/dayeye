# Working in the Dayeye Repository

This repository maintains the Dayeye CLI, core library, optional Go packages, starter template, shared UI kit, and verification scripts. **This file is strictly for agents maintaining Dayeye itself; `templates/default/AGENTS.md` is maintained separately for generated user applications and must never be replaced with this file.**

## Repository layout

- `apps/eye/` — `eye` CLI (`new`, `dev`, `build`, `deploy`, `env`, `logs`, `open`, `cloud`).
- `core/` — `github.com/2013xile/dayeye/core` (config, `go.laravel.com/db` helpers, HTTP/transport, sessions, `slog` logging, OpenAPI CLI).
- `packages/` — Optional Go modules: `sso`, `mail`, `verify`, `mfa` (`mfa/totp`), `audit`, and `token`.
- `templates/default/` — Standalone starter application (Go + React + Vite + Tailwind v4 + Playwright E2E) packaged as `default.zip`.
- `ui/` — Canonical UI primitives (`ui/components/`) and blocks (`ui/blocks/`) built on shadcn/ui Base UI (`base-lyra`).
- `scripts/` — Release packaging (`build-eye-release.sh`), UI sync (`sync-ui.mjs`), license collection (`licenses.py`), and verification suites (`scripts/verify/`).

## Task workflow

1. Inspect the working directory, Git status, and local README/tests in the affected module first. Confirm current behavior from code and tests rather than assumptions.
2. Define a concrete verification path before making minimal, complete edits. Ask the user before making irreversible or high-impact changes (breaking public contracts, deleting real data, publishing releases, or deploying).
3. Run tests inside the affected module covering both happy and failure paths. Never report an unverified command as passing, and update the relevant README whenever commands or behavior change.

## Engineering rules

- **Preserve user edits**: Never revert or overwrite uncommitted changes made by the user.
- **Backend stack**: Use plain Go functions, `chi` routing, typed Huma operations, explicit dependency passing, and `go.laravel.com/db` with `CGO_ENABLED=0` support for SQLite, PostgreSQL, and MySQL. Avoid introducing heavy frameworks or ORMs.
- **Frontend stack**: Keep the starter UI lean and self-owned on React, TypeScript, Tailwind v4, and shadcn/ui Base UI (`base-lyra`). Sync shared primitives/blocks from `ui/` using `node scripts/sync-ui.mjs` rather than hand-diverging copies.
- **Template independence**: `templates/default` must copy, build, and pass tests completely outside this repository (`GOWORK=off`). Never add local `replace` directives, workspace-only links, or speculative abstractions (plugin engines, generic CRUD layers).
- **Optional packages boundary**: Keep all six optional packages (`sso`, `mail`, `verify`, `mfa` + `mfa/totp`, `audit`, `token`) independently tested, included in the release build, and out of `templates/default/go.mod`.
- **Security and licensing**: Record every new dependency in `THIRD_PARTY.md` and `NOTICES.txt` and keep Apache-2.0 `LICENSE` intact across exports and releases. Never commit secrets, databases, `node_modules`, or build artifacts.
- **Repository boundary**: This public repository only maintains the `eye` client integration for Dayeye Cloud via the checked-in OpenAPI spec and HTTP APIs. Builds and tests must succeed without any private repository present.

## Verification and handoff

- Run Go checks with `GOWORK=off CGO_ENABLED=0 go vet ./...` and `GOWORK=off CGO_ENABLED=0 go test -count=1 ./...` inside each modified Go module.
- Check UI sync with `node scripts/sync-ui.mjs --check --local-only`.
- Check commits and git author/committer identity before committing; use the contributor's identity and never substitute a bot account.
- Report clearly when handing off: what works (with shortest run/stop commands), the exact commands executed with real outcomes, and anything not verified.
