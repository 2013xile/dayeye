# Yuanfan Trade CRM

This standalone application uses Go, React and TypeScript. Use Go 1.27.5, Node.js 22 or 24 and pnpm 11 or 12.

## Run locally

Install dependencies with `pnpm install --frozen-lockfile`. In separate terminals at the project root, run `CGO_ENABLED=0 go run .` and `pnpm dev`. Open [the application](http://127.0.0.1:5173) and create your first administrator. Press Ctrl+C in both terminals to stop.

If the default ports are busy, update `ADDR` and the port and proxy in `vite.config.ts`. Set `ORIGIN` to the origin the browser uses.

## Explore the demo

Start with an empty data directory and run the following command alongside `pnpm dev`.

```sh
DEMO_MODE=true DATA_DIR=./data/demo CGO_ENABLED=0 go run .
```

The demo creates 21 synthetic customers using the Shanghai business date. Changes persist across restarts. Use this mode only in an isolated environment with synthetic data.

Choose Lin Xia (sales), Chen Zhou (manager) or Zhou Ming (administrator) on the sign-in page to open `/customers`. Chen Zhou can read Team A's 20 customers, including five overdue and five due today, without editing them.

With demo mode off, create an administrator during setup and provision sales and manager accounts separately. Managers require the `manager` role and a nonempty `team_id`.

## Build a standalone executable

```sh
pnpm typecheck
pnpm build
CGO_ENABLED=0 go build -trimpath -o bin/app .
ORIGIN=http://127.0.0.1:8080 ./bin/app
```

Open [the built application](http://127.0.0.1:8080). Restrict access during initial setup before exposing a deployment. Set `ORIGIN` to your deployment origin. Export environment variables explicitly using `.env.example` as a reference.

SQLite stores data in `data/app.sqlite` by default. The default build includes only the SQLite driver. To use PostgreSQL or MySQL, [add the driver](.agents/skills/develop/SKILL.md#database-drivers), rebuild and set `DATABASE_URL` to a `postgres://` or `mysql://` URL for an empty database. Migrations run at startup. Pause writes and take a backup before migrating. Sessions persist in the database across restarts. Protect backups as session data.

## Application branding

Set `app_name` (default `FarSail CRM`) and `app_logo = "/logo.svg"` in the project’s `config.toml`. Put your logo in `public/logo.svg` beside the adaptive `public/favicon.svg`. Browsers revalidate both paths. Reserve `/assets/` for fingerprinted bundles.

Commit non-sensitive settings with the app. `eye dev` restarts the backend when `config.toml` changes. Both `eye build` and `eye deploy` embed the settings and frontend in the executable. Rebuild after changing the settings or SVGs. In a project created with `eye new`, run `eye login <cloud-url>` once. The first `eye deploy` creates and links a Cloud app. Later runs update it in place.

You can also use a public image URL or an SVG string. An empty logo uses the built-in Dayeye mark.

The browser title and sign-in and sidebar branding come from `GET /api/setup`. First-time setup asks only for the administrator’s display name, email and password.

## Runtime and logging

The binary runs with its embedded settings alone. At startup, a `config.toml` in the working directory overrides them. Export `CONFIG=/path/to/app.toml` to use a required TOML or YAML file instead. Then `.env` and finally process variables such as `APP_NAME` and `APP_LOGO` override those values.

Keep secrets and environment-specific overrides out of Git. Use an untracked `.env` locally, `eye env set --from-file ~/.config/my-app.env` on Cloud or server environment variables when self-hosting. Use `eye env list` to see names and `eye env unset APP_NAME` to restore the embedded name.

Set `ADDR`, `ORIGIN`, `DATA_DIR` and `TIMEZONE` as shown in `.env.example`. An optional `SOCKET` takes precedence over TCP. Use `DEMO_MODE=true` only with synthetic data.

Use standard Go `log/slog` in business code, for example `slog.Info("order created", "order_id", id)`. Use `log.FromContext(ctx)` from Dayeye Core to include the request ID. Set `LOG_LEVEL` to `debug`, `info` (default), `warn` or `error` and `LOG_FORMAT` to `text` (default) or `json`. Logs go to stderr. Sensitive attribute names are masked. Keep secrets out of messages, paths and error text.

## On-demand extensions

The starter uses email and password sign-in. See [On-Demand Extensions](.agents/skills/develop/SKILL.md#on-demand-extensions) to add federated sign-in, outbound mail or another database driver. Adding an extension requires a rebuild.

## Server and application CLI

Run the executable with no arguments or with `serve`. Press Ctrl+C to stop. Set `SOCKET` to serve a Unix socket. The generated application requires `github.com/2013xile/dayeye/core v0.1.0`. Before publication, obtain the matching core-proxy directory from the trusted Eye release and set the following in your shell before building.

```sh
export GOPROXY="file:///absolute/path/to/core-proxy,https://proxy.golang.org,direct"
export GONOSUMDB="github.com/2013xile/dayeye/*"
```

Print the OpenAPI 3.1 contract with `./bin/app openapi` or read `/openapi.json` on the server. Run `./bin/app cli --help` and `./bin/app cli system health --json`. Set `API_URL` and `ORIGIN` for a different server and supply the session cookie value via `SESSION` for private operations. Keep session values out of source control.

Try `./bin/app cli customers list --limit 5 --json` with a sales session. Demo sign-in requires demo mode.

## UI conventions

The project owns its editable React source. Reuse the layouts and panels in `client/ui/blocks/` and the Tailwind v4 tokens in `client/ui/theme.css`. Customize the light and dark browser icon in `public/favicon.svg` and rebuild.

Keep controls in `client/ui/components/`. Follow the shadcn/ui Base UI implementation with the square-cornered Lyra style (`base-lyra`). Reuse [Select](client/ui/components/select.tsx) for language selection. Check the active option, keyboard navigation and focus restoration in a real browser.

## Test

Install the headless Chromium build once with `pnpm exec playwright install chromium --only-shell`.

```sh
GOWORK=off CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
pnpm typecheck && pnpm build && pnpm test:e2e
```

Tests use temporary SQLite storage. Screenshots go to `test-results/`.

## License

The Dayeye template is distributed under the [Apache License 2.0](LICENSE). Third-party code and assets retain their own licenses. Include `LICENSE`, [THIRD_PARTY.md](THIRD_PARTY.md) and [NOTICES.txt](NOTICES.txt) with the executable.
