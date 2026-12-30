import {
  ArrowUpRight,
  Box,
  Database,
  LayoutGrid,
  Layers,
  Sparkle,
  Terminal,
  type LucideIcon,
} from "lucide-react";
import type { ReactNode } from "react";
import { Badge } from "../ui/components/badge";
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
          <Badge
            variant="outline"
            className="h-auto bg-background px-[7px] text-[10.5px] font-normal text-muted-foreground"
          >
            {badge}
          </Badge>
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
            {t("home.slogan")}
          </h1>
          <div className="hero-pillars flex flex-wrap items-center gap-y-1 gap-x-2.5 text-[12.5px] text-foreground/78">
            <span>{t("home.code")}</span>
            <span>/</span>
            <span>{t("home.ai")}</span>
            <span>/</span>
            <span>{t("home.light")}</span>
          </div>
          <div className="flex flex-wrap items-end justify-between gap-4 mt-0.5">
            <p className="max-w-[62ch] text-[13.5px] text-muted-foreground leading-[1.7]">
              {t("home.intro")}
            </p>
            <a
              href={t("common.docsUrl")}
              target="_blank"
              rel="noopener noreferrer"
              className="inline-flex items-center gap-2 bg-primary px-3 h-9 text-sm font-medium text-primary-foreground hover:bg-primary/85"
            >
              {t("home.start")} <ArrowUpRight size={13} />
            </a>
          </div>
        </section>

        <div className="bento-frame">
          <Cell
            icon={Box}
            badge={t("home.modularBadge")}
            title={t("home.packages")}
            subtitle={t("home.packagesHelp")}
          >
            <div className="grid grid-cols-2 gap-[7px]">
              <div className="mini-mod">
                {t("home.core")}
                <span className="dot" />
              </div>
              <div className="mini-mod dashed">
                + SSO (OAuth / OIDC)
                <span className="dot" />
              </div>
              <div className="mini-mod dashed">
                {t("home.mail")}
                <span className="dot" />
              </div>
              <div className="mini-mod dashed">
                {t("home.audit")}
                <span className="dot" />
              </div>
            </div>
            <div className="mini-mod dashed">{t("home.extensions")}</div>
          </Cell>

          <Cell
            icon={LayoutGrid}
            title={t("home.admin")}
            subtitle={t("home.adminHelp")}
          >
            <div className="flex items-center justify-between gap-2 text-[11px] text-muted-foreground">
              <strong className="text-foreground font-medium">
                {t("home.built")}
              </strong>
              <span>{t("home.features")}</span>
            </div>
            <Wireframe />
          </Cell>

          <Cell
            icon={Database}
            badge={t("home.schemaBadge")}
            title={t("home.databases")}
            subtitle={t("home.databasesHelp")}
          >
            <div className="flex items-center justify-between gap-2 text-muted-foreground">
              <span>DATABASE_URL</span>
              <span className="text-[10.5px]">{t("home.driver")}</span>
            </div>
            <hr />
            <div className="mini-grid">
              <div className="mini-mod">
                SQLite
                <span className="dot" title={t("home.default")} />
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
            icon={Sparkle}
            title={t("home.conventions")}
            subtitle={t("home.conventionsHelp")}
          >
            <div className="mini-row">
              <span>.agents/skills/</span>
              <span className="ok-text">{t("home.skills")}</span>
            </div>
            <div className="mini-row">
              <span>AGENTS.md</span>
              <span className="text-muted-foreground">{t("home.rules")}</span>
            </div>
            <div className="mini-row">
              <span>tests/</span>
              <span className="ok-text">{t("home.checks")}</span>
            </div>
          </Cell>

          <Cell
            icon={Terminal}
            badge="CLI · OpenAPI"
            title={t("home.agents")}
            subtitle={t("home.agentsHelp")}
          >
            <div className="mini-row">
              <span>
                <Badge
                  variant="outline"
                  className="mr-1.5 h-auto bg-muted px-[5px] py-px align-middle text-[10px] font-semibold"
                >
                  POST
                </Badge>
                /api/tasks
              </span>
              <span className="text-muted-foreground">→ openapi.json</span>
            </div>
            <div className="mini-row">
              <span>$ myapp-cli tasks create</span>
              <span className="ok-text font-medium">✓ {t("home.ready")}</span>
            </div>
          </Cell>

          <Cell
            icon={Layers}
            badge="Go · React"
            title={t("home.binary")}
            subtitle={t("home.binaryHelp")}
          >
            <div className="flex items-center justify-between gap-2 text-muted-foreground">
              <span>$ eye build</span>
              <span className="ok-text font-medium">{t("home.single")}</span>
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
                {t("home.migrations")}
              </div>
            </div>
          </Cell>
        </div>
      </div>
    </div>
  );
}
