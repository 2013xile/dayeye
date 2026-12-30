"""Run after pnpm install within the template. Collect redistributable notices."""
import json, re, subprocess
from pathlib import Path


def run(*args):
    return subprocess.check_output(args, text=True)


notices = {}


def collect(path, identity):
    for file in sorted(path.iterdir()):
        if file.is_file() and re.match("^(licen[cs]e|copying|notice)", file.name, re.I):
            content = file.read_text(errors="replace").strip()
            notices.setdefault(
                "\n".join(s.rstrip() for s in content.splitlines()), []
            ).append(identity + " " + file.name)


rows = []
collect(Path("client/ui/components"), "shadcn/ui base-lyra")
rows.append(
    "shadcn/ui | base-lyra · Mono (buFzoQa) | https://github.com/shadcn-ui/ui | Official Base UI components (Alert, Badge, Button, Dialog, DropdownMenu, Input, Label, Select, Sheet, Spinner), utility and theme | MIT"
)
# Use the version declared by the exported project even in workspace mode.
module = "github.com/2013xile/dayeye/core"
core = Path(run("go", "list", "-m", "-f", "{{.Dir}}", module).strip())
requirements = json.loads(run("go", "mod", "edit", "-json"))["Require"]
version = next(r["Version"] for r in requirements if r["Path"] == module)
rows.append(
    f"{module} | {version} | https://github.com/2013xile/dayeye/tree/main/core | Application configuration, storage, HTTP, sessions and CLI | Apache-2.0"
)
core_rows, _, core_notes = (
    (core / "THIRD_PARTY.md").read_text().split("---|---|---|---|---\n")[1]
    .partition("\n\n")
)
rows.extend(core_rows.splitlines())
for dep in requirements:
    if not any(row.startswith(dep["Path"] + " | " + dep["Version"] + " |") for row in rows):
        raise ValueError("Add dependency notices for " + dep["Path"])
notices[(core / "NOTICES.txt").read_text().strip()] = [
    f"Dayeye Core {version} (Apache-2.0, see LICENSE)"
]
packages = json.loads(run("pnpm", "licenses", "list", "--json"))
dependencies = json.loads(Path("package.json").read_text())["dependencies"]
available = {}
for lic, group in packages.items():
    for m in group:
        for path in m["paths"]:
            collect(Path(path), m["name"])
        for v in m["versions"]:
            available[m["name"], v] = lic
for item in (
    Path("pnpm-lock.yaml")
    .read_text()
    .split("packages:\n")[1]
    .split("snapshots:")[0]
    .splitlines()
):
    if not re.match("^  [^ ]", item):
        continue
    name, v = item.strip().rstrip(":").strip("'").rsplit("@", 1)
    lic = available.get((name, v))
    if not lic:
        lic = json.loads(run("curl", "-fsSL", f"https://registry.npmjs.org/{name}/{v}"))[
            "license"
        ]
    use = "Build, browser test or transitive dependency"
    if name == "shadcn":
        use = "Component CLI and Tailwind styles"
    elif name in dependencies:
        use = "UI, interaction or validation"
    rows.append(
        f"{name} | {v} | https://www.npmjs.com/package/{name}/v/{v} | {use} | {lic}"
    )
Path("THIRD_PARTY.md").write_text(
    """# Third-Party Dependencies (2026-12-30)

Go runtime and test modules, locked pnpm packages (including optional platform tools), and shadcn/ui source. See `go.sum` and `pnpm-lock.yaml` for exact versions and integrity hashes. Include `LICENSE` and `NOTICES.txt` when redistributing the binary. Development tools and browsers are not bundled into the binary.

Commercial use is permitted; redistributions must retain licenses, copyright notices, and disclaimers. Apache-2.0 additionally requires retaining NOTICE files and stating modifications; BSD forbids endorsement by name. OFL fonts must ship with their license and cannot be sold standalone or use reserved names. MPL components require source and modifications for covered files if redistributed separately. CC BY data requires attribution, license link, and modification notices; BlueOak requires retaining the license; see original text for Unlicense.

Package | Version | Source | Purpose | License
---|---|---|---|---
"""
    + "\n".join(rows)
    + "\n"
    + ("\n" + core_notes if core_notes else "")
)
Path("NOTICES.txt").write_text(
    "\n\n".join(
        "\n".join(dict.fromkeys(names)) + "\n\n" + body for body, names in notices.items()
    )
    + "\n"
)
