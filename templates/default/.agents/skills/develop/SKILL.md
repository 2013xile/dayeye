---
name: develop
description: 在当前 Go 与 React 应用内开发、检查业务决定和回归测试。
---

从 AGENTS.md、server/ 的 Go 测试和 tests/e2e.mjs 查阅现行规则。迁移按版本追加，服务端用会话身份限制数据范围。界面沿用本地控件和中英双语。改变规则时记录适用范围和关联测试，区分演示假设与正式决定。用隔离数据库检查成功、拒绝和失败路径，页面修改用真实浏览器回读结果。

Use Dayeye Core v0.1.0 without workspace replacements. Register typed Huma operations in server/, append migrations, and verify persistent SQL sessions across restarts. Check `go run . openapi` and `go run . cli --help` alongside browser tests. Use the matching pre-release Go proxy described in README.md until the module is published.

Put each new migration in a numbered file under `database/migrations/` and append it to the registry in `all.go`. Keep applied migrations unchanged. Inside Run, get the transaction with `d := db.From(ctx)`. Use `d.Schema().Create(ctx, name, func(t *db.Blueprint) { ... })` or `d.Schema().Alter` for schema changes. Bound every indexed string with `t.String("id").Length(64)`, match foreign key types and collations, and use `?` parameters with d.Exec. Avoid dialect-specific DDL. Run the SQLite tests before and after changing drivers.

## Interface text and API errors

The starter uses i18next and react-i18next. Add each flat key to the canonical `client/locales/en.json` and its translation to `client/locales/zh.json`. Preserve placeholders such as `{{name}}` in both files. Use `const { t } = useTranslation()` from `react-i18next` or `const { t } = useLocale()` when you need preferences. Call `t("auth.signIn")` or `t("device.title", { name })` and pass translated labels into shared blocks.

Return stable API codes with English messages and translate `errors.<code>` on the client using `errorKey`. To add a language, register its JSON dictionary in both `locales` and the i18next resources in `client/locales/index.ts`. Check its keys against English in both directions. Run `pnpm typecheck` and verify both language switchers and a page reload.

## Starter home and online documentation

Replace `client/pages/home.tsx` with the business dashboard and update its assertions in `tests/e2e.mjs`. The sidebar in `client/layouts/shell.tsx` places **Get Help** above **Settings**. It shares the localized documentation URL with the Home link. Verify that the English and Chinese links open the live documentation in a new tab on desktop, in the collapsed sidebar and on mobile.

## Application branding

Commit only non-sensitive settings such as `app_name` and `app_logo` in `config.toml`. Both `eye deploy` and `eye build` embed it. Check the binary in an empty directory, then check working-directory overrides. Saving `config.toml` restarts the backend under `eye dev`. Keep secrets in an untracked `.env` locally or use `eye env set --from-file` with a private file on Cloud.

Use `APP_NAME` and `APP_LOGO` for runtime branding overrides. These values are public via `GET /api/setup`. Render custom SVG as an image, never as HTML. Check the browser title, sign-in page and collapsed sidebar in `tests/e2e.mjs`. Only an empty users table permits administrator setup with `displayName`, `email` and `password`. Preserve the concurrent setup test in `server/auth_test.go`.

## Runtime and logging

Set `ADDR`, `ORIGIN`, `DATA_DIR` and `TIMEZONE` as shown in `.env.example`. Export `CONFIG` to require an external TOML or YAML file in place of the optional working-directory file. An optional `SOCKET` takes precedence over TCP.

Behind a reverse proxy, set `TRUSTED_PROXIES` to its IPs or CIDRs separated by commas, or use a `trusted_proxies` array in TOML. Only trust proxies that sanitize forwarding headers. Leave it empty for direct access. Use `transport.ClientIP(r)` for client limits. Set `ORIGIN` to the public HTTPS origin to enable secure cookies and HSTS.

SQLite defaults to one connection. Close rows before another query and use the transaction handle inside transactions. Override pool settings with `DB_MAX_OPEN_CONNS`, `DB_MAX_IDLE_CONNS` and `DB_CONN_MAX_LIFETIME` (for example `30m`).

Use standard Go `log/slog` in business code, for example `slog.Info("order created", "order_id", id)`. Use `log.FromContext(ctx)` from Dayeye Core to include the request ID. Set `LOG_LEVEL` to `debug`, `info` (default), `warn` or `error` and `LOG_FORMAT` to `text` (default) or `json`. Logs go to stderr. Sensitive attribute names are masked. Keep secrets out of messages, paths and error text.

## On-Demand Extensions

Use the release proxy in README.md for unpublished modules. Install only the extensions the application needs. Keep credentials in the deployment environment, register exact HTTPS callbacks and run `go mod tidy` after adding imports.

- Run `go get github.com/2013xile/dayeye/packages/sso@v0.1.0`. Import `sso` and the selected subpackage. Use `github.New(github.Config{...})` from `packages/sso/github` or `oidc.New(ctx, issuer, cfg)` from `packages/sso/oidc`. For Google, import `github.com/2013xile/dayeye/packages/sso/google` and use `google.New(sso.OAuthConfig{...})` for static endpoints or `oidc.New(ctx, google.Issuer, cfg)` for discovery. Supply ClientID, ClientSecret, RedirectURL and optional Scopes. Append `sso.Migration()` after users. Share one `sso.Manager{Providers: providers, Secure: true}` and wire Start and Callback to GET routes. Keep first administrator setup password-only. Check errors and verified email, bind issuer and subject, reject email collisions and issue the local session only after authorization. Test replay and failure paths.
- Run `go get github.com/2013xile/dayeye/packages/mail@v0.1.0`. Select `mail.NewResendMailer(key, from)`, `mail.NewSMTPMailer(mail.SMTPConfig{...})` or `mail.NewFileMailer(path)` for private development. Reuse the mailer and call `Send(ctx, mail.Message{To: address, Subject: subject, Text: text})`. Keep verification and reset tokens single-use and time-limited.
- Run `go get github.com/2013xile/dayeye/packages/verify@v0.1.0` for one-time links or numeric codes. Append `verify.Migration()` and share `verify.NewStore(d)`. Use `IssueLink` and `ConsumeLink` or `IssueOTP` and `VerifyOTP` with distinct purposes, normalized subjects, short lifetimes and resend limits. For codes, supply `verify.WithOTPKey(key)` from protected configuration. Schedule `Cleanup` and test expiry, lockout and replay.
- For authenticator apps, run `go get github.com/2013xile/dayeye/packages/mfa/totp@v0.1.0`. Import both `packages/mfa` and `packages/mfa/totp`, append `mfa.Migration()` and pass the cipher from `mfa.NewAEAD` to `totp.NewStore`. Keep the 32-byte key outside the database. Rate limit checks and show recovery codes only once.
- For structured activity logs, run `go get github.com/2013xile/dayeye/packages/audit@v0.1.0`. Append `audit.Migration()` and share `audit.NewStore(d)`. Pass the transaction context to `Record`, snapshot actor and target names, keep secrets out of metadata and paginate `List` with `BeforeID`.
- For `go.laravel.com/db/postgres` or `go.laravel.com/db/mysql`, import the driver and update one line as shown below.

Include each extension's LICENSE, THIRD_PARTY.md and NOTICES.txt with redistributions. Rebuild and test with the selected providers and database.

## Database drivers

The default build uses only SQLite. In `server/database.go`, add the indicated import and change the return line in `OpenWithPool` to one of the following.

| Import | Return line |
| --- | --- |
| `"go.laravel.com/db/postgres"` | `return database.OpenWithPool(url, pool, sqlite.Driver, postgres.Driver)` |
| `"go.laravel.com/db/mysql"` | `return database.OpenWithPool(url, pool, sqlite.Driver, mysql.Driver)` |

Run `go mod tidy`, rebuild and set `DATABASE_URL` to a `postgres://` or `mysql://` URL. The existing migrations use `d.Schema()` and queries use bound parameters. Neither requires changes. Moving existing data is a separate operation.
