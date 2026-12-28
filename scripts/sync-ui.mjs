import { existsSync, statSync } from "node:fs";
import { mkdir, readFile, writeFile } from "node:fs/promises";
import { dirname, join, resolve } from "node:path";
import { parseArgs } from "node:util";

const root = resolve(import.meta.dirname, "..");
const { values } = parseArgs({
  options: {
    check: { type: "boolean" },
    cloud: { type: "string" },
    site: { type: "string" },
    "local-only": { type: "boolean" },
  },
});
const common = ["app-shell", "auth-layout", "preferences"];
const starter = [...common, "device-approve"];
const crm = [...common, "data-table"];
const cloud = [
  ...crm,
  "device-approve",
  "two-factor-dialog",
  "log-viewer",
  "env-editor",
  "dotenv",
];
const site = [...cloud, "api-tokens"];
const files = [
  "components/LICENSE",
  "theme.css",
  ...["button", "input", "select", "spinner"].map(
    (name) => "components/" + name + ".tsx",
  ),
];

function manifest(blocks) {
  const paths = [
    ...files,
    ...blocks.map(
      (name) => "blocks/" + name + (name === "dotenv" ? ".ts" : ".tsx"),
    ),
  ];
  if (blocks === cloud || blocks === site)
    paths.push("components/use-copy.ts", "components/copy-button.tsx");
  return paths;
}

async function sync(app, client, blocks) {
  const paths = manifest(blocks);
  if (values.check) {
    for (const path of manifest(site)) {
      const target = join(app, client, "ui", path);
      if (!paths.includes(path) && existsSync(target)) {
        console.error("Unexpected UI copy:", target);
        process.exitCode = 1;
      }
    }
  }
  for (const path of [...paths, "favicon.svg"]) {
    const source = await readFile(join(root, "ui", path));
    const target = join(
      app,
      path === "favicon.svg" ? "public" : client + "/ui",
      path,
    );
    if (values.check) {
      if (!existsSync(target) || !(await readFile(target)).equals(source)) {
        console.error("UI drift:", target);
        process.exitCode = 1;
      }
    } else {
      await mkdir(dirname(target), { recursive: true });
      await writeFile(target, source);
    }
  }
}

await sync(join(root, "templates/default"), "client", starter);
await sync(join(root, "examples/crm"), "client", crm);
if (!values["local-only"]) {
  for (const name of ["cloud", "site"]) {
    // Linked worktrees must opt into updating external checkouts.
    if (
      !values[name] &&
      statSync(join(root, ".git"), { throwIfNoEntry: false })?.isFile()
    )
      continue;
    const repo = values[name]
      ? resolve(values[name])
      : resolve(root, "../dayeye-" + name);
    if (!values[name] && !existsSync(repo)) continue;
    const app = name === "cloud" ? join(repo, "apps/cloud") : repo;
    if (!existsSync(join(app, "package.json")))
      throw Error("Missing application at " + app);
    if (name === "cloud") await sync(app, "client", cloud);
    else await sync(app, "src", site);
  }
}
