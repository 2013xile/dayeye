import { useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { Button } from "../components/ui/button";
import { Input } from "../components/ui/input";
import { Brand } from "../layouts/shell";
import { Monitor, Sun, Moon } from "lucide-react";
import { Language } from "./settings";
import { api, ApiError, useLocale } from "../lib";
export type Setup = {
  needsSetup: boolean;
  demo: boolean;
  appName: string;
  cloudURL: string;
  appID: string;
};
type Data = {
  appName: string;
  displayName: string;
  email: string;
  password: string;
};
export function Auth({ setup }: { setup: Setup }) {
  const { t, theme, setTheme } = useLocale();
  const Icon = { system: Monitor, light: Sun, dark: Moon }[theme];
  const [first, start] = useState(setup.needsSetup),
    [name, rename] = useState(setup.appName || "Dayeye"),
    [msg, error] = useState(0);
  const {
    register,
    handleSubmit,
    formState: { isSubmitting, errors },
    setError,
    reset,
  } = useForm<Data>({ defaultValues: { appName: name } });
  const fields = {
    appName: t("应用名称", "App name"),
    displayName: t("你的名字", "Your name"),
    email: t("邮箱", "Email"),
    password: t("密码", "Password"),
  };
  const submit = handleSubmit(async (data) => {
    error(0);
    if (first) {
      const result = z
        .object({
          appName: z.string().trim().min(1).max(80),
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
        rename(data.appName);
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
        error(e.status);
      } else error(500);
    }
  });
  return (
    <main className="min-h-dvh bg-muted/40 flex flex-col items-center justify-center gap-6 px-5 py-20">
      <div className="absolute top-4 right-5 flex gap-2 items-center">
        <Button
          aria-label={t("切换主题", "Switch theme")}
          data-theme={theme}
          size="icon-sm"
          variant="ghost"
          onClick={() =>
            setTheme(
              theme === "system"
                ? "light"
                : theme === "light"
                  ? "dark"
                  : "system",
            )
          }
        >
          <Icon size={16} />
        </Button>
        <Language compact />
      </div>
      <Brand name={name} />
      <section className="bg-card border p-6 w-full max-w-sm">
        <h1 className="text-lg font-semibold">
          {first
            ? t("设置管理员账号", "Create your admin account")
            : t("登录", "Sign in")}
        </h1>
        <p className="text-muted-foreground mt-1 mb-6">
          {first
            ? t(
                "首次启动应用，请创建你的管理员账号。",
                "Set up your first administrator.",
              )
            : t(
                "输入邮箱和密码进入你的工作区。",
                "Enter your email and password to continue.",
              )}
        </p>
        <form className="grid gap-4" noValidate onSubmit={submit}>
          {(Object.keys(fields) as (keyof Data)[])
            .slice(first ? 0 : 2)
            .map((k) => (
              <label key={k}>
                {fields[k]}
                <Input
                  {...register(k)}
                  type={k === "password" || k === "email" ? k : "text"}
                  aria-invalid={!!errors[k]}
                  placeholder={
                    k === "email"
                      ? "you@company.com"
                      : k === "password" && first
                        ? t("至少 8 位字符", "At least 8 characters")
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
                  <span role="alert">
                    {k === "password"
                      ? t(
                          "至少 8 字符，最多 72 字节",
                          "8+ characters, up to 72 bytes",
                        )
                      : t("请检查", "Check ") + fields[k]}
                  </span>
                )}
              </label>
            ))}
          {!!msg && (
            <div role="alert">
              {msg === 401
                ? t("邮箱或密码不正确，请重试。", "Invalid email or password.")
                : msg === 409
                  ? t(
                      "已初始化，请刷新登录",
                      "Already set up. Refresh to sign in.",
                    )
                  : msg === 429
                    ? t("请稍后重试", "Too many attempts. Try later.")
                    : t(
                        "请求失败，请检查连接和来源",
                        "Check connection and origin",
                      )}
            </div>
          )}
          <Button disabled={isSubmitting}>
            {first ? t("创建并继续", "Create account") : t("登录", "Sign in")}
          </Button>
        </form>
        {setup.demo && (
          <div className="border-t mt-5 pt-4 grid gap-2">
            <p className="text-xs text-muted-foreground mb-1">
              {t("一键体验演示角色", "Quick demo sign-in")} · Demo
            </p>
            {[
              ["sales", t("林夏 · A 组销售", "Lin Xia · Sales A")],
              ["manager", t("陈舟 · A 组主管", "Chen Zhou · Manager A")],
              ["admin", t("周明 · 管理员", "Zhou Ming · Admin")],
            ].map(([role, label]) => (
              <Button
                variant="outline"
                key={role}
                onClick={async () => {
                  try {
                    await api("demo/" + role, {});
                    location.assign("/customers" + location.search);
                  } catch {
                    error(500);
                  }
                }}
              >
                {label}
              </Button>
            ))}
          </div>
        )}
      </section>
    </main>
  );
}
