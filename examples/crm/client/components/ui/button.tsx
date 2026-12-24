// Based on shadcn/ui Button (MIT), native controls only.
import type { ComponentProps } from "react";
export function Button({
  variant = "default",
  className = "",
  ...props
}: ComponentProps<"button"> & { variant?: "outline" | "ghost" | "default" }) {
  const style = {
    default: "bg-primary text-primary-foreground hover:bg-primary/85",
    outline: "border bg-background hover:bg-muted",
    ghost: "hover:bg-muted",
  }[variant];
  return (
    <button
      data-slot="button"
      className={`inline-flex gap-2 items-center justify-center font-medium h-9 px-3 text-sm disabled:opacity-50 ${style} ${className}`}
      {...props}
    />
  );
}
