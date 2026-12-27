import { useRef, useState } from "react";

import { FileInput, LockKeyhole, Pencil, Trash2, X } from "lucide-react";
import { Button } from "../components/button";
import { Input } from "../components/input";
import { parseEnv, validKey, validValue } from "./dotenv";

type Variable = { key: string; value: string };
export type EnvEntry = { key: string; updatedAt: string };

export function EnvEditor({
  entries,
  suspended = false,
  locale = "en-GB",
  t = (_, en) => en,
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
  t?: (zh: string, en: string) => string;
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
    key: t("变量名无效或已保留", "Invalid or reserved name"),
    value: t(
      "值须为 1–8192 个字符的单行文本",
      "Use a single line of 1–8192 characters",
    ),
    pair: t("请使用 KEY=VALUE 格式", "Use KEY=VALUE"),
    quote: t("引号不匹配", "Unmatched quotes"),
    duplicate: t("变量名重复", "Duplicate name"),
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
        setStatus(t("变量已删除", "Variable deleted"));
      } else {
        if (bulk) await onImport(variables);
        else await onSave({ key, value });
        reset();
        setStatus(
          bulk
            ? t(
                `已导入 ${variables.length} 个变量`,
                `Imported ${variables.length} variables`,
              )
            : t("变量已保存", "Variable saved"),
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
          {t(
            "实例已停用，变量仅供查看。",
            "This instance is suspended. Variables are read-only.",
          )}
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
              ? t("批量导入 .env", "Bulk import .env")
              : editing
                ? t("编辑变量", "Edit variable")
                : t("添加变量", "Add variable")}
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
                {t("批量导入 .env", "Bulk import .env")}
              </>
            ) : (
              <>
                <X size={14} />
                {t("取消", "Cancel")}
              </>
            )}
          </Button>
        </div>
        {bulk ? (
          <>
            <label className="text-xs min-w-0">
              {t(
                "每行一个 KEY=VALUE，同名变量将被覆盖。",
                "One KEY=VALUE per line. Existing names will be overwritten.",
              )}
              <textarea
                className="min-w-0 w-full resize-y border px-3 py-2 text-sm font-mono leading-6 bg-muted/25"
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
            </label>
            {errors.length > 0 && (
              <ul role="alert" className="max-h-32 overflow-y-auto">
                {errors.map(({ line, reason }) => (
                  <li key={line}>
                    {t(`第 ${line} 行`, `Line ${line}`)} · {problems[reason]}
                  </li>
                ))}
              </ul>
            )}
            <div className="flex flex-wrap gap-3 items-center justify-between">
              <span
                aria-live="polite"
                className="text-xs text-muted-foreground"
              >
                {t(
                  `已解析 ${variables.length} 个变量`,
                  `Parsed ${variables.length} variables`,
                )}
              </span>
              <Button type="submit" disabled={disabled || !valid}>
                {t("导入变量", "Import variables")}
              </Button>
            </div>
          </>
        ) : (
          <>
            <div className="grid grid-cols-1 gap-3 lg:grid-cols-[1fr_1fr_auto] items-end">
              <label className="text-xs min-w-0">
                {t("变量名", "Key")}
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
              </label>
              <label className="text-xs min-w-0">
                {t("新值", "New value")}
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
              </label>
              <Button type="submit" disabled={disabled || !valid}>
                {t("保存变量", "Save variable")}
              </Button>
            </div>
            {key && !validKey(key) ? (
              <p role="alert">{problems.key}</p>
            ) : value && !validValue(value) ? (
              <p role="alert">{problems.value}</p>
            ) : (
              <p className="text-xs text-muted-foreground">
                {t(
                  "使用大写字母、数字和下划线，不能以数字开头，最多 64 位。同名变量将被覆盖。",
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
          {pending ? t("正在应用…", "Applying…") : status}
        </p>
      )}
      <section className="grid gap-3 min-w-0">
        <h2 className="font-medium flex items-center gap-2">
          {t("已保存的变量", "Saved variables")}
          {entries && (
            <span className="px-1.5 bg-muted text-xs">{entries.length}</span>
          )}
        </h2>
        <div className="border min-w-0">
          <table
            className="w-full table-fixed text-xs"
            aria-label={t("已保存的变量", "Saved variables")}
          >
            <thead>
              <tr className="border-b!">
                <th>{t("变量名", "Key")}</th>
                <th className="hidden lg:table-cell w-40">
                  {t("值", "Value")}
                </th>
                <th className="hidden lg:table-cell w-52">
                  {t("更新时间", "Updated")}
                </th>
                <th className="w-24 lg:w-32 text-right">
                  {t("操作", "Actions")}
                </th>
              </tr>
            </thead>
            <tbody>
              {entries?.length === 0 && (
                <tr>
                  <td
                    colSpan={4}
                    className="text-center py-8 text-muted-foreground"
                  >
                    {t("尚未添加变量", "No variables yet")}
                  </td>
                </tr>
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
                  <tr key={item.key}>
                    <td className="whitespace-normal wrap-anywhere">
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
                    </td>
                    <td className="hidden lg:table-cell">{masked}</td>
                    <td className="hidden lg:table-cell text-muted-foreground">
                      <time dateTime={item.updatedAt}>{date}</time>
                    </td>
                    <td className="px-2 lg:px-4 text-right">
                      {remove === item.key ? (
                        <div className="flex flex-col gap-1">
                          <Button
                            size="xs"
                            disabled={disabled}
                            onClick={() => run("delete")}
                          >
                            {t("确认删除", "Delete")}
                          </Button>
                          <Button
                            variant="ghost"
                            size="xs"
                            disabled={disabled}
                            onClick={() => setRemove("")}
                          >
                            {t("取消", "Cancel")}
                          </Button>
                        </div>
                      ) : (
                        <>
                          <Button
                            size="icon-sm"
                            variant="ghost"
                            disabled={disabled || !validKey(item.key)}
                            aria-label={t("编辑", "Edit") + " " + item.key}
                            onClick={() => {
                              reset("edit", item.key);
                              requestAnimationFrame(() =>
                                input.current?.focus(),
                              );
                            }}
                          >
                            <Pencil size={14} />
                          </Button>
                          <Button
                            size="icon-sm"
                            variant="ghost"
                            disabled={disabled}
                            aria-label={t("删除", "Delete") + " " + item.key}
                            onClick={() => setRemove(item.key)}
                          >
                            <Trash2 size={14} />
                          </Button>
                        </>
                      )}
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      </section>
    </>
  );
}
