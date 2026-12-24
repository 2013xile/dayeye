import { chromium } from "playwright";
import { spawn, execFileSync } from "node:child_process";
import { once } from "node:events";
import { mkdtempSync, rmSync, mkdirSync } from "node:fs";
import { tmpdir } from "node:os";
import { createServer } from "node:net";
import assert from "node:assert/strict";
import { setTimeout as wait } from "node:timers/promises";
const tmp = mkdtempSync(tmpdir() + "/dayeye-");
const bin = tmp + "/app";
const pg = process.env.TEST_DATABASE_URL;
const out = "test-results/" + (pg ? "pg" : "sqlite");
mkdirSync(out, { recursive: true });
execFileSync("go", ["build", "-tags=e2e", "-o", bin, "."], {
  env: { ...process.env, CGO_ENABLED: "0", GOWORK: "off" },
});
const browser = await chromium.launch();
async function scenario(width, test, demo = false) {
  const probe = createServer().listen(0, "127.0.0.1");
  await once(probe, "listening");
  const addr = "127.0.0.1:" + probe.address().port;
  probe.close();
  const url = "http://" + addr;
  const schema = "dayeye_" + crypto.randomUUID().replaceAll("-", "");
  const u = pg ? new URL(pg) : null;
  const sql = (query) =>
    execFileSync("psql", ["-X", "-v", "ON_ERROR_STOP=1", "-c", query], {
      env: {
        ...process.env,
        PGDATABASE: u.pathname.slice(1),
        PGHOST: u.hostname,
        PGPORT: u.port,
        PGUSER: decodeURIComponent(u.username),
        PGPASSWORD: decodeURIComponent(u.password),
        PGSSLMODE: u.searchParams.get("sslmode") || "prefer",
      },
      stdio: "ignore",
    });
  let db = "";
  if (pg) {
    const u = new URL(pg);
    u.searchParams.set("search_path", schema);
    sql("create schema " + schema);
    db = u.href;
  }
  const page = await browser.newPage({
    viewport: { width, height: width === 390 ? 844 : 960 },
    locale: "zh-CN",
  });
  page.setDefaultTimeout(6000);
  page.on("pageerror", console.error);
  let child;
  async function stop() {
    if (child && child.exitCode === null) {
      child.kill();
      await once(child, "exit");
    }
  }
  async function restart() {
    await stop();
    child = spawn(bin, [], {
      env: {
        ...process.env,
        APP_DEMO_MODE: String(demo),
        APP_ADDR: addr,
        APP_ORIGIN: url,
        APP_DATA_DIR: tmp + "/" + schema,
        DATABASE_URL: db,
      },
      stdio: "inherit",
    });
    for (let i = 0; i < 100; i++) {
      if (
        await fetch(url + "/api/health")
          .then((r) => r.ok)
          .catch(() => false)
      )
        return;
      await wait(100);
    }
    throw Error("server failed");
  }
  const shot = async (name) => {
    await page.evaluate(() => document.fonts.ready);
    await page.screenshot({
      path: out + "/" + name + width + ".png",
      fullPage: true,
    });
    assert(await page.evaluate(() => document.body.scrollWidth <= innerWidth));
  };
  try {
    await restart();
    await page.goto(url);
    await test(page, shot, restart, () =>
      pg
        ? sql(
            "ALTER TABLE " + schema + ".audit_events RENAME TO disabled_audit",
          )
        : execFileSync("sqlite3", [
            tmp + "/" + schema + "/app.sqlite",
            "ALTER TABLE audit_events RENAME TO disabled_audit",
          ]),
    );
    console.log(out, width, test.name, "OK");
  } catch (e) {
    await page.screenshot({ path: out + "/error.png" });
    throw e;
  } finally {
    await page.close();
    await stop();
    if (pg) sql("drop schema " + schema + " cascade");
  }
}
async function auth(p, shot, restart) {
  const key = (k) => p.keyboard.press(k),
    field = (k) => p.locator("[name=" + k + "]");
  await field("displayName").focus();
  await key("Enter");
  await p.getByRole("alert").first().waitFor();
  await field("displayName").fill("Ada");
  await key("Tab");
  await p.keyboard.type("ada@example.org");
  await key("Tab");
  const pass = crypto.randomUUID();
  await p.keyboard.type(pass);
  await key("Enter");
  const login = p.getByRole("heading", { name: "登录" });
  await login.waitFor();
  await field("password").fill("wrong");
  await key("Enter");
  await p.getByText(/邮箱或密码/).waitFor();
  const signIn = async () => {
    await field("email").fill("ada@example.org");
    await field("password").fill(pass);
    await key("Enter");
    await p.getByText("Agent Prompt").waitFor();
  };
  await signIn();
  await p.reload();
  await p.getByText("Agent Prompt").waitFor();
  assert.equal(
    (await (await p.request.get(new URL("/api/me", p.url()).href)).json())
      .displayName,
    "Ada",
  );
  await shot("home");
  await p.getByRole("tab", { name: "CLI" }).click();
  await p.getByText(/pnpm install/).waitFor();
  await p.getByLabel("Language").click();
  await p.getByText("Home", { exact: true }).first().waitFor();
  await p.getByLabel("Language").click();
  if (p.viewportSize().width === 390)
    await p.getByLabel("Toggle Sidebar").click();
  await p.locator("#account").press("Enter");
  await key("Tab");
  await key("Enter");
  await login.waitFor();
  await restart();
  await p.reload();
  await login.waitFor();
  await signIn();
}
try {
  const loginDemo = async (p, role = "林夏") => {
    await p.getByRole("button", { name: new RegExp(role) }).click();
    await p.locator("tbody tr").first().waitFor();
  };
  async function crm(p, shot, restart) {
    await loginDemo(p);
    const row = p.locator("#row-c01"),
      dialog = p.locator("dialog"),
      save = p.getByText("保存跟进"),
      note = p.locator("textarea");
    await shot("list");
    assert.deepEqual(await p.locator("[data-due] b").allTextContents(), [
      "18",
      "4",
      "4",
    ]);
    await row.press("Enter");
    await p.getByText(/FOB/).first().waitFor();
    await shot("sheet");
    await p.reload();
    await note.waitFor();
    if (p.viewportSize().width === 390)
      assert.equal((await dialog.boundingBox()).width, 390);
    await save.click();
    await p.getByRole("alert").first().waitFor();
    assert(await note.evaluate((el) => document.activeElement === el));
    await shot("invalid");
    await note.fill("确认交期");
    await save.click();
    await p.getByText(/已移出/).waitFor();
    await p.getByText("v4").waitFor();
    await p.keyboard.press("Escape");
    await dialog.waitFor({ state: "hidden" });
    await p.waitForFunction(() => document.activeElement.tagName === "TR");
    assert.equal(await row.count(), 0);
    assert.equal(await p.locator("[data-due=overdue] b").innerText(), "3");
    await p.reload();
    await p.locator("[data-due=all]").click();
    await row.click();
    await p.getByText("确认交期").first().waitFor();
    await p.keyboard.press("Escape");
    const last = p.locator("#row-c18");
    await last.focus();
    const y = await p.evaluate(() => scrollY);
    assert(y > 0);
    await last.press("Enter");
    await p.getByText("v4").waitFor();
    await p.keyboard.press("Escape");
    await p.waitForFunction(() => document.activeElement.id === "row-c18");
    assert.equal(await p.evaluate(() => scrollY), y);
    await p.getByText("新增客户").click();
    await p.locator("[name=name]").fill("Sunrise Ltd");
    await p.getByText("创建", { exact: true }).click();
    await p.locator("dialog h2").filter({ hasText: "Sunrise" }).waitFor();
    await p.keyboard.press("Escape");
    await p.locator("#query").fill("Sunri");
    await p.reload();
    await p.locator("td").filter({ hasText: "Sunrise" }).waitFor();
    assert.equal(await p.locator("tbody tr").count(), 1);
    await p.getByText("清空筛选").first().click();
    await row.waitFor();
    await restart();
    await p.reload();
    await loginDemo(p, "周明");
    await p.locator("td").filter({ hasText: "Sunrise" }).waitFor();
  }
  async function manager(p, shot) {
    await loginDemo(p, "主管");
    await p.getByText("主管", { exact: true }).waitFor();
    await p.getByText(/本组客户 · 只读/).waitFor();
    assert.deepEqual(await p.locator("[data-due] b").allTextContents(), [
      "20",
      "5",
      "5",
    ]);
    assert.equal(await p.locator("tbody tr").count(), 5);
    assert.equal(await p.getByText("新增客户").count(), 0);
    assert.equal(await p.locator("#row-c21").count(), 0);
    await shot("manager");
    await p.locator("#row-c19").press("Enter");
    const dialog = p.locator("dialog");
    await dialog.getByText("跟进记录").waitFor();
    await dialog.locator("section").getByText(/色卡报价/).waitFor();
    await dialog.getByText(/宋毅 · 只读/).waitFor();
    assert.equal(await dialog.locator("form,textarea").count(), 0);
    await shot("manager-history");
    await p.keyboard.press("Escape");
    await p.locator("[data-due=all]").click();
    await p.locator("#row-c18").waitFor();
    assert.equal(await p.locator("tbody tr").count(), 20);
    assert.equal(await p.locator("#row-c21").count(), 0);
    await p.goto(new URL("/customers?id=c21", p.url()).href);
    await dialog.getByText(/页面不存在或无权查看/).waitFor();
    assert.equal(await p.getByText(/Pacific Craft/).count(), 0);
    await p.goto(new URL("/customers?id=new", p.url()).href);
    await p.locator("#row-c19").waitFor();
    assert.equal(await p.locator("dialog,form").count(), 0);
    await p.getByLabel("Language").click();
    await p.getByText("Manager", { exact: true }).waitFor();
    await p.getByText(/Team customers · Read only/).waitFor();
    await shot("manager-en");
  }
  async function conflict(p, shot) {
    const base = p.url();
    await loginDemo(p);
    const b = await browser.newPage();
    try {
      await b.goto(base);
      await loginDemo(b);
      for (const page of [p, b]) {
        await page.locator("#row-c01").click();
        await page
          .locator("textarea")
          .fill(page === p ? "我的草稿" : "同事更新");
      }
      await b.getByText("保存跟进").click();
      await b.getByText("v4").waitFor();
      await p.getByText("保存跟进").click();
      await p.getByText(/版本冲突/).waitFor();
      await p
        .getByRole("alert")
        .getByText(/同事更新/)
        .waitFor();
      assert.equal(await p.locator("textarea").inputValue(), "我的草稿");
      await shot("conflict");
      p.once("dialog", (d) => d.dismiss());
      await p.keyboard.press("Escape");
      await p.getByText("基于最新版重提").click();
      await p.getByText("v5").waitFor();
    } finally {
      await b.close();
    }
  }
  async function rollback(p, shot, _restart, disable) {
    await loginDemo(p);
    await p.locator("#row-c01").click();
    await p.locator("textarea").fill("必须回滚");
    disable();
    await p.getByText("保存跟进").click();
    await p.getByText(/请核对/).waitFor();
    assert.equal(await p.getByText(/已保存跟进/).count(), 0);
    await p.reload();
    await p.getByText("v3").waitFor();
    assert.equal(await p.getByText("必须回滚").count(), 0);
  }
  async function timeout(p, shot) {
    await loginDemo(p);
    await p.locator("#row-c01").click();
    let writes = 0;
    await p.route("**/api/customers/c01/follow-ups", async (r) => {
      writes++;
      assert.equal((await r.fetch()).status(), 201);
      await r.abort("timedout");
    });
    await p.locator("textarea").fill("送达但未响应");
    await p.getByText("保存跟进").click();
    await p.getByText(/请核对/).waitFor();
    await shot("timeout");
    await p.reload();
    await p.getByText("v4").waitFor();
    assert.equal(writes, 1);
  }
  for (const width of [1440, 390]) {
    await scenario(width, auth);
    for (const test of [manager, crm, conflict, timeout, rollback])
      await scenario(width, test, true);
  }
} finally {
  await browser.close();
  rmSync(tmp, { recursive: true, force: true });
}
