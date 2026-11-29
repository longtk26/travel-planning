import { apiGet, apiGetOrNull, apiSend } from "@/lib/api-client";
import type { TDestinationList, TDestinationLookup, TDestinationOverview, TDestinationRequestResult } from "../types";

export function fetchDestinations(lang: string, q: string, signal?: AbortSignal): Promise<TDestinationList> {
  const params = new URLSearchParams({ lang });
  if (q.trim()) params.set("q", q.trim());
  return apiGet<TDestinationList>(`/api/v1/destinations?${params}`, signal);
}

export function fetchDestinationOverview(slug: string, lang: string): Promise<TDestinationOverview | null> {
  return apiGetOrNull<TDestinationOverview>(`/api/v1/destinations/${encodeURIComponent(slug)}?lang=${lang}`);
}

/** "Where do you want to go?": known destinations by name, else one Google lookup (cached on the server). */
export function lookupDestination(q: string, lang: string, signal?: AbortSignal): Promise<TDestinationLookup> {
  return apiGet<TDestinationLookup>(`/api/v1/destination-lookup?${new URLSearchParams({ q, lang })}`, signal);
}

/** Ask for a place that is not in the notebook (signed in): it is prepared in the background. */
export function requestDestination(placeId: string, lang: string): Promise<TDestinationRequestResult> {
  return apiSend<TDestinationRequestResult>("POST", "/api/v1/destination-requests", { place_id: placeId, lang });
}
