---
slug: quick-start
order: 1
title: Quick Start
summary: Create a local Dayeye app or continue working on an existing preview.
---

Open an empty folder in your coding agent. Replace `<project-name>` with a folder name such as `my-app`.

```prompt
Check Go, Node.js, pnpm and the eye CLI against the Dayeye README. Help me install missing tools, create <project-name> with eye new and start eye dev in that folder. Verify the local URL and show me where to create the first administrator.
```

## Prepare the tools yourself

- Use Go 1.27.5, Node.js 22 or 24 and pnpm 11 or 12.
- Install the `eye` CLI on macOS or Linux with the commands below. If a release is unavailable, follow the [source setup](https://github.com/2013xile/dayeye#quick-start).

```sh
curl -fsSL https://dayeye.dev/install.sh | sh
export PATH="$HOME/.local/bin:$PATH"
eye version
```

## Start a new app

```sh
eye new my-app
cd my-app
eye dev
```

1. Open [the local app](http://127.0.0.1:5173) and create the first administrator.
2. Sign in and press `?` to open the guide. Press `Esc` to close it.
3. Stop the servers with `Ctrl+C`. Run `eye dev` in the same folder to restart.

## Continue a Dayeye Cloud preview locally

For an existing preview, skip `eye new`. Copy the console URL and app ID, choose a new folder and approve the login in your browser.

```sh
eye login <cloud-url>
eye pull <app-id> ./my-app
cd my-app
eye dev
```

> The download contains the original template source and a current SQLite snapshot. Use your existing account and keep the snapshot out of Git.

See [Deploy & Configuration](/docs/deploy) when you’re ready to publish changes.
