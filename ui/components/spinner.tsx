import type { ComponentProps } from "react";
import { Loader2Icon } from "lucide-react";

export function Spinner({
  className = "size-4",
  ...props
}: ComponentProps<"svg">) {
  return (
    <Loader2Icon
      role="status"
      aria-label="Loading"
      className={`animate-spin ${className}`}
      {...props}
    />
  );
}
