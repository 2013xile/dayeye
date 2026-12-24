import { Layers, Box as Boxes, LayoutGrid, Sparkles, Copy } from "lucide-react";
import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { Button } from "../components/ui/button";
import { useLocale } from "../lib";
export function Home() {
  const { en, t } = useLocale();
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
      <div className="max-w-5xl mx-auto grid gap-10">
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
                  <span className="size-1.5 rounded-full bg-muted-foreground"></span>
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
                  <span className="size-1.5 rounded-full bg-muted-foreground"></span>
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
                  <span className="size-1.5 rounded-full bg-muted-foreground"></span>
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
                  <span className="size-1.5 rounded-full bg-muted-foreground"></span>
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
function QuickStart() {
  const { t } = useLocale(),
    [cli, tab] = useState(false),
    [msg, set] = useState("");
  const local = cli
    ? "pnpm install --frozen-lockfile\nCGO_ENABLED=0 go run .\n# " +
      t("另一个终端", "Second terminal") +
      "\npnpm dev"
    : t(
        "帮我启动当前 Dayeye 项目。\n1. 阅读 AGENTS.md 和 README.md，确认目录结构、迁移与测试约定。\n2. 检查 Go、Node 和 pnpm，执行 pnpm install --frozen-lockfile。\n3. 用两个终端运行 CGO_ENABLED=0 go run . 和 pnpm dev，验证 /api/health 和首页。\n4. 告诉我访问地址，等我们确认需求后再修改代码并补齐回归测试。",
        "Start this Dayeye project.\n1. Review AGENTS.md and README.md for migrations and tests.\n2. Check Go, Node and pnpm, then run pnpm install --frozen-lockfile.\n3. Run CGO_ENABLED=0 go run . and pnpm dev in separate terminals. Verify /api/health and Home.\n4. Report the URL and confirm the first feature with me before editing and testing.",
      );
  const info = useQueryClient().getQueryData<{
    cloudURL: string;
    appID: string;
  }>(["setup"]);
  const connect =
    "eye login " +
    info?.cloudURL +
    "\neye pull " +
    info?.appID +
    " ./my-app\ncd my-app";
  const content = !info?.appID
    ? local
    : cli
      ? connect +
        "\neye dev\n# " +
        t("按 Ctrl+C 停止后发布", "After Ctrl+C") +
        "\neye deploy\neye logs"
      : t(
          "请帮我连接 Dayeye Cloud。检查 Go、Node、pnpm 和 eye CLI，缺少 eye 时从受信控制面 " +
            info.cloudURL +
            " 获取。运行以下命令，由我在浏览器授权。\n" +
            connect +
            "\n读取 AGENTS.md、.agents/skills/develop/SKILL.md 和 docs/decisions，确认迁移与测试约定。运行 eye dev 验证首页和 /api/health。告诉我地址，等待需求确认再改代码并测试。经确认后用 eye deploy 更新原预览，保留云端数据。",
          "Check Go, Node, pnpm and eye. Get eye from the trusted console " +
            info.cloudURL +
            " if needed. Run these commands and let me authorize in the browser.\n" +
            connect +
            "\nRead AGENTS.md, .agents/skills/develop/SKILL.md and docs/decisions. Check migrations and tests. Run eye dev and verify Home and /api/health. Report the URL. Wait for my requirements before editing and testing. After approval run eye deploy to update the preview and preserve cloud data.",
        );
  async function copy() {
    try {
      await navigator.clipboard.writeText(content);
      set(t("已复制", "Copied"));
    } catch {
      const el = document.createElement("textarea");
      el.value = content;
      document.body.append(el);
      el.select();
      set(
        document.execCommand("copy")
          ? t("已复制", "Copied")
          : t("请手动复制", "Select text to copy"),
      );
      el.remove();
    }
    setTimeout(() => set(""), 1800);
  }
  return (
    <section className="border bg-card">
      <div className="px-5 flex gap-5 border-b items-center" role="tablist">
        {["Agent Prompt", "CLI"].map((label, i) => (
          <button
            role="tab"
            aria-selected={cli === !!i}
            className="py-3 text-xs md:text-sm aria-selected:border-b-2 aria-selected:border-foreground"
            key={label}
            onClick={() => tab(!!i)}
          >
            {label}
          </button>
        ))}
        <Button
          variant="outline"
          className="ml-auto text-xs h-7"
          onClick={copy}
        >
          <Copy size={13} />
          {msg || t("复制", "Copy")}
        </Button>
      </div>
      <div
        role="tabpanel"
        className="p-5 text-[13px] whitespace-pre-wrap leading-7 break-words"
      >
        {content}
      </div>
    </section>
  );
}
