import {
  createContext,
  useContext,
  useLayoutEffect,
  useState,
  type ReactNode,
} from "react";

type Language = "auto" | "zh" | "en";
type Theme = "system" | "light" | "dark";

function usePreferences() {
  const [language, setLanguage] = useState<Language>(() => {
    const value = localStorage.getItem("lang");
    return value === "en" || value === "zh" ? value : "auto";
  });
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
  const detected = /^zh(-|$)/i.test(browserLanguage) ? "zh" : "en";
  const en = (language === "auto" ? detected : language) === "en";
  useLayoutEffect(() => {
    document.documentElement.lang = en ? "en" : "zh-CN";
    localStorage.setItem("lang", language);
  }, [language, en]);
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
    en,
    language,
    setLanguage,
    detected,
    theme,
    setTheme,
    t: (zh: string, english: string) => (en ? english : zh),
  };
}

const Locale = createContext<ReturnType<typeof usePreferences> | null>(null);
export function Preferences({ children }: { children: ReactNode }) {
  const value = usePreferences();
  return <Locale.Provider value={value}>{children}</Locale.Provider>;
}
export function useLocale() {
  const value = useContext(Locale);
  if (!value) throw new Error("Missing Preferences provider");
  return value;
}
