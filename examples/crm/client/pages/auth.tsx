import { useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { Button } from "../ui/components/button";
import { Input } from "../ui/components/input";
import { Brand } from "../layouts/shell";
import { AuthLayout } from "../ui/blocks/auth-layout";
import { ThemeToggle } from "../ui/blocks/preferences";
import { Language } from "./settings";
import { api, ApiError, useLocale } from "../lib";
export type Setup = {
  needsSetup: boolean;
  demo: boolean;
  appName: string;
  appLogo?: string;
  cloudURL: string;
  appID: string;
};
type Data = {
  displayName: string;
  email: string;
  password: string;
};
export function Auth({ setup }: { setup: Setup }) {
  const { t, theme, setTheme } = useLocale();

  const [first, start] = useState(setup.needsSetup),
    [msg, error] = useState(0);
  const {
    register,
    handleSubmit,
    formState: { isSubmitting, errors },
    setError,
    reset,
  } = useForm<Data>();
  const fields = {
    displayName: t("你的名字", "Your name"),
    email: t("邮箱", "Email"),
    password: t("密码", "Password"),
  };
  const submit = handleSubmit(async (data) => {
    error(0);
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
        error(e.status);
      } else error(500);
    }
  });
  return (
    <AuthLayout
      title={
        first
          ? t("设置管理员账号", "Create your admin account")
          : t("登录", "Sign in")
      }
      description={
        first
          ? t(
              "首次启动应用，请创建你的管理员账号。",
              "Set up your first administrator.",
            )
          : t(
              "输入邮箱和密码进入你的工作区。",
              "Enter your email and password to continue.",
            )
      }
      topRight={
        <>
          <ThemeToggle
            label={t("切换主题", "Switch theme")}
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
        <Button type="submit" disabled={isSubmitting}>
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
    </AuthLayout>
  );
}
