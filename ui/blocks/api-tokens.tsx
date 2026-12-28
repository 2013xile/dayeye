import { Dialog } from "@base-ui/react/dialog";
import { KeyRound, Plus, TriangleAlert } from "lucide-react";
import { useEffect, useId, useState, type FormEvent } from "react";
import { Button } from "../components/button";
import { CopyButton } from "../components/copy-button";
import { Input } from "../components/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "../components/select";
import { Spinner } from "../components/spinner";

export type ApiTokenItem = {
  id: string;
  name: string;
  prefix: string;
  last4: string;
  scopes: string[];
  createdAt: string;
  lastUsedAt: string | null;
  expiresAt: string | null;
  revokedAt: string | null;
};

export type ApiTokenLabels = {
  create: string;
  empty: string;
  name: string;
  expiration: string;
  scopes: string;
  active: string;
  expired: string;
  revoked: string;
  created: string;
  lastUsed: string;
  expires: string;
  never: string;
  reveal: string;
  warning: string;
  copy: (zh: string, en: string) => string;
  done: string;
  revoke: string;
  revokeWarning: string;
  confirmRevoke: string;
  cancel: string;
  pending: string;
  error: (error: unknown) => string;
};

export type ApiTokensProps = {
  tokens: readonly ApiTokenItem[];
  labels: ApiTokenLabels;
  locale?: string;
  expirationOptions: readonly { days: number | null; label: string }[];
  availableScopes?: readonly { value: string; label: string }[];
  onCreate: (input: {
    name: string;
    expiresInDays: number | null;
    scopes: string[];
  }) => Promise<{ plaintext: string; token: ApiTokenItem }>;
  onRevoke: (id: string) => Promise<void>;
};

function Mask({ token }: { token: ApiTokenItem }) {
  return (
    <code className="font-mono text-xs text-muted-foreground">
      {token.prefix}…{token.last4}
    </code>
  );
}

// The caller owns the list and refreshes it in the mutation callbacks.
export function ApiTokens(props: ApiTokensProps) {
  const { tokens, labels, locale, availableScopes } = props;
  const [dialog, setDialog] = useState<"create" | ApiTokenItem>();
  const dates = new Intl.DateTimeFormat(locale, { dateStyle: "medium" });
  const [now, setNow] = useState(Date.now);
  useEffect(() => {
    let next = Infinity;
    for (const token of tokens) {
      if (!token.expiresAt || token.revokedAt) continue;
      const expiry = Date.parse(token.expiresAt);
      if (expiry > now) next = Math.min(next, expiry);
    }
    if (!Number.isFinite(next)) return;
    // Long-lived tokens can exceed the browser's maximum timeout.
    const timer = setTimeout(
      () => setNow(Date.now()),
      Math.min(next - Date.now(), 2 ** 31 - 1),
    );
    return () => clearTimeout(timer);
  }, [tokens, now]);

  return (
    <div className="grid min-w-0 grid-cols-1 gap-3 wrap-anywhere">
      <div className="flex justify-end">
        <Button size="sm" onClick={() => setDialog("create")}>
          <Plus size={14} aria-hidden />
          {labels.create}
        </Button>
      </div>
      {tokens.length === 0 ? (
        <div className="grid justify-items-center gap-2 border border-dashed p-8 text-center text-sm text-muted-foreground">
          <KeyRound size={18} aria-hidden />
          {labels.empty}
        </div>
      ) : (
        <ul className="divide-y border">
          {tokens.map((token) => {
            const status = token.revokedAt
              ? "revoked"
              : token.expiresAt && Date.parse(token.expiresAt) <= now
                ? "expired"
                : "active";
            return (
              <li
                key={token.id}
                className="flex flex-col items-start gap-3 p-4 sm:flex-row sm:justify-between"
              >
                <div className="grid w-full min-w-0 grid-cols-1 gap-2">
                  <div className="flex flex-wrap items-center gap-2">
                    <span className="text-sm font-medium">{token.name}</span>
                    <span className="inline-flex items-center gap-1.5 bg-muted px-1.5 py-0.5 text-[11px]">
                      <span
                        className={`size-1.5 rounded-full ${status === "active" ? "bg-emerald-500" : "bg-muted-foreground"}`}
                      />
                      {labels[status]}
                    </span>
                  </div>
                  <div className="flex flex-wrap items-center gap-1.5">
                    <Mask token={token} />
                    {token.scopes.map((scope) => (
                      <span
                        key={scope}
                        className="border px-1.5 py-0.5 text-[11px]"
                      >
                        {availableScopes?.find((item) => item.value === scope)
                          ?.label ?? scope}
                      </span>
                    ))}
                  </div>
                  <dl className="flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted-foreground">
                    {(["created", "lastUsed", "expires"] as const).map(
                      (key) => {
                        const date = token[`${key}At`];
                        return (
                          <div key={key} className="flex flex-wrap gap-x-1.5">
                            <dt>{labels[key]}</dt>
                            <dd>
                              {date ? (
                                <time dateTime={date}>
                                  {dates.format(new Date(date))}
                                </time>
                              ) : (
                                labels.never
                              )}
                            </dd>
                          </div>
                        );
                      },
                    )}
                  </dl>
                </div>
                {status === "active" && (
                  <Button
                    size="xs"
                    variant="outline"
                    className="shrink-0 text-destructive"
                    aria-label={`${labels.revoke} ${token.name}`}
                    onClick={() => setDialog(token)}
                  >
                    {labels.revoke}
                  </Button>
                )}
              </li>
            );
          })}
        </ul>
      )}
      {dialog && (
        <TokenDialog
          {...props}
          target={dialog === "create" ? undefined : dialog}
          onClose={() => setDialog(undefined)}
        />
      )}
    </div>
  );
}

function TokenDialog({
  labels,
  target,
  expirationOptions,
  availableScopes = [],
  onCreate,
  onRevoke,
  onClose,
}: ApiTokensProps & { target?: ApiTokenItem; onClose: () => void }) {
  const id = useId();
  const [name, setName] = useState("");
  const [expiry, setExpiry] = useState(0);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState("");
  const [plaintext, setPlaintext] = useState<string>();
  const options = expirationOptions.map(({ label }, value) => ({
    label,
    value,
  }));
  const selected = expirationOptions[expiry];

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (pending || (!target && (!name.trim() || !selected))) return;
    const form = new FormData(event.currentTarget);
    setPending(true);
    setError("");
    try {
      if (target) {
        await onRevoke(target.id);
        onClose();
      } else {
        const result = await onCreate({
          name: name.trim(),
          expiresInDays: selected.days,
          scopes: form.getAll("scope").map(String),
        });
        setPlaintext(result.plaintext);
      }
    } catch (err) {
      setError(labels.error(err));
    } finally {
      setPending(false);
    }
  }

  return (
    <Dialog.Root
      open
      onOpenChange={(open, details) => {
        if (open || pending) return;
        if (plaintext && details.reason !== "close-press") return;
        onClose();
      }}
    >
      <Dialog.Portal>
        <Dialog.Backdrop className="fixed inset-0 z-40 bg-black/40" />
        <Dialog.Popup className="fixed top-1/2 left-1/2 z-50 max-h-[90dvh] w-[92vw] max-w-md -translate-1/2 overflow-y-auto border bg-background p-4 wrap-anywhere min-[360px]:p-5 sm:p-6">
          <Dialog.Title className="text-base font-semibold tracking-tight">
            {plaintext ? labels.reveal : target ? labels.revoke : labels.create}
          </Dialog.Title>
          {plaintext ? (
            <div className="mt-4 grid grid-cols-1 gap-4">
              <Dialog.Description
                role="alert"
                className="flex items-start gap-2 text-sm"
              >
                <TriangleAlert
                  size={16}
                  className="mt-0.5 shrink-0 text-amber-600"
                  aria-hidden
                />
                {labels.warning}
              </Dialog.Description>
              <div className="flex items-center gap-2 border bg-muted/50 p-3">
                <code className="min-w-0 flex-1 font-mono text-xs break-all select-all">
                  {plaintext}
                </code>
                <CopyButton iconOnly text={plaintext} t={labels.copy} />
              </div>
              <Dialog.Close
                render={<Button size="sm" className="justify-self-end" />}
              >
                {labels.done}
              </Dialog.Close>
            </div>
          ) : (
            <form onSubmit={submit} className="mt-4 grid grid-cols-1 gap-4">
              {target ? (
                <>
                  <Dialog.Description className="text-sm text-muted-foreground">
                    {labels.revokeWarning}
                  </Dialog.Description>
                  <div className="flex flex-wrap items-center gap-2 border bg-muted/50 p-3 text-sm font-medium">
                    {target.name}
                    <Mask token={target} />
                  </div>
                </>
              ) : (
                <>
                  <label className="grid grid-cols-1 gap-1.5 text-xs font-medium">
                    {labels.name}
                    <Input
                      required
                      maxLength={255}
                      autoComplete="off"
                      disabled={pending}
                      value={name}
                      onChange={(event) => setName(event.target.value)}
                    />
                  </label>
                  <div className="grid grid-cols-1 gap-1.5">
                    <label htmlFor={id} className="text-xs font-medium">
                      {labels.expiration}
                    </label>
                    <Select
                      items={options}
                      value={expiry}
                      onValueChange={(value) => {
                        if (value !== null) setExpiry(value);
                      }}
                      disabled={pending}
                    >
                      <SelectTrigger id={id} className="min-w-0">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        {options.map(({ label, value }) => (
                          <SelectItem key={value} value={value}>
                            {label}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                  </div>
                  {availableScopes.length > 0 && (
                    <fieldset disabled={pending} className="min-w-0">
                      <legend className="mb-1.5 text-xs font-medium">
                        {labels.scopes}
                      </legend>
                      <div className="flex flex-wrap gap-2">
                        {availableScopes.map(({ value, label }) => (
                          <label
                            key={value}
                            className="flex cursor-pointer items-center gap-2 border px-2.5 py-2 text-xs has-checked:border-primary has-checked:bg-muted"
                          >
                            <input
                              type="checkbox"
                              name="scope"
                              value={value}
                              className="shrink-0 accent-primary"
                            />
                            {label}
                          </label>
                        ))}
                      </div>
                    </fieldset>
                  )}
                </>
              )}
              {error && (
                <p role="alert" className="text-xs text-destructive">
                  {error}
                </p>
              )}
              <div className="flex flex-wrap justify-end gap-2 border-t pt-4">
                <Dialog.Close
                  disabled={pending}
                  render={<Button type="button" variant="outline" size="sm" />}
                >
                  {labels.cancel}
                </Dialog.Close>
                <Button
                  type="submit"
                  variant={target ? "destructive" : "default"}
                  size="sm"
                  disabled={pending || (!target && (!name.trim() || !selected))}
                >
                  {pending && <Spinner aria-label={labels.pending} />}
                  {target ? labels.confirmRevoke : labels.create}
                </Button>
              </div>
            </form>
          )}
        </Dialog.Popup>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
