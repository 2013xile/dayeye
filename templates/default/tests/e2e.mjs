import { createServer as createViteServer } from "vite";
import { chromium } from "playwright";
import { spawn, execFileSync } from "node:child_process";
import { once } from "node:events";
import {
  mkdtempSync,
  rmSync,
  mkdirSync,
  readdirSync,
  readFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { createServer } from "node:net";
import assert from "node:assert/strict";
import { setTimeout as wait } from "node:timers/promises";
for (const file of readdirSync("web/dist/assets")) {
  if (/\.(js|css)$/.test(file)) {
    assert.doesNotMatch(
      readFileSync("web/dist/assets/" + file, "utf8"),
      /Dayeye Guide|dayeye:open-guide|Start Building|开始构建|edge-dock|guide-card|Read AGENTS\.md and|阅读 AGENTS\.md 与/,
      "Development guide leaked into " + file,
    );
  }
}

const tmp = mkdtempSync(tmpdir() + "/dayeye-");
const bin = tmp + "/app";
const pg = process.argv.includes("--postgres") && process.env.TEST_DATABASE_URL;
const out = "test-results/" + (pg ? "pg" : "sqlite");
mkdirSync(out, { recursive: true });
execFileSync("go", ["build", "-o", bin, "."], {
  env: { ...process.env, CGO_ENABLED: "0", GOWORK: "off" },
});
const browser = await chromium.launch();
async function scenario(width, test) {
  const probe = createServer().listen(0, "127.0.0.1");
  await once(probe, "listening");
  const addr = "127.0.0.1:" + probe.address().port;
  probe.close();
  const backend = "http://" + addr;
  let url = backend;
  let vite;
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
    locale: test === auth && width === 390 ? "en-US" : "zh-CN",
  });
  page.setDefaultTimeout(test === guide ? 12000 : 6000);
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
        DAYEYE_ADDR: addr,
        DAYEYE_ORIGIN: url,
        DAYEYE_DATA_DIR: tmp + "/" + schema,
        DATABASE_URL: db,
      },
      stdio: "inherit",
    });
    for (let i = 0; i < 100; i++) {
      if (
        await fetch(backend + "/api/health")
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
      fullPage: !(await page.locator("dialog[open]").isVisible()),
      animations: "disabled",
    });
    assert(await page.evaluate(() => document.body.scrollWidth <= innerWidth));
  };
  try {
    if (test === guide) {
      vite = await createViteServer({
        server: { port: 15173, strictPort: false, proxy: { "/api": backend } },
        logLevel: "error",
      });
      await vite.listen();
      url = "http://127.0.0.1:" + vite.httpServer.address().port;
    }
    await restart();
    await page.goto(url);
    await test(page, shot, restart);
    console.log(out, width, test.name, "OK");
  } catch (e) {
    await page.screenshot({ path: out + "/error.png" });
    throw e;
  } finally {
    await page.close();
    await vite?.close();
    await stop();
    if (pg) sql("drop schema " + schema + " cascade");
  }
}
async function openSidebar(p) {
  if (!(await p.locator("aside").isVisible()))
    await p.getByLabel("Toggle Sidebar").click();
}

async function sidebarLink(p, name) {
  await openSidebar(p);
  await p.getByRole("link", { name, exact: true }).click();
}

const slogan = "The right start for vibe coding business apps";
const home = (p) => p.getByRole("heading", { name: slogan, exact: true });

async function productionHome(p, en = false) {
  await home(p).waitFor();
  assert.deepEqual(
    await p.locator(".bento-cell h2").allTextContents(),
    en
      ? [
          "Full-Stack Single Binary",
          "Modular Packages",
          "Agent-Callable by Default",
          "Multi-Database Ready",
          "Admin Foundation",
          "Agent-Ready Conventions",
        ]
      : [
          "单文件全栈架构",
          "按需装配的能力生态",
          "原生支持 Agent 调用",
          "多数据库支持",
          "企业级后台底座",
          "面向 Agent 的工程规范",
        ],
  );
  const visuals = await p
    .locator(".bento-visual")
    .evaluateAll((nodes) =>
      nodes.map((node) => node.getBoundingClientRect().toJSON()),
    );
  const tops = visuals.map((box) => box.top);
  assert(visuals.every((box) => box.width === visuals[0].width));
  assert.equal(tops.length, 6);
  for (let i = 0; i < tops.length; i += 2) {
    if (p.viewportSize().width === 390) assert(tops[i] < tops[i + 1]);
    else assert.equal(tops[i], tops[i + 1]);
  }
  assert.equal(await p.locator(".edge-dock, dialog, .hero-start").count(), 0);
  assert.equal(
    await p
      .getByRole("button", { name: /开始构建|Start Building|指南|GUIDE/ })
      .count(),
    0,
  );
  assert.equal(await p.locator("header button").count(), 1);
}

async function guide(p, shot) {
  const mobile = p.viewportSize().width === 390;
  const dock = p.locator(".edge-dock");
  const drawer = p.getByRole("dialog", { name: "Dayeye Guide" });
  const nav = drawer.getByRole("navigation");
  const toc = drawer.locator(".drawer-mobile-toc");
  const article = drawer.getByRole("article");
  const search = drawer.getByRole("searchbox");
  const hidden = { state: "hidden" };
  await p.getByLabel("Language").waitFor();
  assert.equal(await dock.count(), 0);
  const data = {
    displayName: "Ada",
    email: "ada@example.org",
    password: crypto.randomUUID(),
  };
  for (const path of ["setup", "session"]) {
    const r = await p.request.post(new URL("/api/" + path, p.url()).href, {
      data,
      headers: { Origin: new URL(p.url()).origin },
    });
    assert(r.ok(), String(r.status()));
  }
  await p.reload();
  await home(p).waitFor();
  await dock.getByText("指南").waitFor();
  assert.equal(await p.locator("header button").count(), 1);
  assert(
    await dock.evaluate((el) => {
      const style = getComputedStyle(el);
      return (
        style.backgroundColor ===
          getComputedStyle(document.querySelector("main")).backgroundColor &&
        style.color !== style.backgroundColor &&
        style.borderLeftWidth === "1px" &&
        style.borderRightWidth === "0px"
      );
    }),
  );
  assert.equal(await dock.locator("kbd").isVisible(), !mobile);
  const box = await dock.boundingBox();
  assert.equal(box.x + box.width, p.viewportSize().width);
  if (mobile) assert.equal(box.y + box.height, p.viewportSize().height - 20);
  else assert.equal(box.y + box.height / 2, p.viewportSize().height / 2);
  await shot("dev");
  await p.getByRole("button", { name: "开始构建" }).click();
  await article.getByRole("heading", { name: "起步" }).waitFor();
  await p.context().grantPermissions(["clipboard-read", "clipboard-write"]);
  await shot("start");
  assert.equal((await drawer.boundingBox()).width, mobile ? 390 : 700);
  await search.fill("no-such-chapter");
  await article.getByText("无匹配项。").waitFor();
  await search.press("?");
  await drawer.waitFor();
  await search.fill("PostgreSQL");
  await article.getByRole("heading", { name: "数据库" }).waitFor();
  assert.equal(await drawer.locator("nav button").count(), 1);
  await search.fill("");
  if (mobile) {
    await nav.waitFor(hidden);
    const before = await article.boundingBox();
    await toc.click();
    await nav.waitFor();
    assert.equal((await article.boundingBox()).y, before.y);
    assert((await nav.boundingBox()).y < before.y + 5);
    await shot("chapters");
    await drawer.locator(".drawer-head").click();
    await nav.waitFor(hidden);
    await search.fill("skills");
    await nav.waitFor();
    assert((await nav.getByRole("button").count()) > 1);
  } else {
    assert.equal((await nav.boundingBox()).width, 185);
    assert.equal(await toc.isVisible(), false);
  }
  await nav.getByRole("button", { name: "认证与接入" }).click();
  if (mobile) await nav.waitFor(hidden);
  await article.getByRole("heading", { name: "认证与接入" }).waitFor();
  await shot("guide");
  assert(await article.evaluate((el) => el.scrollWidth <= el.clientWidth));
  for (const card of await article.locator(".guide-card").all()) {
    const button = card.getByRole("button");
    await button.click();
    await button.getByText("已复制").waitFor();
    assert.equal(
      await p.evaluate(() => navigator.clipboard.readText()),
      await card.locator("pre").textContent(),
    );
  }
  await search.press("Escape");
  await drawer.waitFor(hidden);
  await dock.click();
  await drawer.getByRole("button", { name: "关闭" }).click();
  await drawer.waitFor(hidden);
  await p.goto(new URL("/settings", p.url()).href);
  await chooseLanguage(p, "English");
  await dock.getByText("GUIDE").waitFor();
  await p.keyboard.press("?");
  await drawer.getByText("Dev only · stripped on build").waitFor();
  if (mobile) await toc.click();
  await nav.getByRole("button", { name: "Build & Ship" }).click();
  await p.evaluate(() => {
    navigator.clipboard.writeText = () => Promise.reject(new Error("denied"));
  });
  await article.getByRole("button", { name: "Copy" }).first().click();
  await article.getByText("Copied").waitFor();
  assert.equal(
    await p.evaluate(() => navigator.clipboard.readText()),
    "eye dev\ngo run . cli --help\neye build",
  );
  if (mobile) await p.keyboard.press("Escape");
  else await p.mouse.click(50, 50);
  await drawer.waitFor(hidden);
  await sidebarLink(p, "Back to app");
  await p.getByRole("button", { name: "Start Building" }).click();
  await drawer.waitFor();
}

async function chooseLanguage(p, name) {
  const trigger = p.getByRole("combobox");
  await trigger.click();
  const popup = p.getByRole("listbox");
  await popup.getByRole("option", { name }).click();
  await popup.waitFor({ state: "hidden" });
}

async function settings(p, shot) {
  const mobile = p.viewportSize().width === 390;
  const toggle = p.getByLabel("Toggle Sidebar");
  const sidebar = p.locator("aside");
  const account = p.locator("#account");
  const menu = p.getByRole("menu");
  assert.equal(await p.getByLabel("Language").count(), 0);
  const box = await toggle.boundingBox();
  assert.deepEqual([box.width, box.height], [28, 28]);
  assert.equal((await toggle.locator("svg").boundingBox()).width, 16);
  await openSidebar(p);
  await account.press("Enter");
  await menu.getByText("ada@example.org").waitFor();
  await menu.getByText("Ada", { exact: true }).waitFor();
  assert.equal(
    (await menu.getByText("A", { exact: true }).boundingBox()).width,
    32,
  );
  assert.deepEqual(await menu.getByRole("menuitem").allTextContents(), [
    "设置",
    "退出登录",
  ]);
  for (const item of await menu.getByRole("menuitem").all()) {
    const icon = await item.locator("svg").boundingBox();
    assert.equal(icon.x - (await item.boundingBox()).x, 8);
    assert.equal(icon.width, 15);
  }
  if (!mobile) {
    const aside = await sidebar.boundingBox(),
      popup = await menu.boundingBox(),
      trigger = await account.boundingBox();
    assert.equal(popup.x - aside.x - aside.width, 8);
    assert.equal(popup.y + popup.height, trigger.y + trigger.height);
  }
  await shot("menu");
  await p.keyboard.press("Escape");
  assert(await account.evaluate((el) => document.activeElement === el));
  await account.click();
  await menu.getByRole("menuitem", { name: "设置" }).click();
  await p.waitForURL("**/settings");
  const language = p.getByRole("combobox");
  await p.getByText("Ada Workspace", { exact: true }).waitFor();
  await shot("general");
  assert.equal(await language.getAttribute("data-slot"), "select-trigger");
  await language.press("Enter");
  const popup = p.getByRole("listbox");
  await popup.waitFor();
  assert.equal(await popup.getByRole("option").count(), 3);
  await popup
    .getByRole("option", { name: "简体中文", selected: true })
    .locator('[data-slot="select-item-indicator"]')
    .waitFor();
  await shot("language");
  await p.keyboard.press("Escape");
  await popup.waitFor({ state: "hidden" });
  assert(await language.evaluate((el) => document.activeElement === el));
  await language.press("Enter");
  await popup.waitFor();
  await p.keyboard.press("End");
  await p
    .getByRole("option", { name: "English" })
    .and(p.locator("[data-highlighted]"))
    .waitFor();
  await p.keyboard.press("Enter");
  await p.getByRole("heading", { name: "General" }).waitFor();
  await p.reload();
  await p.getByRole("heading", { name: "General" }).waitFor();
  assert.equal(await language.innerText(), "English");
  await sidebarLink(p, "Back to app");
  await p.locator("header").getByText("Home", { exact: true }).waitFor();
  await productionHome(p, true);
  await shot("english");
  await openSidebar(p);
  await account.click();
  await menu.getByRole("menuitem", { name: "Settings" }).click();
  await chooseLanguage(p, "简体中文");
  await p.getByRole("heading", { name: "通用" }).waitFor();
  await chooseLanguage(p, /自动检测/);
  await p.getByRole("heading", { name: mobile ? "General" : "通用" }).waitFor();
  assert.equal(await p.evaluate(() => localStorage.lang), "auto");
  assert.equal(
    await p.locator("html").getAttribute("lang"),
    mobile ? "en" : "zh-CN",
  );
  await chooseLanguage(p, "简体中文");
  await sidebarLink(p, "外观");
  const mode = (name) => p.getByRole("button", { name, exact: true });
  async function checkTheme(name, dark) {
    await mode(name).waitFor();
    await p.waitForFunction(
      (value) => document.documentElement.classList.contains("dark") === value,
      dark,
    );
    assert.equal(await mode(name).getAttribute("aria-pressed"), "true");
    assert.equal(
      await p.evaluate(
        () => getComputedStyle(document.documentElement).colorScheme === "dark",
      ),
      dark,
    );
  }
  await p.emulateMedia({ colorScheme: "dark" });
  await mode("浅色").click();
  await checkTheme("浅色", false);
  await p.emulateMedia({ colorScheme: "light" });
  await mode("深色").click();
  await checkTheme("深色", true);
  await p.reload();
  await checkTheme("深色", true);
  await shot("appearance");
  await mode("跟随系统").click();
  await checkTheme("跟随系统", false);
  await p.emulateMedia({ colorScheme: "dark" });
  await checkTheme("跟随系统", true);
  await p.emulateMedia({ colorScheme: "light" });
  await checkTheme("跟随系统", false);
  assert.equal(await p.evaluate(() => localStorage.theme), "system");
  await sidebarLink(p, "通用");
  await language.waitFor();
  await sidebarLink(p, "返回应用");
  await home(p).waitFor();
}

async function auth(p, shot, restart) {
  const key = (k) => p.keyboard.press(k),
    field = (k) => p.locator("[name=" + k + "]");
  const language = p.getByLabel("Language");
  await language.waitFor();
  if (p.viewportSize().width === 390) {
    await p
      .getByRole("heading", { name: "Create your admin account" })
      .waitFor();
    await language.click();
  }
  await field("appName").fill("Ada Workspace");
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
  await language.click();
  await p.getByRole("heading", { name: "Sign in" }).waitFor();
  await language.click();
  await field("password").fill("wrong");
  await key("Enter");
  await p.getByText(/邮箱或密码/).waitFor();
  const signIn = async () => {
    await field("email").fill("ada@example.org");
    await field("password").fill(pass);
    await key("Enter");
    await home(p).waitFor();
  };
  await signIn();
  await p.reload();
  await home(p).waitFor();
  assert.equal(
    (await (await p.request.get(new URL("/api/me", p.url()).href)).json())
      .displayName,
    "Ada",
  );
  await shot("home");
  await productionHome(p);
  await settings(p, shot);
  await openSidebar(p);
  await p.locator("#account").press("Enter");
  await key("ArrowDown");
  await key("Enter");
  await login.waitFor();
  assert.equal(
    await p.getByRole("button", { name: /GitHub|Google/ }).count(),
    0,
  );
  await restart();
  await p.reload();
  await login.waitFor();
  assert.equal(
    await p.getByRole("button", { name: /GitHub|Google/ }).count(),
    0,
  );
  const setup = await p.request.get(new URL("/api/setup", p.url()).href);
  assert.deepEqual(await setup.json(), {
    needsSetup: false,
    appName: "Ada Workspace",
  });
  await signIn();
  await productionHome(p);
}
try {
  for (const width of [1440, 390]) {
    await scenario(width, auth);
    await scenario(width, guide);
  }
} finally {
  await browser.close();
  rmSync(tmp, { recursive: true, force: true });
}
