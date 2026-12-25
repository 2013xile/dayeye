// Based on shadcn/ui Button (MIT), native controls only.
import type { ComponentProps } from "react";
export function Button({
  variant = "default",
  size = "default",
  className = "",
  ...props
}: ComponentProps<"button"> & {
  variant?: "outline" | "ghost" | "default";
  size?: "default" | "sm" | "xs" | "icon-sm";
}) {
  const style = {
    default: "bg-primary text-primary-foreground hover:bg-primary/85",
    outline: "border bg-background hover:bg-muted",
    ghost: "hover:bg-muted",
  }[variant];
  const dimensions = {
    default: "h-9 px-3 text-sm",
    sm: "h-8 px-2.5 text-sm",
    xs: "h-6 px-2 text-xs",
    "icon-sm": "size-7 p-0",
  }[size];
  return (
    <button
      data-slot="button"
      className={`inline-flex gap-2 items-center justify-center font-medium ${dimensions} disabled:opacity-50 ${style} ${className}`}
      {...props}
    />
  );
}
