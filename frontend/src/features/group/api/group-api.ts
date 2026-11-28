import { ApiError, apiGet, apiSend } from "@/lib/api-client";
import type { TBank, TCostNoteInput, TCosts, TGroup, TInvitePreview, TJoinResult, TPaymentInput } from "../types";

// Group trips (Epic 5): browser calls; the session cookie identifies the member.

const trip = (id: string) => `/api/v1/trips/${encodeURIComponent(id)}`;

export const fetchGroup = (tripId: string, lang: string, signal?: AbortSignal) =>
  apiGet<TGroup>(`${trip(tripId)}/group?lang=${lang}`, signal);
export const createGroup = (tripId: string, name: string, lang: string) =>
  apiSend<TGroup>("POST", `${trip(tripId)}/group`, { name, lang });
export const updateGroup = (tripId: string, body: { name?: string; edit_permission?: string }, lang: string) =>
  apiSend<TGroup>("PATCH", `${trip(tripId)}/group`, { ...body, lang });
export const inviteAction = (tripId: string, action: "regenerate" | "revoke", lang: string) =>
  apiSend<TGroup>("POST", `${trip(tripId)}/group/invite`, { action, lang });
export const addMember = (tripId: string, email: string, lang: string) =>
  apiSend<TGroup>("POST", `${trip(tripId)}/group/members`, { email, lang });
export const changeRole = (tripId: string, memberId: string, role: "treasurer" | "member", lang: string) =>
  apiSend<TGroup>("PATCH", `${trip(tripId)}/group/members/${memberId}`, { role, lang });
export const transferOwnership = (tripId: string, memberId: string, lang: string) =>
  apiSend<TGroup>("POST", `${trip(tripId)}/group/members/${memberId}/owner?lang=${lang}`, {});
export const removeMember = (tripId: string, memberId: string, confirm: boolean, lang: string) =>
  apiSend<TGroup>("DELETE", `${trip(tripId)}/group/members/${memberId}?lang=${lang}${confirm ? "&confirm=true" : ""}`, undefined);
export const resolveClaim = (tripId: string, memberId: string, approve: boolean, lang: string) =>
  apiSend<TGroup>(approve ? "POST" : "DELETE", `${trip(tripId)}/group/members/${memberId}/claim?lang=${lang}`, {});

export const fetchInvite = (code: string, lang: string, signal?: AbortSignal) =>
  apiGet<TInvitePreview>(`/api/v1/invites/${encodeURIComponent(code)}?lang=${lang}`, signal);
export const joinInvite = (code: string, claimMemberId: string | null) =>
  apiSend<TJoinResult>("POST", `/api/v1/invites/${encodeURIComponent(code)}/join`, claimMemberId ? { claim_member_id: claimMemberId } : {});

export const fetchCosts = (tripId: string, lang: string, signal?: AbortSignal) =>
  apiGet<TCosts>(`${trip(tripId)}/costs?lang=${lang}`, signal);
export const createCost = (tripId: string, body: TCostNoteInput) => apiSend<TCosts>("POST", `${trip(tripId)}/costs`, body);
export const updateCost = (tripId: string, noteId: string, body: TCostNoteInput) =>
  apiSend<TCosts>("PUT", `${trip(tripId)}/costs/${noteId}`, body);
export const deleteCost = (tripId: string, noteId: string, lang: string) =>
  apiSend<TCosts>("DELETE", `${trip(tripId)}/costs/${noteId}?lang=${lang}`, undefined);

// Epic 7: settle up.
export const fetchBanks = (signal?: AbortSignal) => apiGet<{ items: TBank[] }>("/api/v1/banks", signal);
export const setPayoutQR = (tripId: string, memberId: string, qr: string, lang: string) =>
  apiSend<TCosts>("PUT", `${trip(tripId)}/payouts/${memberId}`, { qr, lang });
export const setPayoutBank = (
  tripId: string,
  memberId: string,
  body: { bank_bin: string; account_number: string; account_name: string },
  lang: string,
) => apiSend<TCosts>("PUT", `${trip(tripId)}/payouts/${memberId}`, { ...body, lang });
export const deletePayout = (tripId: string, memberId: string, lang: string) =>
  apiSend<TCosts>("DELETE", `${trip(tripId)}/payouts/${memberId}?lang=${lang}`, undefined);
/** The image itself is the request body (already downsized and re-encoded by the browser). */
export async function setPayoutImage(tripId: string, memberId: string, image: Blob, lang: string): Promise<TCosts> {
  const response = await fetch(`${trip(tripId)}/payouts/${memberId}/image?lang=${lang}`, {
    method: "PUT",
    credentials: "same-origin",
    headers: { Accept: "application/json", "Content-Type": image.type },
    body: image,
  });
  if (!response.ok) {
    const body = (await response.json().catch(() => ({}))) as { message?: string };
    throw new ApiError(response.status, body.message ?? response.statusText);
  }
  return response.json() as Promise<TCosts>;
}
export const recordPayment = (tripId: string, body: TPaymentInput) => apiSend<TCosts>("POST", `${trip(tripId)}/payments`, body);
export const confirmPayment = (tripId: string, paymentId: string, lang: string) =>
  apiSend<TCosts>("POST", `${trip(tripId)}/payments/${paymentId}/confirm?lang=${lang}`, {});
export const deletePayment = (tripId: string, paymentId: string, lang: string) =>
  apiSend<TCosts>("DELETE", `${trip(tripId)}/payments/${paymentId}?lang=${lang}`, undefined);
