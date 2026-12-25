"""Run after pnpm install within the template. Collect redistributable notices."""
import json,re,subprocess
from pathlib import Path
def run(*args):
    return subprocess.check_output(args,text=True)
notices={}
def collect(path,identity):
    for file in sorted(path.iterdir()):
        if file.is_file() and re.match('^(licen[cs]e|copying|notice)',file.name,re.I):
            content=file.read_text(errors='replace').strip()
            notices.setdefault("\n".join(s.rstrip() for s in content.splitlines()),[]).append(identity+' '+file.name)
rows=[]
collect(Path("client/components/ui"),"shadcn/ui")
rows.append('shadcn/ui | new-york-v4 · 2026-12-24 | https://ui.shadcn.com/r/styles/new-york-v4/input.json | Input 和 Button 本地适配 | MIT')
rows.append('shadcn/ui | base-lyra · 2026-12-25 | https://ui.shadcn.com/r/styles/base-lyra/select.json | Select 本地适配（Base UI） | MIT')
collect(Path(run("go","env","GOROOT").strip()),"Go")
for line in sorted(set(run("go","list","-deps","-test","-f","{{with .Module}}{{.Path}} {{.Version}} {{.Dir}}{{end}}","./...").splitlines())):
    if not line or line.startswith("example.com"):continue
    name,v,path=line.split(" ",2)
    collect(Path(path),name)
    lic="Apache-2.0" if 'opentelemetry' in name else 'BSD-3-Clause' if name.startswith(('modernc','golang','github.com/google','github.com/remy')) else 'MIT'
    use='会话' if 'scs' in name else '路由' if 'chi/' in name else '密码' if 'crypto' in name else '数据库、驱动或其运行依赖'
    rows.append(f'{name} | {v} | https://pkg.go.dev/{name}@{v} | {use} | {lic}')
packages=json.loads(run("pnpm","licenses","list","--json"))
available={}
for lic,group in packages.items():
    for m in group:
        for path in m["paths"]:collect(Path(path),m["name"])
        available[m['name']]=lic
for item in Path('pnpm-lock.yaml').read_text().split('packages:\n')[1].split('snapshots:')[0].splitlines():
    if not re.match('^  [^ ]',item):continue
    name,v=item.strip().rstrip(':').strip("'").rsplit('@',1)
    lic=available.get(name)
    if not lic:
        lic=json.loads(run('curl','-fsSL',f'https://registry.npmjs.org/{name}/{v}'))['license']
    use='构建、浏览器测试或传递依赖'
    if name in json.loads(Path('package.json').read_text())['dependencies']:use='界面、交互或校验'
    rows.append(f'{name} | {v} | https://www.npmjs.com/package/{name}/v/{v} | {use} | {lic}')
Path('THIRD_PARTY.md').write_text("""# 2026-12-25 依赖清单

Go 运行与测试模块、pnpm 锁定包（含其他平台可选工具）和 UI 源码。版本与完整性见 go.sum、pnpm-lock.yaml。分发程序时请附 LICENSE 和 NOTICES.txt。工具与浏览器不随二进制分发。

允许商用，分发须保留许可、版权和免责声明。Apache-2.0 另保留 NOTICE、标明修改，BSD 不借名背书。OFL 字体随软件附许可，不能单卖或擅用保留名。MPL 工具如另行分发须提供受覆盖文件源码及修改。CC BY 数据须署名、链接许可并标明修改，BlueOak 保留许可，Unlicense 见原文。

包 | 版本 | 来源 | 用途 | 许可
---|---|---|---|---
"""+'\n'.join(rows)+'\n')
Path('NOTICES.txt').write_text('\n\n'.join('\n'.join(names)+'\n\n'+body for body,names in notices.items())+'\n')
