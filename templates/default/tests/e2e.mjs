import { chromium } from "playwright";
import { spawn, execFileSync } from "node:child_process";
import { once } from "node:events";
import { mkdtempSync, rmSync, mkdirSync, readFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { createServer } from "node:net";
import assert from "node:assert/strict";
import { setTimeout as wait } from "node:timers/promises";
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
async function scenario(width) {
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
    locale: width === 390 ? "en-US" : "zh-CN",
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
        APP_NAME: "Ada Workspace",
        APP_LOGO: width !== 390 ? logo : "",
        ADDR: addr,
        ORIGIN: url,
        DATA_DIR: tmp + "/" + schema,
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
      fullPage:
        !name.startsWith("menu") &&
        !(await page.getByRole("dialog").isVisible()),
      animations: "disabled",
    });
    assert(await page.evaluate(() => document.body.scrollWidth <= innerWidth));
  };
  try {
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
    const icon = await fetch(url + "/favicon.svg");
    assert.equal(icon.status, 200);
    assert.match(icon.headers.get("content-type"), /^image\/svg\+xml/);
    const svg = await icon.text();
    assert.equal(svg, readFileSync("public/favicon.svg", "utf8"));
    assert.match(svg, /@media\(prefers-color-scheme:dark\)/);
    await auth(page, shot, restart);
    console.log(out, width, "auth and navigation OK");
  } catch (e) {
    await page.screenshot({ path: out + "/error.png" });
    throw e;
  } finally {
    await page.close();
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
  if (p.viewportSize().width === 390)
    await p.locator("aside").waitFor({ state: "hidden" });
}

const slogan = "The right start for vibe coding";
const home = (p) => p.getByRole("heading", { name: slogan, exact: true });

async function productionHome(p, en = false) {
  await home(p).waitFor();
  assert.equal(await p.locator('.cell-head [data-slot="badge"]').count(), 4);
  assert.deepEqual(
    await p.locator(".bento-cell h2").allTextContents(),
    en
      ? [
          "Modular Packages",
          "Starter UI & Blocks",
          "Multi-Database Ready",
          "Agent-Ready Conventions",
          "Agent-Callable by Default",
          "Full-Stack Single Binary",
        ]
      : [
          "按需装配的能力生态",
          "基础界面和可复用组件",
          "多数据库支持",
          "面向 Agent 的工程规范",
          "原生支持 Agent 调用",
          "单文件全栈架构",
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
  await checkDocsLink(
    p.getByRole("link", { name: en ? "Start Building" : "开始构建" }),
    en,
  );
  assert.equal(await p.locator("header button").count(), 1);
}

async function checkDocsLink(link, en) {
  await link.waitFor();
  assert.equal(
    await link.getAttribute("href"),
    en ? "https://dayeye.dev/docs" : "https://dayeye.dev/zh/docs",
  );
  assert.equal(await link.getAttribute("target"), "_blank");
  const rel = await link.evaluate((el) => [...el.relList]);
  assert(rel.includes("noopener") && rel.includes("noreferrer"));
}

async function checkHelp(p, en, rail = false) {
  const footer = p.locator("aside footer");
  const label = en ? "Get Help" : "帮助文档";
  const help = footer.getByRole("link", { name: label, exact: true });
  const settings = footer.getByRole("link", {
    name: en ? "Settings" : "设置",
    exact: true,
  });
  await checkDocsLink(help, en);
  assert.equal(await help.getAttribute("title"), label);
  assert.equal(await help.innerText(), rail ? "" : label);
  const box = await help.boundingBox();
  const next = await settings.boundingBox();
  assert.equal(box.y + box.height, next.y);
  assert.equal(box.x, next.x);
  assert.equal((await help.locator("svg").boundingBox()).width, 16);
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
      document.querySelector("aside")?.getBoundingClientRect().x === 0 &&
      document.querySelector("aside").getBoundingClientRect().width === width &&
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
  const account = sidebar.getByRole("button", { name: email });
  const settings = sidebar.getByRole("link", { name: "设置", exact: true });
  const link = await settings.boundingBox();
  const trigger = await account.boundingBox();
  assert.equal(link.y + link.height, trigger.y);
  assert.equal((await settings.locator("svg").boundingBox()).width, 16);
  await account.press(key);
  const menu = p.getByRole("menu");
  await menu.getByText(email, { exact: true }).waitFor();
  assert.equal(await menu.getAttribute("data-slot"), "dropdown-menu-content");
  await menu.evaluate((el) =>
    Promise.all(el.getAnimations().map((a) => a.finished)),
  );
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

async function changePassword(p, shot, currentPassword, newPassword) {
  await sidebarLink(p, "安全");
  await p.waitForURL("**/settings/security");
  await p.getByRole("heading", { name: "安全", exact: true }).waitFor();
  await p.getByRole("heading", { name: "密码", exact: true }).waitFor();
  await p
    .getByText("已设置", { exact: true })
    .and(p.locator('[data-slot="badge"]'))
    .waitFor();
  assert.equal(await p.locator('input[type="password"]').count(), 0);
  const trigger = p.getByRole("button", { name: "修改密码", exact: true });
  const dialog = p.getByRole("dialog", { name: "修改密码" });
  const current = dialog.getByLabel("当前密码", { exact: true });
  const next = dialog.getByLabel("新密码", { exact: true });
  const confirm = dialog.getByLabel("确认新密码", { exact: true });
  const submit = dialog.getByRole("button", { name: "修改密码" });
  const alert = dialog.getByRole("alert");
  async function openDialog() {
    await trigger.click();
    await dialog.waitFor();
    assert.equal(await dialog.getAttribute("data-slot"), "dialog-content");
    assert.equal(await alert.count(), 0);
    for (const field of [current, next, confirm])
      assert.equal(await field.inputValue(), "");
  }
  await openDialog();
  await shot("password-dialog");
  const requests = [];
  const record = (request) => {
    if (request.url().endsWith("/api/password")) requests.push(request);
  };
  p.on("request", record);
  await current.fill("wrong");
  await next.fill(newPassword);
  await confirm.fill("mismatch");
  await submit.click();
  await alert.filter({ hasText: "两次输入的新密码不一致" }).waitFor();
  assert.equal(requests.length, 0);

  await confirm.fill(newPassword);
  await submit.click();
  await alert.filter({ hasText: "当前密码不正确" }).waitFor();
  assert.equal(await next.inputValue(), newPassword);
  assert.equal(await confirm.inputValue(), newPassword);
  await dialog.getByRole("button", { name: "取消" }).click();
  await dialog.waitFor({ state: "hidden" });
  await trigger.and(p.locator(":focus")).waitFor();
  await openDialog();
  await current.fill(currentPassword);
  await next.fill(newPassword);
  await confirm.fill(newPassword);
  await submit.click();
  await dialog.waitFor({ state: "hidden" });
  await p.getByRole("status").filter({ hasText: "密码已修改" }).waitFor();
  p.off("request", record);
  assert.equal(requests.length, 2);
  assert.equal(requests[1].method(), "POST");
  assert.deepEqual(requests[1].postDataJSON(), {
    currentPassword,
    newPassword,
  });
  await shot("security");
  await openDialog();
  await p.keyboard.press("Escape");
  await dialog.waitFor({ state: "hidden" });
  assert.equal(await p.getByText("密码已修改。").count(), 0);
  await p.reload();
  await p.getByRole("heading", { name: "安全", exact: true }).waitFor();
}

async function settings(p, shot, currentPassword, newPassword) {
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
    assert.equal(await sidebar.getAttribute("data-slot"), "sheet-content");
    assert.equal(await sidebar.getAttribute("data-side"), "left");
    await p.mouse.click(360, 200);
    await sidebar.waitFor({ state: "hidden" });
  }
  await openSidebar(p);
  await checkWidth(p, 256);
  await sidebar.getByText("工作区").waitFor();
  await sidebar.getByText("ada@example.org").waitFor();
  await checkBrand(p);
  await checkHelp(p, false);
  await checkMenu(p, shot, "Enter");
  if (!mobile) {
    await toggle.click();
    await checkRail(p);
    await checkBrand(p, true);
    await checkHelp(p, false, true);
    await checkMenu(p, shot, "Space");
  }
  await sidebarLink(p, "设置");
  await p.waitForURL("**/settings");
  if (!mobile) {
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
    .locator("svg")
    .waitFor();
  await shot("language");
  await p.keyboard.press("Escape");
  await popup.waitFor({ state: "hidden" });
  assert(await language.evaluate((el) => document.activeElement === el));
  await language.press("Enter");
  await popup
    .getByRole("option", { selected: true })
    .and(p.locator(":focus"))
    .waitFor();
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
  await checkWidth(p, 256);
  await checkHelp(p, true);
  if (!mobile) {
    await toggle.click();
    await checkRail(p);
    await checkHelp(p, true, true);
    await toggle.click();
    await checkWidth(p, 256);
  }
  await sidebarLink(p, "Settings");
  await sidebarLink(p, "Security");
  await p.getByText("Configured", { exact: true }).waitFor();
  await p.getByRole("button", { name: "Change password" }).click();
  const dialog = p.getByRole("dialog", { name: "Change password" });
  await dialog.getByLabel("Current password").waitFor();
  await dialog.getByRole("button", { name: "Cancel" }).click();
  await dialog.waitFor({ state: "hidden" });
  await sidebarLink(p, "General");
  await chooseLanguage(p, "简体中文");
  await p.getByRole("heading", { name: "通用" }).waitFor();
  await chooseLanguage(p, /自动检测/);
  await p.getByRole("heading", { name: mobile ? "General" : "通用" }).waitFor();
  assert.equal(await p.evaluate(() => localStorage.lang), "auto");
  assert.equal(
    await p.locator("html").getAttribute("lang"),
    mobile ? "en" : "zh",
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
  await changePassword(p, shot, currentPassword, newPassword);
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
  const mobile = p.viewportSize().width === 390;
  await chooseLanguage(p, mobile ? "Auto-detect (EN)" : "Auto-detect (中文)");
  assert.equal(await p.evaluate(() => localStorage.lang), "auto");
  await p.evaluate(
    (value) => {
      Object.defineProperty(navigator, "language", {
        value,
        configurable: true,
      });
      window.dispatchEvent(new Event("languagechange"));
    },
    mobile ? "zh-CN" : "en-US",
  );
  await p
    .getByRole("heading", {
      name: mobile ? "设置管理员账号" : "Create your admin account",
    })
    .waitFor();
  await chooseLanguage(p, "简体中文");
  await p.evaluate(() => {
    delete navigator.language;
    window.dispatchEvent(new Event("languagechange"));
  });
  await p.getByRole("heading", { name: "设置管理员账号" }).waitFor();
  assert.equal(await field("appName").count(), 0);
  await field("displayName").focus();
  await key("Enter");
  await p.getByRole("alert").first().waitFor();
  await p.getByText("请检查你的名字", { exact: true }).waitFor();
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
  await chooseLanguage(p, "English");
  await p
    .getByRole("alert")
    .and(p.locator('[data-slot="alert"]'))
    .getByText("Invalid email or password.", { exact: true })
    .waitFor();
  await chooseLanguage(p, "简体中文");
  await p.getByText(/邮箱或密码/).waitFor();
  const signIn = async (password) => {
    await field("email").fill("ada@example.org");
    await field("password").fill(password);
    await key("Enter");
    await home(p).waitFor();
  };
  await signIn(pass);
  await p.reload();
  await home(p).waitFor();
  assert.equal(
    (await (await p.request.get(new URL("/api/me", p.url()).href)).json())
      .displayName,
    "Ada",
  );
  await shot("home");
  await productionHome(p);
  const newPassword = crypto.randomUUID();
  await settings(p, shot, pass, newPassword);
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
    appName: "Ada Workspace",
    ...(p.viewportSize().width === 390 ? {} : { appLogo: logo }),
  });
  await signIn(newPassword);
  await productionHome(p);
  const server = new URL(p.url()).origin;
  await sidebarLink(p, "设置");
  await sidebarLink(p, "安全");
  await p.getByRole("button", { name: "修改密码" }).click();
  await field("currentPassword").fill(newPassword);
  await field("newPassword").fill(pass);
  await field("confirmPassword").fill(pass);
  await p.context().clearCookies();
  await p.getByRole("dialog").getByRole("button", { name: "修改密码" }).click();
  await login.waitFor();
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
  await field("password").fill(newPassword);
  await key("Enter");
  await p.getByText(grant.user_code, { exact: true }).waitFor();
  await p.getByRole("heading", { name: "授权 Ada Workspace CLI" }).waitFor();
  await chooseLanguage(p, "English");
  await p
    .getByRole("heading", { name: "Authorize the Ada Workspace CLI" })
    .waitFor();
  await chooseLanguage(p, "简体中文");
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

  await p.reload();
  const approve = p.getByRole("button", { name: "确认授权" });
  await approve.waitFor();
  await p.context().clearCookies();
  await p.evaluate(() => {
    window.beforeExpiry = true;
  });
  await approve.click();
  await login.waitFor();
  assert.equal(await p.evaluate(() => window.beforeExpiry), true);
  assert.equal(new URL(p.url()).pathname, "/login");
}
try {
  for (const width of [1440, 390]) await scenario(width);
} finally {
  await browser.close();
  rmSync(tmp, { recursive: true, force: true });
}
