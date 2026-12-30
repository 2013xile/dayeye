import type { MessageKey } from "../locales";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { Alert, AlertDescription } from "@/ui/components/alert";
import { Button } from "../ui/components/button";
import { Input } from "../ui/components/input";
import { Label } from "../ui/components/label";
import { Brand } from "../layouts/shell";
import { AuthLayout } from "../ui/blocks/auth-layout";
import { ThemeToggle } from "../ui/blocks/preferences";
import { Language } from "./settings";
import { api, ApiError, useLocale } from "../lib";
export type Setup = {
  needsSetup: boolean;
  appName: string;
  appLogo?: string;
};
type Data = {
  displayName: string;
  email: string;
  password: string;
};
export function Auth({ setup }: { setup: Setup }) {
  const { t, theme, setTheme } = useLocale();

  const [first, start] = useState(setup.needsSetup),
    [msg, error] = useState<MessageKey>();
  const {
    register,
    handleSubmit,
    formState: { isSubmitting, errors },
    setError,
    reset,
  } = useForm<Data>();
  const fields = {
    displayName: t("auth.name"),
    email: t("auth.email"),
    password: t("auth.password"),
  };
  const submit = handleSubmit(async (data) => {
    error(undefined);
    if (first) {
      const result = z
        .object({
          displayName: z.string().trim().min(1).max(80),
          email: z.email(),
          password: z
            .string()
            .min(8)
            .refine((p) => new TextEncoder().encode(p).length <= 72),
        })
        .safeParse(data);
      if (!result.success) {
        result.error.issues.forEach((v, i) =>
          setError(
            v.path[0] as keyof Data,
            { type: "invalid" },
            { shouldFocus: i === 0 },
          ),
        );
        return;
      }
    }
    try {
      await api(first ? "setup" : "session", data);
      if (first) {
        reset({ email: data.email, password: "" });
        start(false);
      } else location.reload();
    } catch (e) {
      if (e instanceof ApiError) {
        const k = Object.keys(e.fields)[0];
        if (k) {
          setError(k as keyof Data, { type: "invalid" }, { shouldFocus: true });
          return;
        }
        error(e.messageKey);
      } else error("errors.failed");
    }
  });
  return (
    <AuthLayout
      title={first ? t("auth.createAdmin") : t("auth.signIn")}
      description={first ? t("auth.setupHelp") : t("auth.signInHelp")}
      topRight={
        <>
          <ThemeToggle
            label={t("settings.switchTheme")}
            theme={theme}
            onChange={setTheme}
          />
          <Language compact />
        </>
      }
      brand={<Brand name={setup.appName} logo={setup.appLogo} />}
    >
      <form className="grid gap-4" noValidate onSubmit={submit}>
        {(Object.keys(fields) as (keyof Data)[])
          .filter((k) => first || k !== "displayName")
          .map((k) => (
            <div key={k} className="grid gap-1.5">
              <Label htmlFor={k} className="text-sm font-medium">
                {fields[k]}
              </Label>
              <Input
                id={k}
                {...register(k)}
                type={k === "password" || k === "email" ? k : "text"}
                aria-invalid={!!errors[k]}
                aria-describedby={errors[k] ? k + "-error" : undefined}
                placeholder={
                  k === "email"
                    ? "you@company.com"
                    : k === "password" && first
                      ? t("auth.passwordHint")
                      : ""
                }
                autoComplete={
                  k === "password"
                    ? first
                      ? "new-password"
                      : "current-password"
                    : k === "email"
                      ? "username"
                      : "off"
                }
              />
              {errors[k] && (
                <span
                  id={k + "-error"}
                  role="alert"
                  className="text-xs text-destructive"
                >
                  {k === "password"
                    ? t("auth.passwordLength")
                    : t("auth.checkField", { name: fields[k] })}
                </span>
              )}
            </div>
          ))}
        {msg && (
          <Alert variant="destructive">
            <AlertDescription>{t(msg)}</AlertDescription>
          </Alert>
        )}
        <Button type="submit" disabled={isSubmitting}>
          {first ? t("auth.create") : t("auth.signIn")}
        </Button>
      </form>
    </AuthLayout>
  );
}
