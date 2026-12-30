import { Alert, AlertDescription } from "../components/alert";
import { Button } from "../components/button";
import { Spinner } from "../components/spinner";

type Decision = "approved" | "denied";
export type DeviceState = "pending" | Decision | "invalid";

export function DeviceApprove({
  code,
  labels,
  state,
  busy,
  disabled,
  onDecision,
}: {
  code: string;
  labels: Record<
    "description" | "approve" | "cancel" | Exclude<DeviceState, "pending">,
    string
  >;
  state: DeviceState;
  busy?: Decision;
  disabled?: boolean;
  onDecision: (decision: Decision) => void;
}) {
  if (state === "invalid")
    return (
      <Alert variant="destructive">
        <AlertDescription>{labels.invalid}</AlertDescription>
      </Alert>
    );
  if (state !== "pending")
    return (
      <p className="text-center text-sm leading-relaxed" role="status">
        {labels[state]}
      </p>
    );
  return (
    <div className="grid gap-5" aria-busy={!!busy}>
      <p className="text-sm leading-relaxed">{labels.description}</p>
      <code
        dir="ltr"
        className="bg-muted border py-4 text-center font-mono font-semibold text-2xl tracking-widest wrap-anywhere"
      >
        {code}
      </code>
      <div className="grid grid-cols-2 gap-3">
        <Button
          variant="outline"
          disabled={disabled || !!busy}
          onClick={() => onDecision("denied")}
        >
          {busy === "denied" && <Spinner />}
          {labels.cancel}
        </Button>
        <Button
          disabled={disabled || !!busy}
          onClick={() => onDecision("approved")}
        >
          {busy === "approved" && <Spinner />}
          {labels.approve}
        </Button>
      </div>
    </div>
  );
}
