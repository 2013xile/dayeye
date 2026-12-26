# Yuanfan Trade CRM

This standalone application uses Go, React and TypeScript. Use Go 1.27.5, Node.js 22 or 24 and pnpm 11 or 12.

## Run locally

Install dependencies with `pnpm install --frozen-lockfile`. In separate terminals at the project root, run `CGO_ENABLED=0 go run .` and `pnpm dev`. Open [the application](http://127.0.0.1:5173) and create your first administrator. Press Ctrl+C in both terminals to stop.

If the default ports are busy, update `APP_ADDR` and the port and proxy in `vite.config.ts`. Set `APP_ORIGIN` to the origin the browser uses.

## Explore the demo

Start with an empty data directory and run the following command alongside `pnpm dev`.

```sh
APP_DEMO_MODE=true APP_DATA_DIR=./data/demo CGO_ENABLED=0 go run .
```

The demo creates 21 synthetic customers using the Shanghai business date. Changes persist across restarts. Use this mode only in an isolated environment with synthetic data.

Choose Lin Xia (sales), Chen Zhou (manager) or Zhou Ming (administrator) on the sign-in page to open `/customers`. Chen Zhou can read Team A's 20 customers, including five overdue and five due today, without editing them.

With demo mode off, create an administrator during setup and provision sales and manager accounts separately. Managers require the `manager` role and a nonempty `team_id`.

## Build a standalone executable

```sh
pnpm typecheck
pnpm build
CGO_ENABLED=0 go build -trimpath -o bin/app .
APP_ORIGIN=http://127.0.0.1:8080 ./bin/app
```

Open [the built application](http://127.0.0.1:8080). Restrict access during initial setup before exposing a deployment. Set `APP_ORIGIN` to your deployment origin. Export environment variables explicitly using `.env.example` as a reference.

SQLite stores data in `data/app.sqlite` by default. Set `DATABASE_URL` to an empty PostgreSQL or MySQL database using a `postgres://` or `mysql://` URL. Migrations run at startup. Pause writes and take a backup before migrating. Sessions persist in the database across restarts. Protect backups as session data.

## Optional sign-in

Set `APP_ORIGIN` to the browser origin without a trailing slash. Use HTTPS in production. Configure credentials in a protected environment or untracked .env file. Register the matching callback path under that origin.

| Provider | Variables | Callback |
| --- | --- | --- |
| GitHub | `APP_GITHUB_CLIENT_ID`, `APP_GITHUB_CLIENT_SECRET` | `/oauth/github/callback` |
| Google | `APP_GOOGLE_CLIENT_ID`, `APP_GOOGLE_CLIENT_SECRET` | `/oauth/google/callback` |
| OpenID Connect | `APP_OIDC_ISSUER`, `APP_OIDC_CLIENT_ID`, `APP_OIDC_CLIENT_SECRET`, optional `APP_OIDC_NAME` | `/oauth/oidc/callback` |

Restart after changes. Complete password-based administrator setup first. Configured buttons use `/oauth/{provider}/start`. The setup API returns provider IDs and labels only. Enabling a provider permits new accounts with verified email addresses to join as members. Restrict enrollment at the provider if needed. Members have no administrative permissions. Each account is bound to its provider and subject. Email collisions are rejected. A generic issuer must support discovery, PKCE, signed ID tokens, nonce and verified email.

## Server and application CLI

Run the executable with no arguments or with `serve`. Press Ctrl+C to stop. Set `APP_SOCKET` to serve a Unix socket. Configuration is loaded from optional `APP_CONFIG` (TOML or YAML, using lower-case environment names), then `.env`, then environment variables. The generated application requires `github.com/2013xile/dayeye/core v0.1.0`. Before publication, obtain the matching core-proxy directory from the trusted Eye release and set the following in your shell before building.

```sh
export GOPROXY="file:///absolute/path/to/core-proxy,https://proxy.golang.org,direct"
export GONOSUMDB=github.com/2013xile/dayeye/core
```

Print the OpenAPI 3.1 contract with `./bin/app openapi` or read `/openapi.json` on the server. Run `./bin/app cli --help` and `./bin/app cli system health --json`. Set `APP_API_URL` and `APP_ORIGIN` for a different server and supply the session cookie value via `APP_SESSION` for private operations. Keep session values out of source control.

Try `./bin/app cli customers list --limit 5 --json` with a sales session. Demo sign-in requires demo mode.

## UI conventions

Keep controls in `client/components/ui/`. Follow the shadcn/ui Base UI implementation with the square-cornered Lyra style (`base-lyra`). Reuse [Select](client/components/ui/select.tsx) for language selection. Check the active option, keyboard navigation and focus restoration in a real browser.

## Test

Install the headless Chromium build once with `pnpm exec playwright install chromium --only-shell`.

```sh
GOWORK=off CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
pnpm typecheck && pnpm build && pnpm test:e2e
```

Tests use temporary SQLite storage by default. Set `TEST_DATABASE_URL` to a PostgreSQL test database with permission to create schemas and rerun the Go and browser tests. The PostgreSQL browser tests require `psql`. For MySQL 8, set `TEST_DATABASE_URL` to a dedicated `mysql://` test account with permission to create and drop test databases and run the Go tests. Clear the variable before running browser tests. Screenshots go to `test-results/`.

## License

The Dayeye template is distributed under the [Apache License 2.0](LICENSE). Third-party code and assets retain their own licenses. Include `LICENSE`, [THIRD_PARTY.md](THIRD_PARTY.md) and [NOTICES.txt](NOTICES.txt) with the executable.
