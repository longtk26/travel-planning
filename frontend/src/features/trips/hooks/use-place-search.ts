import { useEffect, useState } from "react";
import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { searchPlaces } from "@/features/places/api/places-api";

/** Debounced place search inside a destination (wizard must-visit picker, "add place" sheet). */
export function usePlaceSearch(destinationSlug: string, lang: string, category: string | null = null) {
  const [query, setQuery] = useState("");
  const [debounced, setDebounced] = useState("");

  useEffect(() => {
    const id = window.setTimeout(() => setDebounced(query), 250);
    return () => window.clearTimeout(id);
  }, [query]);

  const result = useQuery({
    queryKey: ["places", "search", destinationSlug, lang, debounced, category],
    queryFn: ({ signal }) => searchPlaces(destinationSlug, debounced, lang, { category, signal }),
    placeholderData: keepPreviousData,
  });

  return {
    query,
    setQuery,
    places: result.data?.items ?? [],
    isLoading: result.isPending,
    isError: result.isError,
  };
}
