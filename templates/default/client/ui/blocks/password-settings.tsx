import { useId, useRef, useState, type FormEvent } from "react";
import { Badge } from "../components/badge";
import { Button } from "../components/button";
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "../components/dialog";
import { Input } from "../components/input";
import { Label } from "../components/label";

export type PasswordSettingsLabels = {
  title: string;
  statusSet: string;
  statusNotSet: string;
  description: string;
  action: string;
  dialogTitle: string;
  dialogDescription: string;
  currentPassword: string;
  newPassword: string;
  confirmPassword: string;
  mismatch: string;
  cancel: string;
  submit: string;
};

export type PasswordValues = {
  currentPassword?: string;
  newPassword: string;
};

export function PasswordSettings({
  hasPassword,
  pending = false,
  error,
  success,
  labels,
  onOpenChange,
  onSubmit,
}: {
  hasPassword: boolean;
  pending?: boolean;
  error?: string;
  success?: string;
  labels: PasswordSettingsLabels;
  onOpenChange?: (open: boolean) => void;
  onSubmit: (values: PasswordValues) => Promise<unknown> | void;
}) {
  const id = useId();
  const form = useRef<HTMLFormElement>(null);
  const [state, setState] = useState<
    "closed" | "editing" | "mismatch" | "submitting" | "error" | "success"
  >("closed");
  const open = state !== "closed" && state !== "success";
  const busy = pending || state === "submitting";
  const mismatch = state === "mismatch";
  const message = mismatch ? labels.mismatch : state === "error" && error;

  function close(result: "closed" | "success") {
    form.current?.reset();
    setState(result);
    onOpenChange?.(false);
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (busy) return;
    const data = new FormData(event.currentTarget);
    const newPassword = String(data.get("newPassword"));
    if (newPassword !== data.get("confirmPassword")) {
      setState("mismatch");
      return;
    }
    setState("submitting");
    try {
      await onSubmit(
        hasPassword
          ? {
              currentPassword: String(data.get("currentPassword")),
              newPassword,
            }
          : { newPassword },
      );
    } catch {
      // The caller supplies the error message. Keep the fields for correction.
      setState("error");
      return;
    }
    close("success");
  }

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        if (busy) return;
        if (!next) return close("closed");
        setState("editing");
        onOpenChange?.(true);
      }}
    >
      <div className="py-5 flex items-start sm:items-center justify-between gap-4">
        <div className="min-w-0">
          <div className="flex items-center gap-2 flex-wrap">
            <h3 className="text-sm font-medium">{labels.title}</h3>
            <Badge
              variant="secondary"
              className={hasPassword ? undefined : "text-muted-foreground"}
            >
              <span
                aria-hidden
                className={`size-1.5 shrink-0 rounded-full ${hasPassword ? "bg-emerald-500" : "bg-muted-foreground"}`}
              />
              {hasPassword ? labels.statusSet : labels.statusNotSet}
            </Badge>
          </div>
          <p className="text-xs leading-relaxed text-muted-foreground mt-1">
            {labels.description}
          </p>
          {state === "success" && success && (
            <p
              role="status"
              className="mt-1 text-xs text-emerald-700 dark:text-emerald-400"
            >
              {success}
            </p>
          )}
        </div>
        <DialogTrigger
          disabled={busy}
          render={<Button size="sm" variant="outline" className="shrink-0" />}
        >
          {labels.action}
        </DialogTrigger>
      </div>
      <DialogContent
        className="max-h-[90dvh] overflow-y-auto sm:max-w-md"
        showCloseButton={false}
      >
        <DialogHeader>
          <DialogTitle>{labels.dialogTitle}</DialogTitle>
          <DialogDescription>{labels.dialogDescription}</DialogDescription>
        </DialogHeader>
        <form
          ref={form}
          className="grid gap-4"
          method="post"
          onSubmit={submit}
          onInput={() => setState("editing")}
        >
          {(["currentPassword", "newPassword", "confirmPassword"] as const).map(
            (name) => {
              const current = name === "currentPassword";
              if (current && !hasPassword) return null;
              const invalid = name === "confirmPassword" && mismatch;
              return (
                <div key={name} className="grid gap-1.5">
                  <Label htmlFor={id + name} className="font-medium">
                    {labels[name]}
                  </Label>
                  <Input
                    id={id + name}
                    name={name}
                    type="password"
                    autoComplete={current ? "current-password" : "new-password"}
                    minLength={current ? undefined : 8}
                    maxLength={current ? undefined : 72}
                    required
                    disabled={busy}
                    aria-invalid={invalid}
                    aria-describedby={invalid ? id + "error" : undefined}
                  />
                </div>
              );
            },
          )}
          {!busy && message && (
            <p
              id={id + "error"}
              role="alert"
              className="text-xs text-destructive"
            >
              {message}
            </p>
          )}
          <DialogFooter>
            <DialogClose
              disabled={busy}
              render={<Button type="button" variant="outline" size="sm" />}
            >
              {labels.cancel}
            </DialogClose>
            <Button type="submit" size="sm" disabled={busy}>
              {labels.submit}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
