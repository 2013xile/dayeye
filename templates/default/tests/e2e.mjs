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
const pg = process.argv.includes("--postgres") && process.env.TEST_DATABASE_URL;
const out = "test-results/" + (pg ? "pg" : "sqlite");
mkdirSync(out, { recursive: true });
execFileSync("go", ["build", "-o", bin, "."], {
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
  async function restart(cloud = false, sso = false) {
    await stop();
    child = spawn(bin, [], {
      env: {
        ...process.env,
        GITHUB_CLIENT_ID: sso ? "test-client" : "",
        GITHUB_CLIENT_SECRET: sso ? crypto.randomUUID() : "",
        GOOGLE_CLIENT_ID: sso ? "test-client" : "",
        GOOGLE_CLIENT_SECRET: sso ? crypto.randomUUID() : "",
        OIDC_ISSUER: "",
        DAYEYE_DEMO_MODE: String(demo),
        DAYEYE_CLOUD_ID: cloud ? "app_e2e01" : "",
        DAYEYE_CLOUD_URL: cloud ? "https://console.example.org" : "",
        DAYEYE_ADDR: addr,
        DAYEYE_ORIGIN: url,
        DAYEYE_DATA_DIR: tmp + "/" + schema,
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
    await test(page, shot, restart);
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
  await p.getByText("Agent Prompt").waitFor();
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
  await p.locator("#account").press("Enter");
  await key("ArrowDown");
  await key("Enter");
  await login.waitFor();
  assert.equal(await p.getByRole("button", { name: /GitHub|Google/ }).count(), 0);
  await restart(true, true);
  await p.reload();
  await login.waitFor();
  await p.getByRole("button", { name: /GitHub/ }).waitFor();
  await p.getByRole("button", { name: /Google/ }).waitFor();
  const start = await p.request.get(new URL("/oauth/github/start", p.url()).href, {
    maxRedirects: 0,
  });
  assert.equal(start.status(), 302);
  const target = new URL(start.headers().location);
  assert.equal(target.origin, "https://github.com");
  assert.equal(target.searchParams.get("code_challenge_method"), "S256");
  await signIn();
  await quickStart(p, shot, true);
}
try {
  for (const width of [1440, 390]) {
    await scenario(width, auth);
  }
} finally {
  await browser.close();
  rmSync(tmp, { recursive: true, force: true });
}
