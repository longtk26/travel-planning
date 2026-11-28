/**
 * Server components call the Go API directly; the browser calls the same-origin `/api/v1/*` path,
 * which `next.config.ts` rewrites to the API (no CORS, and photo proxy URLs work as-is).
 */
const SERVER_API_BASE_URL = process.env.API_BASE_URL ?? "http://localhost:8080";

export class ApiError extends Error {
  readonly status: number;

  constructor(status: number, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

function baseUrl(): string {
  return typeof window === "undefined" ? SERVER_API_BASE_URL : "";
}

export async function apiGet<TData>(path: string, signal?: AbortSignal): Promise<TData> {
  const response = await fetch(`${baseUrl()}${path}`, {
    signal,
    headers: { Accept: "application/json" },
  });
  if (!response.ok) {
    let message = response.statusText;
    try {
      const body: { message?: string } = await response.json();
      message = body.message ?? message;
    } catch {
      // Non-JSON error body: keep the status text.
    }
    throw new ApiError(response.status, message);
  }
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
