import { Input as BaseInput } from "@base-ui/react/input";
import { Button as BaseButton } from "@base-ui/react/button";
import { useEffect, useRef, useState } from "react";
import { Pause, Play, RefreshCw, Search } from "lucide-react";
import { CopyButton } from "../components/copy-button";
function tone(value: string) {
  if (/^(ERROR|5\d\d)$/.test(value)) return "text-rose-400";
  if (/^(WARN|4\d\d)$/.test(value)) return "text-amber-300";
  if (/^2\d\d$/.test(value)) return "text-emerald-400";
  return value === "DEBUG" ? "text-neutral-400" : "text-neutral-100";
}

function Message({ source, text }: { source: string; text: string }) {
  if (source === "http") {
    const match = text.match(/^(.+?) (\d{3}) (\d+ms)$/);
    if (match)
      return (
        <>
          {match[1]} <strong className={tone(match[2])}>{match[2]}</strong>{" "}
          <span className="text-neutral-400">{match[3]}</span>
        </>
      );
  }
  if (source === "app" && text.startsWith("{")) {
    try {
      const { time, level, msg, ...fields } = JSON.parse(text);
      if (typeof msg === "string" && typeof level === "string") {
        return (
          <>
            <strong className={tone(level)}>{level}</strong> {msg}
            {Object.entries(fields).map(([key, value]) => (
              <span key={key}>
                {" "}
                <span className="text-neutral-400">{key}=</span>
                {typeof value === "string" ? value : JSON.stringify(value)}
              </span>
            ))}
          </>
        );
      }
    } catch {
      // Partial JSON and raw application output are still useful as text.
    }
  }
  return <>{text}</>;
}

function LogRow({ line }: { line: string }) {
  const match = line.match(
    /^(\S+T(\d\d:\d\d:\d\d)\S*) (?:\[(http|app|sys)\] )?(.*)$/,
  );
  const source = match?.[3] ?? "sys";
  return (
    <div
      data-source={source}
      className="grid grid-cols-[auto_auto_minmax(0,1fr)] items-baseline gap-x-2 sm:gap-x-3 py-1 px-3 sm:px-4 hover:bg-white/5"
    >
      <time
        className="text-neutral-400 tabular-nums"
        dateTime={match?.[1]}
        title={match?.[1]}
      >
        {match?.[2]}
      </time>
      <span className="w-10 border border-neutral-700 bg-neutral-900 text-center text-neutral-300 text-[10px] leading-4">
        {source}
      </span>
      <span className="whitespace-pre-wrap wrap-anywhere">
        <Message source={source} text={match?.[4] ?? line} />
      </span>
    </div>
  );
}

export function LogViewer({
  lines,
  paused,
  setPaused,
  connected,
  error,
  loading,
  refresh,
  t = (_, en) => en,
}: {
  lines: string[];
  paused: boolean;
  setPaused: (paused: boolean) => void;
  connected: boolean;
  error?: boolean;
  loading?: boolean;
  refresh: () => void;
  t?: (zh: string, en: string) => string;
}) {
  const [filter, setFilter] = useState("");
  const query = filter.trim().toLowerCase();
  const visible = lines.filter((line) => line.toLowerCase().includes(query));
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const el = ref.current;
    if (el) el.scrollTop = el.scrollHeight;
  }, [lines, query]);
  const hint = t("筛选日志...", "Filter logs...");
  return (
    <div className="min-w-0 border border-neutral-800 bg-neutral-950 text-neutral-200 text-xs">
      <div
        role="group"
        aria-label={t("日志控制", "Log controls")}
        className="flex flex-wrap gap-3 items-center justify-between bg-neutral-900 border-b border-neutral-800 p-3 sm:px-4"
      >
        <div className="flex items-center gap-3 min-w-0 flex-auto sm:max-w-sm">
          <span
            role="status"
            className="flex items-center gap-2 rounded-full bg-white/5 px-2 py-1 font-medium whitespace-nowrap"
          >
            <span
              className={
                "size-2 rounded-full " +
                (paused
                  ? "border border-amber-400"
                  : connected
                    ? "bg-emerald-400"
                    : "bg-neutral-500")
              }
            />
            {paused
              ? t("已暂停", "Paused")
              : connected
                ? t("实时", "Live")
                : t("连接中", "Connecting")}
          </span>
          <label className="flex min-w-0 flex-1 items-center gap-2 px-2 border border-neutral-700 bg-neutral-950 text-neutral-400 focus-within:border-neutral-400">
            <Search size={14} />
            <BaseInput
              type="search"
              aria-label={hint}
              placeholder={hint}
              className="h-7 w-full min-w-0 text-neutral-100 placeholder:text-neutral-500 outline-none"
              value={filter}
              onChange={(e) => setFilter(e.target.value)}
            />
          </label>
        </div>
        <div className="grid grid-cols-3 w-full sm:w-auto min-w-0 text-[11px] sm:text-xs border border-neutral-700 divide-x divide-neutral-700 [&>button]:px-1 sm:[&>button]:px-2 [&>button]:h-7 [&>button]:inline-flex [&>button]:items-center [&>button]:justify-center [&>button]:gap-1 [&>button]:hover:bg-neutral-800 [&>button]:disabled:opacity-50">
          <BaseButton onClick={() => setPaused(!paused)}>
            {paused ? <Play size={13} /> : <Pause size={13} />}
            {paused ? t("继续", "Resume") : t("暂停", "Pause")}
          </BaseButton>
          <CopyButton
            variant="ghost"
            t={t}
            text={visible.join("\n")}
            disabled={!visible.length}
            className="hover:bg-neutral-800! text-[length:inherit]!"
          />
          <BaseButton disabled={loading} onClick={refresh}>
            <RefreshCw
              size={13}
              className={loading ? "motion-safe:animate-spin" : ""}
            />
            {t("刷新", "Refresh")}
          </BaseButton>
        </div>
      </div>
      {error && (
        <p className="p-3 text-rose-400" role="alert">
          {t("无法读取日志", "Logs unavailable")}
        </p>
      )}
      <div
        role="log"
        aria-live="off"
        aria-label={t("运行日志", "Runtime Logs")}
        ref={ref}
        tabIndex={0}
        className="h-[420px] overflow-auto py-2 font-mono leading-5 [color-scheme:dark]"
      >
        {visible.map((line, i) => (
          <LogRow key={i} line={line} />
        ))}
        {!visible.length && (
          <p className="p-4 text-neutral-400">
            {query
              ? t("没有匹配的日志", "No matching logs")
              : t("等待日志…", "Waiting for logs…")}
          </p>
        )}
      </div>
      <div className="border-t border-neutral-800 py-2 px-4 text-neutral-400">
        {visible.length} / {lines.length} {t("行", "lines")}
      </div>
    </div>
  );
}
