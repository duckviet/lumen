/** Error body every API failure returns: { error: { code, message } }. */
export class ApiError extends Error {
  override readonly name = "ApiError";
  constructor(
    readonly status: number,
    readonly code: string,
    message: string,
  ) {
    super(message);
  }
}

/** orval fetch mutator: same-origin (Next rewrites /api to Go), JSON in/out, typed errors. */
export async function apiClient<T>(url: string, init?: RequestInit): Promise<T> {
  const headers = new Headers(init?.headers);
  headers.set("X-Lumen-Request", "1"); // required by the API on writes (CSRF guard)
  const res = await fetch(url, { credentials: "same-origin", ...init, headers });
  if (res.status === 204) return undefined as T;
  if (res.ok && res.headers.get("content-type")?.startsWith("image/")) return (await res.blob()) as T; // overlay samples
  const body: unknown = await res.json().catch(() => null);
  if (!res.ok) {
    const err = (body as { error?: { code?: string; message?: string } } | null)?.error;
    throw new ApiError(res.status, err?.code ?? "unknown", err?.message ?? `Lỗi máy chủ (${res.status})`);
  }
  return body as T;
}

/** orval uses these for hook error/body types: every failure is thrown as ApiError. */
export type ErrorType<_E> = ApiError;
export type BodyType<B> = B;
