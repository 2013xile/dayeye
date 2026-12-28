---
slug: deploy
order: 8
title: Deploy & Env
summary: Set variables, publish a Cloud preview or run your own server, then give an agent access to the app.
prompts:
  - title: Update my Cloud settings
    prompt: |
      Check which Cloud app this Dayeye project is bound to. Run eye env list and ask which keys to change. Show me the proposed key names before writing. For secrets, use a private file I provide without displaying its contents. Apply approved updates in one eye env set command and verify the names and update times.
  - title: Check and update my preview
    prompt: |
      In this Dayeye project, confirm the linked Cloud app ID with me. Stop local dev, review pending migrations and confirm a backup. Run go test ./..., pnpm typecheck, pnpm build and browser tests. If they pass and I approve the target, run eye deploy and watch eye logs -f. Check sign-in and one existing record without printing private data.
  - title: Package for my server
    prompt: |
      Prepare this Dayeye app for a Linux VPS. Ask for the CPU architecture and domain. Use eye build for a single executable, include license notices, and prepare Docker and Caddy files with HTTPS, ORIGIN and a persistent DATA_DIR. Test locally and write start, stop, backup, restore and rollback instructions before any live changes.
  - title: Write a guide for another agent
    prompt: |
      Inspect this Dayeye app’s /openapi.json and ./bin/my-app cli --help. Write a short handoff with actual commands to check health, query a record and propose one update. Use placeholders for API_URL, ORIGIN and SESSION. Verify read-only examples with test data. Require confirmation for writes and never include a real cookie.
---

## Where environment variables live

Use the same variable names in each environment. Each keeps its own values.

- Local development reads `.env` from the project folder. Add one `KEY=VALUE` per line and restart `eye dev`.
- In Cloud, you or your agent can run `eye env` directly after `eye login` and `eye pull`. A project linked by `eye deploy --new` or `--bind` works too.
- On your server, set process variables or load `config.toml` with `CONFIG=config.toml`. Use lowercase keys such as `app_name` in the file. Process variables override `.env`, which overrides the file.

From the linked project, set two public values for an existing logo, check the names and update times, then remove the logo override to restore the default.

```sh
eye env set APP_NAME="North Pier" APP_LOGO=/assets/logo-v1.svg
eye env list
eye env unset APP_LOGO
```

Each batch restarts a running app once. Each deletion restarts it separately. For secrets, use `eye env set --from-file ~/.config/my-app.env` or read stdin with `--from-file -`. Keep values out of chat, Git and shell history.

## Update a Cloud preview

Stop `eye dev` with `Ctrl+C`. Ask your agent to run the tests, check which app is linked and review database changes. In a project you pulled from Cloud, run these commands from the project folder.

```sh
eye deploy
eye logs -f
```

Eye builds and uploads your updated program. The Cloud database and environment variables stay in place. Watch the logs while you open a familiar record. Press `Ctrl+C` to stop following the logs.

> Back up data before deploying a migration. The new program can change tables when it starts. Keep your source in Git too.

## Run it on your own server

You can move to a Linux VPS, a Docker container or an internal server without a Cloud account. [Eye](https://github.com/2013xile/dayeye#build-and-deploy) packs the Go backend and React frontend into one executable. Use `eye build` for your own machine. For a 64-bit Intel or AMD Linux server, use this example.

```sh
eye build --os linux --arch amd64
```

1. Copy `bin/my-app` and the license and notice files to the server. Choose `arm64` instead for an ARM64 host.
2. Set `ORIGIN` to your public URL and put Caddy or Nginx in front for HTTPS. Keep setup private until the first admin exists.
3. Persist `DATA_DIR` outside the container. Back it up along with any external database and test a restore.

## Let an agent use the app

Ask your agent to register every new API as a typed Huma operation. Dayeye automatically lists those operations in `/openapi.json` and exposes them through the app's own CLI. Another agent or script can call them without driving a browser.

```sh
./bin/my-app cli --help
./bin/my-app cli system health --json
```

Try the health check with the server running. For a remote app, set `API_URL` and `ORIGIN`. Give private commands a limited account's `SESSION` through the environment. Keep the cookie out of chat. Start with a read and review any proposed change before writing.
