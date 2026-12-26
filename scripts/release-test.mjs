// Run on the host. Only the static binary and private data directory enter the target.
import { spawn, execFileSync } from "node:child_process";
import { once } from "node:events";
import { setTimeout as wait } from "node:timers/promises";
import { mkdirSync, readFileSync, existsSync, appendFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { createRequire } from "node:module";
import assert from "node:assert/strict";
const work = process.cwd();
if (!existsSync(work + "/core-proxy")) {
  execFileSync(
    fileURLToPath(new URL("./local-core-proxy.sh", import.meta.url)),
    [work + "/core-proxy"],
  );
}
Object.assign(
  process.env,
  JSON.parse(
    execFileSync(
      "bash",
      [
        fileURLToPath(new URL("./core-env.sh", import.meta.url)),
        work + "/core-proxy",
      ],
      { encoding: "utf8" },
    ),
  ),
);
process.env.GOWORK = "off";
for (const name of ["cli-default", "cli-crm", "manual-default", "manual-crm"]) {
  execFileSync("go", ["mod", "download", "github.com/2013xile/dayeye/core"], {
    cwd: work + "/" + name,
  });
}
execFileSync("sha256sum", ["-c", "SHA256SUMS"]);
const { chromium } = createRequire(work + "/manual-default/package.json")(
  "playwright",
);
const browser = await chromium.launch();
const base = "http://127.0.0.1:19085";
const read = (f) => readFileSync(f, "utf8");
async function verify(name, pg) {
  const demo = name.endsWith("-crm");
  const label = name + "-" + (pg ? "pg" : "sqlite");
  const tag = "release_" + crypto.randomUUID().replaceAll("-", "");
  const dir = work + "/" + tag;
  mkdirSync(dir);
  const db = pg ? new URL(process.env.TEST_DATABASE_URL) : null;
  const env = db
    ? {
        PGHOST: db.hostname,
        PGPORT: db.port,
        PGUSER: db.username,
        PGPASSWORD: db.password,
        PGDATABASE: db.pathname.slice(1),
      }
    : {};
  const sql = (...args) =>
    execFileSync("psql", ["-X", "-v", "ON_ERROR_STOP=1", ...args], {
      env,
      stdio: "ignore",
    });
  if (db) {
    sql("-c", "create schema " + tag);
    db.searchParams.set("search_path", tag);
  }
  let child, done, pid;
  async function start(volume) {
    const before = performance.now();
    child = spawn(
      "/usr/bin/bwrap",
      [
        "--die-with-parent",
        "--ro-bind",
        work + "/" + (pg ? label : name) + ".app",
        "/app",
        "--dev",
        "/dev",
        "--bind",
        volume,
        "/data",
        "--chdir",
        "/",
        "--",
        "/app",
      ],
      {
        env: {
          DAYEYE_DEMO_MODE: String(demo),
          DAYEYE_ADDR: base.slice(7),
          DAYEYE_ORIGIN: base,
          DATABASE_URL: db?.href ?? "",
        },
        stdio: "inherit",
      },
    );
    done = once(child, "exit");
    for (let i = 0; i < 300; i++) {
      if (child.exitCode !== null) throw Error("unexpected exit");
      if (
        await fetch(base + "/api/health")
          .then((r) => r.ok)
          .catch(() => false)
      ) {
        const ms = Math.round(performance.now() - before);
        pid = Number(
          read("/proc/" + child.pid + "/task/" + child.pid + "/children")
            .trim()
            .split(" ")[0],
        );
        assert(pid > 0);
        const root = "/proc/" + pid + "/root/";
        assert(
          existsSync(root + "app") &&
            !existsSync(root + "usr") &&
            !existsSync(root + "bin"),
        );
        return ms;
      }
      await wait(10);
    }
    throw Error("health timeout");
  }
  async function stop() {
    process.kill(pid, "SIGTERM");
    const [code] = await done;
    assert.equal(code, 0);
    child = null;
  }
  const p = await browser.newPage({ locale: "zh-CN" });
  const pass = crypto.randomUUID();
  async function login(first) {
    await p.goto(base + (demo ? "/customers?id=c01" : "/"));
    if (!first)
      assert.equal((await p.request.get(base + "/api/me")).status(), 200);
    if (demo) {
      if (first) await p.getByText(/A 组销售/).click();
      await p.locator("textarea").waitFor();
      if (first) {
        await p.locator("textarea").fill(tag);
        await p.getByText("保存跟进").click();
        await p.getByText("v4").waitFor();
      }
      await p.reload();
      await p.getByText("v4").waitFor();
      await p.locator("dialog section").getByText(tag).waitFor();
    } else {
      if (first) {
        await p.locator("[name=displayName]").fill("Backup");
        await p.locator("[name=email]").fill("backup@example.org");
        await p.locator("[name=password]").fill(pass);
        await p.getByText("创建并继续").click();
      }
      if (first) {
        await p.getByRole("heading", { name: "登录" }).waitFor();
        await p.locator("[name=email]").fill("backup@example.org");
        await p.locator("[name=password]").fill(pass);
        await p.getByRole("button", { name: "登录", exact: true }).click();
      }
      await p
        .getByRole("heading", {
          name: "The right start for vibe coding business apps",
          exact: true,
        })
        .waitFor();
      assert.equal(await p.locator(".bento-cell").count(), 6);
      await p.goto(base + "/unknown");
      await p.getByText(/页面不存在/).waitFor();
    }
    const me = await (await p.request.get(base + "/api/me")).json();
    assert.equal(
      me.email,
      demo ? "linxia@yuanfan.example" : "backup@example.org",
    );
    for (const path of ["/assets/nothing.js", "/api/missing"]) {
      const r = await p.request.get(base + path, {
        headers: { Accept: "text/html" },
      });
      assert.equal(r.status(), 404);
      if (path.startsWith("/api"))
        assert.equal((await r.json()).code, "NOT_FOUND");
    }
  }
  p.setDefaultTimeout(9000);
  try {
    const ms = await start(dir);
    await login(true);
    const rss = read("/proc/" + pid + "/status").match(/VmRSS:\s+(\d+)/)[1];
    await p.screenshot({ path: label + ".png" });
    await stop();
    await start(dir);
    await login(false);
    await stop();
    const restored = dir + "-restore";
    mkdirSync(restored);
    if (db) {
      execFileSync(
        "pg_dump",
        ["--no-owner", "--no-privileges", "-n", tag, "-f", dir + "/dump.sql"],
        { env },
      );
      sql("-c", "ALTER SCHEMA " + tag + " RENAME TO " + tag + "_old");
      sql("-f", dir + "/dump.sql");
    } else {
      execFileSync("sqlite3", [
        dir + "/app.sqlite",
        ".backup " + restored + "/app.sqlite",
      ]);
      assert.equal(
        execFileSync(
          "sqlite3",
          [restored + "/app.sqlite", "pragma integrity_check"],
          { encoding: "utf8" },
        ).trim(),
        "ok",
      );
    }
    await start(restored);
    await login(false);
    await stop();
    console.log(label, ms, rss, "F01 F02 OK");
    appendFileSync("runtime.txt", label + " " + ms + " " + rss + "\n");
  } finally {
    if (child?.exitCode === null) child.kill();
    await p.close();
    if (db)
      sql(
        "-c",
        "DROP SCHEMA IF EXISTS " +
          tag +
          " CASCADE; DROP SCHEMA IF EXISTS " +
          tag +
          "_old CASCADE",
      );
  }
}
try {
  for (const name of [
    "manual-default",
    "cli-default",
    "manual-crm",
    "cli-crm",
  ]) {
    await verify(name, false);
    if (process.env.TEST_DATABASE_URL) {
      // Build an opt-in PostgreSQL variant without changing the release files.
      const dir = work + "/" + name + "-pg";
      execFileSync("rsync", [
        "-a",
        "--exclude=node_modules",
        "--exclude=bin",
        work + "/" + name + "/",
        dir,
      ]);
      execFileSync(
        fileURLToPath(new URL("./test-drivers.sh", import.meta.url)),
        [dir],
      );
      execFileSync("go", ["build", "-trimpath", "-o", dir + ".app", "."], {
        cwd: dir,
        env: { ...process.env, CGO_ENABLED: "0" },
      });
      await verify(name, true);
    }
  }
} finally {
  await browser.close();
}
