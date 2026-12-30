# ![Dayeye — The right start for vibe coding](assets/dayeye-banner.png)

<p align="center">
  <a href="https://dayeye.dev">Website</a> ·
  <a href="https://dayeye.dev/docs">Docs</a> (<a href="https://dayeye.dev/zh/docs">中文</a> / <a href="https://dayeye.dev/ja/docs">日本語</a>) ·
  <a href="https://dayeye.dev/ui">UI Blocks</a> ·
  <a href="https://cloud.dayeye.dev">Dayeye Cloud</a> ·
  <a href="https://dayeye.dev/llm.txt">llm.txt</a>
</p>

<p align="center">
  <sub><strong>dayeye</strong> <code>/ˈdeɪˌaɪ/</code> <em>n.</em> — An archaic or dialect term for the daisy, recorded in print as early as the 1850s.</sub>
</p>

> [!NOTE]
> **Experimental** — Dayeye is in early development and evolving rapidly. APIs, project conventions, optional Go packages, and UI blocks may change before `1.0`.

No coding background needed, and no rebuilding login, databases, or other basics from scratch. Build with your favorite coding agent, own your code, and deploy anywhere.

## Just skip reading this page

It's the Age of Agents. Paste this into **Claude Code**, **Codex**, **Cursor**, or **OpenCode** — let it read [`dayeye.dev/llm.txt`](https://dayeye.dev/llm.txt) and tell you what Dayeye is and how to start:

```text
Please read https://dayeye.dev/llm.txt and tell me what Dayeye is, how it compares to standard web frameworks, Supabase, or PocketBase, what advantages it brings for building apps, and how we should get started.
```

## Why Dayeye

Coding agents make it possible to build apps without knowing how to code, yet starting from scratch every time still takes a lot of effort.

Stack choices, login, databases, a basic UI, and project rules have to be rebuilt on almost every project. Non-technical builders don't know what to pick, agents produce a different setup each time, and the same pitfalls keep coming back.

The catch: there is a lot to get right, and your time is expensive. Leave the groundwork to us and focus on what you want to build. Dayeye gives you a clean **Go + React** codebase that compiles to a **single executable**:

- **Multi-database ready**: Zero-config SQLite for local dev and preview; switch to PostgreSQL or MySQL whenever you go live.
- **Modular packages & UI blocks**: Opt-in Go packages for SSO, mail, verification, 2FA, API tokens, and audit logs, paired with reusable app blocks built on [shadcn/ui](https://ui.shadcn.com) and [Base UI](https://base-ui.com).
- **Agent-callable by default**: Every API automatically generates OpenAPI 3.1 and a standalone CLI, so agents and scripts can operate your app natively.

No black-box runtime. **Own your code and deploy it anywhere.**

## What's inside

| Pillar | What you get |
| --- | --- |
| **Modular Packages** | Lean starter by default; add only the `packages/*` modules your app needs. |
| **Starter UI & Blocks** | Responsive navigation layout, email/password login, SQL sessions, RFC 8628 device auth, `i18next` i18n (EN/ZH), and light/dark themes. |
| **Multi-Database Ready** | SQLite zero-config for dev and preview; switch to PostgreSQL or MySQL for production by adding the driver and setting `DATABASE_URL`. |
| **Agent-Ready Conventions** | Built-in `AGENTS.md`, `.agents/skills/develop/SKILL.md`, and Go + Playwright verification suites. |
| **Agent-Callable by Default** | Typed APIs auto-generate `/openapi.json`, an embedded `cli` subcommand, and a standalone lightweight client (`eye build --cli`). |
| **Full-Stack Single Binary** | Go (`chi` + `Huma`) + React (`Vite` + `TanStack Router` + `Tailwind v4`), embedded into one executable with SQL migrations. |

## Quick start

### Requirements

- Go `1.27.5`
- Node.js `22` or `24`
- pnpm `11` or `12`

### Install Eye CLI and create an app

```sh
curl -fsSL https://dayeye.dev/install.sh | sh
export PATH="$HOME/.local/bin:$PATH"

eye new my-app
cd my-app
eye dev
```

Open [http://127.0.0.1:5173](http://127.0.0.1:5173) and create your first administrator account.

When ready to ship:

```sh
eye build          # Single full-stack binary (bin/my-app)
eye build --cli    # Lightweight standalone App CLI (bin/my-app-cli)
eye deploy         # Deploy to Dayeye Cloud (auto-creates on first run)
```

<details>
<summary><strong>Build from source (before a release is published or for local development)</strong></summary>

From the root of this repository (requires Git and Python 3 in addition to Go, Node.js, and pnpm):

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

You can also run the starter directly inside `templates/default`:

```sh
cd templates/default
pnpm install --frozen-lockfile
CGO_ENABLED=0 go run .   # Terminal 1
pnpm dev                 # Terminal 2
```

</details>

## Guides

All guides live in [`docs/`](docs/) and are published with copyable Agent prompts and live UI previews at [dayeye.dev/docs](https://dayeye.dev/docs):

- [Quick Start](https://dayeye.dev/docs/quick-start) — Prerequisites, Eye CLI installation, and creating your first project
- [App Name & Logo](https://dayeye.dev/docs/branding) — Configure `app_name`, `app_logo`, `public/logo.svg`, and adaptive `public/favicon.svg`
- [Theme & Visual Style](https://dayeye.dev/docs/theme) — Apply shadcn/ui & Tailwind v4 themes and verify light/dark contrast
- [Languages & i18n](https://dayeye.dev/docs/i18n) — Add translations with typed `i18next` / `react-i18next` JSON resources
- [Build Pages & Features](https://dayeye.dev/docs/build-app) — Add migrations, Huma endpoints, pages, and tests
- [Databases](https://dayeye.dev/docs/databases) — Start on SQLite and switch to PostgreSQL or MySQL
- [Deploy & Configuration](https://dayeye.dev/docs/deploy) — Embed `config.toml`, manage `eye env`, deploy to Cloud, or self-host

## Extensions

The starter stays lean by default. Install optional Go modules only when your application needs them:

| Module | Description | Docs |
| --- | --- | --- |
| [`packages/sso`](packages/sso/README.md) | GitHub, Google, and standard OIDC sign-in with PKCE and nonce binding | [SSO Guide](https://dayeye.dev/docs/sso) |
| [`packages/mail`](packages/mail/README.md) | Transactional email via SMTP, Resend, or a local development file | [Mail Guide](https://dayeye.dev/docs/mail) |
| [`packages/verify`](packages/verify/README.md) | Expiring single-use verification links and numeric OTP codes | [Verify Guide](https://dayeye.dev/docs/verify) |
| [`packages/mfa`](packages/mfa/README.md) + `packages/mfa/totp` | Authenticator app 2FA (TOTP), AES-256-GCM secret encryption, and recovery codes | [MFA Guide](https://dayeye.dev/docs/mfa) |
| [`packages/audit`](packages/audit/README.md) | Structured, transaction-aware audit logs with secret redaction | [Audit Guide](https://dayeye.dev/docs/audit) |
| [`packages/token`](packages/token/README.md) | Scoped, revocable personal and organization API tokens | [Token Guide](https://dayeye.dev/docs/token) |

```sh
go get github.com/2013xile/dayeye/packages/sso@v0.1.0
go get github.com/2013xile/dayeye/packages/mail@v0.1.0
go get github.com/2013xile/dayeye/packages/verify@v0.1.0
go get github.com/2013xile/dayeye/packages/mfa/totp@v0.1.0
go get github.com/2013xile/dayeye/packages/audit@v0.1.0
go get github.com/2013xile/dayeye/packages/token@v0.1.0
```

## UI blocks

Reusable business UI blocks built on shadcn/ui and Base UI are maintained in [`ui/`](ui/) and showcased with desktop/tablet/mobile previews at [dayeye.dev/ui](https://dayeye.dev/ui).

Install any block directly into a project via the shadcn registry:

```sh
npx shadcn@latest add https://dayeye.dev/r/data-table.json
```

Available blocks include `app-shell`, `preferences-panel`, `auth-flow`, `device-approve`, `api-tokens`, `totp-setup-dialog`, `data-table`, `runtime-log-viewer`, and `env-secrets-editor` (browse [`registry.json`](https://dayeye.dev/r/registry.json)).

## Repository structure

| Path | Description |
| --- | --- |
| [`templates/default`](templates/default/README.md) | Default Go + React starter template |
| [`examples/crm`](examples/crm/README.md) | Early CRM example (work in progress) |
| [`apps/eye`](apps/eye) | `eye` CLI (`new`, `dev`, `build`, `build --cli`, `login`, `deploy`, `env`, `pull`, `logs`, `cloud`) |
| [`core`](core/README.md) | Shared Go runtime packages (`config`, `db`, `server`, `auth`, `cli`, `log`) |
| [`packages`](packages) | Optional Go extension modules (`sso`, `mail`, `verify`, `mfa`, `audit`, `token`) |
| [`ui`](ui) | Shared shadcn/ui + Base UI primitives, business blocks, and theme tokens |
| [`docs`](docs) | Canonical Markdown documentation (`en`, `zh`, `ja`) synced to `dayeye.dev` |

## Dayeye Cloud & Eye CLI

Dayeye works completely standalone and self-hosted without any Cloud account. When you want hosted previews:

```sh
eye login https://cloud.dayeye.dev
eye deploy
eye env set --from-file ~/.config/my-app.env
eye logs -f
```

You can also inspect and call Cloud operations directly via `eye cloud --help`, or pull an existing preview (`eye pull <app-id> ./my-app`) with its source template and SQLite snapshot.

## Development & verification

<details>
<summary><strong>Contributor commands (UI sync, Go/Playwright tests, release builds)</strong></summary>

- **Sync shared UI copies** after editing `ui/`:
  ```sh
  node scripts/sync-ui.mjs
  node scripts/sync-ui.mjs --check
  ```
- **Run Go unit & race tests across all modules**:
  ```sh
  for module in core packages/sso packages/mail packages/verify packages/mfa packages/audit packages/token apps; do
    (cd "$module" && GOWORK=off CGO_ENABLED=0 go vet ./... &&
      GOWORK=off CGO_ENABLED=0 go test -count=1 ./... &&
      GOWORK=off CGO_ENABLED=1 go test -race -count=1 ./...)
  done
  ```
- **Run starter, CRM, and Eye CLI verification** (requires Playwright Chromium; optionally set `TEST_DATABASE_URL` and `TEST_MYSQL_URL`):
  ```sh
  scripts/verify/verify.sh templates/default
  scripts/verify/verify.sh examples/crm
  scripts/verify/verify-eye.sh
  ```
- **Build & verify a release archive**:
  ```sh
  scripts/build-eye-release.sh
  (cd bin/eye-release && sha256sum -c SHA256SUMS)
  ```
- **Export a standalone project directory**:
  ```sh
  scripts/export-project.sh templates/default
  ```

</details>

## License

Dayeye, Dayeye Core, optional packages (`sso`, `mail`, `verify`, `mfa`, `audit`, `token`), the `eye` CLI, and the original code in the templates are licensed under the [Apache License 2.0](LICENSE).

Third-party components retain their respective licenses; see [`core/THIRD_PARTY.md`](core/THIRD_PARTY.md), [`apps/THIRD_PARTY.md`](apps/THIRD_PARTY.md), and the `THIRD_PARTY.md` / `NOTICES.txt` files in each package and distribution.
