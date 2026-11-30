/**
 * Server components call the Go API directly; the browser calls the same-origin `/api/v1/*` path,
 * which `next.config.ts` rewrites to the API (no CORS, and photo proxy URLs work as-is).
 */
const SERVER_API_BASE_URL = process.env.API_BASE_URL ?? "http://localhost:8080";

export class ApiError extends Error {
  readonly status: number;
  /** The API's error code (e.g. REQUEST_CAP), when it sends one. */
  readonly code: string;
  /** Extra data the API sends with some errors (e.g. when a limit resets). */
  readonly details: Record<string, unknown>;

  constructor(status: number, message: string, code = "", details: Record<string, unknown> = {}) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
    this.details = details;
  }
}

function baseUrl(): string {
  return typeof window === "undefined" ? SERVER_API_BASE_URL : "";
}

async function toApiError(response: Response): Promise<ApiError> {
  let message = response.statusText;
  let code = "";
  let details: Record<string, unknown> = {};
  try {
    const body: { message?: string; code?: string; details?: Record<string, unknown>; errors?: { field: string; message: string }[] } = await response.json();
    message = body.message ?? body.errors?.map((e) => `${e.field}: ${e.message}`).join("; ") ?? message;
    code = body.code ?? "";
    details = body.details ?? {};
  } catch {
    // Non-JSON error body: keep the status text.
  }
  return new ApiError(response.status, message, code, details);
}

export async function apiGet<TData>(path: string, signal?: AbortSignal): Promise<TData> {
  const response = await fetch(`${baseUrl()}${path}`, {
    signal,
    headers: { Accept: "application/json" },
  });
  if (!response.ok) throw await toApiError(response);
  return response.json() as Promise<TData>;
}

/**
 * JSON write from the browser. Same-origin, so the trip edit-token cookie (httpOnly, set by the API) is sent
 * and stored automatically; page scripts never see it.
 */
export async function apiSend<TData>(
  method: "POST" | "PUT" | "PATCH" | "DELETE",
  path: string,
  body: unknown,
  signal?: AbortSignal,
): Promise<TData> {
  const response = await fetch(`${baseUrl()}${path}`, {
    method,
    signal,
    credentials: "same-origin",
    headers: body === undefined ? { Accept: "application/json" } : { Accept: "application/json", "Content-Type": "application/json" },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (!response.ok) throw await toApiError(response);
  return response.json() as Promise<TData>;
}

/** Returns null for 404 so pages can render their not-found UI. */
export async function apiGetOrNull<TData>(path: string): Promise<TData | null> {
  try {
    return await apiGet<TData>(path);
  } catch (error) {
    if (error instanceof ApiError && error.status === 404) return null;
    throw error;
  }
}
