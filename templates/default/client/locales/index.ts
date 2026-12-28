import { en, type MessageKey } from "./en";
import { zh } from "./zh";

export const locales = {
  zh: { lang: "zh-CN", messages: zh },
  en: { lang: "en", messages: en },
};
export type Locale = keyof typeof locales;

export function isLocale(value: string | null): value is Locale {
  return !!value && Object.hasOwn(locales, value);
}

export function detectLocale(language = navigator.language): Locale {
  const primary = language.toLowerCase().split(/[-_]/)[0];
  return isLocale(primary) ? primary : "en";
}

export function createTranslator(locale: Locale) {
  return (key: MessageKey, vars: Record<string, string | number> = {}) => {
    const message = locales[locale]?.messages[key] ?? en[key] ?? key;
    return message.replace(/\{(\w+)\}/g, (match, name) =>
      Object.hasOwn(vars, name) ? String(vars[name]) : match,
    );
  };
}

export function errorKey(code?: string): MessageKey {
  const key = "errors." + code;
  return Object.hasOwn(en, key) ? (key as MessageKey) : "errors.failed";
}
