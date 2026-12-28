---
slug: deploy
order: 8
title: Deploy & Configuration
summary: Configure each environment, publish a preview or host the app yourself, then connect an external agent.
---

## What belongs in Git?

- Shared settings belong in `config.toml`. Commit non-sensitive values such as `app_name` and `app_logo`. Both `eye deploy` and `eye build` embed the file in the executable.
- Secrets and environment-specific overrides stay out of Git. Use an untracked `.env` locally, `eye env` on Dayeye Cloud and server environment variables or a private `CONFIG` file when self-hosting.

Use one `KEY=VALUE` per line in `.env` and restart `eye dev` after editing it. Process variables override `.env`, which overrides disk settings, which override embedded defaults.

## Publish to Dayeye Cloud

Sign in once with `eye login <cloud-url>`. Stop `eye dev`, run tests and back up data before migrations.

```prompt
Check the deployment target for <project name>. Tell me which app will be updated or whether Eye will create one. Run tests, review migrations and list required variable names without values. Wait for my approval before deploying.
```

From the project root, run one command.

```sh
eye deploy
```

On first deploy, Eye creates an app from the template in `.dayeye/project.json` and saves the binding in `.dayeye/cloud.json`. Subsequent deploys and projects linked by `eye pull` update the same app, preserving its database and variables. To target an existing app from an unbound project, use `eye deploy --bind <app-id>`. Follow logs with `eye logs -f` and press `Ctrl+C` to stop.

## Manage Cloud variables

In the linked project, use a private file for secrets to keep them out of shell history. Include only variables intended for this app. Cloud reserves keys such as `DATABASE_URL`.

```sh
eye env set --from-file ~/.config/my-app.env
eye env list
eye env unset APP_NAME
```

Listings show only names and update times. Changes restart a running preview. Removing an override restores the default. Check the outbound allowlist before calling external APIs. Outbound access may be disabled.

## Host the app yourself

Build for the server’s OS and CPU. The executable includes the frontend and shared settings.

```sh
eye build
./bin/my-app serve
```

At startup, a `config.toml` in the working directory overrides embedded values. To select a different file, export `CONFIG=/etc/my-app/settings.toml`. The selected file must exist and be readable. Set `ORIGIN` to the public URL, use Caddy for HTTPS and back up `DATA_DIR`. In Docker, persist that directory outside the container.

## Connect an external AI agent

Give the agent the running app’s `/openapi.json` for typed operations or let it use the built-in CLI. Set `API_URL` and `ORIGIN` for a remote app.

```sh
./bin/my-app cli --help
./bin/my-app cli system health --json
```

> Start with a read. For private operations, provide a limited account’s `SESSION` through the environment and review writes before execution.
