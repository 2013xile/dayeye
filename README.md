# Dayeye

Dayeye gives you the source for a Go and React business application you can develop with a coding agent. Build the frontend into the Go executable, keep your data in SQLite or PostgreSQL, and deploy on your own server.

## Run the starter from source

In [templates/default](templates/default/README.md), run `pnpm install --frozen-lockfile`. Start `CGO_ENABLED=0 go run .` in one terminal and `pnpm dev` in another. Open [localhost on port 5173](http://127.0.0.1:5173). Press Ctrl+C in each terminal to stop.

## Verify changes

Install Playwright Chromium as described in the starter README. Set `TEST_DATABASE_URL` to a dedicated PostgreSQL test database that allows schema creation. Run the checks from the repository root.

```sh
scripts/verify.sh templates/default
```
