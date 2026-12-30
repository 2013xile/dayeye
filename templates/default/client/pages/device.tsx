import { useMutation } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { Alert, AlertDescription } from "@/ui/components/alert";
import { api, ApiError, type User } from "../lib";
import { Brand } from "../layouts/shell";
import { AuthLayout } from "../ui/blocks/auth-layout";
import { DeviceApprove } from "../ui/blocks/device-approve";
import type { Setup } from "./auth";
import { Language } from "./settings";

export function DevicePage({
  setup,
  user,
  code,
}: {
  setup: Setup;
  user: User;
  code: string;
}) {
  const { t } = useTranslation();
  const decision = useMutation({
    mutationFn: (value: "approved" | "denied") =>
      api("device/approve", { code, approve: value === "approved" }),
  });
  const invalid =
    !/^[A-Z2-7]{4}-[A-Z2-7]{4}$/.test(code) ||
    (decision.error instanceof ApiError &&
      decision.error.code === "expired_token");
  return (
    <AuthLayout
      title={t("device.title", { name: setup.appName })}
      brand={<Brand name={setup.appName} logo={setup.appLogo} />}
      description={user.email}
      topRight={<Language compact />}
    >
      <DeviceApprove
        code={code}
        state={
          invalid
            ? "invalid"
            : decision.isSuccess
              ? decision.variables
              : "pending"
        }
        busy={decision.isPending ? decision.variables : undefined}
        onDecision={(value) => decision.mutate(value)}
        labels={{
          description: t("device.description"),
          approve: t("device.approve"),
          cancel: t("common.cancel"),
          approved: t("device.approved"),
          denied: t("device.denied"),
          invalid: t("errors.expired_token"),
        }}
      />
      {decision.error && !invalid && (
        <Alert variant="destructive">
          <AlertDescription>
            {t(
              decision.error instanceof ApiError
                ? decision.error.messageKey
                : "errors.failed",
            )}
          </AlertDescription>
        </Alert>
      )}
      <a className="text-center underline" href="/">
        {t("common.backHome")}
      </a>
    </AuthLayout>
  );
}
