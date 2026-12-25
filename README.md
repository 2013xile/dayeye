# ![Dayeye — The right start for vibe coding](assets/dayeye-banner-v2.png)

Dayeye gives you the source for a Go and React business application you can develop with a coding agent. Build the frontend into the Go executable, keep your data in SQLite or PostgreSQL, and deploy on your own server.

| Project | What you can try |
| --- | --- |
| [Starter](templates/default/README.md) | Set up the first administrator, sign in and explore a bilingual dashboard. |
| [Trade CRM](examples/crm/README.md) | Work with sample customers, record follow-ups and test access rules. |
| [Eye CLI](apps/eye) | Create a project, run the development servers and build a standalone executable. |

## Quick start

Install Git, Python 3, Go 1.27.5, Node.js 22 or 24 and pnpm 11 or 12. From the repository root, build Eye and start an application.

```sh
scripts/build-eye.sh
export PATH="$PWD/bin:$PATH"
eye version
eye new my-app
cd my-app
eye dev
```

Open [the development server](http://127.0.0.1:5173) and create the first administrator. Press Ctrl+C to stop both servers. Eye embeds the templates, so project creation works offline. Development and builds need the dependencies or a populated package cache.

To explore the CRM, run the following commands from the repository root. Use an empty data directory and synthetic data only.

```sh
eye new my-crm --template crm
cd my-crm
APP_DEMO_MODE=true eye dev
```

## Run the starter from source

In [templates/default](templates/default/README.md), run `pnpm install --frozen-lockfile`. Start `CGO_ENABLED=0 go run .` in one terminal and `pnpm dev` in another. Open [localhost on port 5173](http://127.0.0.1:5173). Press Ctrl+C in each terminal to stop.

For the [CRM example](examples/crm/README.md), install the locked dependencies in `examples/crm` and run `APP_DEMO_MODE=true APP_DATA_DIR=./data/demo CGO_ENABLED=0 go run .` alongside `pnpm dev`.

## Hand off a project

Run `scripts/export-project.sh templates/default` or `scripts/export-project.sh examples/crm`. Give the exported directory to a new developer or coding agent. Each project includes setup instructions, agent guidance and tests. The CRM also includes business rules.

The export uses the working copies of tracked files. Review local edits for sensitive data before sharing the result.

## Build and deploy

From a generated project, stop the development servers and run `eye build`. For example, run `./bin/my-app` for the starter or `APP_DEMO_MODE=true ./bin/my-crm` for the CRM demo. The executable serves the frontend and API at [localhost on port 8080](http://127.0.0.1:8080). Set `APP_ORIGIN` to the browser origin when deploying elsewhere.

Use `eye build --os linux --arch amd64` to cross-compile. A successful build replaces the executable in `bin/`.

Ship the executable with `LICENSE`, `THIRD_PARTY.md` and `NOTICES.txt`. Store application data separately. Pause writes before backing up SQLite with `sqlite3 data/app.sqlite ".backup backup.sqlite"`. Restore into a fresh data directory and run `sqlite3 data/app.sqlite "PRAGMA integrity_check"` before starting the server.

For PostgreSQL, use protected connection settings. Create a dump with `pg_dump -Fc -f backup.dump`, restore it with `pg_restore --no-owner -d NEW_DATABASE backup.dump`, and verify sign-in and data before switching `DATABASE_URL`.

## Connect to Dayeye Cloud

Run `eye login CONTROL_URL`, check the code in your terminal and approve the request in your browser. Use the instance ID from the console.

```sh
eye pull APP_ID ./my-cloud-app
cd my-cloud-app
eye dev
# Stop the development servers and test your changes before publishing.
eye deploy
eye logs
eye open
```

`eye pull` downloads the initial template and a current SQLite snapshot. Keep your edits in Git. Deployment updates the running program and preserves the cloud database.

Set `EYE_CLOUD` to override the saved control URL. Without a configured or saved URL, Eye uses `http://127.0.0.1:9200`. Local development and standalone builds work without a Cloud account.

The Cloud service lives in a separate private repository. Maintainers can run `scripts/build-eye-release.sh` to produce `bin/eye-release/` with the template archives, license files, checksums and Linux and macOS executables for arm64 and amd64. Verify the release with `(cd bin/eye-release && sha256sum -c SHA256SUMS)`.

## Verify changes

Install Playwright Chromium as described in the starter README. Set `TEST_DATABASE_URL` to a dedicated PostgreSQL test database that allows schema creation. Run the checks from the repository root.

```sh
scripts/verify.sh templates/default
scripts/verify.sh examples/crm
scripts/verify-eye.sh
```

The application checks cover SQLite and PostgreSQL. The CLI tests need ports 5173, 8080 and 19082.

To test standalone delivery, run `scripts/build-eye.sh && scripts/release.sh` from a clean checkout. From the release directory printed by the script, run `node /path/to/dayeye/scripts/release-test.mjs`. This requires GNU time, gzip, Bubblewrap, sqlite3, psql, pg_dump, Playwright Chromium and local port 19085.

## License

Dayeye, the Eye CLI and the original code in both templates are available under the [Apache License 2.0](LICENSE). Third-party components retain their own licenses. See `THIRD_PARTY.md` and `NOTICES.txt` in each template.
