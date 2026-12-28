import type { ReactNode } from "react";

export function AuthLayout({
  title,
  description,
  topRight,
  brand,
  terms,
  contained = false,
  children,
}: {
  title: string;
  description?: ReactNode;
  topRight?: ReactNode;
  brand?: ReactNode;
  terms?: ReactNode;
  contained?: boolean;
  children: ReactNode;
}) {
  const Container = contained ? "div" : "main";
  const Heading = contained ? "h2" : "h1";
  return (
    <Container
      className={
        "relative bg-muted/50 flex justify-center items-center px-3 min-[361px]:px-5 " +
        (contained ? (topRight ? "pt-16 pb-6" : "py-8") : "min-h-dvh py-20")
      }
    >
      {topRight && (
        <div className="absolute top-4 right-5 flex gap-2 items-center">
          {topRight}
        </div>
      )}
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
