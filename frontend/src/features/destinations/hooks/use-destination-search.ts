import { useDeferredValue, useState } from "react";
import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { fetchDestinations } from "../api/destinations-api";
import { destinationKeys } from "../query-keys";
import type { TDestinationCard } from "../types";

/**
 * Live, diacritic-insensitive destination search (the API normalises "da lat" / "Đà Lạt" / "dalat").
 * The server-rendered list seeds the empty query, so the first paint needs no client request.
 */
export function useDestinationSearch(lang: string, initialItems: TDestinationCard[]) {
  const [query, setQuery] = useState("");
  const deferredQuery = useDeferredValue(query.trim());

  const result = useQuery({
    queryKey: destinationKeys.list(lang, deferredQuery),
    queryFn: ({ signal }) => fetchDestinations(lang, deferredQuery, signal).then((res) => res.items),
    initialData: deferredQuery === "" ? initialItems : undefined,
    placeholderData: keepPreviousData,
  });

  const items = result.data ?? [];
  return {
    query,
    setQuery,
    published: items.filter((d) => d.status === "published"),
    comingSoon: items.filter((d) => d.status === "coming_soon"),
    isEmpty: !result.isPending && items.length === 0,
    isSearching: result.isFetching && deferredQuery !== "",
  };
}
