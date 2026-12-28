---
slug: deploy
order: 7
group: guide
title: Deploy & Configuration
summary: Keep config clean across environments, publish to Dayeye Cloud in one command, self-host anywhere, or ship a standalone App CLI.
---

## Two layers of configuration

- **Non-sensitive app config goes in `config.toml`**: settings like `app_name` and `app_logo` are committed to Git and embedded automatically by both `eye deploy` and `eye build`. Change them once and they work everywhere.
- **Secrets and environment overrides stay out of Git**: keep database URLs, SMTP passwords, and SSO secrets in `.env` locally, manage them with `eye env` on Dayeye Cloud, or pass server environment variables (or `CONFIG=/path/to/file.toml`) when self-hosting.

Precedence from highest to lowest: process environment variables > `.env` > config file on disk > embedded `config.toml`.

## Deploy to Dayeye Cloud in one command

If you haven't signed in yet, run `eye login <cloud-url>` and approve in your browser. Then, from your project folder:

```sh
eye deploy
```

- On the first run, Eye reads `.dayeye/project.json`, creates a Cloud app automatically, and saves the binding in `.dayeye/cloud.json`.
- Subsequent runs update the same app in place while keeping your Cloud database and secrets intact. To target an existing Cloud instance instead, run `eye deploy --bind <app-id>`.
- Stream live logs anytime with `eye logs -f` (press `Ctrl+C` to stop).

Manage Cloud secrets and runtime overrides with `eye env` (values are never printed back, and changes restart the running app cleanly):

```sh
eye env set KEY=VALUE
eye env set --from-file .env
eye env list
eye env unset KEY
```

> For safety, Dayeye Cloud previews restrict outbound requests to an allowlist — if your app calls external APIs, check the allowed domains in Cloud App Settings.

```prompt
Review my latest changes in <project-name>, run the tests to make sure everything passes, list any environment variables that need to be set in Cloud, and wait for my confirmation before running eye deploy.
```

## Self-host anywhere with a single binary

Zero Cloud lock-in. Build one self-contained executable (Go backend, React UI, and embedded `config.toml`):

```sh
eye build
./bin/my-app serve
```

Drop it onto any Linux VPS or Docker container, set `ORIGIN` to your public URL, put Caddy or Nginx in front for HTTPS, and back up `DATA_DIR` (or your external database). To override settings from a server file, set `CONFIG=/etc/my-app/config.toml`.

## Build a standalone App CLI for humans and AI Agents

Every API your Agent builds is automatically documented at `/openapi.json` and exposed as a CLI. Alongside `./bin/my-app cli`, you can build a lightweight client-only CLI binary (`eye build --cli`, without frontend assets or database drivers) to share with teammates or install on any machine running an AI Agent:

```sh
eye build --cli
./bin/my-app-cli login <your-app-url>
./bin/my-app-cli --help
```

Sign-in uses browser device authorization — no passwords or cookies pasted into terminals or chat prompts.
