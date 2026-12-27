import { Dialog } from "@base-ui/react/dialog";
import { useRef, useState, type ReactNode } from "react";
import { ShieldCheck, X } from "lucide-react";
import { Button } from "../components/button";
import { Input } from "../components/input";
import { CopyButton } from "../components/copy-button";

export type FactorStep =
  | { step: "setup"; setup: { secret: string; qr: ReactNode } }
  | { step: "codes"; codes: string[] }
  | { step: "disable" };

export function TwoFactorDialog({
  dialog,
  pending = false,
  error,
  onClose,
  onSubmit,
  t = (_, en) => en,
}: {
  dialog: FactorStep;
  pending?: boolean;
  error?: ReactNode;
  onClose: () => void;
  onSubmit: (data: FormData) => void;
  t?: (zh: string, en: string) => string;
}) {
  const firstInput = useRef<HTMLInputElement>(null);
  const [valid, setValid] = useState(false);
  const setup = dialog.step === "setup" ? dialog.setup : undefined;
  const codes = dialog.step === "codes";
  const disabling = dialog.step === "disable";
  return (
    <Dialog.Root
      open
      onOpenChange={(open, details) => {
        if (open || pending) return;
        if (codes && details.reason !== "close-press") return;
        onClose();
      }}
    >
      <Dialog.Portal>
        <Dialog.Backdrop className="fixed inset-0 bg-black/40 z-40" />
        <Dialog.Popup
          initialFocus={firstInput}
          className="fixed z-50 w-[92vw] max-w-md max-h-[90dvh] overflow-y-auto left-1/2 top-1/2 -translate-1/2 bg-background border p-4 min-[360px]:p-5 sm:p-6"
        >
          <div className="flex items-start justify-between gap-3">
            <Dialog.Title className="text-base font-semibold tracking-tight text-balance">
              {codes ? (
                <span className="flex items-center gap-2">
                  <ShieldCheck
                    size={16}
                    aria-hidden
                    className="shrink-0 text-muted-foreground"
                  />
                  {t("保存备用恢复码", "Save your recovery codes")}
                </span>
              ) : disabling ? (
                t("关闭双重验证", "Turn off two-factor authentication")
              ) : (
                t("设置身份验证器", "Set up authenticator app")
              )}
            </Dialog.Title>
            {!codes && (
              <Dialog.Close
                aria-label={t("关闭", "Close")}
                disabled={pending}
                className="-mr-1 -mt-0.5 flex size-7 shrink-0 items-center justify-center text-muted-foreground hover:bg-muted hover:text-foreground"
              >
                <X size={16} />
              </Dialog.Close>
            )}
          </div>
          <Dialog.Description className="text-xs text-muted-foreground mt-1 leading-relaxed">
            {codes
              ? t(
                  "当无法使用验证器时，可用恢复码登录。每个恢复码仅限使用一次，关闭此窗口后将不再显示。",
                  "Use these if you lose access to your authenticator app. Each code works once and will not be shown again.",
                )
              : disabling
                ? t(
                    "关闭后，登录管理员账号将仅需邮箱和密码。请输入当前密码和验证码以确认操作。",
                    "Signing in will only require your email and password. Confirm with your current password and a valid code.",
                  )
                : t(
                    "使用 1Password、Google Authenticator 或 Apple 密码等验证器应用绑定此管理员账号。",
                    "Use 1Password, Google Authenticator, or Apple Passwords to protect this administrator account.",
                  )}
          </Dialog.Description>
          {codes ? (
            <>
              <div className="grid grid-cols-2 gap-x-6 gap-y-2.5 bg-muted/50 border p-4 my-5 font-mono text-xs tracking-wider text-center select-all">
                {dialog.codes.map((code) => (
                  <code key={code}>{code}</code>
                ))}
              </div>
              <div className="flex flex-wrap items-center justify-between gap-2 border-t pt-4">
                <CopyButton t={t} text={dialog.codes.join("\n")} />
                <Dialog.Close
                  render={
                    <Button
                      size="sm"
                      className="max-[380px]:px-1 max-[380px]:text-xs"
                    />
                  }
                >
                  {t("我已妥善保存", "I've saved these codes")}
                </Dialog.Close>
              </div>
            </>
          ) : (
            <form
              className={
                setup
                  ? "grid grid-cols-1 gap-5 mt-5"
                  : "grid grid-cols-1 gap-4 mt-5"
              }
              onSubmit={(e) => {
                e.preventDefault();
                onSubmit(new FormData(e.currentTarget));
              }}
            >
              {setup ? (
                <>
                  <div className="grid grid-cols-1 gap-3">
                    <p className="text-xs font-medium">
                      {t("1. 扫描二维码", "1. Scan this QR code")}
                    </p>
                    <div
                      role="img"
                      aria-label={t("验证器二维码", "Authenticator QR code")}
                      className="w-36 h-36 p-1 bg-white border mx-0 flex items-center justify-center"
                    >
                      {setup.qr}
                    </div>
                    <div className="grid gap-1.5">
                      <p className="text-[11px] text-muted-foreground">
                        {t(
                          "无法扫描？手动输入密钥",
                          "Can't scan? Enter setup key manually",
                        )}
                      </p>
                      <div className="flex items-center justify-between gap-2 bg-muted/50 border px-3 py-2">
                        <code className="font-mono text-xs tracking-wider select-all break-all max-w-[21ch]">
                          {setup.secret.replace(/(.{4})(?=.)/g, "$1 ")}
                        </code>
                        <CopyButton t={t} text={setup.secret} />
                      </div>
                    </div>
                  </div>
                  <div className="grid gap-1.5">
                    <label
                      htmlFor="setup-code"
                      className="text-xs font-medium max-[360px]:tracking-tight"
                    >
                      {t(
                        "2. 输入 6 位动态验证码",
                        "2. Enter the 6-digit verification code",
                      )}
                    </label>
                    <Input
                      ref={firstInput}
                      id="setup-code"
                      onChange={(e) => setValid(/^\d{6}$/.test(e.target.value))}
                      name="code"
                      required
                      autoFocus
                      maxLength={6}
                      pattern="[0-9]{6}"
                      inputMode="numeric"
                      autoComplete="one-time-code"
                      placeholder="000000"
                      className="h-10 text-center font-mono text-base md:text-base tracking-[0.35em]"
                    />
                  </div>
                </>
              ) : (
                <>
                  <div className="grid gap-1.5">
                    <label
                      htmlFor="current-password"
                      className="text-xs font-medium"
                    >
                      {t("当前密码", "Current password")}
                    </label>
                    <Input
                      ref={firstInput}
                      id="current-password"
                      name="password"
                      type="password"
                      autoComplete="current-password"
                      required
                    />
                  </div>
                  <div className="grid gap-1.5">
                    <label
                      htmlFor="disable-code"
                      className="text-xs font-medium"
                    >
                      {t("6 位验证码或恢复码", "6-digit code or recovery code")}
                    </label>
                    <Input
                      id="disable-code"
                      required
                      name="code"
                      autoComplete="one-time-code"
                      maxLength={9}
                      className="font-mono tracking-wider"
                      placeholder="000000"
                    />
                  </div>
                </>
              )}
              {error}
              <div className="flex items-center justify-end gap-2 border-t pt-4 mt-1">
                <Dialog.Close
                  render={<Button type="button" variant="outline" size="sm" />}
                  disabled={pending}
                >
                  {t("取消", "Cancel")}
                </Dialog.Close>
                <Button
                  type="submit"
                  size="sm"
                  variant={disabling ? "destructive" : "default"}
                  disabled={pending || (!!setup && !valid)}
                >
                  {disabling
                    ? t("确认关闭", "Turn off 2FA")
                    : t("验证并启用", "Verify & enable")}
                </Button>
              </div>
            </form>
          )}
        </Dialog.Popup>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
