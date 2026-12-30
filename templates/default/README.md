# Dayeye starter

This standalone application uses Go, React and TypeScript. Use Go 1.27.5, Node.js 22 or 24 and pnpm 11 or 12.

## Run locally

Install dependencies with `pnpm install --frozen-lockfile`. In separate terminals at the project root, run `CGO_ENABLED=0 go run .` and `pnpm dev`. Open [the application](http://127.0.0.1:5173) and create your first administrator. Press Ctrl+C in both terminals to stop.

After signing in, explore the six examples on Home. Click **Start Building** or choose **Get Help** above **Settings** in the bottom-left sidebar to open the latest [Dayeye documentation](https://dayeye.dev/docs) in a new tab. When the interface is switched to Chinese, the sidebar link opens the [Chinese documentation](https://dayeye.dev/zh/docs). Replace `client/pages/home.tsx` with your own dashboard whenever you are ready.

Open **Settings → Security** and select **Change password**. In the dialog, enter your current password and the new password twice. The new password must contain at least 8 characters and fit within 72 UTF-8 bytes. A successful change closes the dialog, shows a confirmation under **Password**, and renews your browser session. The `POST /api/password` endpoint requires a web session and rejects CLI device tokens.

If the default ports are busy, update `ADDR` and the port and proxy in `vite.config.ts`. Set `ORIGIN` to the origin the browser uses.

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

Set `app_name` (default `Dayeye`) and `app_logo = "/logo.svg"` in the project’s `config.toml`. Put your logo in `public/logo.svg` beside the adaptive `public/favicon.svg`. Browsers revalidate both paths. Reserve `/assets/` for fingerprinted bundles.

Commit non-sensitive settings with the app. `eye dev` restarts the backend when `config.toml` changes. Both `eye build` and `eye deploy` embed the settings and frontend in the executable. Rebuild after changing the settings or SVGs. In a project created with `eye new`, run `eye login <cloud-url>` once. The first `eye deploy` creates and links a Cloud app. Later runs update it in place.

You can also use a public image URL or an SVG string. An empty logo uses the built-in Dayeye mark.

The browser title and sign-in and sidebar branding come from `GET /api/setup`. First-time setup asks only for the administrator’s display name, email and password.

## Runtime and logging

The binary runs with its embedded settings alone. At startup, a `config.toml` in the working directory overrides them. Export `CONFIG=/path/to/app.toml` to use a required TOML or YAML file instead. Then `.env` and finally process variables such as `APP_NAME` and `APP_LOGO` override those values.

Keep secrets and environment-specific overrides out of Git. Use an untracked `.env` locally, `eye env set --from-file ~/.config/my-app.env` on Cloud or server environment variables when self-hosting. Use `eye env list` to see names and `eye env unset APP_NAME` to restore the embedded name.

Set `ADDR`, `ORIGIN`, `DATA_DIR` and `TIMEZONE` as shown in `.env.example`. An optional `SOCKET` takes precedence over TCP.

Behind a reverse proxy, set `TRUSTED_PROXIES` to its IPs or CIDRs separated by commas, or use a `trusted_proxies` array in TOML. Only trust proxies that sanitize forwarding headers. Leave it empty for direct access. Use `transport.ClientIP(r)` for client limits. Set `ORIGIN` to the public HTTPS origin to enable secure cookies and HSTS.

SQLite defaults to one connection. Close rows before another query and use the transaction handle inside transactions. Override pool settings with `DB_MAX_OPEN_CONNS`, `DB_MAX_IDLE_CONNS` and `DB_CONN_MAX_LIFETIME` (for example `30m`).

Use standard Go `log/slog` in business code, for example `slog.Info("order created", "order_id", id)`. Use `log.FromContext(ctx)` from Dayeye Core to include the request ID. Set `LOG_LEVEL` to `debug`, `info` (default), `warn` or `error` and `LOG_FORMAT` to `text` (default) or `json`. Logs go to stderr. Sensitive attribute names are masked. Keep secrets out of messages, paths and error text.

## On-demand extensions

The starter uses email and password sign-in. See [On-Demand Extensions](.agents/skills/develop/SKILL.md#on-demand-extensions) to add federated sign-in, outbound mail or another database driver. Adding an extension requires a rebuild.

## Server and application CLI

Run the executable with no arguments or with `serve`. Press Ctrl+C to stop. Set `SOCKET` to serve a Unix socket. The generated application uses `github.com/2013xile/dayeye/core v0.1.0` directly from the Go module proxy (no local workspace replacements required).

Print the OpenAPI 3.1 contract with `./bin/app openapi` or read `/openapi.json` on the server. Run `./bin/app cli --help` and `./bin/app cli system health --json`. Set `API_URL` and `ORIGIN` for a different server and supply the session cookie value via `SESSION` for private operations. Keep session values out of source control.

Run `eye build --cli` in the project root. Eye runs `go run . openapi` on the host and embeds the exported contract using a temporary Go overlay. Rebuild the client when the API changes. Use `--os linux --arch amd64` to cross-compile. No Node installation is required for this build.

For an application created with `eye new my-app`, start `./bin/my-app` after `eye build` and create the first account in the browser. In a second terminal, run the following commands. Use Ctrl+C to stop the server.

```sh
./bin/my-app-cli login http://127.0.0.1:8080
./bin/my-app-cli session me --json
```

Only approve a login you started, and check the terminal code in the browser. Use HTTPS outside local development. Agents can run `login --start --json` to get the link and code immediately. After approval use `login --wait` or run an API command to exchange the pending grant automatically. Pending grants expire after five minutes and are lost on server restart.

The client and `./bin/my-app cli` share credentials under the user configuration directory for `my-app`, keyed by server origin. Use `--url` or `API_URL` to override the saved server and `TOKEN` to supply a CI credential. Use `session logout` to revoke a device session on the server and `logout` to erase local state. Device tokens expire after 30 days.

## UI conventions

The project owns its editable React source. Reuse the layouts and panels in `client/ui/blocks/` and the Tailwind v4 tokens in `client/ui/theme.css`. Customize the light and dark browser icon in `public/favicon.svg` and rebuild.

[`components.json`](components.json) configures shadcn/ui v4 for Base UI (`base-lyra`) and Lucide icons. The Mono theme (`buFzoQa`) uses neutral colors, Geist Mono and square corners. Run `pnpm dlx shadcn@latest add <component>` from the project root to add a control to `client/ui/components/`.

The starter includes Alert, Badge, Button, Dialog, DropdownMenu, Input, Label, Select, Sheet and Spinner. Reuse [Select](client/ui/components/select.tsx) for language selection. Check the active option, keyboard navigation and focus restoration in a real browser.

## Translations

The starter uses i18next and react-i18next. It detects the browser language and remembers your choice on the sign-in page or in Settings. Choose **Auto-detect** to follow browser changes again.

Add each key to [en.json](client/locales/en.json) and [zh.json](client/locales/zh.json). Keep placeholders such as `{{name}}` in both translations. In a React component, use `const { t } = useTranslation()` from `react-i18next` or `const { t } = useLocale()` from `client/lib.ts` if you also need preferences. For example, `t("device.title", { name: "Dayeye" })` displays “Authorize the Dayeye CLI” in English. Run `pnpm typecheck` to catch unknown keys and differences between dictionaries.

## Test

Install the headless Chromium build once with `pnpm exec playwright install chromium --only-shell`.

```sh
GOWORK=off CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go vet ./...
pnpm typecheck && pnpm build && pnpm test:e2e
```

Browser tests cover the built executable and the Vite development server at desktop and mobile widths. Tests use temporary SQLite storage. Screenshots go to `test-results/`.

## License

The Dayeye template is distributed under the [Apache License 2.0](LICENSE). Third-party code and assets retain their own licenses. Include `LICENSE`, [THIRD_PARTY.md](THIRD_PARTY.md) and [NOTICES.txt](NOTICES.txt) with the executable.
