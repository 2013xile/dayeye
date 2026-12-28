---
slug: quick-start
order: 1
group: guide
title: Quick Start
summary: All you need is a Coding Agent — get your first Dayeye app running in minutes.
---

## Let your Agent set everything up

Open Claude Code, Codex, Cursor, or OpenCode in an empty folder and send this prompt (replace `<project-name>` with a lowercase name like `my-app`):

```prompt
Read https://dayeye.dev/llm.txt first. Check whether Go, Node.js, pnpm, and the eye CLI are installed on my machine and help install anything missing. Then run eye new <project-name>, start eye dev inside the project, confirm the local app opens cleanly, and tell me the URL to create my first admin account.
```

## Or run the commands yourself

Make sure you have these ready first:

- Go, Node.js, and pnpm
- The `eye` CLI (installed by the first command below on macOS / Linux)

```sh
curl -fsSL https://dayeye.dev/install.sh | sh
export PATH="$HOME/.local/bin:$PATH"
eye new my-app
cd my-app
eye dev
```

1. Open [http://127.0.0.1:5173](http://127.0.0.1:5173) and create your first administrator account.
2. After signing in, click **Get Help** above **Settings** in the bottom-left sidebar to open the latest online documentation in a new tab.
3. Press `Ctrl+C` in the terminal to stop the dev server, and run `eye dev` again whenever you want to resume.

> If a prebuilt `eye` binary is not yet published for your machine, ask your Agent to build it from source following the [GitHub README](https://github.com/2013xile/dayeye#quick-start).

## Continue from a Dayeye Cloud preview

If you started with a blank app in Dayeye Cloud, pull the full source and data snapshot onto your computer so your Agent can build on it. Copy the control URL and app ID from the console:

```sh
eye login <cloud-url>
eye pull <app-id> ./my-app
cd my-app
eye dev
```

`eye login` prints a verification URL and code — open it in your browser and click approve.

> `eye pull` downloads the starter source plus a snapshot of your Cloud SQLite database. Sign in with the same admin account, and keep the local database snapshot out of Git.

When you are ready to ship, continue to [Deploy & Configuration](/docs/deploy).
