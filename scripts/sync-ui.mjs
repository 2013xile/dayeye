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
const baseComponents = [
  "alert",
  "badge",
  "button",
  "dialog",
  "dropdown-menu",
  "input",
  "label",
  "select",
  "sheet",
  "spinner",
];
const extendedComponents = [
  ...baseComponents,
  "table",
  "textarea",
  "switch",
  "copy-button",
];
const starterBlocks = [
  "app-shell",
  "auth-layout",
  "preferences",
  "password-settings",
  "device-approve",
];
const cloudBlocks = [
  ...starterBlocks,
  "data-table",
  "two-factor-dialog",
  "log-viewer",
  "env-editor",
  "dotenv",
];

function manifest(components, blocks) {
  return [
    "components/LICENSE",
    "theme.css",
    "utils.ts",
    ...components.map((name) => `components/${name}.tsx`),
    ...(components.includes("copy-button") ? ["components/use-copy.ts"] : []),
    ...blocks.map(
      (name) => "blocks/" + name + (name === "dotenv" ? ".ts" : ".tsx"),
    ),
  ];
}

const starter = manifest(baseComponents, starterBlocks);
const cloud = manifest(extendedComponents, cloudBlocks);
const site = manifest(
  [...extendedComponents, "checkbox"],
  [...cloudBlocks, "api-tokens"],
);

async function sync(app, client, paths) {
  if (values.check) {
    for (const path of site) {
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
    if (existsSync(target) && (await readFile(target)).equals(source)) continue;
    if (values.check) {
      console.error("UI drift:", target);
      process.exitCode = 1;
    } else {
      await mkdir(dirname(target), { recursive: true });
      await writeFile(target, source);
    }
  }
}

await sync(join(root, "templates/default"), "client", starter);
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
