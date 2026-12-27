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
execFileSync("go", ["build", "-tags=e2e", "-o", bin, "."], {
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
    locale: test === auth && width === 390 ? "en-US" : "zh-CN",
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
  async function restart(cloud = false) {
    await stop();
    child = spawn(bin, [], {
      env: {
        ...process.env,
        DEMO_MODE: String(demo),
        INSTANCE_ID: cloud ? "app_e2e01" : "",
        CONSOLE_URL: cloud ? "https://console.example.org" : "",
        APP_NAME: test === auth ? "Ada Workspace" : "",
        APP_LOGO: test === auth && width !== 390 ? logo : "",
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
      fullPage: !name.startsWith("menu"),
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
async function openSidebar(p) {
  if (!(await p.locator("aside").isVisible()))
    await p.getByLabel("Toggle Sidebar").click();
}

async function sidebarLink(p, name) {
  await openSidebar(p);
  await p.getByRole("link", { name, exact: true }).click();
}

async function quickStart(p, shot, cloud = false) {
  const panel = p.getByRole("tabpanel");
  const tabs = p.getByRole("tablist");
  const copy = tabs.locator("..").getByRole("button");
  await p.context().grantPermissions(["clipboard-read", "clipboard-write"]);
  async function copied(button) {
    await button.click();
    await button.getByText("已复制").waitFor();
    return p.evaluate(() => navigator.clipboard.readText());
  }
  async function checkTab(name) {
    const tab = p.getByRole("tab", { name, selected: true });
    await tab.waitFor();
    const bottom = (el) => el.getBoundingClientRect().bottom;
    assert.equal(
      await tab.evaluate(bottom),
      await tabs.locator("..").evaluate(bottom),
    );
  }
  await checkTab("Agent Prompt");
  assert.equal(await p.locator(".mini-mod .bg-emerald-500").count(), 4);
  const steps = await panel.locator("ol li").allTextContents();
  assert.equal(steps.length, 4);
  assert((await panel.locator("li code").count()) >= 4);
  const prompt = await copied(copy);
  assert.equal(
    prompt,
    (await panel.locator("p").textContent()) +
      "\n\n" +
      steps.map((s, i) => i + 1 + ". " + s).join("\n"),
  );
  assert(!prompt.includes("`"));
  const commands = cloud
    ? [
        'command -v eye >/dev/null || ( mkdir -p "$HOME/.local/bin" && install -m 755 "$HOME/Downloads/eye" "$HOME/.local/bin/eye" )',
        'export PATH="$HOME/.local/bin:$PATH" && eye version',
        "eye login https://console.example.org",
        "eye pull app_e2e01 ./my-app && cd my-app && eye dev",
        "eye deploy && eye logs",
        "eye build",
      ]
    : ["pnpm install --frozen-lockfile", "CGO_ENABLED=0 go run .", "pnpm dev"];
  if (cloud) {
    assert.match(prompt, /安装 Eye CLI.*SHA-256.*~\/Downloads\/eye.*PATH/);
    assert.equal(
      await panel.getByRole("link").getAttribute("href"),
      "https://console.example.org",
    );
    assert(prompt.includes(commands[2]));
    assert(prompt.includes("eye pull app_e2e01 ./my-app"));
  } else {
    assert(!prompt.includes("eye pull"));
    assert(prompt.includes(commands[0]));
  }
  await p.getByRole("tab", { name: "CLI" }).click();
  await checkTab("CLI");
  const comments = await panel.locator("p").allTextContents();
  assert.equal(comments.length, commands.length);
  if (cloud) {
    assert.match(
      comments[0],
      /安装 Eye CLI.*https:\/\/console.example.org.*SHA-256/,
    );
    assert.equal(
      await panel.getByRole("link").getAttribute("href"),
      "https://console.example.org",
    );
  }
  assert.equal(await panel.getByRole("button").count(), commands.length);
  for (const [i, cmd] of commands.entries()) {
    assert(comments[i].startsWith("# " + (i + 1) + ". "));
    const bar = panel.locator("code").nth(i);
    assert.equal(await bar.textContent(), "$" + cmd);
    assert.equal(await copied(panel.getByRole("button").nth(i)), cmd);
  }
  assert.equal(
    await copied(copy),
    commands.map((cmd, i) => comments[i] + "\n" + cmd).join("\n\n"),
  );
  if (cloud && p.viewportSize().width === 390)
    assert(
      await panel
        .locator("code")
        .nth(1)
        .evaluate(
          (el) =>
            el.scrollWidth > el.clientWidth &&
            getComputedStyle(el).overflowX === "auto",
        ),
    );
  await shot(cloud ? "cloud-cli" : "cli");
  await p.getByRole("tab", { name: "Agent Prompt" }).click();
  await checkTab("Agent Prompt");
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
  const toggle = p.getByLabel("Toggle Sidebar");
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
  await p.getByText("Agent Prompt").waitFor();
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
  await quickStart(p, shot);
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
  await restart(true);
  await p.reload();
  await login.waitFor();
  assert.equal(
    await p.getByRole("button", { name: /GitHub|Google/ }).count(),
    0,
  );
  const setup = await p.request.get(new URL("/api/setup", p.url()).href);
  assert.equal("providers" in (await setup.json()), false);
  await signIn();
  await quickStart(p, shot, true);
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
    assert.equal(await p.locator("select").count(), 0);
    await p.getByRole("combobox", { name: "筛选阶段" }).click();
    await p.getByRole("option", { name: "全部阶段" }).click();
    await shot("list");
    assert.deepEqual(await p.locator("[data-due] b").allTextContents(), [
      "18",
      "4",
      "4",
    ]);
    await row.press("Enter");
    await p.getByText(/FOB/).first().waitFor();
    assert.equal(await p.locator("select").count(), 0);
    await dialog.getByRole("combobox", { name: "推进阶段" }).click();
    await dialog.getByRole("option", { name: "已成交" }).click();
    assert(await dialog.locator("input[type=date]").isDisabled());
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
    await row.waitFor();
    assert.equal(
      (await (await p.request.get(new URL("/api/me", p.url()).href)).json()).id,
      "linxia",
    );
    await p.context().clearCookies();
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
    await dialog
      .locator("section")
      .getByText(/色卡报价/)
      .waitFor();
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
    await p.locator("[data-due=all]").click();
    await p.locator("#row-c18").waitFor();
    const before = p.url();
    await sidebarLink(p, "设置");
    await chooseLanguage(p, "English");
    await sidebarLink(p, "Back to app");
    await p.waitForURL(before);
    await p.locator("#row-c18").waitFor();
    await p.getByText("Manager", { exact: true }).waitFor();
    await p.getByText(/Team customers · Read only/).waitFor();
    await shot("manager-en");
  }
  async function conflict(p, shot) {
    const base = p.url();
    await loginDemo(p);
    const b = await browser.newPage({ locale: "zh-CN" });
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
