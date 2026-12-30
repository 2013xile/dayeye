import { QueryClient } from "@tanstack/react-query";
import { errorKey } from "./locales";
export { useLocale } from "./preferences";
export const client = new QueryClient({
  defaultOptions: { queries: { retry: false, refetchOnWindowFocus: false } },
});

export type User = {
  id: string;
  email: string;
  displayName: string;
  role: string;
  teamId: string;
};
export class ApiError extends Error {
  constructor(
    public status: number,
    public fields: Record<string, string> = {},
    public code?: string,
  ) {
    super(code ?? String(status));
  }
  get messageKey() {
    return errorKey(this.code);
  }
}
export async function api<T>(
  path: string,
  data?: unknown,
  method = data ? "POST" : "GET",
): Promise<T> {
  const res = await fetch("/api/" + path, {
    method,
    body: JSON.stringify(data),
    headers: { "Content-Type": "application/json" },
    signal: AbortSignal.timeout(12000),
  });
  if (!res.ok) {
    const body = await res.json().catch(() => null);
    if (
      res.status === 401 &&
      path !== "me" &&
      !(path === "password" && body?.code === "invalid_credentials") &&
      !(path === "session" && method === "POST") &&
      client.getQueryData(["me"])
    ) {
      void client.cancelQueries({ queryKey: ["me"], exact: true });
      client.setQueryData(["me"], null);
    }
    throw new ApiError(res.status, body?.fieldErrors, body?.code);
  }
  return res.status === 204 ? (undefined as T) : await res.json();
}
