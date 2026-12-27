// Based on shadcn/ui Button (MIT).
import { Button as BaseButton } from "@base-ui/react/button";
export function Button({
  variant = "default",
  size = "default",
  className = "",
  ...props
}: Omit<BaseButton.Props, "className"> & {
  className?: string;
  variant?: "outline" | "ghost" | "default" | "destructive";
  size?: "default" | "sm" | "xs" | "icon-sm";
}) {
  const style = {
    default: "bg-primary text-primary-foreground hover:bg-primary/85",
    destructive:
      "bg-destructive text-white hover:bg-destructive/90 dark:text-black",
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
    <BaseButton
      data-slot="button"
      className={`inline-flex gap-2 items-center justify-center font-medium ${dimensions} disabled:opacity-50 ${style} ${className}`}
      {...props}
    />
  );
}
