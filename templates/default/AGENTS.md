# Application Facts

This is a standalone Dayeye application using Go (`chi` + `Huma` + `go.laravel.com/db`) and React (`Vite` + `TanStack Router` + `TanStack Query` + `Tailwind v4` + `shadcn/ui`).

## Layout

- `main.go` — Configuration loading (`config.toml` + `.env` + env vars), embedded `web/dist`, HTTP server, `openapi`, and `cli` subcommands.
- `config.toml` — Committed non-sensitive app defaults (`app_name`, `app_logo`). Keep secrets in untracked `.env` locally or `eye env` on Cloud.
- `server/` — Database opener (`database.go`), typed Huma routes, session auth, device auth, and Go tests (`auth_test.go`, `device_test.go`, `database_test.go`).
- `database/migrations/` — Numbered, append-only SQL migrations registered in `all.go`.
- `client/` — React application (`pages/`, `layouts/`, `locales/`, and editable UI primitives/blocks in `client/ui/`). Replace `client/pages/home.tsx` with your app dashboard when ready.
- `tests/e2e.mjs` — Playwright end-to-end tests against a temporary SQLite database.

## Common commands

- **Develop**: Run `eye dev` (starts backend with auto-restart + Vite HMR at `http://127.0.0.1:5173`, Ctrl+C to stop). Without `eye`, run `pnpm install --frozen-lockfile`, then `CGO_ENABLED=0 go run .` and `pnpm dev` in separate terminals.
- **Verify**:
  - `CGO_ENABLED=0 go vet ./... && CGO_ENABLED=0 go test -count=1 ./...`
  - `pnpm typecheck && pnpm build && pnpm test:e2e`
  - `CGO_ENABLED=0 go run . openapi` and `CGO_ENABLED=0 go run . cli --help`
- **Build & deploy**: `eye build`, `eye build --cli`, `eye deploy`, `eye env set --from-file <file>`.

## Key references & invariants

- Read [.agents/skills/develop/SKILL.md](.agents/skills/develop/SKILL.md) before implementing features, migrations, i18n, branding, database drivers, or optional Dayeye packages.
- See [README.md](README.md) for setup and deployment details and [server/auth_test.go](server/auth_test.go) for session and setup invariants.
- Keep `github.com/2013xile/dayeye/core v0.1.0` without local workspace `replace` directives.
- Enforce authentication and authorization on the server using the active session, verify persistent SQL sessions across restarts, and never commit secrets or local database files.
