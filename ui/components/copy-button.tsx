import { Check, Copy, AlertCircle } from "lucide-react";
import { Button } from "./button";
import { useCopy } from "./use-copy";

export function CopyButton({
  text,
  iconOnly = false,
  label,
  t = (_, en) => en,
  className = "",
  disabled = false,
  variant = "outline",
}: {
  text: string;
  iconOnly?: boolean;
  label?: string;
  t?: (zh: string, en: string) => string;
  className?: string;
  disabled?: boolean;
  variant?: "outline" | "ghost";
}) {
  const { copy, status } = useCopy(text);
  const title =
    status === "copied"
      ? t("已复制", "Copied")
      : status === "failed"
        ? t("请手动复制", "Copy manually")
        : (label ?? t("复制", "Copy"));
  const Icon =
    status === "copied" ? Check : status === "failed" ? AlertCircle : Copy;
  return (
    <Button
      type="button"
      variant={iconOnly ? "ghost" : variant}
      size={iconOnly ? "icon-sm" : "xs"}
      disabled={disabled}
      onClick={copy}
      data-copy={status ?? "idle"}
      aria-label={title}
      title={title}
      className={"shrink-0 self-center " + className}
    >
      <Icon
        size={14}
        className={status === "copied" ? "text-emerald-500" : ""}
      />
      <span aria-live="polite" className={iconOnly ? "sr-only" : undefined}>
        {title}
      </span>
    </Button>
  );
}
