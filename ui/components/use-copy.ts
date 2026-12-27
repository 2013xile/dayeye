import { useState, useEffect } from "react";

export function useCopy(text: string) {
  const [status, setStatus] = useState<"copied" | "failed">();
  useEffect(() => {
    if (!status) return;
    const timer = setTimeout(() => setStatus(undefined), 1800);
    return () => clearTimeout(timer);
  }, [status]);
  async function copy() {
    try {
      await navigator.clipboard.writeText(text);
      setStatus("copied");
    } catch {
      // HTTP previews need a selectable field inside the active focus trap.
      const previous = document.activeElement;
      const field = document.createElement("textarea");
      field.style.cssText =
        "position:fixed;opacity:0;inset:0;pointer-events:none";
      field.value = text;
      (previous?.closest('[role="dialog"],dialog') ?? document.body).append(
        field,
      );
      try {
        field.select();
        const legacy: { execCommand?: (command: string) => boolean } = document;
        setStatus(legacy.execCommand?.("copy") ? "copied" : "failed");
      } catch {
        setStatus("failed");
      } finally {
        field.remove();
        if (previous instanceof HTMLElement)
          previous.focus({ preventScroll: true });
      }
    }
  }
  return { copy, status };
}
