---
slug: quick-start
order: 1
title: Quick Start
summary: Start a blank app on your computer or bring a Cloud preview home. Your coding agent can handle the terminal.
prompts:
  - title: Start my first Dayeye app
    prompt: |
      Check my OS, Go, Node.js, pnpm and Eye versions against the Dayeye README. Explain what is missing and help me install it. Create my-app in a new folder with eye new, start eye dev there and check the page in a browser. Tell me where to create the first administrator myself and how to stop and restart the app.
  - title: Bring my preview to this computer
    prompt: |
      Ask me for the Dayeye Cloud console URL and app ID. Guide me through eye login in my browser, then use eye pull to download the project into a new ./my-app folder. Protect the data snapshot from Git. Start it locally, explain where the home page, API and data live in plain English, and leave Cloud unchanged.
---

## Get your tools ready

Open an empty workspace in Claude Code, Codex, Cursor or OpenCode. Paste the first prompt above. Your coding agent can check your computer and install missing tools for you.

- Go 1.27.5 runs the server.
- Node.js 22 or 24 and pnpm 11 or 12 build the screens.
- `eye` is the command you use to create, run and ship an app.

On macOS or Linux, install Eye and put it on your terminal's search path. Add the `export` line to your shell profile to keep it after closing the terminal.

```sh
curl -fsSL https://dayeye.dev/install.sh | sh
export PATH="$HOME/.local/bin:$PATH"
eye version
```

If a release isn't available yet, ask your agent to follow the [source setup](https://github.com/2013xile/dayeye#quick-start). Then pick one of the two paths below.

## Start locally from scratch

```sh
eye new my-app
cd my-app
eye dev
```

1. Leave that terminal open. Visit [your local app](http://127.0.0.1:5173).
2. Enter your display name, email and password to create the first administrator.
3. Sign in. Press `?` or click Guide to reopen this guide anytime in a local development or demo app.

Press `Ctrl+C` to stop. Next time, open the same folder and run `eye dev`.

## Continue a Cloud preview locally

Create a blank app in [Dayeye Cloud](https://cloud.dayeye.dev). Copy its app ID and the console address. Replace both placeholders below, including the angle brackets. Approve the login in your browser.

```sh
eye login <cloud-url>
eye pull <app-id> ./my-app
cd my-app
eye dev
```

> You get the full original template source and a copy of the current SQLite database. If you already created an admin online, use that account locally. Keep data private and save later code changes in Git. Cloud deployments store the built program.

From the linked folder, your agent can inspect Cloud keys with `eye env list`, change a name with `eye env set APP_NAME="North Pier"` or restore the default with `eye env unset APP_NAME`. See [Deploy & Env](/docs/deploy) before changing a running preview.
