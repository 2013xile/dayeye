import { useRef, useState, type ReactNode } from "react";
import { ShieldCheck, X } from "lucide-react";
import { Button } from "../components/button";
import { CopyButton } from "../components/copy-button";
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "../components/dialog";
import { Input } from "../components/input";
import { Label } from "../components/label";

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
  t = (text) => text,
}: {
  dialog: FactorStep;
  pending?: boolean;
  error?: ReactNode;
  onClose: () => void;
  onSubmit: (data: FormData) => void;
  t?: (text: string) => string;
}) {
  const firstInput = useRef<HTMLInputElement>(null);
  const [valid, setValid] = useState(false);
  const setup = dialog.step === "setup" ? dialog.setup : undefined;
  const codes = dialog.step === "codes";
  const disabling = dialog.step === "disable";
  return (
    <Dialog
      open
      onOpenChange={(open, details) => {
        if (open || pending) return;
        if (codes && details.reason !== "close-press") return;
        onClose();
      }}
    >
      <DialogContent
        initialFocus={codes ? undefined : firstInput}
        showCloseButton={false}
        className="max-h-[90dvh] overflow-y-auto sm:max-w-md"
      >
        <DialogHeader>
          <div className="flex items-start justify-between gap-3">
            <DialogTitle className="text-base font-semibold tracking-tight text-balance">
              {codes ? (
                <span className="flex items-center gap-2">
                  <ShieldCheck
                    size={16}
                    aria-hidden
                    className="shrink-0 text-muted-foreground"
                  />
                  {t("Save your recovery codes")}
                </span>
              ) : disabling ? (
                t("Turn off two-factor authentication")
              ) : (
                t("Set up authenticator app")
              )}
            </DialogTitle>
            {!codes && (
              <DialogClose
                aria-label={t("Close")}
                disabled={pending}
                render={
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    className="-mr-1 -mt-0.5 shrink-0 text-muted-foreground"
                  />
                }
              >
                <X size={16} />
              </DialogClose>
            )}
          </div>
          <DialogDescription>
            {codes
              ? t(
                  "Use these if you lose access to your authenticator app. Each code works once and will not be shown again.",
                )
              : disabling
                ? t(
                    "Signing in will only require your email and password. Confirm with your current password and a valid code.",
                  )
                : t(
                    "Use 1Password, Google Authenticator, or Apple Passwords to protect this administrator account.",
                  )}
          </DialogDescription>
        </DialogHeader>
        {codes ? (
          <>
            <div className="grid grid-cols-2 gap-x-6 gap-y-2.5 bg-muted/50 border p-4 font-mono text-xs tracking-wider text-center select-all">
              {dialog.codes.map((code) => (
                <code key={code}>{code}</code>
              ))}
            </div>
            <DialogFooter className="flex-row flex-wrap items-center justify-between border-t pt-4 sm:justify-between">
              <CopyButton t={t} text={dialog.codes.join("\n")} />
              <DialogClose
                render={
                  <Button
                    size="sm"
                    className="max-[380px]:px-1 max-[380px]:text-xs"
                  />
                }
              >
                {t("I've saved these codes")}
              </DialogClose>
            </DialogFooter>
          </>
        ) : (
          <form
            className="grid grid-cols-1 gap-4"
            onSubmit={(e) => {
              e.preventDefault();
              onSubmit(new FormData(e.currentTarget));
            }}
          >
            {setup ? (
              <>
                <div className="grid grid-cols-1 gap-3">
                  <p className="text-xs font-medium">
                    {t("1. Scan this QR code")}
                  </p>
                  <div
                    role="img"
                    aria-label={t("Authenticator QR code")}
                    className="w-36 h-36 p-1 bg-white border mx-0 flex items-center justify-center"
                  >
                    {setup.qr}
                  </div>
                  <div className="grid gap-1.5">
                    <p className="text-[11px] text-muted-foreground">
                      {t("Can't scan? Enter setup key manually")}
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
                  <Label
                    htmlFor="setup-code"
                    className="font-medium leading-normal max-[360px]:tracking-tight"
                  >
                    {t("2. Enter the 6-digit verification code")}
                  </Label>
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
                  <Label htmlFor="current-password" className="font-medium">
                    {t("Current password")}
                  </Label>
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
                  <Label htmlFor="disable-code" className="font-medium">
                    {t("6-digit code or recovery code")}
                  </Label>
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
            <DialogFooter className="flex-row items-center justify-end border-t pt-4 mt-1">
              <DialogClose
                render={<Button type="button" variant="outline" size="sm" />}
                disabled={pending}
              >
                {t("Cancel")}
              </DialogClose>
              <Button
                type="submit"
                size="sm"
                variant={disabling ? "destructive" : "default"}
                disabled={pending || (!!setup && !valid)}
              >
                {disabling ? t("Turn off 2FA") : t("Verify & enable")}
              </Button>
            </DialogFooter>
          </form>
        )}
      </DialogContent>
    </Dialog>
  );
}
