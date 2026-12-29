import {
  createContext,
  useContext,
  useLayoutEffect,
  useState,
  type ReactNode,
} from "react";

import { I18nextProvider, useTranslation } from "react-i18next";
import { detectLocale, i18n, locales, readLanguage } from "./locales";

type Theme = "system" | "light" | "dark";

function usePreferences() {
  const [language, setLanguage] = useState(readLanguage);
  const [theme, setTheme] = useState<Theme>(() => {
    const value = localStorage.getItem("theme");
    return value === "dark" || value === "light" ? value : "system";
  });
  const [browserLanguage, setBrowserLanguage] = useState(navigator.language);
  useLayoutEffect(() => {
    const detect = () => setBrowserLanguage(navigator.language);
    window.addEventListener("languagechange", detect);
    return () => window.removeEventListener("languagechange", detect);
  }, []);
  const detected = detectLocale(browserLanguage);
  const locale = language === "auto" ? detected : language;
  useLayoutEffect(() => {
    if (i18n.language !== locale) void i18n.changeLanguage(locale);
    document.documentElement.lang = locales[locale].lang;
    localStorage.setItem("lang", language);
  }, [language, locale]);
  useLayoutEffect(() => {
    localStorage.setItem("theme", theme);
    const system = window.matchMedia("(prefers-color-scheme: dark)");
    const apply = () =>
      document.documentElement.classList.toggle(
        "dark",
        theme === "dark" || (theme === "system" && system.matches),
      );
    apply();
    if (theme === "system") {
      system.addEventListener("change", apply);
      return () => system.removeEventListener("change", apply);
    }
  }, [theme]);
  return {
    locale,
    language,
    setLanguage,
    detected,
    theme,
    setTheme,
  };
}

const LocaleContext = createContext<ReturnType<typeof usePreferences> | null>(
  null,
);
export function Preferences({ children }: { children: ReactNode }) {
  const value = usePreferences();
  return (
    <I18nextProvider i18n={i18n}>
      <LocaleContext.Provider value={value}>{children}</LocaleContext.Provider>
    </I18nextProvider>
  );
}
export function useLocale() {
  const value = useContext(LocaleContext);
  const { t } = useTranslation();
  if (!value) throw new Error("Missing Preferences provider");
  return { ...value, t };
}
