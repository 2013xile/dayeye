import { Button as BaseButton } from "@base-ui/react/button";
import { Layers, Box as Boxes, LayoutGrid, Sparkles, Copy } from "lucide-react";
import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { Button } from "../ui/components/button";
import { useLocale } from "../lib";
import type { Setup } from "./auth";
export function Home() {
  const { en } = useLocale();
  const b = en
    ? {
        starterTitle: "Full-Stack Starter",
        starterSub: "Go + React · SQLite / PostgreSQL",
        libTitle: "Core Libraries",
        libSub: "Auth (SSO) · RBAC · Notification · AI & more",
        libMore: "+ Audit · Files · Workflow · Webhooks & more",
        uiTitle: "Business Components",
        uiSub: "Business components & Admin shell built on shadcn/ui",
        uiBar: "Built on shadcn/ui",
        uiTags: "DataTable · FilterBar · FormSheet",
        skillsTitle: "Skills",
        skillsSub: "AGENTS.md · Domain refs · Decisions · Tests",
      }
    : {
        starterTitle: "全栈脚手架",
        starterSub: "Go + React · SQLite / PostgreSQL",
        libTitle: "基础库",
        libSub: "Auth (SSO) · RBAC · Notification · AI 等",
        libMore: "+ Audit · Files · Workflow · Webhook 等按需组合",
        uiTitle: "业务组件",
        uiSub: "基于 shadcn/ui 封装的业务组件与后台框架",
        uiBar: "Built on shadcn/ui",
        uiTags: "DataTable · FilterBar · FormSheet",
        skillsTitle: "Skills",
        skillsSub: "AGENTS.md · 业务参考 · 决策记录 · 验收",
      };
  return (
    <div className="landing-hero-glow p-6 md:px-10 md:py-14">
      <div className="max-w-5xl mx-auto grid grid-cols-1 gap-10">
        <section>
          <h1 className="text-2xl md:text-[36px] font-semibold tracking-tight leading-tight mb-3">
            The right start for vibe coding
          </h1>
          <div className="text-xs md:text-sm text-foreground/80">
            Code-first　/　AI-native　/　Lightweight　/　Full source ownership
          </div>
        </section>
        <section className="bento-frame">
          <div className="bento-cell">
            <div className="flex items-center justify-between gap-3">
              <div className="flex items-center gap-2.5">
                <span className="inline-flex size-8 items-center justify-center border border-border bg-background text-foreground">
                  <Layers size={18} />
                </span>
                <div>
                  <div className="text-sm font-semibold">{b.starterTitle}</div>
                  <div className="text-xs text-muted-foreground">
                    {b.starterSub}
                  </div>
                </div>
              </div>
              <span
                className="badge font-mono text-[11px]"
                data-variant="outline"
              >
                Go
              </span>
            </div>
            <div className="bento-visual font-mono grid gap-1.5 text-[11.5px]">
              <div className="flex items-center justify-between text-muted-foreground">
                <span>$ go build</span>
                <span className="text-emerald-600 dark:text-emerald-400">
                  ✓ single binary
                </span>
              </div>
              <div className="h-px bg-border my-0.5"></div>
              <div className="grid grid-cols-3 gap-2 pt-0.5 text-[11px]">
                <div className="border border-border bg-background px-2.5 py-1.5">
                  <span className="text-muted-foreground block">server/</span>Go
                  · chi
                </div>
                <div className="border border-border bg-background px-2.5 py-1.5">
                  <span className="text-muted-foreground block">client/</span>
                  React · Vite
                </div>
                <div className="border border-border bg-background px-2.5 py-1.5">
                  <span className="text-muted-foreground block">database/</span>
                  SQLite · PG
                </div>
              </div>
            </div>
          </div>

          <div className="bento-cell">
            <div className="flex items-center justify-between gap-3">
              <div className="flex items-center gap-2.5">
                <span className="inline-flex size-8 items-center justify-center border border-border bg-background text-foreground">
                  <Boxes size={18} />
                </span>
                <div>
                  <div className="text-sm font-semibold">{b.libTitle}</div>
                  <div className="text-xs text-muted-foreground">
                    {b.libSub}
                  </div>
                </div>
              </div>
            </div>
            <div className="bento-visual grid gap-2">
              <div className="grid grid-cols-2 gap-2">
                <div className="mini-mod">
                  <span className="flex items-center gap-1.5">
                    <svg
                      width="13"
                      height="13"
                      viewBox="0 0 24 24"
                      fill="none"
                      stroke="currentColor"
                      strokeWidth="2"
                      className="text-muted-foreground"
                    >
                      <rect width="18" height="11" x="3" y="11" rx="2" />
                      <path d="M7 11V7a5 5 0 0 1 10 0v4" />
                    </svg>
                    Auth (SSO)
                  </span>
                  <span className="size-1.5 rounded-full bg-emerald-500"></span>
                </div>
                <div className="mini-mod">
                  <span className="flex items-center gap-1.5">
                    <svg
                      width="13"
                      height="13"
                      viewBox="0 0 24 24"
                      fill="none"
                      stroke="currentColor"
                      strokeWidth="2"
                      className="text-muted-foreground"
                    >
                      <path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10" />
                    </svg>
                    RBAC
                  </span>
                  <span className="size-1.5 rounded-full bg-emerald-500"></span>
                </div>
                <div className="mini-mod">
                  <span className="flex items-center gap-1.5">
                    <svg
                      width="13"
                      height="13"
                      viewBox="0 0 24 24"
                      fill="none"
                      stroke="currentColor"
                      strokeWidth="2"
                      className="text-muted-foreground"
                    >
                      <path d="M6 8a6 6 0 0 1 12 0c0 7 3 9 3 9H3s3-2 3-9" />
                      <path d="M10.3 21a1.94 1.94 0 0 0 3.4 0" />
                    </svg>
                    Notification
                  </span>
                  <span className="size-1.5 rounded-full bg-emerald-500"></span>
                </div>
                <div className="mini-mod">
                  <span className="flex items-center gap-1.5">
                    <svg
                      width="13"
                      height="13"
                      viewBox="0 0 24 24"
                      fill="none"
                      stroke="currentColor"
                      strokeWidth="2"
                      className="text-muted-foreground"
                    >
                      <path d="m12 3-1.912 5.813a2 2 0 0 1-1.275 1.275L3 12l5.813 1.912a2 2 0 0 1 1.275 1.275L12 21l1.912-5.813a2 2 0 0 1 1.275-1.275L21 12l-5.813-1.912a2 2 0 0 1-1.275-1.275L12 3Z" />
                    </svg>
                    AI SDK
                  </span>
                  <span className="size-1.5 rounded-full bg-emerald-500"></span>
                </div>
              </div>
              <div className="border border-dashed border-border bg-background/70 px-2.5 py-1.5 text-[11px] text-muted-foreground truncate">
                {b.libMore}
              </div>
            </div>
          </div>

          <div className="bento-cell">
            <div className="flex items-center justify-between gap-3">
              <div className="flex items-center gap-2.5">
                <span className="inline-flex size-8 items-center justify-center border border-border bg-background text-foreground">
                  <LayoutGrid size={18} />
                </span>
                <div>
                  <div className="text-sm font-semibold">{b.uiTitle}</div>
                  <div className="text-xs text-muted-foreground">{b.uiSub}</div>
                </div>
              </div>
            </div>
            <div className="bento-visual grid gap-2">
              <div className="flex items-center justify-between text-[11px] text-muted-foreground">
                <span className="font-medium text-foreground">{b.uiBar}</span>
                <span className="truncate ml-2">{b.uiTags}</span>
              </div>

              <div className="border border-border bg-background overflow-hidden flex h-[76px]">
                <div className="w-12 border-r border-border bg-muted/40 p-2 flex flex-col gap-1.5">
                  <div className="h-2 w-6 bg-foreground/75"></div>
                  <div className="h-1.5 w-7 bg-muted-foreground/30 mt-1"></div>
                  <div className="h-1.5 w-5 bg-muted-foreground/20"></div>
                </div>
                <div className="flex-1 p-2.5 flex flex-col justify-between">
                  <div className="flex items-center justify-between">
                    <div className="h-2 w-14 bg-foreground/70"></div>
                    <div className="h-3.5 w-10 bg-foreground/85"></div>
                  </div>
                  <div className="grid gap-1.5">
                    <div className="h-2 w-full bg-muted"></div>
                    <div className="h-2 w-5/6 bg-muted"></div>
                    <div className="h-2 w-2/3 bg-muted"></div>
                  </div>
                </div>
                <div className="w-24 border-l border-border bg-muted/20 p-2 flex flex-col gap-1.5">
                  <div className="h-2 w-12 bg-foreground/60"></div>
                  <div className="h-5 w-full border border-border bg-background"></div>
                  <div className="h-2.5 w-10 bg-foreground/80 self-end mt-auto"></div>
                </div>
              </div>
            </div>
          </div>

          <div className="bento-cell">
            <div className="flex items-center justify-between gap-3">
              <div className="flex items-center gap-2.5">
                <span className="inline-flex size-8 items-center justify-center border border-border bg-background text-foreground">
                  <Sparkles size={18} />
                </span>
                <div>
                  <div className="text-sm font-semibold">{b.skillsTitle}</div>
                  <div className="text-xs text-muted-foreground">
                    {b.skillsSub}
                  </div>
                </div>
              </div>
            </div>
            <div className="bento-visual grid gap-1.5 font-mono text-[11.5px]">
              <div className="flex items-center justify-between border border-border bg-background px-2.5 py-1.5">
                <span>AGENTS.md</span>
                <span className="text-muted-foreground text-[11px]">
                  project rules
                </span>
              </div>
              <div className="flex items-center justify-between border border-border bg-background px-2.5 py-1.5">
                <span>README.md</span>
                <span className="text-muted-foreground text-[11px]">
                  patterns &amp; refs
                </span>
              </div>
              <div className="flex items-center justify-between border border-border bg-background px-2.5 py-1.5">
                <span>tests/</span>
                <span className="text-emerald-600 dark:text-emerald-400 text-[11px]">
                  Playwright
                </span>
              </div>
            </div>
          </div>
        </section>
        <QuickStart />
      </div>
    </div>
  );
}

function CopyButton({ text, line = false }: { text: string; line?: boolean }) {
  const { t } = useLocale();
  const [status, setStatus] = useState<"copied" | "failed">();
  useEffect(() => {
    if (!status) return;
    const timer = setTimeout(() => setStatus(undefined), 1800);
    return () => clearTimeout(timer);
  }, [status]);

  async function copy() {
    try {
      await navigator.clipboard.writeText(text);
      setStatus("copied");
    } catch {
      // HTTP previews may not expose navigator.clipboard.
      const el = document.createElement("textarea");
      el.value = text;
      el.style.position = "fixed";
      document.body.append(el);
      el.select();
      try {
        setStatus(document.execCommand("copy") ? "copied" : "failed");
      } finally {
        el.remove();
      }
    }
  }
  return (
    <Button
      type="button"
      size="xs"
      variant={line ? "ghost" : "outline"}
      className="shrink-0 self-center"
      onClick={copy}
    >
      {!line && <Copy size={13} />}
      <span aria-live="polite">
        {status === "copied"
          ? t("已复制", "Copied")
          : status === "failed"
            ? t("请手动复制", "Copy manually")
            : t("复制", "Copy")}
      </span>
    </Button>
  );
}

function QuickStart() {
  const { t } = useLocale();
  const [cli, setCli] = useState(false);
  const info = useQueryClient().getQueryData<Setup>(["setup"]);
  const cloudURL = info?.cloudURL;
  const bound = cloudURL && info.appID;
  const install =
    'mkdir -p "$HOME/.local/bin" && install -m 755 "$HOME/Downloads/eye" "$HOME/.local/bin/eye"';
  const check = 'export PATH="$HOME/.local/bin:$PATH" && eye version';
  const login = "eye login " + cloudURL;
  const pull = "eye pull " + info?.appID + " ./my-app";
  const intro = bound
    ? t(
        "帮我把 Dayeye Cloud 项目拉到本地并启动。",
        "Help me pull and run this Dayeye Cloud app locally.",
      )
    : t(
        "帮我在本地启动当前 Dayeye 项目，无需安装 Eye CLI。",
        "Help me run this project locally. No Eye CLI is required.",
      );
  const review = t(
    "阅读 `AGENTS.md`、`.agents/skills/` 和 `README.md`，确认目录结构、迁移和测试约定。",
    "Review `AGENTS.md`, `.agents/skills/` and `README.md` for project structure, migrations and tests.",
  );
  const download = t(
    `若需安装 Eye CLI，从 ${cloudURL} 的「↓ Eye CLI」下载适合本机系统和架构的版本，核对 SHA-256 后保存为 ~/Downloads/eye（Linux 还需 keyctl）。`,
    `To install Eye CLI, open ↓ Eye CLI at ${cloudURL}, download the build for your OS and architecture, verify SHA-256 and save it as ~/Downloads/eye. Linux also requires keyctl.`,
  );
  const steps = bound
    ? [
        t(
          `检查 Go、Node、pnpm 和 \`eye version\`。${download}将其安装到 \`~/.local/bin/eye\`，加入 \`PATH\` 后验证版本。`,
          `Check Go, Node, pnpm and \`eye version\`. ${download} Install it at \`~/.local/bin/eye\`, add the directory to \`PATH\` and verify the version.`,
        ),
        t(
          `运行 \`${login}\`，由我核对授权码并在浏览器中授权。再执行 \`${pull}\` 拉取初始模板和当前 SQLite 快照，进入 \`./my-app\`。`,
          `Run \`${login}\` and let me verify the code and approve in the browser. Run \`${pull}\` to fetch the initial template and current SQLite snapshot, then \`cd my-app\`.`,
        ),
        review,
        t(
          "用 `eye dev` 验证首页和 `/api/health`，告诉我访问地址。等我确认需求后再修改和测试，经同意后用 `eye deploy` 更新预览或用 `eye build` 独立构建。",
          "Run `eye dev`, check Home and `/api/health`, and share the URL. Confirm requirements before editing and testing. With approval, update the preview with `eye deploy` or build locally with `eye build`.",
        ),
      ]
    : [
        review,
        t(
          "检查 Go、Node 和 pnpm，执行 `pnpm install --frozen-lockfile`。",
          "Check Go, Node and pnpm, then run `pnpm install --frozen-lockfile`.",
        ),
        t(
          "在两个终端分别运行 `CGO_ENABLED=0 go run .` 和 `pnpm dev`。",
          "Run `CGO_ENABLED=0 go run .` and `pnpm dev` in separate terminals.",
        ),
        t(
          "验证首页和 `/api/health`，告诉我访问地址。等我确认需求后再修改代码并补齐测试。",
          "Check Home and `/api/health`, then share the URL. Confirm requirements with me before editing and adding tests.",
        ),
      ];
  const lines = bound
    ? [
        [download, "command -v eye >/dev/null || ( " + install + " )"],
        [
          t(
            "在当前终端启用 Eye CLI 并检查版本",
            "Add Eye CLI to this shell and verify the version",
          ),
          check,
        ],
        [
          t(
            "登录 Cloud，在浏览器中授权",
            "Sign in to Cloud and authorize in the browser",
          ),
          login,
        ],
        [
          t(
            "拉取初始模板和当前 SQLite 快照，启动本地开发",
            "Pull the initial template and current SQLite snapshot, then start local dev",
          ),
          pull + " && cd my-app && eye dev",
        ],
        [
          t(
            "停止开发服务并确认发布后，更新预览并查看日志",
            "After stopping dev and confirming release, update the preview and check logs",
          ),
          "eye deploy && eye logs",
        ],
        [t("构建独立单文件", "Build a standalone binary"), "eye build"],
      ]
    : [
        [
          t("安装依赖", "Install dependencies"),
          "pnpm install --frozen-lockfile",
        ],
        [t("启动后端", "Start the server"), "CGO_ENABLED=0 go run ."],
        [
          t("在另一个终端启动前端", "Start the client in another terminal"),
          "pnpm dev",
        ],
      ];
  function linkConsole(text: string) {
    if (!cloudURL || !text.includes(cloudURL)) return text;
    const [before, after] = text.split(cloudURL);
    return (
      <span key={text}>
        {before}
        <a
          className="underline underline-offset-2 wrap-anywhere hover:text-foreground"
          href={cloudURL}
          target="_blank"
          rel="noopener noreferrer"
        >
          {cloudURL}
        </a>
        {after}
      </span>
    );
  }
  const script = lines.map(([label, cmd], i) => ({
    comment: `# ${i + 1}. ${label}`,
    cmd,
  }));
  const text = cli
    ? script.map(({ comment, cmd }) => comment + "\n" + cmd).join("\n\n")
    : intro +
      "\n\n" +
      steps
        .map((step, i) => `${i + 1}. ${step.replaceAll("`", "")}`)
        .join("\n");
  return (
    <section className="border bg-card">
      <div className="px-5 flex justify-between gap-2 border-b">
        <div className="flex gap-6" role="tablist">
          {["Agent Prompt", "CLI"].map((label, i) => (
            <BaseButton
              type="button"
              role="tab"
              id={`quick-tab-${i}`}
              aria-controls="quick-panel"
              aria-selected={cli === Boolean(i)}
              tabIndex={cli === Boolean(i) ? 0 : -1}
              className="py-3 text-xs md:text-sm -mb-px transition-colors border-b-2 border-transparent text-muted-foreground hover:text-foreground aria-selected:border-foreground aria-selected:font-medium aria-selected:text-foreground"
              key={label}
              onClick={() => setCli(Boolean(i))}
              onKeyDown={(e) => {
                if (e.key === "ArrowLeft" || e.key === "ArrowRight") {
                  e.preventDefault();
                  setCli(i === 0);
                  document.getElementById(`quick-tab-${1 - i}`)?.focus();
                }
              }}
            >
              {label}
            </BaseButton>
          ))}
        </div>
        <CopyButton key={text} text={text} />
      </div>
      <div
        role="tabpanel"
        id="quick-panel"
        aria-labelledby={`quick-tab-${Number(cli)}`}
        className="p-5 md:p-6 text-xs md:text-[13px] leading-relaxed"
      >
        {cli ? (
          <div className="grid grid-cols-1 gap-2.5">
            {script.map(({ comment, cmd }) => (
              <div key={cmd} className="grid grid-cols-1 gap-1">
                <p className="text-[11.5px] text-muted-foreground">
                  {linkConsole(comment)}
                </p>
                <div className="flex items-center justify-between gap-2 border bg-muted pl-3 pr-2 py-[7px]">
                  <code className="text-xs font-mono whitespace-nowrap overflow-x-auto [scrollbar-width:none]">
                    <span className="mr-2 text-muted-foreground select-none">
                      $
                    </span>
                    {cmd}
                  </code>
                  <CopyButton text={cmd} line />
                </div>
              </div>
            ))}
          </div>
        ) : (
          <>
            <p className="mb-3">{intro}</p>
            <ol className="grid gap-2.5 list-decimal pl-5 text-foreground/85 wrap-anywhere">
              {steps.map((step) => (
                <li key={step} className="pl-1">
                  {step.split("`").map((part, i) =>
                    i % 2 ? (
                      <code
                        key={i}
                        className="inline-block max-w-full border border-border bg-muted px-1.5 py-0.5 font-mono text-[11.5px] leading-tight text-foreground"
                      >
                        {part}
                      </code>
                    ) : (
                      linkConsole(part)
                    ),
                  )}
                </li>
              ))}
            </ol>
          </>
        )}
      </div>
    </section>
  );
}
