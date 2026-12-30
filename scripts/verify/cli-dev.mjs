import { chromium } from "playwright";
import { spawn, execFileSync } from "node:child_process";
import { readFileSync, writeFileSync } from "node:fs";
import { once } from "node:events";
import { setTimeout as wait } from "node:timers/promises";
import assert from "node:assert/strict";
import { createServer } from "node:net";

const browser = await chromium.launch();
const pg = process.env.TEST_DATABASE_URL;
const schema = "eye_" + crypto.randomUUID().replaceAll("-", "");
const db = pg ? new URL(pg) : null;
function sql(query) {
  execFileSync("psql", ["-X", "-v", "ON_ERROR_STOP=1", "-c", query], {
    env: {
      ...process.env,
      PGHOST: db.hostname,
      PGPORT: db.port,
      PGUSER: db.username,
      PGPASSWORD: db.password,
      PGDATABASE: db.pathname.slice(1),
    },
    stdio: "ignore",
  });
}
if (db) {
  sql("create schema " + schema);
  db.searchParams.set("search_path", schema);
}
const go = "server/routes.go";
const localeFile = "client/locales/en.json";
const read = (f) => readFileSync(f, "utf8");
const src = read(go);
const locale = read(localeFile);
const config = read("config.toml");
const dev = spawn(process.env.EYE, ["dev"], {
  env: { ...process.env, DATABASE_URL: db?.href || "" },
  stdio: ["ignore", "pipe", "pipe"],
});
const done = once(dev, "exit");
let log = "";
for (const s of [dev.stdout, dev.stderr])
  s.on("data", (b) => {
    log += b;
    process.stdout.write(b);
  });
async function until(check) {
  for (let i = 0; i < 300; i++) {
    if (dev.exitCode !== null) throw Error("dev stopped");
    if (await check().catch(() => false)) return;
    await wait(200);
  }
  throw Error("timed out: " + check);
}
try {
  const p = await browser.newPage({ locale: "en-US" });
  const base = "http://127.0.0.1:5173";
  await until(async () => (await fetch(base + "/api/health")).ok);
  writeFileSync("config.toml", 'app_name = "Restart check"\n');
  await until(
    async () =>
      (await (await fetch(base + "/api/setup")).json()).appName ===
      "Restart check",
  );
  await p.goto(base);
  await p.getByText("Create your admin account", { exact: false }).waitFor();
  writeFileSync(
    localeFile,
    locale.replace("Create your admin account", "HMR live check"),
  );
  await p.getByText(/HMR live check/).waitFor();
  const health = () =>
    p.evaluate(async () => await (await fetch("/api/health")).json());
  writeFileSync(go, src + "\ninvalid syntax\n");
  await until(async () => log.includes("compile failed"));
  assert.equal((await health()).ready, true);
  writeFileSync(
    go,
    src.replace('"ready": true', '"ready": true, "updated": true'),
  );
  await until(async () => (await health()).updated);
  await p.reload();
  await p.getByText(/HMR live check/).waitFor();
  await p.screenshot({ path: db ? "dev-pg.png" : "dev-sqlite.png" });
} finally {
  dev.kill("SIGTERM");
  await done;
  await browser.close();
  writeFileSync(localeFile, locale);
  writeFileSync(go, src);
  writeFileSync("config.toml", config);
  if (db) sql("drop schema " + schema + " cascade");
}
for (const port of [5173, 8080]) {
  const probe = createServer().listen(port, "127.0.0.1");
  await once(probe, "listening");
  probe.close();
}
console.log(
  "E02 config restart, HMR, compile recovery, cleanup OK",
  pg ? "postgres" : "sqlite",
);
