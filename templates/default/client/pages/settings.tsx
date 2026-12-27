import { Globe } from "lucide-react";
import { useQueryClient } from "@tanstack/react-query";
import type { ReactNode } from "react";
import {
  Select,
  SelectTrigger,
  SelectValue,
  SelectContent,
  SelectItem,
} from "../components/ui/select";
import { useLocale } from "../lib";
import type { Setup } from "./auth";

function Panel({
  title,
  description,
  section,
  children,
}: {
  title: string;
  description: string;
  section: string;
  children: ReactNode;
}) {
  return (
    <section className="max-w-3xl mx-auto box-content grid grid-cols-1 gap-6 px-6 md:px-10 pt-10 pb-28">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">{title}</h1>
        <p className="text-xs md:text-sm text-muted-foreground mt-1.5">
          {description}
        </p>
      </div>
      <div>
        <h2 className="text-xs font-medium pb-3 border-b">{section}</h2>
        <div className="divide-y border-b">{children}</div>
      </div>
    </section>
  );
}

const row = "py-5 flex items-center justify-between gap-6 flex-wrap";
export function Language({ compact = false }: { compact?: boolean }) {
  const { t, language, detected, setLanguage } = useLocale();
  const languages = {
    auto: `${t("自动检测", "Auto-detect")} (${detected === "zh" ? "中文" : "EN"})`,
    zh: "简体中文",
    en: "English",
  };
  return (
    <Select<typeof language>
      items={languages}
      value={language}
      onValueChange={(value) => {
        if (value) setLanguage(value);
      }}
    >
      <SelectTrigger
        id="language"
        className={
          compact
            ? "w-auto border-transparent! bg-transparent! hover:bg-muted!"
            : "w-48"
        }
      >
        {compact ? (
          <>
            <Globe size={15} />
            {t("中文", "EN")}
          </>
        ) : (
          <SelectValue />
        )}
      </SelectTrigger>
      <SelectContent>
        {Object.entries(languages).map(([value, label]) => (
          <SelectItem key={value} value={value}>
            {label}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  );
}
export function General() {
  const { t } = useLocale();
  const setup = useQueryClient().getQueryData<Setup>(["setup"]);
  return (
    <Panel
      title={t("通用", "General")}
      description={t(
        "管理语言与基础工作区偏好",
        "Manage language and workspace preferences",
      )}
      section={t("工作区偏好", "Workspace preferences")}
    >
      <div className={row}>
        <div className="grid gap-1">
          <label htmlFor="language" className="text-sm">
            {t("语言", "Language")}
          </label>
          <p className="text-xs text-muted-foreground">
            {t(
              "默认自动检测浏览器语言，或手动固定界面语言",
              "Auto-detect from browser or choose a fixed display language",
            )}
          </p>
        </div>
        <Language />
      </div>
      <div className={row}>
        <div className="grid gap-1">
          <h3 className="text-sm font-medium">{t("应用名称", "App name")}</h3>
          <p className="text-xs text-muted-foreground">
            {t(
              "在服务器上设置 APP_NAME 和 APP_LOGO 后重启应用",
              "Set APP_NAME and APP_LOGO on the server and restart the app.",
            )}
          </p>
        </div>
        <span className="text-xs font-mono text-muted-foreground wrap-anywhere">
          {setup?.appName}
        </span>
      </div>
    </Panel>
  );
}

function Preview({ dark, split }: { dark?: boolean; split?: boolean }) {
  return (
    <span
      className={`absolute inset-0 p-1.5 flex gap-1 ${dark ? "bg-neutral-900 text-neutral-200" : "bg-white text-neutral-800"} ${split ? "[clip-path:inset(0_0_0_50%)]" : ""}`}
    >
      <span className="w-4 border border-current/15 bg-current/5 p-0.5 flex flex-col gap-1">
        <span className="size-2 bg-current" />
        <span className="h-1 bg-current/25" />
        <span className="h-1 w-2/3 bg-current/15" />
      </span>
      <span
        className={`flex-1 border border-current/15 p-1.5 flex flex-col gap-1 ${dark ? "bg-neutral-950" : "bg-white"}`}
      >
        <span className="h-1 w-3/5 bg-current ml-auto" />
        <span className="h-1 w-4/5 bg-current/20" />
        <span className="h-1 w-1/2 bg-current/15" />
        <span className="mt-auto h-2.5 border border-current/15 bg-current/5" />
      </span>
    </span>
  );
}

export function Appearance() {
  const { t, theme, setTheme } = useLocale();
  const labels = {
    system: t("跟随系统", "System"),
    light: t("浅色", "Light"),
    dark: t("深色", "Dark"),
  };
  return (
    <Panel
      title={t("外观", "Appearance")}
      description={t(
        "选择你在应用中看到的色彩模式",
        "Choose the colors you see in the app",
      )}
      section={t("视觉样式", "Visual style")}
    >
      <div className={row}>
        <div className="grid gap-1">
          <h3 className="text-sm font-medium" id="color-mode">
            {t("色彩模式", "Color mode")}
          </h3>
          <p className="text-xs text-muted-foreground">
            {t(
              "使用浅色、深色，或跟随系统设置",
              "Use light or dark colors, or follow your system setting",
            )}
          </p>
        </div>
        <div
          role="group"
          aria-labelledby="color-mode"
          className="grid grid-cols-3 gap-3 w-full max-w-[348px]"
        >
          {(["system", "light", "dark"] as const).map((mode) => (
            <button
              key={mode}
              type="button"
              aria-pressed={theme === mode}
              onClick={() => setTheme(mode)}
              className="group grid gap-1.5 text-[11px] text-muted-foreground aria-pressed:text-foreground aria-pressed:font-medium"
            >
              <span
                aria-hidden
                className={`relative h-[68px] overflow-hidden border-2 transition-colors ${theme === mode ? "border-emerald-500" : "border-border group-hover:border-muted-foreground"}`}
              >
                {mode !== "dark" && <Preview />}
                {mode !== "light" && <Preview dark split={mode === "system"} />}
                {mode === "system" && (
                  <span className="absolute inset-y-0 left-1/2 w-px bg-neutral-400/60" />
                )}
              </span>
              {labels[mode]}
            </button>
          ))}
        </div>
      </div>
    </Panel>
  );
}
