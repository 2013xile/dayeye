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
const assets = readdirSync("web/dist/assets");
const guideFiles = assets.filter((file) => /^guide-.*\.(js|css)$/.test(file));
assert.equal(guideFiles.filter((file) => file.endsWith(".js")).length, 1);
const { chapters } = JSON.parse(readFileSync("client/dev/guide.json"));
for (const file of assets) {
  if (guideFiles.includes(file)) continue;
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
const logo =
  '<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24"><circle cx="12" cy="12" r="10"/></svg>';
const browser = await chromium.launch();
async function scenario(width, test, demo = false) {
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
  const requests = [];
  page.on("request", (r) => {
    if (guideFiles.some((file) => r.url().endsWith("/" + file)))
      requests.push(r.url());
  });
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
        APP_NAME: test === auth ? "Ada Workspace" : "",
        APP_LOGO: test === auth && width !== 390 ? logo : "",
        DEMO_MODE: String(demo),
        ADDR: addr,
        ORIGIN: url,
        DATA_DIR: tmp + "/" + schema,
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
      fullPage:
        !name.startsWith("menu") &&
        !(await page.locator("dialog[open]").isVisible()),
      animations: "disabled",
    });
    assert(await page.evaluate(() => document.body.scrollWidth <= innerWidth));
  };
  try {
    if (test === guide && !demo) {
      vite = await createViteServer({
        server: { port: 15173, strictPort: false, proxy: { "/api": backend } },
        logLevel: "error",
      });
      await vite.listen();
      url = "http://127.0.0.1:" + vite.httpServer.address().port;
    }
    await restart();
    if (!pg) {
      assert.equal(
        execFileSync(
          "sqlite3",
          [
            tmp + "/" + schema + "/app.sqlite",
            "SELECT count(*) FROM sqlite_master WHERE type='table' AND name='settings'",
          ],
          { encoding: "utf8" },
        ).trim(),
        "0",
      );
    }
    await page.goto(url);
    assert.equal(
      await page
        .locator('link[rel="icon"][type="image/svg+xml"]')
        .getAttribute("href"),
      "/favicon.svg",
    );
    const icon = await fetch(backend + "/favicon.svg");
    assert.equal(icon.status, 200);
    assert.match(icon.headers.get("content-type"), /^image\/svg\+xml/);
    const svg = await icon.text();
    assert.equal(svg, readFileSync("public/favicon.svg", "utf8"));
    assert.match(svg, /@media\(prefers-color-scheme:dark\)/);
    await test(page, shot, restart, demo);
    if (!vite)
      assert.equal(
        requests.some((url) => url.endsWith(".js")),
        demo,
      );
    if (test === auth) assert.deepEqual(requests, []);
    console.log(out, width, test.name, demo ? "demo" : "", "OK");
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
    await p.getByLabel(/Toggle Sidebar|切换侧边栏/).click();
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

async function guide(p, shot, _restart, demo) {
  const mobile = p.viewportSize().width === 390;
  const dock = p.locator(".edge-dock");
  const drawer = p.getByRole("dialog", { name: "Dayeye Guide" });
  const nav = drawer.getByRole("navigation");
  const toc = drawer.locator(".drawer-mobile-toc");
  const article = drawer.getByRole("article");
  const search = drawer.getByRole("searchbox");
  const hidden = { state: "hidden" };
  await p.getByRole("combobox").waitFor();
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
  await shot(demo ? "demo" : "dev");
  if (demo) await dock.click();
  else await p.getByRole("button", { name: "开始构建" }).click();
  await article.getByRole("heading", { name: "快速开始" }).waitFor();
  await p.context().grantPermissions(["clipboard-read", "clipboard-write"]);
  assert.equal(await drawer.locator("nav button").count(), 8);
  for (const selector of [
    "ul li",
    "ol li",
    "blockquote",
    "pre code",
    "p code",
    "a[href]",
  ]) {
    assert(await article.locator(selector).first().isVisible(), selector);
  }
  assert(await article.evaluate((el) => el.scrollWidth <= el.clientWidth));
  assert.equal(
    await article.locator(".guide-section:first-of-type .guide-card").count(),
    1,
  );
  await shot("start");
  await article.getByRole("button", { name: "配置与部署" }).click();
  await article.getByRole("heading", { name: "配置与部署" }).waitFor();
  assert((await article.locator("strong").count()) >= 1);
  assert.equal((await article.innerText()).includes("**"), false);
  await search.fill("public/logo.svg");
  await article.getByRole("heading", { name: "更换应用名称与 Logo" }).waitFor();
  assert.equal(await article.locator(".guide-section .guide-card").count(), 1);
  assert.equal((await drawer.boundingBox()).width, mobile ? 390 : 700);
  await search.fill("no-such-chapter");
  await article.getByText("无匹配项。").waitFor();
  await search.press("?");
  await drawer.waitFor();
  await search.fill("PostgreSQL");
  await article.getByRole("heading", { name: "数据库与更多能力" }).waitFor();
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
    await search.fill("GitHub");
    await nav.waitFor();
    assert((await nav.getByRole("button").count()) > 1);
  } else {
    assert.equal((await nav.boundingBox()).width, 185);
    assert.equal(await toc.isVisible(), false);
  }
  await nav.getByRole("button", { name: "接入登录方式与账号安全" }).click();
  if (mobile) await nav.waitFor(hidden);
  await article
    .getByRole("heading", { name: "接入登录方式与账号安全" })
    .waitFor();
  await shot("guide");
  assert(await article.evaluate((el) => el.scrollWidth <= el.clientWidth));
  const cards = article.locator(".guide-section > .guide-card");
  assert.equal(await cards.count(), 2);
  assert.equal(await article.locator("ul + .guide-card").count(), 1);
  assert.equal(await article.locator("ol + .guide-card").count(), 1);
  for (const card of await cards.all()) {
    const button = card.getByRole("button");
    await button.click();
    await button.getByText("已复制").waitFor();
    assert.equal(
      await p.evaluate(() => navigator.clipboard.readText()),
      await card.locator(".guide-card-body").textContent(),
    );
  }
  await search.fill("");
  await search.press("Escape");
  await drawer.waitFor(hidden);
  await dock.click();
  await drawer.getByRole("button", { name: "关闭" }).click();
  await drawer.waitFor(hidden);
  await p.goto(new URL("/settings", p.url()).href);
  await chooseLanguage(p, "English");
  await dock.getByText("GUIDE").waitFor();
  await p.keyboard.press("?");
  await drawer.getByText(demo ? "DEMO" : "DEV", { exact: true }).waitFor();
  if (mobile) await toc.click();
  await nav.getByRole("button", { name: "Deploy & Configuration" }).click();
  await p.evaluate(() => {
    navigator.clipboard.writeText = () => Promise.reject(new Error("denied"));
  });
  await article.getByRole("button", { name: "Copy" }).first().click();
  await article.getByText("Copied").waitFor();
  assert.equal(
    await p.evaluate(() => navigator.clipboard.readText()),
    chapters
      .find((ch) => ch.slug === "deploy")
      .en.sections.flatMap((section) => section.blocks)
      .find((block) => block.kind === "prompt").text,
  );
  if (mobile) await p.keyboard.press("Escape");
  else await p.mouse.click(50, 50);
  await drawer.waitFor(hidden);
  await sidebarLink(p, "Back to app");
  if (demo) await dock.click();
  else await p.getByRole("button", { name: "Start Building" }).click();
  await drawer.waitFor();
}

async function chooseLanguage(p, name) {
  const trigger = p.getByRole("combobox");
  await trigger.click();
  const popup = p.getByRole("listbox");
  await popup.getByRole("option", { name }).click();
  await popup.waitFor({ state: "hidden" });
}

async function checkBrand(p, rail = false) {
  const brand = p.getByRole("link", { name: "Ada Workspace", exact: true });
  await brand.waitFor();
  assert.equal(await p.title(), "Ada Workspace");
  assert.equal(await brand.innerText(), rail ? "" : "Ada Workspace");
  if (p.viewportSize().width === 390) {
    await brand.locator("svg").waitFor();
  } else {
    const img = brand.locator("img");
    assert.equal(
      await img.getAttribute("src"),
      "data:image/svg+xml," + encodeURIComponent(logo),
    );
    await img.evaluate((node) => node.decode());
  }
}

async function checkAuth(p) {
  await checkBrand(p);
  const theme = p.getByRole("button", { name: /切换主题|Switch theme/ });
  await theme.and(p.locator("[data-theme=system]")).waitFor();
  for (const mode of ["light", "dark", "system"]) {
    await theme.click();
    await theme.and(p.locator('[data-theme="' + mode + '"]')).waitFor();
    assert.equal(await p.locator("html.dark").count(), Number(mode === "dark"));
  }
  assert.equal(await p.locator("select").count(), 0);
  assert.equal(
    await p.getByRole("combobox").getAttribute("data-slot"),
    "select-trigger",
  );
  assert(
    await p.evaluate(() => document.documentElement.scrollWidth <= innerWidth),
  );
}

async function checkWidth(p, width) {
  await p.waitForFunction(
    (width) =>
      document.querySelector("aside")?.getBoundingClientRect().width ===
        width &&
      document.querySelector("main").getBoundingClientRect().x ===
        (innerWidth < 768 ? 0 : width),
    width,
  );
  assert(
    await p.evaluate(() => document.documentElement.scrollWidth <= innerWidth),
  );
}

async function checkRail(p) {
  await checkWidth(p, 56);
  const sidebar = p.locator("aside");
  await sidebar.evaluate(async (el) => {
    await Promise.all(
      el.getAnimations({ subtree: true }).map((a) => a.finished),
    );
  });
  const links = sidebar.locator("a, button:not([aria-haspopup])");
  assert((await links.count()) >= 3);
  for (const link of await links.all()) {
    const label = await link.getAttribute("aria-label");
    assert(label);
    assert.equal(await link.getAttribute("title"), label);
    assert.equal(await link.innerText(), "");
    const icon = await link.locator("svg, img").boundingBox();
    assert(icon.width >= 16);
    assert.equal(icon.x + icon.width / 2, 28);
  }
  const avatar = sidebar
    .locator('footer button[aria-haspopup="menu"] > span')
    .first();
  const box = await avatar.boundingBox();
  assert.deepEqual([box.width, box.height, box.x], [32, 32, 12]);
  assert.equal(await sidebar.innerText(), await avatar.innerText());
}

async function checkMenu(p, shot, key) {
  const email = "ada@example.org";
  const mobile = p.viewportSize().width === 390;
  const sidebar = p.locator("aside");
  await p.waitForFunction(
    () => document.querySelector("aside")?.getBoundingClientRect().x === 0,
  );
  const account = sidebar.getByRole("button", { name: email });
  const settings = sidebar.getByRole("link", { name: "设置", exact: true });
  const link = await settings.boundingBox();
  const trigger = await account.boundingBox();
  assert.equal(link.y + link.height, trigger.y);
  assert.equal((await settings.locator("svg").boundingBox()).width, 16);
  await account.press(key);
  const menu = p.getByRole("menu");
  await menu.getByText(email, { exact: true }).waitFor();
  assert.deepEqual(await menu.getByRole("menuitem").allTextContents(), [
    "退出登录",
  ]);
  assert.equal(await menu.getByRole("separator").count(), 1);
  await menu.getByText("Ada", { exact: true }).waitFor();
  assert.equal(
    (await menu.getByText("A", { exact: true }).boundingBox()).width,
    32,
  );
  const item = menu.getByRole("menuitem");
  const icon = await item.locator("svg").boundingBox();
  assert.equal(icon.x - (await item.boundingBox()).x, 8);
  assert.equal(icon.width, 15);
  await shot("menu" + (key === "Space" ? "-rail" : ""));
  const popup = await menu.boundingBox();
  if (mobile) {
    assert.equal(trigger.y - popup.y - popup.height, 4);
    assert.equal(popup.x + popup.width, trigger.x + trigger.width);
  } else {
    assert.equal(popup.x - (await sidebar.boundingBox()).width, 4);
    assert.equal(popup.y + popup.height, trigger.y + trigger.height);
  }
  assert(
    await p.evaluate(() => document.documentElement.scrollWidth <= innerWidth),
  );
  await p.keyboard.press("Escape");
  await menu.waitFor({ state: "hidden" });
  await account.and(p.locator(":focus")).waitFor();
}

async function settings(p, shot) {
  const mobile = p.viewportSize().width === 390;
  const toggle = p.getByLabel(/Toggle Sidebar|切换侧边栏/);
  const sidebar = p.locator("aside");
  assert.equal(await p.getByLabel("Language").count(), 0);
  const box = await toggle.boundingBox();
  assert.deepEqual([box.width, box.height], [28, 28]);
  assert.equal((await toggle.locator("svg").boundingBox()).width, 16);
  if (mobile) {
    assert.equal(await sidebar.count(), 0);
    await toggle.click();
    await checkWidth(p, 256);
    await p.mouse.click(360, 200);
    await sidebar.waitFor({ state: "hidden" });
  }
  await openSidebar(p);
  await checkWidth(p, 256);
  await sidebar.getByText("工作区").waitFor();
  await sidebar.getByText("ada@example.org").waitFor();
  await checkBrand(p);
  await checkMenu(p, shot, "Enter");
  if (!mobile) {
    await toggle.click();
    await checkRail(p);
    await checkBrand(p, true);
    await checkMenu(p, shot, "Space");
  }
  await sidebarLink(p, "设置");
  await p.waitForURL("**/settings");
  if (mobile) await sidebar.waitFor({ state: "hidden" });
  else {
    await sidebar.getByRole("link", { name: "外观" }).waitFor();
    await checkRail(p);
    assert.equal(await sidebar.locator("footer a").count(), 0);
    await toggle.click();
    await checkWidth(p, 256);
  }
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
  await sidebarLink(p, "Settings");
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
  await checkAuth(p);
  if (p.viewportSize().width === 390)
    await p
      .getByRole("heading", { name: "Create your admin account" })
      .waitFor();
  await chooseLanguage(p, "English");
  await p.getByRole("heading", { name: "Create your admin account" }).waitFor();
  await chooseLanguage(p, /Auto-detect/);
  assert.equal(await p.evaluate(() => localStorage.lang), "auto");
  await chooseLanguage(p, "简体中文");
  await p.getByRole("heading", { name: "设置管理员账号" }).waitFor();
  assert.equal(await field("appName").count(), 0);
  await field("displayName").focus();
  await key("Enter");
  await p.getByRole("alert").first().waitFor();
  await field("displayName").fill("Ada");
  await key("Tab");
  await p.keyboard.type("ada@example.org");
  await key("Tab");
  const pass = crypto.randomUUID();
  await p.keyboard.type(pass);
  const submitted = p.waitForRequest(
    (r) => r.url().endsWith("/api/setup") && r.method() === "POST",
  );
  await key("Enter");
  assert.deepEqual((await submitted).postDataJSON(), {
    displayName: "Ada",
    email: "ada@example.org",
    password: pass,
  });
  const login = p.getByRole("heading", { name: "登录" });
  await login.waitFor();
  await checkAuth(p);
  await chooseLanguage(p, "English");
  await p.getByRole("heading", { name: "Sign in" }).waitFor();
  await chooseLanguage(p, "简体中文");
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
  await p.locator("#account").click();
  await p.getByRole("menuitem", { name: "退出登录" }).waitFor();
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
    demoMode: false,
    appName: "Ada Workspace",
    ...(p.viewportSize().width === 390 ? {} : { appLogo: logo }),
  });
  await signIn();
  await productionHome(p);
  const server = new URL(p.url()).origin;
  await p.context().clearCookies();
  const grant = await (
    await fetch(server + "/oauth/device", { method: "POST" })
  ).json();
  await p.goto(grant.verification_uri);
  await login.waitFor();
  assert.equal(
    new URL(p.url()).searchParams.get("next"),
    "/oauth/authorize?code=" + grant.user_code,
  );
  await field("email").fill("ada@example.org");
  await field("password").fill(pass);
  await key("Enter");
  await p.getByText(grant.user_code, { exact: true }).waitFor();
  await shot("device");
  await p.getByRole("button", { name: "确认授权" }).click();
  await p.getByText(/已授权/).waitFor();
  const response = await fetch(server + "/oauth/token", {
    method: "POST",
    body: new URLSearchParams({
      device_code: grant.device_code,
      grant_type: "urn:ietf:params:oauth:grant-type:device_code",
    }),
  });
  assert.equal(response.status, 200);
  const token = await response.json();
  const identity = execFileSync(bin, ["cli", "session", "me", "--json"], {
    env: {
      ...process.env,
      API_URL: server,
      TOKEN: token.access_token,
      XDG_CONFIG_HOME: tmp,
    },
  });
  assert.equal(JSON.parse(identity).displayName, "Ada");
  const other = await (
    await fetch(server + "/oauth/device", { method: "POST" })
  ).json();
  await p.goto(other.verification_uri);
  await p.getByRole("button", { name: "取消" }).click();
  await p.getByText("已取消授权。").waitFor();
  await p.reload();
  await p.getByRole("button", { name: "确认授权" }).click();
  await p
    .getByRole("alert")
    .filter({ hasText: /授权码无效/ })
    .waitFor();
}
try {
  for (const width of [1440, 390]) {
    await scenario(width, auth);
    await scenario(width, guide);
    await scenario(width, guide, true);
  }
} finally {
  await browser.close();
  rmSync(tmp, { recursive: true, force: true });
}
