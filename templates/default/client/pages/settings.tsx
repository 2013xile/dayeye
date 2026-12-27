import {
  SettingsPanel,
  SettingsRow,
  ThemeModePicker,
} from "../ui/blocks/preferences";
import { Globe } from "lucide-react";
import { useQueryClient } from "@tanstack/react-query";
import {
  Select,
  SelectTrigger,
  SelectValue,
  SelectContent,
  SelectItem,
} from "../ui/components/select";
import { useLocale } from "../lib";
import type { Setup } from "./auth";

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
    <SettingsPanel
      title={t("通用", "General")}
      description={t(
        "管理语言与基础工作区偏好",
        "Manage language and workspace preferences",
      )}
      section={t("工作区偏好", "Workspace preferences")}
    >
      <SettingsRow>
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
      </SettingsRow>
      <SettingsRow>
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
      </SettingsRow>
    </SettingsPanel>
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
    <SettingsPanel
      title={t("外观", "Appearance")}
      description={t(
        "选择你在应用中看到的色彩模式",
        "Choose the colors you see in the app",
      )}
      section={t("视觉样式", "Visual style")}
    >
      <SettingsRow>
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
        <ThemeModePicker
          label={t("色彩模式", "Color mode")}
          labels={labels}
          theme={theme}
          onChange={setTheme}
        />
      </SettingsRow>
    </SettingsPanel>
  );
}
