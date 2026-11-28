import { useState } from "react";
import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { tripKeys } from "@/features/trips/query-keys";
import { ApiError } from "@/lib/api-client";
import { fetchTripStay, saveTripStay } from "../api/stays-api";
import { stayKeys } from "../query-keys";
import type { TSaveStay, TTripStay } from "../types";

/** Server state of a trip's stay page with its area/type filters. Saving refreshes the trip's itinerary. */
export function useTripStay(tripId: string, lang: string) {
  const queryClient = useQueryClient();
  const [type, setType] = useState("");
  const [area, setArea] = useState("");

  const query = useQuery({
    queryKey: stayKeys.trip(tripId, lang, type, area),
    queryFn: ({ signal }) => fetchTripStay(tripId, lang, { type, area }, signal),
    placeholderData: keepPreviousData,
    retry: (count, error) => !(error instanceof ApiError && error.status === 404) && count < 2,
  });

  const save = useMutation({
    mutationFn: (body: TSaveStay) => saveTripStay(tripId, body),
    onSuccess: (next: TTripStay) => {
      queryClient.setQueryData(stayKeys.trip(tripId, lang, type, area), next);
      void queryClient.invalidateQueries({ queryKey: stayKeys.all });
      void queryClient.invalidateQueries({ queryKey: tripKeys.all });
    },
  });

  return {
    data: query.data,
    isLoading: query.isLoading,
    isFetching: query.isFetching,
    notFound: query.error instanceof ApiError && query.error.status === 404,
    retry: () => void query.refetch(),
    type,
    setType: (t: string) => setType((cur) => (cur === t ? "" : t)),
    area,
    setArea: (a: string) => setArea((cur) => (cur === a ? "" : a)),
    save,
  };
}
