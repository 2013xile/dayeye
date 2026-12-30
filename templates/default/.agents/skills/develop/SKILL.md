---
name: develop
description: Build and verify features in this Go + React Dayeye application, including SQL migrations, Huma APIs, React UI pages, i18n, branding, database drivers, optional Dayeye packages, and regression tests.
---

Read `AGENTS.md`, `server/` tests, and `tests/e2e.mjs` before making changes so new code follows existing conventions. Distinguish temporary demo assumptions from final product rules, and update the corresponding Go and browser tests whenever behavior changes.

## Feature development workflow

1. **Schema**: Add a numbered migration under `database/migrations/` and append it to `all.go`. Never modify an already-applied migration.
2. **Backend API**: Register typed Huma operations in `server/`, enforce authentication and resource scope server-side from the session, and return stable API error codes with English messages.
3. **Frontend UI**: Add routes and pages under `client/pages/` using `@tanstack/react-router`, `@tanstack/react-query`, `react-hook-form`, and `zod`. Reuse layouts in `client/ui/blocks/`, controls in `client/ui/components/` and Mono theme tokens in `client/ui/theme.css`. Run `pnpm dlx shadcn@latest add <component>` from the project root. The existing `components.json` selects `base-lyra` and Lucide icons.
4. **Tests & contract**:
   - Add Go tests covering success, unauthorized/forbidden, and invalid-input paths against an isolated temporary database.
   - Verify persistent SQL sessions across restarts when touching auth.
   - Verify UI changes in a real browser via `tests/e2e.mjs` (desktop and mobile).
   - Check `CGO_ENABLED=0 go run . openapi` and `CGO_ENABLED=0 go run . cli --help` whenever API operations change.

## Database migrations and drivers

Inside a migration `Run`, obtain the transaction handle with `d := db.From(ctx)`. Use `d.Schema().Create(ctx, name, func(t *db.Blueprint) { ... })` or `d.Schema().Alter` for schema changes.

- Bound every indexed string with `t.String("id").Length(64)`.
- Match foreign key column types and collations.
- Use `?` placeholders with `d.Exec` and avoid dialect-specific DDL so migrations stay portable across SQLite, PostgreSQL, and MySQL.
- SQLite defaults to a single connection: close rows before issuing another query, and use the transaction handle inside transactions. Tune pools with `DB_MAX_OPEN_CONNS`, `DB_MAX_IDLE_CONNS`, and `DB_CONN_MAX_LIFETIME` (e.g. `30m`).

The default build bundles only SQLite. To add PostgreSQL or MySQL, run `go get` for the driver, update `server/database.go`, and run `go mod tidy`:

| Import | `OpenWithPool` return line in `server/database.go` |
| --- | --- |
| `"go.laravel.com/db/postgres"` | `return database.OpenWithPool(url, pool, sqlite.Driver, postgres.Driver)` |
| `"go.laravel.com/db/mysql"` | `return database.OpenWithPool(url, pool, sqlite.Driver, mysql.Driver)` |

Rebuild and set `DATABASE_URL` to a `postgres://` or `mysql://` connection string. Run the SQLite tests before and after adding a driver. Moving existing data between engines is a separate operation.

## Interface text and API errors

The frontend uses `i18next` and `react-i18next`.

- Add every new flat key to canonical `client/locales/en.json` and keep `client/locales/zh.json` (plus any added locales) in sync. Preserve interpolation placeholders such as `{{name}}`.
- In components, call `const { t } = useTranslation()` (or `const { t } = useLocale()` when preferences are also needed) and pass translated labels into shared blocks.
- Map backend error codes on the client via `errorKey` (`errors.<code>`).
- To add another language, register its JSON file in `locales` and the `i18next` resources in `client/locales/index.ts`, run `pnpm typecheck`, and verify switching and page reload in Playwright.

## Starter home, branding, and configuration

- Replace `client/pages/home.tsx` with your application dashboard and update `tests/e2e.mjs` accordingly. The sidebar in `client/layouts/shell.tsx` places **Get Help** above **Settings** with localized documentation links.
- Commit only non-sensitive settings (`app_name`, `app_logo`) in `config.toml`; both `eye build` and `eye deploy` embed it into the binary, and `eye dev` restarts the backend when `config.toml` changes. Verify the binary in an empty directory as well as with working-directory overrides.
- Keep secrets out of Git: use an untracked `.env` locally or `eye env set --from-file` on Cloud.
- `APP_NAME` and `APP_LOGO` override branding at runtime and are exposed via `GET /api/setup`. Render custom SVG logos as an image (`<img>`), never as raw HTML.
- Only an empty `users` table permits first administrator setup (`displayName`, `email`, `password`). Keep first-admin setup password-only and preserve the concurrent setup test in `server/auth_test.go`.

## Runtime, reverse proxy, and logging

- Configure `ADDR`, `ORIGIN`, `DATA_DIR`, and `TIMEZONE` per `.env.example`. Export `CONFIG` to require an external TOML or YAML file instead of the optional working-directory `config.toml`. `SOCKET` takes precedence over TCP `ADDR`.
- Behind a reverse proxy, set `TRUSTED_PROXIES` (comma-separated IPs/CIDRs, or `trusted_proxies` array in TOML) only for proxies that sanitize forwarding headers. Leave it empty for direct access. Use `transport.ClientIP(r)` for rate limiting, and set `ORIGIN` to the public HTTPS origin to enable secure cookies and HSTS.
- Use standard `log/slog` in business code (e.g. `slog.Info("order created", "order_id", id)`) and `log.FromContext(ctx)` from Dayeye Core to include request IDs. Configure `LOG_LEVEL` (`debug`, `info`, `warn`, `error`) and `LOG_FORMAT` (`text`, `json`). Logs write to stderr with sensitive attribute names masked; never embed secrets in messages, paths, or error strings.

## Optional Dayeye packages

Install only the packages the application needs, keep credentials in environment variables, and run `go mod tidy` after adding imports. Include each package's `LICENSE`, `THIRD_PARTY.md`, and `NOTICES.txt` in redistributions.

- **SSO (`github.com/2013xile/dayeye/packages/sso@v0.1.0`)**
  - Import `sso` plus `packages/sso/github`, `packages/sso/google`, or `packages/sso/oidc`.
  - Construct providers with `github.New(...)`, `google.New(sso.OAuthConfig{...})` (static endpoints), or `oidc.New(ctx, issuer, cfg)` (discovery, including `google.Issuer`), providing `ClientID`, `ClientSecret`, exact HTTPS `RedirectURL`, and optional `Scopes`.
  - Append `sso.Migration()` after users, share one `sso.Manager{Providers: providers, Secure: true}`, and wire `Start` and `Callback` to `GET` routes.
  - Keep first-admin setup password-only; verify errors and verified email, bind `(issuer, subject)`, reject email collisions, issue a local session only after authorization, and test replay/failure paths.
- **Mail (`github.com/2013xile/dayeye/packages/mail@v0.1.0`)**
  - Choose `mail.NewResendMailer(key, from)`, `mail.NewSMTPMailer(mail.SMTPConfig{...})`, or `mail.NewFileMailer(path)` for local development.
  - Reuse one mailer instance and call `Send(ctx, mail.Message{To, Subject, Text})`. Keep verification and reset tokens single-use and short-lived.
- **Verification links & OTP (`github.com/2013xile/dayeye/packages/verify@v0.1.0`)**
  - Append `verify.Migration()` and share `verify.NewStore(d)` (pass `verify.WithOTPKey(key)` from protected config for OTP codes).
  - Use `IssueLink`/`ConsumeLink` or `IssueOTP`/`VerifyOTP` with distinct purposes, normalized subjects, short TTLs, and resend limits. Schedule `Cleanup` and test expiry, lockout, and replay.
- **Authenticator 2FA (`github.com/2013xile/dayeye/packages/mfa@v0.1.0` + `packages/mfa/totp`)**
  - Run `go get github.com/2013xile/dayeye/packages/mfa@v0.1.0` (or `.../packages/mfa/totp@v0.1.0`), import both `packages/mfa` and `packages/mfa/totp`, append `mfa.Migration()`, and pass `mfa.NewAEAD(key32)` to `totp.NewStore`.
  - Keep the 32-byte encryption key outside the database, rate-limit verification checks, and show recovery codes only once.
- **Audit logs (`github.com/2013xile/dayeye/packages/audit@v0.1.0`)**
  - Append `audit.Migration()` and share `audit.NewStore(d)`.
  - Pass the transaction context to `Record`, snapshot actor and target names, keep secrets out of metadata, and paginate `List` with `BeforeID`.
- **API tokens (`github.com/2013xile/dayeye/packages/token@v0.1.0`)**
  - Append `token.Migration()` and share `token.NewStore(d, token.WithDefaultPrefix("app_pat_"))` (prefix must match `^[a-z0-9_]{2,16}_$`).
  - Return `issued.Plaintext` only once over an authenticated channel and never log credentials.
  - Extract credentials via `token.BearerFromRequest(r)`, verify with `store.Verify(ctx, plaintext)`, check current owner permissions plus `t.HasScope(...)`, and schedule `store.Prune(ctx, cutoff)`.
