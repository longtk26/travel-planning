import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { tripKeys } from "@/features/trips/query-keys";
import type { TTripTransport } from "@/features/trips/types";
import { ApiError } from "@/lib/api-client";
import { fetchTripTransport, saveTripTransport } from "../api/transport-api";
import { transportKeys } from "../query-keys";
import type { TSaveTransport } from "../types";

/** Server state of a trip's transport page. Saving replaces the cached page and refreshes the trip's itinerary. */
export function useTripTransport(tripId: string, lang: string) {
  const queryClient = useQueryClient();
  const key = transportKeys.trip(tripId, lang);

  const query = useQuery({
    queryKey: key,
    queryFn: ({ signal }) => fetchTripTransport(tripId, lang, signal),
    retry: (count, error) => !(error instanceof ApiError && error.status === 404) && count < 2,
  });

  const save = useMutation({
    mutationFn: (body: TSaveTransport) => saveTripTransport(tripId, body),
    onSuccess: (next: TTripTransport) => {
      queryClient.setQueryData(key, next);
      void queryClient.invalidateQueries({ queryKey: tripKeys.all });
    },
  });

  return {
    data: query.data,
    isLoading: query.isLoading,
    notFound: query.error instanceof ApiError && query.error.status === 404,
    retry: () => void query.refetch(),
    save,
  };
}
