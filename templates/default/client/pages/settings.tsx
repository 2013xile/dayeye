import { useState } from "react";
import { PasswordSettings } from "../ui/blocks/password-settings";
import { locales, type MessageKey } from "../locales";
import {
  SettingsPanel,
  SettingsRow,
  ThemeModePicker,
} from "../ui/blocks/preferences";
import { Label } from "../ui/components/label";
import { Globe } from "lucide-react";
import { useQueryClient } from "@tanstack/react-query";
import {
  Select,
  SelectTrigger,
  SelectValue,
  SelectContent,
  SelectItem,
} from "../ui/components/select";
import { api, ApiError, useLocale } from "../lib";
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
            ? "border-transparent hover:bg-muted dark:bg-transparent dark:hover:bg-muted"
            : "w-48"
        }
      >
        {compact ? (
          <>
            <Globe className="size-3.5" />
            {t("settings.short")}
          </>
        ) : (
          <SelectValue />
        )}
      </SelectTrigger>
      <SelectContent alignItemWithTrigger={false}>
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
          <Label htmlFor="language" className="text-sm font-medium">
            {t("settings.language")}
          </Label>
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

function passwordError(error: unknown): MessageKey {
  if (!(error instanceof ApiError)) return "errors.failed";
  if (error.code === "invalid_credentials") return "settings.incorrectPassword";
  if (error.fields.newPassword) return "auth.passwordLength";
  return error.messageKey;
}

export function Security() {
  const { t } = useLocale();
  const [error, setError] = useState<MessageKey>();
  return (
    <SettingsPanel
      title={t("settings.security")}
      description={t("settings.securityHelp")}
      section={t("settings.signInMethods")}
    >
      <PasswordSettings
        hasPassword
        labels={{
          title: t("auth.password"),
          statusSet: t("settings.passwordSet"),
          statusNotSet: t("settings.passwordNotSet"),
          description: t("settings.passwordHelp"),
          action: t("settings.changePassword"),
          dialogTitle: t("settings.changePassword"),
          dialogDescription: t("settings.changePasswordHelp"),
          currentPassword: t("settings.currentPassword"),
          newPassword: t("settings.newPassword"),
          confirmPassword: t("settings.confirmPassword"),
          mismatch: t("settings.passwordMismatch"),
          cancel: t("common.cancel"),
          submit: t("settings.changePassword"),
        }}
        onOpenChange={() => setError(undefined)}
        error={error && t(error)}
        success={t("settings.passwordChanged")}
        onSubmit={async (values) => {
          try {
            await api("password", values);
          } catch (error) {
            setError(passwordError(error));
            throw error;
          }
        }}
      />
    </SettingsPanel>
  );
}
