import { apiGet, apiGetOrNull, apiSend } from "@/lib/api-client";
import type { TDestinationStays, TSaveStay, TTripStay } from "../types";

export type TStayFilters = { type?: string; area?: string; budget?: string; party?: number };

/** Public "where to stay" (server components): 404 → null. */
export function fetchDestinationStays(slug: string, filters: TStayFilters, lang: string): Promise<TDestinationStays | null> {
  const params = new URLSearchParams({ lang });
  if (filters.type) params.set("type", filters.type);
  if (filters.area) params.set("area", filters.area);
  if (filters.budget) params.set("budget", filters.budget);
  if (filters.party) params.set("party", String(filters.party));
  return apiGetOrNull<TDestinationStays>(`/api/v1/destinations/${encodeURIComponent(slug)}/stays?${params}`);
}

// The trip's stay is private: these run in the browser, which sends the trip's edit-token cookie.

export function fetchTripStay(tripId: string, lang: string, filters: TStayFilters, signal?: AbortSignal): Promise<TTripStay> {
  const params = new URLSearchParams({ lang });
  if (filters.type) params.set("type", filters.type);
  if (filters.area) params.set("area", filters.area);
  return apiGet<TTripStay>(`/api/v1/trips/${encodeURIComponent(tripId)}/stay?${params}`, signal);
}

export function saveTripStay(tripId: string, body: TSaveStay): Promise<TTripStay> {
  return apiSend<TTripStay>("PUT", `/api/v1/trips/${encodeURIComponent(tripId)}/stay`, body);
}
