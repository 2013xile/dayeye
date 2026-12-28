import { Button as BaseButton } from "@base-ui/react/button";
import { Monitor, Moon, Sun } from "lucide-react";
import type { ReactNode } from "react";
import { Button } from "../components/button";

export type ThemeMode = "system" | "light" | "dark";

export function ThemeToggle({
  label,
  theme,
  onChange,
}: {
  label: string;
  theme: ThemeMode;
  onChange: (mode: ThemeMode) => void;
}) {
  const Icon = { system: Monitor, light: Sun, dark: Moon }[theme];
  const next = { system: "light", light: "dark", dark: "system" } as const;
  return (
    <Button
      aria-label={label}
      data-theme={theme}
      size="icon-sm"
      variant="ghost"
      onClick={() => onChange(next[theme])}
    >
      <Icon size={16} />
    </Button>
  );
}

export function SettingsPanel({
  contained = false,
  title,
  description,
  section,
  children,
}: {
  contained?: boolean;
  title: string;
  description: string;
  section: string;
  children: ReactNode;
}) {
  const Heading = contained ? "h2" : "h1";
  return (
    <section
      className={
        "max-w-3xl mx-auto box-content grid grid-cols-1 gap-6 " +
        (contained ? "p-4 sm:p-6" : "px-6 md:px-10 pt-10 pb-28")
      }
    >
      <div>
        <Heading className="text-2xl font-semibold tracking-tight">
          {title}
        </Heading>
        <p className="text-xs md:text-sm text-muted-foreground mt-1.5">
          {description}
        </p>
      </div>
      <div>
        <h2 className="text-xs font-medium pb-3 border-b">{section}</h2>
        <div className="divide-y border-b">{children}</div>
      </div>
    </section>
  );
}

export function SettingsRow({ children }: { children: ReactNode }) {
  return (
    <div className="py-5 flex items-center justify-between gap-6 flex-wrap">
      {children}
    </div>
  );
}
function Preview({ dark, split }: { dark?: boolean; split?: boolean }) {
  return (
    <span
      className={`absolute inset-0 p-1.5 flex gap-1 ${dark ? "bg-neutral-900 text-neutral-200" : "bg-white text-neutral-800"} ${split ? "[clip-path:inset(0_0_0_50%)]" : ""}`}
    >
      <span className="w-4 border border-current/15 bg-current/5 p-0.5 flex flex-col gap-1">
        <span className="size-2 bg-current" />
        <span className="h-1 bg-current/25" />
        <span className="h-1 w-2/3 bg-current/15" />
      </span>
      <span
        className={`flex-1 border border-current/15 p-1.5 flex flex-col gap-1 ${dark ? "bg-neutral-950" : "bg-white"}`}
      >
        <span className="h-1 w-3/5 bg-current ml-auto" />
        <span className="h-1 w-4/5 bg-current/20" />
        <span className="h-1 w-1/2 bg-current/15" />
        <span className="mt-auto h-2.5 border border-current/15 bg-current/5" />
      </span>
    </span>
  );
}

export function ThemeModePicker({
  label,
  theme,
  labels,
  onChange: setTheme,
}: {
  label: string;
  theme: ThemeMode;
  labels: Record<ThemeMode, string>;
  onChange: (mode: ThemeMode) => void;
}) {
  return (
    <div
      role="group"
      aria-label={label}
      className="grid grid-cols-3 gap-3 w-full max-w-[348px]"
    >
      {(["system", "light", "dark"] as const).map((mode) => (
        <BaseButton
          key={mode}
          type="button"
          aria-pressed={theme === mode}
          onClick={() => setTheme(mode)}
          className="group grid gap-1.5 text-[11px] text-muted-foreground aria-pressed:text-foreground aria-pressed:font-medium"
        >
          <span
            aria-hidden
            className={`relative h-[68px] overflow-hidden border-2 transition-colors ${theme === mode ? "border-emerald-500" : "border-border group-hover:border-muted-foreground"}`}
          >
            {mode !== "dark" && <Preview />}
            {mode !== "light" && <Preview dark split={mode === "system"} />}
            {mode === "system" && (
              <span className="absolute inset-y-0 left-1/2 w-px bg-neutral-400/60" />
            )}
          </span>
          {labels[mode]}
        </BaseButton>
      ))}
    </div>
  );
}
