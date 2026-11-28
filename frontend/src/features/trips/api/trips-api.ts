import { apiGet, apiSend } from "@/lib/api-client";
import type {
  TCreateTripInput,
  TPlaceSuggestion,
  TSaveItinerary,
  TTripCard,
  TTripDetail,
  TUpdateTripInput,
  TVersion,
} from "../types";

// Trips are private: every call runs in the browser, which sends the trip's httpOnly edit-token cookie.

const base = "/api/v1/trips";

export function createTrip(input: TCreateTripInput): Promise<TTripDetail> {
  return apiSend<TTripDetail>("POST", base, input);
}

export function fetchTrip(tripId: string, lang: string, signal?: AbortSignal): Promise<TTripDetail> {
  return apiGet<TTripDetail>(`${base}/${encodeURIComponent(tripId)}?lang=${lang}`, signal);
}

export function fetchMyTrips(lang: string, signal?: AbortSignal): Promise<{ items: TTripCard[] }> {
  return apiGet<{ items: TTripCard[] }>(`${base}/mine?lang=${lang}`, signal);
}

export function updateTrip(tripId: string, input: TUpdateTripInput): Promise<TTripDetail> {
  return apiSend<TTripDetail>("PATCH", `${base}/${encodeURIComponent(tripId)}`, input);
}

export function generateItinerary(tripId: string, lang: string, dayIndex?: number): Promise<TTripDetail> {
  return apiSend<TTripDetail>("POST", `${base}/${encodeURIComponent(tripId)}/generate`, {
    lang,
    ...(dayIndex === undefined ? {} : { day_index: dayIndex }),
  });
}

export function saveItinerary(tripId: string, body: TSaveItinerary): Promise<TTripDetail> {
  return apiSend<TTripDetail>("PUT", `${base}/${encodeURIComponent(tripId)}/itinerary`, body);
}

export function fetchVersions(tripId: string, signal?: AbortSignal): Promise<{ items: TVersion[] }> {
  return apiGet<{ items: TVersion[] }>(`${base}/${encodeURIComponent(tripId)}/versions`, signal);
}

export function restoreVersion(tripId: string, version: number, lang: string): Promise<TTripDetail> {
  return apiSend<TTripDetail>("POST", `${base}/${encodeURIComponent(tripId)}/versions/${version}/restore?lang=${lang}`, {});
}

export function fetchAlternatives(
  tripId: string,
  itemId: string,
  lang: string,
  signal?: AbortSignal,
): Promise<{ items: TPlaceSuggestion[] }> {
  return apiGet(`${base}/${encodeURIComponent(tripId)}/items/${encodeURIComponent(itemId)}/alternatives?lang=${lang}`, signal);
}
