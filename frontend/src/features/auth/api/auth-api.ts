import { apiGet, apiSend } from "@/lib/api-client";
import type { TMe } from "../types";

// The session lives in an httpOnly cookie set by the API; these calls only ask who is signed in, or sign out.

export function fetchMe(signal?: AbortSignal): Promise<TMe> {
  return apiGet<TMe>("/api/v1/auth/me", signal);
}

export function signOut(): Promise<{ ok: boolean }> {
  return apiSend<{ ok: boolean }>("POST", "/api/v1/auth/logout", {});
}

/** Google sign-in is a full-page navigation through the API, which returns to `next` afterwards. */
export function signInHref(next: string): string {
  return `/api/v1/auth/google?next=${encodeURIComponent(next)}`;
}
