import { KeyRound, Plus, TriangleAlert } from "lucide-react";
import { useEffect, useId, useState, type FormEvent } from "react";
import { Badge } from "../components/badge";
import { Button } from "../components/button";
import { Checkbox } from "../components/checkbox";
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
  copy?: (text: string) => string;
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
                    <Badge variant="secondary">
                      <span
                        aria-hidden
                        className={`size-1.5 rounded-full ${status === "active" ? "bg-emerald-500" : "bg-muted-foreground"}`}
                      />
                      {labels[status]}
                    </Badge>
                  </div>
                  <div className="flex flex-wrap items-center gap-1.5">
                    <Mask token={token} />
                    {token.scopes.map((scope) => (
                      <Badge
                        key={scope}
                        variant="outline"
                        className="h-auto max-w-full whitespace-normal"
                      >
                        {availableScopes?.find((item) => item.value === scope)
                          ?.label ?? scope}
                      </Badge>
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
    <Dialog
      open
      onOpenChange={(open, details) => {
        if (open || pending) return;
        if (plaintext && details.reason !== "close-press") return;
        onClose();
      }}
    >
      <DialogContent
        showCloseButton={false}
        className="max-h-[90dvh] overflow-y-auto wrap-anywhere sm:max-w-md"
      >
        <DialogHeader>
          <DialogTitle className="text-base font-semibold tracking-tight">
            {plaintext ? labels.reveal : target ? labels.revoke : labels.create}
          </DialogTitle>
        </DialogHeader>
        {plaintext ? (
          <>
            <DialogDescription
              role="alert"
              className="flex items-start gap-2 text-sm"
            >
              <TriangleAlert
                size={16}
                className="mt-0.5 shrink-0 text-amber-600"
                aria-hidden
              />
              {labels.warning}
            </DialogDescription>
            <div className="flex items-center gap-2 border bg-muted/50 p-3">
              <code className="min-w-0 flex-1 font-mono text-xs break-all select-all">
                {plaintext}
              </code>
              <CopyButton iconOnly text={plaintext} t={labels.copy} />
            </div>
            <DialogFooter>
              <DialogClose render={<Button size="sm" />}>
                {labels.done}
              </DialogClose>
            </DialogFooter>
          </>
        ) : (
          <form onSubmit={submit} className="grid grid-cols-1 gap-4">
            {target ? (
              <>
                <DialogDescription className="text-sm text-muted-foreground">
                  {labels.revokeWarning}
                </DialogDescription>
                <div className="flex flex-wrap items-center gap-2 border bg-muted/50 p-3 text-sm font-medium">
                  {target.name}
                  <Mask token={target} />
                </div>
              </>
            ) : (
              <>
                <div className="grid grid-cols-1 gap-1.5">
                  <Label htmlFor={id + "-name"} className="font-medium">
                    {labels.name}
                  </Label>
                  <Input
                    id={id + "-name"}
                    required
                    maxLength={255}
                    autoComplete="off"
                    disabled={pending}
                    value={name}
                    onChange={(event) => setName(event.target.value)}
                  />
                </div>
                <div className="grid grid-cols-1 gap-1.5">
                  <Label htmlFor={id} className="font-medium">
                    {labels.expiration}
                  </Label>
                  <Select
                    items={options}
                    value={expiry}
                    onValueChange={(value) => {
                      if (value !== null) setExpiry(value);
                    }}
                    disabled={pending}
                  >
                    <SelectTrigger id={id} className="w-full min-w-0">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent alignItemWithTrigger={false}>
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
                        <Label
                          key={value}
                          className="cursor-pointer border px-2.5 py-2 has-data-checked:border-primary has-data-checked:bg-muted"
                        >
                          <Checkbox
                            name="scope"
                            value={value}
                            disabled={pending}
                          />
                          {label}
                        </Label>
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
            <DialogFooter className="flex-row flex-wrap justify-end border-t pt-4">
              <DialogClose
                disabled={pending}
                render={<Button type="button" variant="outline" size="sm" />}
              >
                {labels.cancel}
              </DialogClose>
              <Button
                type="submit"
                variant={target ? "destructive" : "default"}
                size="sm"
                disabled={pending || (!target && (!name.trim() || !selected))}
              >
                {pending && <Spinner aria-label={labels.pending} />}
                {target ? labels.confirmRevoke : labels.create}
              </Button>
            </DialogFooter>
          </form>
        )}
      </DialogContent>
    </Dialog>
  );
}
