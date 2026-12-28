---
slug: deploy
order: 8
title: Deploy & Configuration
summary: Configure each environment, publish a preview or host the app yourself, then connect an external agent.
---

## Configuration and environment variables

Use the same keys in each environment and choose values separately. Process variables override `.env`, which overrides the configuration file.

- Local development reads `.env` in the project root. Use one `KEY=VALUE` per line and restart `eye dev`. To load a file, run `CONFIG=config.toml eye dev`.
- Dayeye Cloud keeps preview variables with the linked app. After `eye login`, you or your agent can run the commands below from the linked project.
- For self-hosting, set server environment variables or load `config.toml` with `CONFIG=config.toml`. Use lowercase keys such as `app_name` in TOML.

```sh
eye env list
eye env set KEY=VALUE OTHER_KEY=OTHER_VALUE
eye env unset KEY
```

Listing shows names and update times. Each change restarts a running preview. Use `eye env set --from-file .env` for a batch only after reviewing every key. Exclude local secrets and reserved keys such as `DATABASE_URL`. For external APIs, check the preview’s outbound allowlist. Outbound access may be disabled.

## Publish to Dayeye Cloud

Stop `eye dev` and back up data before applying migrations. In a project linked by `eye pull`, run the checks first.

```prompt
Check the linked app ID against <app ID>, run the tests and review pending migrations. Show me which settings need changes without printing values. Wait for my approval before deploying.
```

```sh
eye deploy
eye logs -f
```

The upload replaces the program and retains the preview database and variables. Press `Ctrl+C` to stop following logs.

## Host the app yourself

Run `eye build` for the target OS and CPU. The single executable includes the frontend. Run it directly or in Docker, set `ORIGIN` to the public URL and use Caddy for HTTPS. Persist and back up `DATA_DIR` outside the container.

```sh
CONFIG=config.toml ./bin/my-app serve
```

## Connect an external AI agent

Give the agent the running app’s `/openapi.json` for typed operations or let it use the built-in CLI. Set `API_URL` and `ORIGIN` for a remote app.

```sh
./bin/my-app cli --help
./bin/my-app cli system health --json
```

> Start with a read. For private operations, provide a limited account’s `SESSION` through the environment and review writes before execution.
