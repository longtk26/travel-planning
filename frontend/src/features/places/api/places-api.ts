import { apiGet, apiGetOrNull } from "@/lib/api-client";
import { filtersToApiQuery } from "../filters";
import type { TPlaceDetail, TPlaceFilters, TPlacePage } from "../types";

export function fetchPlaces(
  destinationSlug: string,
  filters: TPlaceFilters,
  page: number,
  lang: string,
  signal?: AbortSignal,
): Promise<TPlacePage> {
  const query = filtersToApiQuery(filters, page, lang);
  return apiGet<TPlacePage>(`/api/v1/destinations/${encodeURIComponent(destinationSlug)}/places?${query}`, signal);
}

export function fetchPlaceDetail(placeId: string, lang: string): Promise<TPlaceDetail | null> {
  return apiGetOrNull<TPlaceDetail>(`/api/v1/places/${encodeURIComponent(placeId)}?lang=${lang}`);
}

/** Name search inside a destination (diacritic-insensitive), best-ranked first; used by trip planning. */
export function searchPlaces(
  destinationSlug: string,
  q: string,
  lang: string,
  options: { category?: string | null; pageSize?: number; signal?: AbortSignal } = {},
): Promise<TPlacePage> {
  const params = new URLSearchParams({ lang, page_size: String(options.pageSize ?? 20) });
  if (q.trim()) params.set("q", q.trim());
  if (options.category) params.set("category", options.category);
  return apiGet<TPlacePage>(
    `/api/v1/destinations/${encodeURIComponent(destinationSlug)}/places?${params}`,
    options.signal,
  );
}
