# ![Dayeye — The right start for vibe coding business apps](assets/dayeye-banner.png)

Dayeye gives you the source for a Go and React business application you can develop with a coding agent. Build the frontend into the Go executable, use SQLite by default or add PostgreSQL or MySQL, and deploy on your own server.

| Project | What you can try |
| --- | --- |
| [Starter](templates/default/README.md) | Set up the first administrator, sign in and explore a bilingual dashboard. |
| [Trade CRM](examples/crm/README.md) | Work with sample customers, record follow-ups and test access rules. |
| [Eye CLI](apps/eye) | Create a project, run the development servers and build a standalone executable. |
| [Go packages](core/README.md) | Add typed configuration, database, HTTP, authentication or OpenAPI CLI helpers to a Go project. |

## Quick start

Install Git, Python 3, Go 1.27.5, Node.js 22 or 24 and pnpm 11 or 12. From the repository root, build Eye and start an application.

```sh
scripts/build-eye-release.sh
export DAYEYE_TEMPLATE_URL="file://$PWD/bin/eye-release"
source scripts/core-env.sh
use_core_proxy "$PWD/bin/eye-release/core-proxy"
export PATH="$PWD/bin:$PATH"
eye version
eye new my-app
cd my-app
eye dev
```

Open [the development server](http://127.0.0.1:5173) and create the first administrator. Press Ctrl+C to stop both servers. Development and builds need the dependencies or a populated package cache.

To customize either application, edit `app_name` and `app_logo` in `config.toml`. Commit this file so `eye build` and `eye deploy` embed the same non-sensitive defaults. Keep secrets in an untracked `.env` locally and use `eye env set` on Cloud. The starter defaults to Dayeye and the CRM to FarSail CRM. The [branding guide](templates/default/README.md#application-branding) covers file configuration and logo formats.

### Template downloads and offline use

`scripts/build-eye.sh` builds just the CLI and copies its notices. Only the Cloud API snapshot is embedded. By default, `eye new` downloads `SHA256SUMS` and the selected ZIP from `https://github.com/2013xile/dayeye/releases/download/v<version>`. Use `DAYEYE_TEMPLATE_URL` for a trusted HTTPS mirror, local HTTP server or absolute `file://` directory. The quick start uses a local release.

Eye verifies the exact filename and SHA-256 before extraction. It rechecks cached bytes under `dayeye/templates/v<version>/` in the user cache directory and works offline with the same source. Clear that version directory when testing a rebuilt candidate. To bypass downloads and caching, use `eye new my-app --from /path/to/default.zip` or `eye new my-crm --template crm --from /path/to/crm.zip`. Verify local files yourself before using them.

To explore the CRM, run the following commands from the repository root. Use an empty data directory and synthetic data only.

```sh
eye new my-crm --template crm
cd my-crm
DEMO_MODE=true eye dev
```

The template flag also works before the name, as in `eye new --template crm my-crm`. Run `eye --help` for the command list, `eye -v` for the version and platform or `eye completion --help` for shell completion. During development Eye watches Go files, module changes and the root `config.toml`. It compiles a candidate before restarting the backend, so a compile error leaves the last working server running.

## Run the starter from source

In [templates/default](templates/default/README.md), run `pnpm install --frozen-lockfile`. Start `CGO_ENABLED=0 go run .` in one terminal and `pnpm dev` in another. Open [localhost on port 5173](http://127.0.0.1:5173). Press Ctrl+C in each terminal to stop.

For the [CRM example](examples/crm/README.md), install the locked dependencies in `examples/crm` and run `DEMO_MODE=true DATA_DIR=./data/demo CGO_ENABLED=0 go run .` alongside `pnpm dev`.

## On-demand extensions

Both applications start with email and password sign-in and SQLite. To add [GitHub, Google or another OIDC issuer](packages/sso/README.md), [Resend, SMTP or file delivery](packages/mail/README.md), [one-time links and codes](packages/verify/README.md), [authenticator apps and recovery codes](packages/mfa/README.md), [structured audit logs](packages/audit/README.md) or [API tokens](packages/token/README.md), use the matching release proxy and install the modules you need.

```sh
go get github.com/2013xile/dayeye/packages/sso@v0.1.0
go get github.com/2013xile/dayeye/packages/mail@v0.1.0
go get github.com/2013xile/dayeye/packages/verify@v0.1.0
go get github.com/2013xile/dayeye/packages/mfa/totp@v0.1.0
go get github.com/2013xile/dayeye/packages/audit@v0.1.0
go get github.com/2013xile/dayeye/packages/token@v0.1.0
```

The MFA module includes `packages/mfa` for encryption, recovery codes and the shared schema, and `packages/mfa/totp` for authenticator enrollment and verification.

See the [starter guide](templates/default/.agents/skills/develop/SKILL.md#on-demand-extensions) for wiring and database drivers. The proxy includes Core and all six extensions, each with its own license and notices.

## Hand off a project

Run `scripts/export-project.sh templates/default` or `scripts/export-project.sh examples/crm`. Give the exported directory to a new developer or coding agent. Each project includes setup instructions, agent guidance and tests. The CRM also includes business rules.

The export uses the working copies of tracked files. Review local edits for sensitive data before sharing the result.

## Build and deploy

From a generated project, stop the development servers and run `eye build`. For example, run `./bin/my-app` for the starter or `DEMO_MODE=true ./bin/my-crm` for the CRM demo. The executable serves the frontend and API at [localhost on port 8080](http://127.0.0.1:8080). Set `ORIGIN` to the browser origin when deploying elsewhere.

Use `eye build --os linux --arch amd64` to cross-compile. A successful build replaces the executable in `bin/`.

Ship the executable with `LICENSE`, `THIRD_PARTY.md` and `NOTICES.txt`. Store application data separately. Pause writes before backing up SQLite with `sqlite3 data/app.sqlite ".backup backup.sqlite"`. Restore into a fresh data directory and run `sqlite3 data/app.sqlite "PRAGMA integrity_check"` before starting the server.

For the default starter, run `eye build --cli` to create `bin/my-app-cli` with the current OpenAPI commands. Use `--os` and `--arch` to target another platform. See the [starter CLI guide](templates/default/README.md#server-and-application-cli) for device login.

Both projects ship with just SQLite. [Add the driver](templates/default/.agents/skills/develop/SKILL.md#database-drivers) and rebuild before using PostgreSQL or MySQL. For PostgreSQL, use protected connection settings. Create a dump with `pg_dump -Fc -f backup.dump`, restore it with `pg_restore --no-owner -d NEW_DATABASE backup.dump`, and verify sign-in and data before switching `DATABASE_URL`.

## Connect to Dayeye Cloud

Run `eye login CONTROL_URL`, check the code in your terminal and approve the request in your browser. From a project created with `eye new`, run `eye deploy`. The first run creates a Cloud app from the project template and saves its binding in `.dayeye/cloud.json`. Later runs update the same app.

To start from an existing Cloud app, use the instance ID from the console.

```sh
eye pull INSTANCE_ID ./my-cloud-app
cd my-cloud-app
eye dev
# Stop the development servers and test your changes before publishing.
eye deploy
eye logs
eye logs -f  # Press Ctrl+C to stop following logs.
eye open
```

`eye pull` downloads the initial template and a current SQLite snapshot. Keep your edits in Git. Deployment updates the running program and preserves the cloud database.

Set `DAYEYE_CLOUD` to override the saved control URL. Without a configured or saved URL, Eye uses `http://127.0.0.1:9200`. Local development and standalone builds work without a Cloud account.

Use `eye deploy --bind INSTANCE_ID` to deploy to an existing app or `eye deploy --new TEMPLATE` to create another app with the same template. Both commands change the project binding on success.

For an agent-assisted login, run `eye login --start --json CONTROL_URL` and show the returned link and code to the user. After approval, run `eye login --wait` or call a Cloud command directly. Use `eye logout` to remove the local credentials.

### Manage Cloud environment variables

Run these commands inside a bound project. Each set saves one batch and restarts a running app once. Each removal restarts it separately. Listings show only names and update times.

```sh
eye env list --json
eye env set LOG_LEVEL=debug
eye env set --from-file ~/.config/my-app.env
eye env unset LOG_LEVEL
```

For secrets, use a private, untracked file or pipe it to `eye env set --from-file -` to keep values out of shell history. Use one nonempty `KEY=VALUE` per line. Blank lines and comment lines are ignored. Optional `export` prefixes and matching quotes are stripped. Duplicate or reserved keys reject the whole batch.

### Use the Cloud API

Eye generates the `cloud` commands from the [embedded OpenAPI 3.1 snapshot](apps/eye/catalog/cloud-openapi.json). Help and completion work offline. API calls require a running control service and the permissions of the selected endpoint.

```sh
eye cloud --help
eye cloud apps --help
eye cloud apps list
eye cloud apps info INSTANCE_ID --json
eye cloud apps check-slug --slug my-app
eye cloud apps secrets INSTANCE_ID
eye cloud apps set-secret INSTANCE_ID --body-file -
eye cloud apps import-secrets INSTANCE_ID --body-file -
eye cloud apps delete-secret INSTANCE_ID API_KEY
eye cloud admin overview --help
```

If the service requires email verification, verify a new email account before creating an instance. Check `expiresAt` in the app details and pull before the preview expires (seven days by default). Setting or deleting a secret restarts a running instance. Supply a JSON object with `key` and `value` to `set-secret` on standard input, ending with EOF. For `import-secrets`, wrap an array of those objects in a `variables` field. A batch is saved in a single transaction and restarts a running instance once. Secret listings contain names and update times only.

Use `--control URL` to override the control address for one command. Eye checks `DAYEYE_TOKEN` first, then the system keyring and finally `dayeye/credentials.json` in the user configuration directory. When the keyring is unavailable, login saves a plaintext fallback with mode 0600. Prefer `DAYEYE_TOKEN` for CI or `--token -` to read a one-off override from stdin. Literal flag values can appear in shell history and process listings. Use `--body-file` for sensitive JSON fields. The device token does not confer administrator privileges or replace endpoints' cookie requirements.

The Cloud service lives in a separate private repository. Maintainers can run `scripts/build-eye-release.sh` to produce `bin/eye-release/` with the template archives, license files, checksums and Linux and macOS executables for arm64 and amd64. Verify the release with `(cd bin/eye-release && sha256sum -c SHA256SUMS)`.

## Develop the Go packages

[Dayeye Core](core/README.md) is a separate Go module. Only the internal `apps/go.mod` uses a local replacement for the unreleased module. The repository workspace uses live source for both applications. Each exported application requires Core v0.1.0 and contains no workspace or local replacements. Until publication, use the proxy settings above for standalone builds. The release includes all six v0.1.0 modules under `core-proxy/`. The helper sets `GONOSUMDB="github.com/2013xile/dayeye/*"` and isolates each candidate in a separate module cache. Go caches modules by version, so keep a given version immutable and use a fresh cache when testing a changed candidate. The application binaries support `serve`, `openapi` and `cli --help`. Their SQL sessions survive restarts. Refresh the public contract by replacing `apps/eye/catalog/cloud-openapi.json` with a reviewed snapshot, then rebuild Eye. Builds and tests require no Cloud checkout.

## Maintain the shared UI

Edit React primitives and business blocks in [ui/](ui/). Keep routing, requests and persistence in the consuming apps. The same directory owns the Tailwind v4 theme, the adaptive favicon and the MIT notice for the adapted primitives.

Run `node scripts/sync-ui.mjs` to refresh the standalone copies, then `node scripts/sync-ui.mjs --check` to compare their bytes. The starter receives the shell, auth layout, preferences and device approval. CRM receives the shell, auth layout, preferences and table. The script includes sibling Dayeye Cloud and site checkouts when present in a regular checkout. Linked worktrees require explicit paths for external copies. Use `--cloud <repo>` or `--site <repo>` for other locations, or `--local-only` to restrict copying and verification to this repository. Commit the copies with the source changes. The Eye release checks the public copies and includes tracked files in each archive.

## Verify changes

Edit the Markdown chapters in `docs/{en,zh,ja}/`. Match the filename, slug and order across languages. Use only `slug`, `order`, `title` and `summary` as single-line YAML fields. Place one or two fenced `prompt` blocks where readers can use them. An introduction can precede the first `##` heading. Start each section with `##` and use paragraphs, single-line list items, quotes, fenced code, inline code, HTTP(S) links and localized chapter links such as `/zh/docs/deploy`. Run `node scripts/sync-guide.mjs` to refresh the standalone starter and `node scripts/sync-guide.mjs --check` to verify it. The release build rejects drift.

Install Playwright Chromium as described in the starter README. Set `TEST_DATABASE_URL` for PostgreSQL 16 and `TEST_MYSQL_URL` for MySQL 8.0.46. Use dedicated accounts that can create and drop disposable schemas. Run the checks from the repository root.

```sh
for module in core packages/sso packages/mail packages/verify packages/mfa packages/audit packages/token apps; do
  (cd "$module" && GOWORK=off CGO_ENABLED=0 go vet ./... &&
    GOWORK=off CGO_ENABLED=0 go test -count=1 ./... &&
    GOWORK=off CGO_ENABLED=1 go test -race -count=1 ./...)
done
scripts/verify/verify.sh templates/default
scripts/verify/verify.sh examples/crm
scripts/verify/verify-eye.sh
```

The application checks run SQLite first. They add optional drivers to disposable copies for MySQL grammar checks and, with the test URLs set, full Go tests on both engines and PostgreSQL browser checks. The CLI tests need ports 5173, 8080 and 19082.

To test standalone delivery, run `scripts/verify/release.sh` from a clean checkout. From the release directory printed by the script, run `node /path/to/dayeye/scripts/verify/release-test.mjs`. This requires GNU time, gzip, Bubblewrap, sqlite3, psql, pg_dump, Playwright Chromium and local port 19085.

## License

Dayeye, Dayeye Core, SSO, Mail, Verify, MFA, Audit, Token, the Eye CLI and the original code in both templates are available under the [Apache License 2.0](LICENSE). Third-party components retain their own licenses. See the [Core](core/THIRD_PARTY.md), [SSO](packages/sso/THIRD_PARTY.md), [Mail](packages/mail/THIRD_PARTY.md), [Verify](packages/verify/THIRD_PARTY.md), [MFA](packages/mfa/THIRD_PARTY.md), [Audit](packages/audit/THIRD_PARTY.md), [Token](packages/token/THIRD_PARTY.md) and [Eye](apps/THIRD_PARTY.md) inventories and the `THIRD_PARTY.md` and `NOTICES.txt` files in each distribution.
