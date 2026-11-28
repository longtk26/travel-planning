import { useState } from "react";
import { keepPreviousData, useInfiniteQuery } from "@tanstack/react-query";
import { fetchPlaces } from "../api/places-api";
import { defaultFilters, filtersToSearchParams, hasActiveFilters } from "../filters";
import { placeKeys } from "../query-keys";
import type { TPlaceFilters, TPlacePage, TPlaceSort } from "../types";

type TLocationState = "idle" | "locating" | "denied";

/**
 * Filter state, infinite pagination and URL sync for the browse page.
 * The server renders page 1 for the URL's filters; later filter changes fetch on the client and
 * update the URL in place (shareable links without a server round trip).
 */
export function usePlaceBrowser(destinationSlug: string, lang: string, initialFilters: TPlaceFilters, initialPage: TPlacePage) {
  const [filters, setFilters] = useState<TPlaceFilters>(initialFilters);
  const [locationState, setLocationState] = useState<TLocationState>("idle");

  const query = useInfiniteQuery({
    queryKey: placeKeys.list(destinationSlug, lang, filters),
    queryFn: ({ pageParam, signal }) => fetchPlaces(destinationSlug, filters, pageParam, lang, signal),
    initialPageParam: 1,
    getNextPageParam: (last) =>
      last.meta.page * last.meta.page_size < last.meta.total ? last.meta.page + 1 : undefined,
    initialData:
      filters === initialFilters ? { pages: [initialPage], pageParams: [1] } : undefined,
    placeholderData: keepPreviousData,
  });

  function apply(next: TPlaceFilters) {
    setFilters(next);
    const params = filtersToSearchParams(next).toString();
    window.history.replaceState(null, "", params ? `?${params}` : window.location.pathname);
  }

  function update(patch: Partial<TPlaceFilters>) {
    apply({ ...filters, ...patch });
  }

  function toggleTag(tag: string) {
    update({ tags: filters.tags.includes(tag) ? filters.tags.filter((t) => t !== tag) : [...filters.tags, tag] });
  }

  function setSort(sort: TPlaceSort) {
    if (sort !== "distance") {
      update({ sort, near: null });
      return;
    }
    if (!("geolocation" in navigator)) {
      setLocationState("denied");
      return;
    }
    setLocationState("locating");
    navigator.geolocation.getCurrentPosition(
      (position) => {
        setLocationState("idle");
        update({ sort: "distance", near: { lat: position.coords.latitude, lng: position.coords.longitude } });
      },
      () => setLocationState("denied"),
      { enableHighAccuracy: false, timeout: 10_000, maximumAge: 5 * 60_000 },
    );
  }

  const pages = query.data?.pages ?? [];
  return {
    filters,
    update,
    toggleTag,
    setSort,
    clear: () => apply({ ...defaultFilters, sort: filters.sort, near: filters.near }),
    hasActiveFilters: hasActiveFilters(filters),
    locationState,
    places: pages.flatMap((page) => page.items),
    total: pages[0]?.meta.total ?? 0,
    isLoading: query.isPending,
    isRefreshing: query.isPlaceholderData,
    isError: query.isError && pages.length === 0,
    retry: () => query.refetch(),
    hasNextPage: query.hasNextPage,
    isFetchingNextPage: query.isFetchingNextPage,
    fetchNextPage: () => query.fetchNextPage(),
  };
}
