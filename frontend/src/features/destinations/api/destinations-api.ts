import { apiGet, apiGetOrNull } from "@/lib/api-client";
import type { TDestinationList, TDestinationOverview } from "../types";

export function fetchDestinations(lang: string, q: string, signal?: AbortSignal): Promise<TDestinationList> {
  const params = new URLSearchParams({ lang });
  if (q.trim()) params.set("q", q.trim());
  return apiGet<TDestinationList>(`/api/v1/destinations?${params}`, signal);
}

export function fetchDestinationOverview(slug: string, lang: string): Promise<TDestinationOverview | null> {
  return apiGetOrNull<TDestinationOverview>(`/api/v1/destinations/${encodeURIComponent(slug)}?lang=${lang}`);
}
