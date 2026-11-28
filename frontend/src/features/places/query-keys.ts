import type { TPlaceFilters } from "./types";

export const placeKeys = {
  all: ["places"] as const,
  lists: () => [...placeKeys.all, "list"] as const,
  list: (destinationSlug: string, lang: string, filters: TPlaceFilters) =>
    [...placeKeys.lists(), { destinationSlug, lang, filters }] as const,
};
