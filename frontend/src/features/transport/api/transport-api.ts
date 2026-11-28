import { apiGet, apiGetOrNull, apiSend } from "@/lib/api-client";
import type { TTripTransport } from "@/features/trips/types";
import type { TDestinationGuide, TSaveTransport } from "../types";

/** Public guide (server components): 404 → null. */
export function fetchTransportGuide(slug: string, origin: string, lang: string): Promise<TDestinationGuide | null> {
  const params = new URLSearchParams({ lang });
  if (origin) params.set("origin", origin);
  return apiGetOrNull<TDestinationGuide>(`/api/v1/destinations/${encodeURIComponent(slug)}/transport?${params}`);
}

// The trip's transport is private: these run in the browser, which sends the trip's edit-token cookie.

export function fetchTripTransport(tripId: string, lang: string, signal?: AbortSignal): Promise<TTripTransport> {
  return apiGet<TTripTransport>(`/api/v1/trips/${encodeURIComponent(tripId)}/transport?lang=${lang}`, signal);
}

export function saveTripTransport(tripId: string, body: TSaveTransport): Promise<TTripTransport> {
  return apiSend<TTripTransport>("PUT", `/api/v1/trips/${encodeURIComponent(tripId)}/transport`, body);
}
