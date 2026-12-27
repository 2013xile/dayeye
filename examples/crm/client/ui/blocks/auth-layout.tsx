import { Monitor, Sun, Moon } from "lucide-react";
import type { ReactNode } from "react";
import { Button } from "../components/button";
import type { ThemeMode } from "./preferences";

export function AuthLayout({
  title,
  description,
  theme,
  onThemeChange,
  toggleLabel,
  language,
  brand,
  terms,
  contained = false,
  children,
}: {
  title: string;
  description?: ReactNode;
  theme: ThemeMode;
  onThemeChange: (mode: ThemeMode) => void;
  toggleLabel: string;
  language?: ReactNode;
  brand?: ReactNode;
  terms?: ReactNode;
  contained?: boolean;
  children: ReactNode;
}) {
  const Icon = { system: Monitor, light: Sun, dark: Moon }[theme];
  const Container = contained ? "div" : "main";
  const Heading = contained ? "h2" : "h1";
  return (
    <Container
      className={
        "relative bg-muted/50 flex justify-center items-center px-3 min-[361px]:px-5 " +
        (contained ? "pt-16 pb-6" : "min-h-dvh py-20")
      }
    >
      <div className="absolute top-4 right-5 flex gap-2 items-center">
        <Button
          aria-label={toggleLabel}
          data-theme={theme}
          size="icon-sm"
          variant="ghost"
          onClick={() =>
            onThemeChange(
              theme === "system"
                ? "light"
                : theme === "light"
                  ? "dark"
                  : "system",
            )
          }
        >
          <Icon size={16} />
        </Button>
        {language}
      </div>
      <div className="grid grid-cols-1 gap-6 w-full max-w-sm text-xs">
        {brand && <div className="mx-auto max-w-full text-base">{brand}</div>}
        <section className="border bg-card text-card-foreground px-4 py-6 min-[361px]:px-6 grid grid-cols-1 gap-6">
          <header className="text-center grid gap-1.5">
            <Heading className="font-semibold text-xl">{title}</Heading>
            {description && (
              <p className="text-muted-foreground">{description}</p>
            )}
          </header>
          {children}
        </section>
        {terms}
      </div>
    </Container>
  );
}
