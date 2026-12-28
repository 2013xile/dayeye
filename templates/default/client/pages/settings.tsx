import { locales } from "../locales";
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
    auto: t("settings.auto", {
      name: locales[detected].messages["settings.short"],
    }),
    ...Object.fromEntries(
      Object.entries(locales).map(([key, { messages }]) => [
        key,
        messages["settings.languageName"],
      ]),
    ),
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
            {t("settings.short")}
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
      title={t("settings.general")}
      description={t("settings.generalHelp")}
      section={t("settings.preferences")}
    >
      <SettingsRow>
        <div className="grid gap-1">
          <label htmlFor="language" className="text-sm">
            {t("settings.language")}
          </label>
          <p className="text-xs text-muted-foreground">
            {t("settings.languageHelp")}
          </p>
        </div>
        <Language />
      </SettingsRow>
      <SettingsRow>
        <div className="grid gap-1">
          <h3 className="text-sm font-medium">{t("settings.appName")}</h3>
          <p className="text-xs text-muted-foreground">
            {t("settings.appNameHelp")}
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
    system: t("settings.system"),
    light: t("settings.light"),
    dark: t("settings.dark"),
  };
  return (
    <SettingsPanel
      title={t("settings.appearance")}
      description={t("settings.appearanceHelp")}
      section={t("settings.style")}
    >
      <SettingsRow>
        <div className="grid gap-1">
          <h3 className="text-sm font-medium" id="color-mode">
            {t("settings.colorMode")}
          </h3>
          <p className="text-xs text-muted-foreground">
            {t("settings.colorHelp")}
          </p>
        </div>
        <ThemeModePicker
          label={t("settings.colorMode")}
          labels={labels}
          theme={theme}
          onChange={setTheme}
        />
      </SettingsRow>
    </SettingsPanel>
  );
}
