import i18n from "i18next";
import { initReactI18next } from "react-i18next";
import en from "./en.json";
import zh from "./zh.json";

export type MessageKey = keyof typeof en;
export const locales = {
  zh: { lang: "zh-CN", messages: zh satisfies Record<MessageKey, string> },
  en: { lang: "en", messages: en satisfies Record<keyof typeof zh, string> },
};
export type Locale = keyof typeof locales;

export function isLocale(value: string | null): value is Locale {
  return !!value && Object.hasOwn(locales, value);
}

export function detectLocale(language = navigator.language): Locale {
  const primary = language.toLowerCase().split(/[-_]/)[0];
  return isLocale(primary) ? primary : "en";
}

export function readLanguage(): "auto" | Locale {
  const value = localStorage.getItem("lang");
  return isLocale(value) ? value : "auto";
}

const language = readLanguage();
void i18n.use(initReactI18next).init({
  resources: { en: { translation: en }, zh: { translation: zh } },
  lng: language === "auto" ? detectLocale() : language,
  fallbackLng: "en",
  keySeparator: false,
  interpolation: { escapeValue: false },
});

export { i18n };

export function errorKey(code?: string): MessageKey {
  const key = "errors." + code;
  return Object.hasOwn(en, key) ? (key as MessageKey) : "errors.failed";
}
