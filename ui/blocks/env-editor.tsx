import { useRef, useState } from "react";

import { FileInput, LockKeyhole, Pencil, Trash2, X } from "lucide-react";
import { Badge } from "../components/badge";
import { Button } from "../components/button";
import { Input } from "../components/input";
import { Label } from "../components/label";
import {
  Table,
  TableHeader,
  TableBody,
  TableRow,
  TableHead,
  TableCell,
} from "../components/table";
import { Textarea } from "../components/textarea";
import { parseEnv, validKey, validValue } from "./dotenv";

type Variable = { key: string; value: string };
export type EnvEntry = { key: string; updatedAt: string };

export function EnvEditor({
  entries,
  suspended = false,
  locale = "en-GB",
  t = (text) => text,
  onSave,
  onImport,
  onDelete,
  loadError,
  header,
  describeError,
  onSettled,
}: {
  entries?: EnvEntry[];
  suspended?: boolean;
  locale?: string;
  t?: (text: string) => string;
  onSave: (variable: Variable) => Promise<void>;
  onImport: (variables: Variable[]) => Promise<void>;
  onDelete: (key: string) => Promise<void>;
  loadError?: string;
  header?: (
    pending: boolean,
    run: (action: () => Promise<string>) => void,
  ) => React.ReactNode;
  describeError: (error: unknown) => { message: string; clear?: boolean };
  onSettled?: () => Promise<void>;
}) {
  const [mode, setMode] = useState<"add" | "edit" | "bulk">("add");
  const [key, setKey] = useState("");
  const [value, setValue] = useState("");
  const [source, setSource] = useState("");
  const [remove, setRemove] = useState("");
  const [pending, setPending] = useState(false);
  const [status, setStatus] = useState("");
  const [error, setError] = useState("");
  const input = useRef<HTMLInputElement>(null);

  const disabled = suspended || pending;
  const bulk = mode === "bulk";
  const editing = mode === "edit";
  const { variables, errors } = parseEnv(source);
  const problems = {
    key: t("Invalid or reserved name"),
    value: t("Use a single line of 1–8192 characters"),
    pair: t("Use KEY=VALUE"),
    quote: t("Unmatched quotes"),
    duplicate: t("Duplicate name"),
  };
  const valid = bulk
    ? variables.length > 0 && errors.length === 0
    : validKey(key) && validValue(value);

  function reset(next: typeof mode = "add", name = "") {
    setMode(next);
    setKey(name);
    setValue("");
    setSource("");
    setRemove("");
    setStatus("");
    setError("");
  }

  async function run(action: "save" | "delete" | (() => Promise<string>)) {
    if (disabled) return;
    setPending(true);
    setStatus("");
    setError("");
    try {
      if (typeof action === "function") {
        setStatus(await action());
      } else if (action === "delete") {
        await onDelete(remove);
        if (key === remove) reset();
        setRemove("");
        setStatus(t("Variable deleted"));
      } else {
        if (bulk) await onImport(variables);
        else await onSave({ key, value });
        reset();
        setStatus(
          bulk
            ? t(`Imported ${variables.length} variables`)
            : t("Variable saved"),
        );
      }
    } catch (e) {
      const { message, clear } = describeError(e);
      if (clear) reset();
      setError(message);
    } finally {
      try {
        await onSettled?.();
      } finally {
        setPending(false);
      }
    }
  }
  return (
    <>
      {header?.(pending, run)}
      {suspended && (
        <p role="status">
          {t("This instance is suspended. Variables are read-only.")}
        </p>
      )}
      <form
        autoComplete="off"
        className="border p-4 md:p-5 grid grid-cols-1 gap-4 min-w-0"
        onSubmit={(event) => {
          event.preventDefault();
          if (valid) void run("save");
        }}
        onChange={() => {
          setStatus("");
          setError("");
        }}
      >
        <div className="flex items-center justify-between gap-2 flex-wrap">
          <h2 className="font-medium">
            {bulk
              ? t("Bulk import .env")
              : editing
                ? t("Edit variable")
                : t("Add variable")}
          </h2>
          <Button
            type="button"
            variant="outline"
            size="sm"
            disabled={disabled}
            onClick={() => reset(mode === "add" ? "bulk" : "add")}
          >
            {mode === "add" ? (
              <>
                <FileInput size={14} />
                {t("Bulk import .env")}
              </>
            ) : (
              <>
                <X size={14} />
                {t("Cancel")}
              </>
            )}
          </Button>
        </div>
        {bulk ? (
          <>
            <Label className="grid min-w-0 gap-1.5 leading-normal">
              {t("One KEY=VALUE per line. Existing names will be overwritten.")}
              <Textarea
                className="min-w-0 field-sizing-fixed resize-y bg-muted/25 font-mono text-sm leading-6 md:text-sm"
                name="env"
                rows={6}
                placeholder={"API_KEY=...\nREGION='east'"}
                spellCheck={false}
                autoCapitalize="off"
                autoComplete="off"
                disabled={disabled}
                value={source}
                onChange={(e) => setSource(e.target.value)}
              />
            </Label>
            {errors.length > 0 && (
              <ul role="alert" className="max-h-32 overflow-y-auto">
                {errors.map(({ line, reason }) => (
                  <li key={line}>
                    {t(`Line ${line}`)} · {problems[reason]}
                  </li>
                ))}
              </ul>
            )}
            <div className="flex flex-wrap gap-3 items-center justify-between">
              <span
                aria-live="polite"
                className="text-xs text-muted-foreground"
              >
                {t(`Parsed ${variables.length} variables`)}
              </span>
              <Button type="submit" disabled={disabled || !valid}>
                {t("Import variables")}
              </Button>
            </div>
          </>
        ) : (
          <>
            <div className="grid grid-cols-1 gap-3 lg:grid-cols-[1fr_1fr_auto] items-end">
              <Label className="grid min-w-0 gap-1.5 leading-normal">
                {t("Key")}
                <Input
                  name="key"
                  placeholder="API_KEY"
                  required
                  autoComplete="off"
                  spellCheck={false}
                  readOnly={editing}
                  disabled={disabled}
                  value={key}
                  onChange={(e) => setKey(e.target.value)}
                />
              </Label>
              <Label className="grid min-w-0 gap-1.5 leading-normal">
                {t("New value")}
                <Input
                  name="value"
                  type="password"
                  ref={input}
                  placeholder="••••••••"
                  autoComplete="new-password"
                  required
                  disabled={disabled}
                  value={value}
                  onChange={(e) => setValue(e.target.value)}
                />
              </Label>
              <Button type="submit" disabled={disabled || !valid}>
                {t("Save variable")}
              </Button>
            </div>
            {key && !validKey(key) ? (
              <p role="alert">{problems.key}</p>
            ) : value && !validValue(value) ? (
              <p role="alert">{problems.value}</p>
            ) : (
              <p className="text-xs text-muted-foreground">
                {t(
                  "Use up to 64 uppercase letters, digits or underscores. Start with a letter or underscore. Existing names will be overwritten.",
                )}
              </p>
            )}
          </>
        )}
      </form>
      {(error || loadError) && <p role="alert">{error || loadError}</p>}
      {(pending || status) && (
        <p role="status" className="text-xs">
          {pending ? t("Applying…") : status}
        </p>
      )}
      <section className="grid gap-3 min-w-0">
        <h2 className="font-medium flex items-center gap-2">
          {t("Saved variables")}
          {entries && <Badge variant="secondary">{entries.length}</Badge>}
        </h2>
        <div className="border min-w-0">
          <Table className="table-fixed" aria-label={t("Saved variables")}>
            <TableHeader>
              <TableRow>
                <TableHead scope="col">{t("Key")}</TableHead>
                <TableHead scope="col" className="hidden lg:table-cell w-40">
                  {t("Value")}
                </TableHead>
                <TableHead scope="col" className="hidden lg:table-cell w-52">
                  {t("Updated")}
                </TableHead>
                <TableHead scope="col" className="w-24 lg:w-32 text-right">
                  {t("Actions")}
                </TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {entries?.length === 0 && (
                <TableRow>
                  <TableCell
                    colSpan={4}
                    className="text-center py-8 text-muted-foreground"
                  >
                    {t("No variables yet")}
                  </TableCell>
                </TableRow>
              )}
              {entries?.map((item) => {
                const date = new Date(item.updatedAt).toLocaleString(locale, {
                  dateStyle: "medium",
                  timeStyle: "short",
                });
                const masked = (
                  <span className="inline-flex gap-2 items-center text-muted-foreground">
                    <LockKeyhole size={12} />
                    ••••••••
                  </span>
                );
                return (
                  <TableRow key={item.key}>
                    <TableCell className="whitespace-normal wrap-anywhere">
                      <code className="font-medium text-sm">{item.key}</code>
                      <div className="mt-1 lg:hidden grid grid-cols-1 gap-1 whitespace-normal">
                        {masked}
                        <time
                          className="text-muted-foreground"
                          dateTime={item.updatedAt}
                        >
                          {date}
                        </time>
                      </div>
                    </TableCell>
                    <TableCell className="hidden lg:table-cell">
                      {masked}
                    </TableCell>
                    <TableCell className="hidden lg:table-cell text-muted-foreground">
                      <time dateTime={item.updatedAt}>{date}</time>
                    </TableCell>
                    <TableCell className="px-2 lg:px-4 text-right">
                      {remove === item.key ? (
                        <div className="flex flex-col gap-1">
                          <Button
                            size="xs"
                            disabled={disabled}
                            onClick={() => run("delete")}
                          >
                            {t("Delete")}
                          </Button>
                          <Button
                            variant="ghost"
                            size="xs"
                            disabled={disabled}
                            onClick={() => setRemove("")}
                          >
                            {t("Cancel")}
                          </Button>
                        </div>
                      ) : (
                        <>
                          <Button
                            size="icon-sm"
                            variant="ghost"
                            disabled={disabled || !validKey(item.key)}
                            aria-label={t("Edit") + " " + item.key}
                            onClick={() => {
                              reset("edit", item.key);
                              requestAnimationFrame(() =>
                                input.current?.focus(),
                              );
                            }}
                          >
                            <Pencil className="size-3.5" />
                          </Button>
                          <Button
                            size="icon-sm"
                            variant="ghost"
                            disabled={disabled}
                            aria-label={t("Delete") + " " + item.key}
                            onClick={() => setRemove(item.key)}
                          >
                            <Trash2 className="size-3.5" />
                          </Button>
                        </>
                      )}
                    </TableCell>
                  </TableRow>
                );
              })}
            </TableBody>
          </Table>
        </div>
      </section>
    </>
  );
}
