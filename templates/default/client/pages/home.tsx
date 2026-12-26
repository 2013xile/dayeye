import {
  ArrowRight,
  Box,
  Database,
  LayoutGrid,
  Layers,
  Sparkle,
  Terminal,
  type LucideIcon,
} from "lucide-react";
import type { ReactNode } from "react";
import { Button } from "../components/ui/button";
import { useLocale } from "../lib";

function Cell({
  icon: Icon,
  title,
  subtitle,
  badge,
  children,
}: {
  icon: LucideIcon;
  title: string;
  subtitle: string;
  badge?: string;
  children: ReactNode;
}) {
  return (
    <section className="bento-cell">
      <div className="cell-head flex items-start justify-between gap-3">
        <div className="flex items-start gap-2.5">
          <span className="grid place-items-center shrink-0 size-8 mt-px border bg-background">
            <Icon size={17} />
          </span>
          <div>
            <h2 className="text-[13.5px] font-semibold leading-[1.3]">
              {title}
            </h2>
            <p className="text-[11.5px] text-muted-foreground mt-0.5">
              {subtitle}
            </p>
          </div>
        </div>
        {badge && (
          <span className="border bg-background px-[7px] py-0.5 text-[10.5px] text-muted-foreground whitespace-nowrap">
            {badge}
          </span>
        )}
      </div>
      <div className="bento-visual">{children}</div>
    </section>
  );
}

function Wireframe() {
  return (
    <div
      className="wireframe flex overflow-hidden h-[78px] border bg-background"
      aria-hidden="true"
    >
      <div className="flex flex-col gap-1.5 w-[50px] p-2 border-r bg-muted/55">
        <div className="bar w-[22px] bg-foreground/72" />
        <div className="bar w-7 mt-1 bg-foreground/32" />
        <div className="bar w-5" />
      </div>
      <div className="flex flex-col flex-1 justify-between px-2.5 py-[9px]">
        <div className="flex items-center justify-between">
          <div className="bar w-[52px] bg-foreground/72" />
          <div className="w-[34px] h-[11px] bg-foreground/72" />
        </div>
        <div className="grid gap-[5px]">
          <div className="bar" />
          <div className="bar w-[82%]" />
          <div className="bar w-[65%]" />
        </div>
      </div>
      <div className="flex flex-col gap-1.5 w-[94px] border-l bg-muted/28 p-2">
        <div className="bar w-11 bg-foreground/32" />
        <div className="h-[17px] border bg-background" />
        <div className="w-8 h-[9px] bg-foreground/72 self-end mt-auto" />
      </div>
    </div>
  );
}

export function Home() {
  const { t } = useLocale();
  return (
    <div className="starter-home">
      <div className="mx-auto max-w-[1020px] flex flex-col gap-[34px]">
        <section className="flex flex-col gap-3">
          <h1 className="text-[clamp(26px,3.2vw,37px)] font-semibold tracking-[-0.03em] leading-[1.16]">
            The right start for vibe coding business apps
          </h1>
          <div className="hero-pillars flex flex-wrap items-center gap-y-1 gap-x-2.5 text-[12.5px] text-foreground/78">
            <span>Code-first</span>
            <span>/</span>
            <span>AI-native</span>
            <span>/</span>
            <span>Lightweight</span>
            <span>/</span>
            <span>Full source ownership</span>
          </div>
          <div className="flex flex-wrap items-end justify-between gap-4 mt-0.5">
            <p className="max-w-[62ch] text-[13.5px] text-muted-foreground leading-[1.7]">
              {t(
                "不必再折腾技术选型与基础搭建。专注业务逻辑本身，让你的 Coding Agent 从稳固的工程底座起步。",
                "No more hunting for libraries or wiring up boilerplate. Focus on your business, and let your coding agent build on a solid foundation.",
              )}
            </p>
            {import.meta.env.DEV && (
              <Button
                type="button"
                className="hero-start"
                onClick={() =>
                  window.dispatchEvent(new CustomEvent("dayeye:open-guide"))
                }
              >
                {t("开始构建", "Start Building")} <ArrowRight size={13} />
              </Button>
            )}
          </div>
        </section>

        <div className="bento-frame">
          <Cell
            icon={Layers}
            badge="Go · React"
            title={t("单文件全栈架构", "Full-Stack Single Binary")}
            subtitle={t(
              "Go + React 单文件交付，源码完全归你",
              "Go + React single binary, full source ownership",
            )}
          >
            <div className="flex items-center justify-between gap-2 text-muted-foreground">
              <span>$ eye build</span>
              <span className="ok-text font-medium">
                {t("✓ 单二进制产物", "✓ single binary")}
              </span>
            </div>
            <hr />
            <div className="mini-grid">
              <div className="mini-box">
                <small>server/</small>Go API
              </div>
              <div className="mini-box">
                <small>client/</small>React UI
              </div>
              <div className="mini-box">
                <small>database/</small>
                {t("结构迁移", "SQL Migrations")}
              </div>
            </div>
          </Cell>

          <Cell
            icon={Box}
            badge="Modular"
            title={t("按需装配的能力生态", "Modular Packages")}
            subtitle={t(
              "内核轻量精简，更多能力随业务按需引入",
              "Lean core by default; add packages on demand",
            )}
          >
            <div className="grid grid-cols-2 gap-[7px]">
              <div className="mini-mod">
                Core · Auth &amp; Config
                <span className="dot" />
              </div>
              <div className="mini-mod dashed">
                + SSO (OAuth / OIDC)
                <span className="dot" />
              </div>
              <div className="mini-mod dashed">
                + Mail &amp; Verify (OTP)
                <span className="dot" />
              </div>
              <div className="mini-mod dashed">
                + RBAC · Audit · AI
                <span className="dot" />
              </div>
            </div>
            <div className="mini-mod dashed">
              {t(
                "+ 权限 · 审计 · 文件 · 工作流 · AI 等",
                "+ RBAC · Audit · Files · Workflow · AI & more",
              )}
            </div>
          </Cell>

          <Cell
            icon={Terminal}
            badge="CLI · OpenAPI"
            title={t("原生支持 Agent 调用", "Agent-Callable by Default")}
            subtitle={t(
              "接口自动生成 OpenAPI 与 CLI，天然支持 Agent 调用",
              "APIs generate OpenAPI & CLI for agents",
            )}
          >
            <div className="mini-row">
              <span>
                <span className="text-[10px] font-semibold px-[5px] py-px border bg-muted mr-1.5">
                  POST
                </span>
                /api/customers
              </span>
              <span className="text-muted-foreground">→ openapi.json</span>
            </div>
            <div className="mini-row">
              <span>$ app cli customers create</span>
              <span className="ok-text font-medium">
                ✓ {t("Agent 就绪", "agent-ready")}
              </span>
            </div>
          </Cell>

          <Cell
            icon={Database}
            badge="Schema"
            title={t("多数据库支持", "Multi-Database Ready")}
            subtitle={t(
              "默认 SQLite 零配置，支持 PostgreSQL 与 MySQL",
              "SQLite by default; PostgreSQL & MySQL ready",
            )}
          >
            <div className="flex items-center justify-between gap-2 text-muted-foreground">
              <span>DATABASE_URL</span>
              <span className="text-[10.5px]">
                {t("按需选配", "pick your driver")}
              </span>
            </div>
            <hr />
            <div className="mini-grid">
              <div className="mini-mod">
                SQLite
                <span className="dot" title={t("默认", "default")} />
              </div>
              <div className="mini-mod dashed">
                PostgreSQL
                <span className="dot" />
              </div>
              <div className="mini-mod dashed">
                MySQL
                <span className="dot" />
              </div>
            </div>
          </Cell>

          <Cell
            icon={LayoutGrid}
            title={t("企业级后台底座", "Admin Foundation")}
            subtitle={t(
              "内置后台布局、账号认证、多语言与明暗主题",
              "Layout, auth, i18n, and themes ready",
            )}
          >
            <div className="flex items-center justify-between gap-2 text-[11px] text-muted-foreground">
              <strong className="text-foreground font-medium">
                Built on shadcn/ui
              </strong>
              <span>
                {t(
                  "布局 · 认证 · 多语言 · 主题",
                  "Layout · Auth · i18n · Themes",
                )}
              </span>
            </div>
            <Wireframe />
          </Cell>

          <Cell
            icon={Sparkle}
            title={t("面向 Agent 的工程规范", "Agent-Ready Conventions")}
            subtitle={t(
              "内置工程规范、技能指引与自动化验收",
              "Conventions, skills, and automated checks",
            )}
          >
            <div className="mini-row">
              <span>.agents/skills/</span>
              <span className="ok-text">
                {t("开发与扩展技能", "domain & package skills")}
              </span>
            </div>
            <div className="mini-row">
              <span>AGENTS.md</span>
              <span className="text-muted-foreground">
                {t("工程约定", "project conventions")}
              </span>
            </div>
            <div className="mini-row">
              <span>tests/</span>
              <span className="ok-text">
                {t("自动化验收", "automated checks")}
              </span>
            </div>
          </Cell>
        </div>
      </div>
    </div>
  );
}
