"use client";

import { useQuery } from "@tanstack/react-query";
import { fetchPlaceDetail } from "../api/places-api";
import { placeKeys } from "../query-keys";

/**
 * Fetches cached place details (address, opening hours, rating, editorial note) from the Go API.
 * Uses DB-cached snapshots only (no extra Google Places API call).
 */
export function usePlaceDetail(placeId: string | null, lang: string) {
  return useQuery({
    queryKey: placeKeys.detail(placeId ?? "", lang),
    queryFn: () => fetchPlaceDetail(placeId!, lang),
    enabled: Boolean(placeId),
    staleTime: 5 * 60_000,
  });
}
