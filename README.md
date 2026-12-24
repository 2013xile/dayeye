# Dayeye

Dayeye gives you the source for a Go and React business application you can develop with a coding agent. Build the frontend into the Go executable, keep your data in SQLite or PostgreSQL, and deploy on your own server.

| Project | What you can try |
| --- | --- |
| [Starter](templates/default/README.md) | Set up the first administrator, sign in and explore a bilingual dashboard. |
| [Trade CRM](examples/crm/README.md) | Work with sample customers, record follow-ups and test access rules. |

## Run the starter from source

In [templates/default](templates/default/README.md), run `pnpm install --frozen-lockfile`. Start `CGO_ENABLED=0 go run .` in one terminal and `pnpm dev` in another. Open [localhost on port 5173](http://127.0.0.1:5173). Press Ctrl+C in each terminal to stop.

For the [CRM example](examples/crm/README.md), install the locked dependencies in `examples/crm` and run `APP_DEMO_MODE=true APP_DATA_DIR=./data/demo CGO_ENABLED=0 go run .` alongside `pnpm dev`.

## Hand off a project

Run `scripts/export-project.sh templates/default` or `scripts/export-project.sh examples/crm`. Give the exported directory to a new developer or coding agent. Each project includes setup instructions, agent guidance and tests. The CRM also includes business rules.

The export uses the working copies of tracked files. Review local edits for sensitive data before sharing the result.

## Verify changes

Install Playwright Chromium as described in the starter README. Set `TEST_DATABASE_URL` to a dedicated PostgreSQL test database that allows schema creation. Run the checks from the repository root.

```sh
scripts/verify.sh templates/default
scripts/verify.sh examples/crm
```
