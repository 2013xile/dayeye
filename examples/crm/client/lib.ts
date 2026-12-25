export { useLocale } from "./preferences";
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
  ) {
    super(String(status));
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
  if (!res.ok)
    throw new ApiError(
      res.status,
      (await res.json().catch(() => ({}))).fieldErrors,
    );
  return res.status === 204 ? undefined as T : await res.json();
}
